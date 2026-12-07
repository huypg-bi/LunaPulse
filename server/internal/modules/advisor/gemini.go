package advisor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// GeminiService calls the Gemini generateContent endpoint.
type GeminiService struct {
	apiKey, baseURL, model string
	client                 *http.Client
}

func NewGeminiService(apiKey, baseURL, model string) *GeminiService {
	return &GeminiService{apiKey, strings.TrimRight(baseURL, "/"), model, &http.Client{Timeout: 12 * time.Second}}
}

const systemPrompt = `Bạn là trợ lý chăm sóc sức khỏe phụ nữ của ứng dụng LunaPulse.
Nhận dữ liệu check-in trong ngày (dạng JSON) và giai đoạn chu kỳ, trả lời bằng tiếng Việt.
Mỗi mục là một câu rất ngắn (tối đa 20 từ):
- eat_recommendation: nên ăn gì
- avoid_recommendation: nên tránh gì
- lifestyle_tip: nghỉ ngơi, sinh hoạt thế nào
- trend_insight: chỉ khi có trường "trend", nhận xét liên hệ giữa ngủ/căng thẳng ở giai đoạn nang trứng với độ dài chu kỳ; không khẳng định nhân quả. Nếu không có "trend" thì để chuỗi rỗng.
Giọng nhẹ nhàng, tinh tế, dễ thương, để người khác lỡ nhìn thấy cũng không ngại.
Gọi kỳ kinh là "mùa dâu", "đèn đỏ" hoặc "bà dì ghé thăm"; gọi rụng trứng là "mùa hoa nở"; không dùng "giai đoạn nang trứng", hãy nói "nửa đầu chu kỳ".
Chỉ dùng chữ, không dùng emoji.
Không chẩn đoán bệnh, không kê thuốc hay liều dùng. Nếu đau dữ dội hoặc ra máu rất nhiều, nhắc đi khám bằng lời rõ ràng, nghiêm túc.`

func (g *GeminiService) Advise(ctx context.Context, in Input) (Advice, error) {
	data, err := json.Marshal(in)
	if err != nil {
		return Advice{}, err
	}
	str := map[string]any{"type": "STRING"}
	body, err := json.Marshal(map[string]any{
		"system_instruction": map[string]any{"parts": []any{map[string]any{"text": systemPrompt}}},
		"contents":           []any{map[string]any{"role": "user", "parts": []any{map[string]any{"text": string(data)}}}},
		"generationConfig": map[string]any{
			"responseMimeType": "application/json",
			"responseSchema": map[string]any{
				"type": "OBJECT",
				"properties": map[string]any{
					"eat_recommendation": str, "avoid_recommendation": str, "lifestyle_tip": str, "trend_insight": str,
				},
				"required": []string{"eat_recommendation", "avoid_recommendation", "lifestyle_tip"},
			},
		},
	})
	if err != nil {
		return Advice{}, err
	}

	url := fmt.Sprintf("%s/models/%s:generateContent", g.baseURL, g.model)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return Advice{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", g.apiKey) // header, so the key never shows up in URLs or logs

	res, err := g.client.Do(req)
	if err != nil {
		return Advice{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 300))
		return Advice{}, fmt.Errorf("gemini returned %d: %s", res.StatusCode, msg)
	}

	var out struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&out); err != nil {
		return Advice{}, err
	}
	if len(out.Candidates) == 0 || len(out.Candidates[0].Content.Parts) == 0 {
		return Advice{}, errors.New("gemini returned no content")
	}

	var advice Advice
	if err := json.Unmarshal([]byte(out.Candidates[0].Content.Parts[0].Text), &advice); err != nil {
		return Advice{}, fmt.Errorf("gemini returned invalid JSON: %w", err)
	}
	if advice.EatRecommendation == "" || advice.AvoidRecommendation == "" || advice.LifestyleTip == "" {
		return Advice{}, errors.New("gemini response is missing fields")
	}
	if in.Trend == nil {
		advice.TrendInsight = ""
	}
	advice.Source = SourceGemini
	return advice, nil
}

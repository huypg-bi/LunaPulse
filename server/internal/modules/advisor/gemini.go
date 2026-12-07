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

const reviewPrompt = `Bạn là trợ lý của ứng dụng LunaPulse.
Nhận số liệu (JSON) của một chu kỳ vừa khép lại: độ dài chu kỳ, độ dài thường lệ (0 nghĩa là chưa có), số ngày đã check-in ở nửa đầu chu kỳ,
số ngày mất ngủ, ngủ muộn, căng thẳng và số ngày có uống bổ sung.
Viết "comment": 1 đến 2 câu tiếng Việt ấm áp, tối đa 45 từ, liên hệ thói quen sinh hoạt với độ dài chu kỳ.
Chỉ dựa trên số được cho; chỉ nói "có thể liên quan", không khẳng định nhân quả. Không có check-in thì khuyến khích ghi nhận.
Gọi kỳ kinh là "mùa dâu" hoặc "bà dì". Chỉ dùng chữ, không dùng emoji. Không chẩn đoán, không khuyên dùng thuốc.`

func (g *GeminiService) Review(ctx context.Context, in ReviewInput) (Comment, error) {
	var c Comment
	err := g.generate(ctx, reviewPrompt, in, []string{"comment"}, []string{"comment"}, &c)
	if err != nil {
		return Comment{}, err
	}
	if strings.TrimSpace(c.Text) == "" {
		return Comment{}, errors.New("gemini response is missing the comment")
	}
	c.Source = SourceGemini
	return c, nil
}

// generate sends in as JSON and decodes the reply, whose string fields are
// named by fields, into out.
func (g *GeminiService) generate(ctx context.Context, prompt string, in any, fields, required []string, out any) error {
	data, err := json.Marshal(in)
	if err != nil {
		return err
	}
	properties := map[string]any{}
	for _, name := range fields {
		properties[name] = map[string]any{"type": "STRING"}
	}
	body, err := json.Marshal(map[string]any{
		"system_instruction": map[string]any{"parts": []any{map[string]any{"text": prompt}}},
		"contents":           []any{map[string]any{"role": "user", "parts": []any{map[string]any{"text": string(data)}}}},
		"generationConfig": map[string]any{
			"responseMimeType": "application/json",
			"responseSchema":   map[string]any{"type": "OBJECT", "properties": properties, "required": required},
		},
	})
	if err != nil {
		return err
	}

	url := fmt.Sprintf("%s/models/%s:generateContent", g.baseURL, g.model)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", g.apiKey) // header, so the key never shows up in URLs or logs

	res, err := g.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(res.Body, 300))
		return fmt.Errorf("gemini returned %d: %s", res.StatusCode, msg)
	}

	var reply struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&reply); err != nil {
		return err
	}
	if len(reply.Candidates) == 0 || len(reply.Candidates[0].Content.Parts) == 0 {
		return errors.New("gemini returned no content")
	}
	if err := json.Unmarshal([]byte(reply.Candidates[0].Content.Parts[0].Text), out); err != nil {
		return fmt.Errorf("gemini returned invalid JSON: %w", err)
	}
	return nil
}

func (g *GeminiService) Advise(ctx context.Context, in Input) (Advice, error) {
	var advice Advice
	err := g.generate(ctx, systemPrompt, in,
		[]string{"eat_recommendation", "avoid_recommendation", "lifestyle_tip", "trend_insight"},
		[]string{"eat_recommendation", "avoid_recommendation", "lifestyle_tip"}, &advice)
	if err != nil {
		return Advice{}, err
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

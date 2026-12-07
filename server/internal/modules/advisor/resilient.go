package advisor

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
)

const maxCacheEntries = 500

// resilient falls back to rules when the LLM fails and remembers its answers so
// that reloading the app does not spend API quota.
type resilient struct {
	primary AIService
	mu      sync.Mutex
	cache   map[string]Advice
	reviews map[ReviewInput]Comment
}

// New picks Gemini when fully configured, otherwise the rule-based advisor.
func New(apiKey, baseURL, model string) AIService {
	if apiKey == "" {
		slog.Info("advisor: GEMINI_API_KEY not set, using rule-based advice")
		return RuleService{}
	}
	if baseURL == "" || model == "" {
		slog.Warn("advisor: GEMINI_API_URL and GEMINI_MODEL are required with GEMINI_API_KEY; using rule-based advice")
		return RuleService{}
	}
	slog.Info("advisor: using Gemini", "model", model)
	return &resilient{
		primary: NewGeminiService(apiKey, baseURL, model),
		cache:   map[string]Advice{},
		reviews: map[ReviewInput]Comment{},
	}
}

func (r *resilient) Review(ctx context.Context, in ReviewInput) (Comment, error) {
	// An unusual length gets the fixed medical note, not the LLM's wording.
	if outOfRange(in.CycleDays) {
		return RuleService{}.Review(ctx, in)
	}
	r.mu.Lock()
	cached, ok := r.reviews[in]
	r.mu.Unlock()
	if ok {
		return cached, nil
	}

	comment, err := r.primary.Review(ctx, in)
	if err != nil {
		slog.Warn("advisor: LLM failed, falling back to rules", "error", err)
		return RuleService{}.Review(ctx, in)
	}

	r.mu.Lock()
	if len(r.reviews) >= maxCacheEntries {
		clear(r.reviews)
	}
	r.reviews[in] = comment
	r.mu.Unlock()
	return comment, nil
}

func (r *resilient) Advise(ctx context.Context, in Input) (Advice, error) {
	keyBytes, err := json.Marshal(in)
	if err != nil {
		return Advice{}, err
	}
	key := string(keyBytes)

	r.mu.Lock()
	cached, ok := r.cache[key]
	r.mu.Unlock()
	if ok {
		return cached, nil
	}

	advice, err := r.primary.Advise(ctx, in)
	if err != nil {
		slog.Warn("advisor: LLM failed, falling back to rules", "error", err)
		return RuleService{}.Advise(ctx, in)
	}

	r.mu.Lock()
	if len(r.cache) >= maxCacheEntries {
		clear(r.cache)
	}
	r.cache[key] = advice
	r.mu.Unlock()
	return advice, nil
}

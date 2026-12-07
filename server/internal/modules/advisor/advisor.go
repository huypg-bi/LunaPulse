// Package advisor is layer 3: short nutrition and lifestyle advice, written by
// an LLM when configured and by rules otherwise.
package advisor

import "context"

const (
	SourceRules  = "rules"
	SourceGemini = "gemini"

	PhaseUnknown    = "unknown"
	PhaseMenstrual  = "menstrual"
	PhaseFollicular = "follicular"
	PhaseOvulatory  = "ovulatory"
	PhaseLuteal     = "luteal"
	PhaseLate       = "late"
)

// Input is everything the advisor may see. It deliberately carries no identity
// and no free-text note, so nothing personal leaves the server.
type Input struct {
	Phase     string   `json:"phase"`
	CycleDay  int      `json:"cycle_day"`
	Lifestyle []string `json:"lifestyle"`
	Flow      string   `json:"flow"`
	Signals   []string `json:"ovulation_signals"`
	BodyState string   `json:"body_state"`
	Trend     *Trend   `json:"trend,omitempty"`
}

type Advice struct {
	EatRecommendation   string `json:"eat_recommendation"`
	AvoidRecommendation string `json:"avoid_recommendation"`
	LifestyleTip        string `json:"lifestyle_tip"`
	TrendInsight        string `json:"trend_insight,omitempty"`
	Source              string `json:"source"`
}

// AIService turns today's check-in into advice and comments on closed cycles.
type AIService interface {
	Advise(ctx context.Context, in Input) (Advice, error)
	Review(ctx context.Context, in ReviewInput) (Comment, error)
}

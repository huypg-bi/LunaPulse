package advisor

import (
	"fmt"
	"math"

	"lunapulse/server/internal/modules/cycle"
	"lunapulse/server/internal/modules/dailylog"
)

// Trend compares cycle length with sleep and stress in the follicular phase.
type Trend struct {
	CompletedCycles int     `json:"completed_cycles"`
	DisturbedCycles int     `json:"disturbed_cycles"`
	CalmCycles      int     `json:"calm_cycles"`
	DisturbedAvg    float64 `json:"disturbed_avg_length"`
	CalmAvg         float64 `json:"calm_avg_length"`
}

const (
	minLoggedDays  = 3   // follicular check-ins needed to judge a cycle
	disturbedShare = 0.4 // share of days with poor sleep or stress
	notableGapDays = 2.0
)

// AnalyzeTrend returns nil until two cycles have been completed.
func AnalyzeTrend(cycles []cycle.Cycle, logs []dailylog.Log) *Trend {
	sorted := cycle.Sorted(cycles)
	if len(sorted) < 3 {
		return nil
	}
	t := &Trend{CompletedCycles: len(sorted) - 1}
	var disturbedSum, calmSum int
	for i := 0; i+1 < len(sorted); i++ {
		start, next := sorted[i].StartDate, sorted[i+1].StartDate
		follicularEnd := next.AddDays(-14)
		logged, disturbed := 0, 0
		for _, l := range logs {
			if l.Date.Before(start) || !l.Date.Before(follicularEnd) {
				continue
			}
			logged++
			if l.Has(dailylog.Insomnia) || l.Has(dailylog.SleepLate) || l.Has(dailylog.Stress) {
				disturbed++
			}
		}
		if logged < minLoggedDays {
			continue
		}
		length := next.Sub(start)
		if float64(disturbed)/float64(logged) >= disturbedShare {
			t.DisturbedCycles++
			disturbedSum += length
		} else {
			t.CalmCycles++
			calmSum += length
		}
	}
	if t.DisturbedCycles > 0 {
		t.DisturbedAvg = round1(float64(disturbedSum) / float64(t.DisturbedCycles))
	}
	if t.CalmCycles > 0 {
		t.CalmAvg = round1(float64(calmSum) / float64(t.CalmCycles))
	}
	return t
}

func describeTrend(t *Trend) string {
	switch {
	case t == nil:
		return ""
	case t.DisturbedCycles > 0 && t.CalmCycles > 0 && t.DisturbedAvg-t.CalmAvg >= notableGapDays:
		return fmt.Sprintf("Những chu kỳ bạn ngủ kém hoặc căng thẳng nhiều trước mùa hoa nở dài hơn khoảng %.0f ngày. "+
			"Đây là mối liên hệ quan sát được, chưa chắc là nguyên nhân.", t.DisturbedAvg-t.CalmAvg)
	case t.DisturbedCycles > 0 && t.CalmCycles > 0:
		return "Chưa thấy chuyện ngủ nghỉ hay căng thẳng khiến bà dì của bạn ghé muộn rõ rệt."
	default:
		return "Check-in giấc ngủ và căng thẳng đều ở nửa đầu chu kỳ để mình so sánh giữa các mùa dâu nhé."
	}
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

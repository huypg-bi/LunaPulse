// The look back at a cycle that has just closed.
package tracking

import (
	"context"
	"math"
	"slices"

	"lunapulse/server/internal/modules/advisor"
	"lunapulse/server/internal/modules/cycle"
	"lunapulse/server/internal/modules/dailylog"
	"lunapulse/server/internal/platform/dates"
)

const (
	reviewDays    = 5  // how long after a period ends its review is offered
	lutealDays    = 14 // the part of a cycle after ovulation
	minUsualCycle = 15 // gaps outside this range are likely logging mistakes
	maxUsualCycle = 90
	usualCycles   = 6 // earlier cycles that make up "usual"
)

// CycleReview describes the cycle that closed when period PeriodID started:
// from the previous start up to the day before this one.
type CycleReview struct {
	PeriodID   string     `json:"period_id"`
	CycleStart dates.Date `json:"cycle_start"`
	CycleEnd   dates.Date `json:"cycle_end"`
	PeriodDays *int       `json:"period_days"` // length of the period that started it all again

	advisor.ReviewInput
	Comment string `json:"comment"`
	Source  string `json:"source"`
}

// buildReview returns nil when no earlier period closes a cycle at id.
func buildReview(cycles []cycle.Cycle, logs []dailylog.Log, id string) *CycleReview {
	sorted := cycle.Sorted(cycles)
	i := slices.IndexFunc(sorted, func(c cycle.Cycle) bool { return c.ID == id })
	if i < 1 {
		return nil
	}
	start, next := sorted[i-1].StartDate, sorted[i].StartDate
	r := &CycleReview{PeriodID: id, CycleStart: start, CycleEnd: next.AddDays(-1)}
	r.CycleDays = next.Sub(start)
	if days, ok := sorted[i].PeriodDays(); ok {
		r.PeriodDays = &days
	}

	ovulation := next.AddDays(-lutealDays)
	for _, l := range logs {
		if l.Date.Before(start) || !l.Date.Before(next) {
			continue
		}
		if l.SupplementTaken {
			r.SupplementDays++
		}
		if !l.Date.Before(ovulation) {
			continue
		}
		r.LoggedDays++
		insomnia, late, stress := l.Has(dailylog.Insomnia), l.Has(dailylog.SleepLate), l.Has(dailylog.Stress)
		if insomnia {
			r.InsomniaDays++
		}
		if late {
			r.LateSleepDays++
		}
		if stress {
			r.StressDays++
		}
		if insomnia || late || stress {
			r.DisturbedDays++
		}
	}

	var total, count int
	for j := i - 1; j > 0 && count < usualCycles; j-- {
		if n := sorted[j].StartDate.Sub(sorted[j-1].StartDate); n >= minUsualCycle && n <= maxUsualCycle {
			total += n
			count++
		}
	}
	if count > 0 {
		r.UsualCycleDays = int(math.Round(float64(total) / float64(count)))
	}
	return r
}

func (s *Service) comment(ctx context.Context, r *CycleReview) (*CycleReview, error) {
	if r == nil {
		return nil, nil
	}
	c, err := s.ai.Review(ctx, r.ReviewInput)
	if err != nil {
		return nil, err
	}
	r.Comment, r.Source = c.Text, c.Source
	return r, nil
}

// LatestReview is non-nil for a few days after the latest period has ended.
func (s *Service) LatestReview(ctx context.Context, userID string) (*CycleReview, error) {
	snap, err := s.load(ctx, userID)
	if err != nil {
		return nil, err
	}
	last, ok := cycle.Latest(snap.cycles, snap.today)
	if !ok || last.EndDate == nil {
		return nil, nil
	}
	if since := snap.today.Sub(*last.EndDate); since < 0 || since >= reviewDays {
		return nil, nil
	}
	return s.comment(ctx, buildReview(snap.cycles, snap.logs, last.ID))
}

// Review looks back at any cycle in the history.
func (s *Service) Review(ctx context.Context, userID, periodID string) (*CycleReview, error) {
	snap, err := s.load(ctx, userID)
	if err != nil {
		return nil, err
	}
	// Old cycles may reach further back than the engines look.
	if sorted := cycle.Sorted(snap.cycles); len(sorted) > 0 {
		if snap.logs, err = s.logs.ListSince(ctx, userID, sorted[0].StartDate); err != nil {
			return nil, err
		}
	}
	r := buildReview(snap.cycles, snap.logs, periodID)
	if r == nil {
		return nil, cycle.ErrNotFound
	}
	return s.comment(ctx, r)
}

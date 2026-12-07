package tracking

import (
	"context"
	"math"
	"slices"

	"lunapulse/server/internal/modules/cycle"
	"lunapulse/server/internal/modules/dailylog"
	"lunapulse/server/internal/modules/triage"
	"lunapulse/server/internal/modules/user"
	"lunapulse/server/internal/platform/dates"
)

type SummaryRow struct {
	StartDate      dates.Date  `json:"start_date"`
	EndDate        *dates.Date `json:"end_date"`
	PeriodDays     *int        `json:"period_days"`
	CycleDays      *int        `json:"cycle_days"` // nil for the current, unfinished cycle
	MaxFlow        string      `json:"max_flow"`
	VeryHeavyDays  int         `json:"very_heavy_days"`
	WorstPain      string      `json:"worst_pain"`
	SeverePainDays int         `json:"severe_pain_days"`
	// Medication and supplements within this cycle.
	LengthDays     int            `json:"length_days"` // days so far for the current cycle
	SupplementDays int            `json:"supplement_days"`
	Supplements    map[string]int `json:"supplements"` // days per kind
}

// DoctorSummary is the one-page history to show a gynaecologist.
type DoctorSummary struct {
	GeneratedOn  dates.Date     `json:"generated_on"`
	User         user.User      `json:"user"`
	Rows         []SummaryRow   `json:"rows"` // newest first
	AverageCycle *float64       `json:"average_cycle_days"`
	MinCycle     *int           `json:"min_cycle_days"`
	MaxCycle     *int           `json:"max_cycle_days"`
	Alerts       []triage.Alert `json:"alerts"`
}

var (
	flowRank = []string{dailylog.FlowNone, dailylog.FlowLight, dailylog.FlowMedium, dailylog.FlowHeavy, dailylog.FlowVeryHeavy}
	painRank = []string{dailylog.BodyMildPain, dailylog.BodyModeratePain, dailylog.BodySeverePain}
)

func (s *Service) DoctorSummary(ctx context.Context, userID string) (DoctorSummary, error) {
	var out DoctorSummary
	u, err := s.users.Get(ctx, userID)
	if err != nil {
		return out, err
	}
	snap, err := s.load(ctx, userID)
	if err != nil {
		return out, err
	}
	_, alerts, err := s.refresh(ctx, userID, snap)
	if err != nil {
		return out, err
	}

	out = DoctorSummary{GeneratedOn: snap.today, User: u, Alerts: alerts, Rows: buildRows(snap)}

	var total, count, lo, hi int
	for _, r := range out.Rows {
		if r.CycleDays == nil {
			continue
		}
		n := *r.CycleDays
		total += n
		count++
		if count == 1 || n < lo {
			lo = n
		}
		hi = max(hi, n)
	}
	if count > 0 {
		avg := math.Round(float64(total)/float64(count)*10) / 10
		out.AverageCycle, out.MinCycle, out.MaxCycle = &avg, &lo, &hi
	}
	return out, nil
}

func buildRows(snap snapshot) []SummaryRow {
	sorted := cycle.Sorted(snap.cycles)
	rows := []SummaryRow{}
	for i := len(sorted) - 1; i >= 0 && len(rows) < summaryPeriods; i-- {
		c := sorted[i]
		row := SummaryRow{StartDate: c.StartDate, EndDate: c.EndDate}
		if days, ok := c.PeriodDays(); ok {
			row.PeriodDays = &days
		}
		until := snap.today.AddDays(1)
		if i+1 < len(sorted) {
			until = sorted[i+1].StartDate
			length := until.Sub(c.StartDate)
			row.CycleDays = &length
		}
		row.LengthDays = until.Sub(c.StartDate)
		row.Supplements = map[string]int{}
		flowBest, painBest := -1, -1
		for _, l := range snap.logs {
			if l.Date.Before(c.StartDate) || !l.Date.Before(until) {
				continue
			}
			if l.SupplementTaken {
				row.SupplementDays++
			}
			for _, kind := range l.Supplements {
				row.Supplements[kind]++
			}
			flowBest = max(flowBest, slices.Index(flowRank, l.Flow))
			painBest = max(painBest, slices.Index(painRank, l.BodyState))
			if l.Flow == dailylog.FlowVeryHeavy {
				row.VeryHeavyDays++
			}
			if l.BodyState == dailylog.BodySeverePain {
				row.SeverePainDays++
			}
		}
		if flowBest >= 0 {
			row.MaxFlow = flowRank[flowBest]
		}
		if painBest >= 0 {
			row.WorstPain = painRank[painBest]
		}
		rows = append(rows, row)
	}
	return rows
}

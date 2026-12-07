// Looking back: the month calendar, and correcting or removing past entries.
// Every change recomputes the prediction and the health alerts.
package tracking

import (
	"context"
	"time"

	"lunapulse/server/internal/modules/cycle"
	"lunapulse/server/internal/modules/dailylog"
	"lunapulse/server/internal/platform/dates"
)

// recompute reloads the user's data and refreshes everything derived from it.
func (s *Service) recompute(ctx context.Context, userID string) error {
	snap, err := s.load(ctx, userID)
	if err != nil {
		return err
	}
	_, _, err = s.refresh(ctx, userID, snap)
	return err
}

// Calendar is one month of recorded data.
type Calendar struct {
	Today         dates.Date     `json:"today"`
	Month         string         `json:"month"` // YYYY-MM
	Logs          []dailylog.Log `json:"logs"`
	Periods       []cycle.Cycle  `json:"periods"` // those touching this month
	PredictedDate *dates.Date    `json:"predicted_date"`
	EarliestDate  dates.Date     `json:"earliest_date"` // older days cannot be edited
}

// Calendar returns a month; month is "YYYY-MM", empty for the current one.
func (s *Service) Calendar(ctx context.Context, userID, month string) (Calendar, error) {
	today := s.Today()
	first := dates.New(today.Time().Year(), today.Time().Month(), 1)
	if month != "" {
		t, err := time.Parse("2006-01", month)
		if err != nil {
			return Calendar{}, invalid("Tháng không đúng định dạng.")
		}
		first = dates.Of(t)
	}
	last := dates.Of(first.Time().AddDate(0, 1, -1))

	snap, err := s.load(ctx, userID)
	if err != nil {
		return Calendar{}, err
	}
	logs, err := s.logs.ListBetween(ctx, userID, first, last)
	if err != nil {
		return Calendar{}, err
	}
	out := Calendar{
		Today:        today,
		Month:        first.Time().Format("2006-01"),
		Logs:         logs,
		Periods:      []cycle.Cycle{},
		EarliestDate: today.AddDays(-maxBackfillDays),
	}
	if out.Logs == nil {
		out.Logs = []dailylog.Log{}
	}
	for _, c := range snap.cycles {
		end := c.StartDate.AddDays(maxPeriodLength)
		if c.EndDate != nil {
			end = *c.EndDate
		}
		if !c.StartDate.After(last) && !end.Before(first) {
			out.Periods = append(out.Periods, c)
		}
	}
	if p := snap.predict(); p.HasPeriodData || p.SignalDate != nil {
		out.PredictedDate = &p.PredictedDate
	}
	return out, nil
}

// DeleteCheckin removes what was recorded on one day.
func (s *Service) DeleteCheckin(ctx context.Context, userID string, date dates.Date) error {
	if err := s.logs.Delete(ctx, userID, date); err != nil {
		return err
	}
	return s.recompute(ctx, userID)
}

// UpdatePeriod corrects the dates of a recorded period.
func (s *Service) UpdatePeriod(ctx context.Context, userID, id string, start dates.Date, end *dates.Date) error {
	cycles, err := s.cycles.List(ctx, userID)
	if err != nil {
		return err
	}
	if err := checkPeriodEdit(cycles, id, start, end, s.Today()); err != nil {
		return err
	}
	if err := s.cycles.Update(ctx, userID, id, start, end); err != nil {
		return err
	}
	return s.recompute(ctx, userID)
}

// checkPeriodEdit validates new dates for period id against all the others.
func checkPeriodEdit(cycles []cycle.Cycle, id string, start dates.Date, end *dates.Date, today dates.Date) error {
	found := false
	for _, c := range cycles {
		found = found || c.ID == id
	}
	if !found {
		return cycle.ErrNotFound
	}
	if start.After(today) || today.Sub(start) > maxBackfillDays {
		return invalid("Ngày bắt đầu không được ở tương lai hoặc quá xa trong quá khứ.")
	}
	last := start
	if end != nil {
		switch {
		case end.After(today):
			return invalid("Ngày kết thúc không được ở tương lai.")
		case end.Before(start):
			return invalid("Ngày kết thúc phải từ ngày " + start.Short() + " trở đi.")
		case end.Sub(start) >= maxPeriodLength:
			return invalid("Ngày kết thúc cách ngày bắt đầu quá xa.")
		}
		last = *end
	}
	for _, c := range cycles {
		if c.ID == id {
			continue
		}
		otherLast := c.StartDate
		if c.EndDate != nil {
			otherLast = *c.EndDate
		}
		gap := start.Sub(c.StartDate)
		overlaps := !start.After(otherLast) && !last.Before(c.StartDate)
		if (gap > -minStartDistance && gap < minStartDistance) || overlaps {
			return invalid("Ngày này chồng lên mùa dâu bắt đầu ngày " + c.StartDate.Short() + ".")
		}
	}
	return nil
}

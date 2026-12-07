// Package cycle stores menstrual periods and derives cycle lengths.
package cycle

import (
	"sort"

	"lunapulse/server/internal/platform/dates"
)

// Cycle is one menstrual period; a cycle runs from its start to the next start.
type Cycle struct {
	ID        string      `json:"id"`
	StartDate dates.Date  `json:"start_date"`
	EndDate   *dates.Date `json:"end_date"`
}

// PeriodDays returns the bleeding length of a finished period.
func (c Cycle) PeriodDays() (int, bool) {
	if c.EndDate == nil {
		return 0, false
	}
	return c.EndDate.Sub(c.StartDate) + 1, true
}

// Sorted returns a copy ordered from oldest to newest.
func Sorted(cycles []Cycle) []Cycle {
	out := append([]Cycle(nil), cycles...)
	sort.Slice(out, func(i, j int) bool { return out[i].StartDate.Before(out[j].StartDate) })
	return out
}

// Lengths returns the day gaps between consecutive starts, oldest first.
func Lengths(cycles []Cycle) []int {
	s := Sorted(cycles)
	var out []int
	for i := 1; i < len(s); i++ {
		out = append(out, s[i].StartDate.Sub(s[i-1].StartDate))
	}
	return out
}

// Latest returns the most recent period starting on or before today.
func Latest(cycles []Cycle, today dates.Date) (Cycle, bool) {
	s := Sorted(cycles)
	for i := len(s) - 1; i >= 0; i-- {
		if !s[i].StartDate.After(today) {
			return s[i], true
		}
	}
	return Cycle{}, false
}

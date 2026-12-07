// Package seed builds sample data, relative to today, for manual testing.
package seed

import (
	"lunapulse/server/internal/modules/cycle"
	"lunapulse/server/internal/modules/dailylog"
	"lunapulse/server/internal/platform/dates"
)

// Data is what a scenario writes for the default user.
type Data struct {
	Cycles []cycle.Cycle
	Logs   []dailylog.Log
}

// Names lists the scenarios in help order.
var Names = []string{"empty", "ovulation", "watch", "redflag", "history"}

// Build returns the data of a scenario, or false for an unknown name.
func Build(name string, today dates.Date) (Data, bool) {
	ago := func(n int) dates.Date { return today.AddDays(-n) }
	period := func(startAgo, days int) cycle.Cycle {
		end := ago(startAgo - days + 1)
		return cycle.Cycle{StartDate: ago(startAgo), EndDate: &end}
	}
	entry := func(daysAgo int, l dailylog.Log) dailylog.Log {
		l.Date = ago(daysAgo)
		return l
	}

	switch name {
	case "empty":
		// No data at all: cold start.
		return Data{}, true

	case "ovulation":
		// One period 19 days ago, then fertile signs yesterday: the expected
		// date moves from "start + 29" to "signal + 14".
		return Data{
			Cycles: []cycle.Cycle{period(19, 5)},
			Logs: []dailylog.Log{
				entry(19, dailylog.Log{Flow: dailylog.FlowMedium, BodyState: dailylog.BodyMildPain}),
				entry(1, dailylog.Log{
					Lifestyle:        []string{dailylog.SleepGood},
					Flow:             dailylog.FlowNone,
					OvulationSignals: []string{dailylog.SignalMucus, dailylog.SignalOneSidePain},
					BodyState:        dailylog.BodyGreat,
				}),
			},
		}, true

	case "watch":
		// A normal cycle then one of 19 days: a notice, not a red flag.
		return Data{Cycles: []cycle.Cycle{period(53, 5), period(24, 5), period(5, 4)}}, true

	case "redflag":
		// Two 19-day cycles, then an unfinished period in day 9 with two very
		// heavy days and severe pain.
		return Data{
			Cycles: []cycle.Cycle{period(46, 6), period(27, 5), {StartDate: ago(8)}},
			Logs: []dailylog.Log{
				entry(8, dailylog.Log{Flow: dailylog.FlowHeavy, BodyState: dailylog.BodyModeratePain}),
				entry(7, dailylog.Log{Flow: dailylog.FlowVeryHeavy, BodyState: dailylog.BodySeverePain, Lifestyle: []string{dailylog.Insomnia}}),
				entry(6, dailylog.Log{Flow: dailylog.FlowVeryHeavy, BodyState: dailylog.BodySeverePain}),
				entry(5, dailylog.Log{Flow: dailylog.FlowHeavy, BodyState: dailylog.BodyModeratePain}),
				entry(1, dailylog.Log{Flow: dailylog.FlowMedium, BodyState: dailylog.BodyFatigue}),
			},
		}, true

	case "history":
		// Four completed irregular cycles; the long ones had poor sleep and
		// stress early on, which the trend analysis picks up.
		starts := []int{128, 100, 65, 36, 10} // lengths 28, 35, 29, 26
		var d Data
		for _, s := range starts {
			d.Cycles = append(d.Cycles, period(s, 5))
			d.Logs = append(d.Logs, entry(s, dailylog.Log{Flow: dailylog.FlowMedium, BodyState: dailylog.BodyMildPain}))
		}
		for i, start := range starts[:len(starts)-1] {
			state := []string{dailylog.SleepGood}
			if i == 1 { // the 35-day cycle
				state = []string{dailylog.Insomnia, dailylog.Stress}
			}
			for offset := 6; offset <= 9; offset++ {
				d.Logs = append(d.Logs, entry(start-offset, dailylog.Log{Lifestyle: state, Flow: dailylog.FlowNone}))
			}
		}
		return d, true
	}
	return Data{}, false
}

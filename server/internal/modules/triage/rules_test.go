package triage

import (
	"testing"

	"lunapulse/server/internal/modules/cycle"
	"lunapulse/server/internal/modules/dailylog"
	"lunapulse/server/internal/platform/dates"
)

var today = dates.New(2026, 3, 15)

func period(startAgo, days int) cycle.Cycle {
	c := cycle.Cycle{StartDate: today.AddDays(-startAgo)}
	if days > 0 {
		end := c.StartDate.AddDays(days - 1)
		c.EndDate = &end
	}
	return c
}

func logAt(daysAgo int, flow, body string) dailylog.Log {
	return dailylog.Log{Date: today.AddDays(-daysAgo), Flow: flow, BodyState: body}
}

func TestThresholds(t *testing.T) {
	cases := []struct {
		name   string
		cycles []cycle.Cycle
		logs   []dailylog.Log
		want   string // "" = no alert
	}{
		{"45 days without period is fine", []cycle.Cycle{period(45, 5)}, nil, ""},
		{"46 days without period", []cycle.Cycle{period(46, 5)}, nil, RuleAmenorrhea},
		{"21 day cycle is fine", []cycle.Cycle{period(26, 5), period(5, 5)}, nil, ""},
		{"single 20 day cycle is a notice", []cycle.Cycle{period(25, 5), period(5, 5)}, nil, RuleShortWatch},
		{"single 17 day cycle is a notice", []cycle.Cycle{period(22, 5), period(5, 5)}, nil, RuleShortWatch},
		{"single 16 day cycle is a red flag", []cycle.Cycle{period(21, 5), period(5, 5)}, nil, RuleShortCycle},
		{"two short cycles in a row", []cycle.Cycle{period(45, 5), period(25, 5), period(5, 5)}, nil, RuleShortCycle},
		{"short then normal clears", []cycle.Cycle{period(53, 5), period(34, 5), period(5, 5)}, nil, ""},
		{"normal then short is a notice", []cycle.Cycle{period(53, 5), period(24, 5), period(5, 5)}, nil, RuleShortWatch},
		{"earlier very short cycle still counts", []cycle.Cycle{period(50, 5), period(35, 5), period(5, 5)}, nil, RuleShortCycle},
		{"very short cycle expires after 90 days", []cycle.Cycle{period(135, 5), period(120, 5), period(90+1, 5), period(62, 5), period(34, 5), period(5, 5)}, nil, ""},
		{"7 day period is fine", []cycle.Cycle{period(10, 7)}, nil, ""},
		{"8 day period", []cycle.Cycle{period(10, 8)}, nil, RuleLongPeriod},
		{"still bleeding on day 8", []cycle.Cycle{period(7, 0)},
			[]dailylog.Log{logAt(0, dailylog.FlowLight, "")}, RuleLongPeriod},
		{"backdated period without end date", []cycle.Cycle{period(17, 0)},
			[]dailylog.Log{logAt(17, dailylog.FlowMedium, "")}, ""},
		{"open period but bleeding stopped", []cycle.Cycle{period(7, 0)},
			[]dailylog.Log{logAt(1, dailylog.FlowNone, "")}, ""},
		{"one very heavy day is fine", []cycle.Cycle{period(2, 0)},
			[]dailylog.Log{logAt(1, dailylog.FlowVeryHeavy, "")}, ""},
		{"very heavy on separate days is fine", []cycle.Cycle{period(4, 0)},
			[]dailylog.Log{logAt(3, dailylog.FlowVeryHeavy, ""), logAt(1, dailylog.FlowVeryHeavy, "")}, ""},
		{"two very heavy days in a row", []cycle.Cycle{period(3, 0)},
			[]dailylog.Log{logAt(2, dailylog.FlowVeryHeavy, ""), logAt(1, dailylog.FlowVeryHeavy, "")}, RuleHeavyBleeding},
		{"one severe pain day during period is fine", []cycle.Cycle{period(1, 0)},
			[]dailylog.Log{logAt(0, dailylog.FlowMedium, dailylog.BodySeverePain)}, ""},
		{"severe pain two days", []cycle.Cycle{period(1, 0)}, []dailylog.Log{
			logAt(1, dailylog.FlowMedium, dailylog.BodySeverePain), logAt(0, dailylog.FlowMedium, dailylog.BodySeverePain),
		}, RuleSeverePain},
		{"severe pain with heavy flow", []cycle.Cycle{period(1, 0)},
			[]dailylog.Log{logAt(0, dailylog.FlowHeavy, dailylog.BodySeverePain)}, RuleSeverePain},
		{"severe pain outside period", []cycle.Cycle{period(15, 5)},
			[]dailylog.Log{logAt(0, dailylog.FlowNone, dailylog.BodySeverePain)}, RuleSeverePain},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Evaluate(today, tc.cycles, tc.logs)
			switch {
			case tc.want == "" && len(got) != 0:
				t.Errorf("unexpected alert %s", got[0].RuleCode)
			case tc.want != "" && (len(got) != 1 || got[0].RuleCode != tc.want):
				t.Errorf("got %+v, want only %s", got, tc.want)
			case tc.want != "" && got[0].Notice != (tc.want == RuleShortWatch):
				t.Errorf("%s: wrong severity", got[0].RuleCode)
			}
		})
	}
}

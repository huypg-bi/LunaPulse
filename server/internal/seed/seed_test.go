package seed

import (
	"slices"
	"testing"

	"lunapulse/server/internal/modules/advisor"
	"lunapulse/server/internal/modules/prediction"
	"lunapulse/server/internal/modules/triage"
	"lunapulse/server/internal/platform/dates"
)

// These tests run each documented scenario through the real engines.

var today = dates.New(2026, 3, 15)

func run(t *testing.T, name string) (Data, prediction.Result, []string) {
	t.Helper()
	d, ok := Build(name, today)
	if !ok {
		t.Fatalf("unknown scenario %q", name)
	}
	p := prediction.Predict(prediction.Input{Today: today, Cycles: d.Cycles, Logs: d.Logs})
	var codes []string
	for _, f := range triage.Evaluate(today, d.Cycles, d.Logs) {
		codes = append(codes, f.RuleCode)
	}
	slices.Sort(codes)
	return d, p, codes
}

func TestEmpty(t *testing.T) {
	_, p, codes := run(t, "empty")
	if p.Method != prediction.MethodColdStart || p.ConfidencePercent != 45 {
		t.Errorf("got %s %d%%, want cold start 45%%", p.Method, p.ConfidencePercent)
	}
	if p.PredictedLabel == "" || p.FertilityStatus != prediction.FertilityCaution {
		t.Errorf("label %q status %q", p.PredictedLabel, p.FertilityStatus)
	}
	if len(codes) != 0 {
		t.Errorf("unexpected alerts %v", codes)
	}
}

func TestOvulationShiftsDate(t *testing.T) {
	d, p, codes := run(t, "ovulation")
	before := prediction.Predict(prediction.Input{Today: today, Cycles: d.Cycles})

	if want := today.AddDays(-1 + 14); !p.PredictedDate.Equal(want) {
		t.Errorf("predicted %s, want signal+14 = %s", p.PredictedDate, want)
	}
	if p.PredictedDate.Equal(before.PredictedDate) {
		t.Error("signal did not move the expected date")
	}
	if p.ConfidencePercent < 70 || p.ConfidencePercent > 75 {
		t.Errorf("confidence %d, want 70–75", p.ConfidencePercent)
	}
	if len(codes) != 0 {
		t.Errorf("unexpected alerts %v", codes)
	}
}

func TestRedFlag(t *testing.T) {
	_, _, codes := run(t, "redflag")
	want := []string{triage.RuleHeavyBleeding, triage.RuleLongPeriod, triage.RuleSeverePain, triage.RuleShortCycle}
	slices.Sort(want)
	if !slices.Equal(codes, want) {
		t.Errorf("alerts %v, want %v", codes, want)
	}
}

func TestWatchIsOnlyANotice(t *testing.T) {
	d, _, codes := run(t, "watch")
	if !slices.Equal(codes, []string{triage.RuleShortWatch}) {
		t.Fatalf("alerts %v", codes)
	}
	if f := triage.Evaluate(today, d.Cycles, d.Logs); !f[0].Notice {
		t.Error("watch scenario must not be a red flag")
	}
}

func TestHistory(t *testing.T) {
	d, p, codes := run(t, "history")
	if p.Method != prediction.MethodWeightedAverage || p.CompletedCycles != 4 {
		t.Errorf("got %s with %d cycles", p.Method, p.CompletedCycles)
	}
	if p.StdDevDays == nil || p.MarginDays < 3 {
		t.Errorf("irregular history should widen the margin, got ±%d", p.MarginDays)
	}
	trend := advisor.AnalyzeTrend(d.Cycles, d.Logs)
	if trend == nil || trend.DisturbedCycles != 1 || trend.DisturbedAvg <= trend.CalmAvg {
		t.Errorf("trend %+v", trend)
	}
	if len(codes) != 0 {
		t.Errorf("unexpected alerts %v", codes)
	}
}

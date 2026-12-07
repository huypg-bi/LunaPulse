package prediction

import (
	"testing"

	"lunapulse/server/internal/modules/cycle"
	"lunapulse/server/internal/modules/dailylog"
	"lunapulse/server/internal/platform/dates"
)

var today = dates.New(2026, 3, 15)

func starts(daysAgo ...int) []cycle.Cycle {
	var out []cycle.Cycle
	for _, n := range daysAgo {
		out = append(out, cycle.Cycle{StartDate: today.AddDays(-n)})
	}
	return out
}

func signalLog(daysAgo int, signals ...string) dailylog.Log {
	return dailylog.Log{Date: today.AddDays(-daysAgo), OvulationSignals: signals}
}

func TestRegularCyclesAreMoreConfidentThanIrregular(t *testing.T) {
	regular := Predict(Input{Today: today, Cycles: starts(122, 94, 66, 38, 10)})    // 28,28,28,28
	irregular := Predict(Input{Today: today, Cycles: starts(135, 112, 70, 44, 10)}) // 23,42,26,34

	if regular.CycleLengthDays != 28 || regular.MarginDays != 1 || regular.ConfidencePercent != 90 {
		t.Errorf("regular: length %d ±%d %d%%", regular.CycleLengthDays, regular.MarginDays, regular.ConfidencePercent)
	}
	if irregular.ConfidencePercent >= regular.ConfidencePercent || irregular.MarginDays <= regular.MarginDays {
		t.Errorf("irregular: ±%d %d%%", irregular.MarginDays, irregular.ConfidencePercent)
	}
}

func TestWeightedAverageFavoursRecentCycles(t *testing.T) {
	// Lengths oldest to newest: 40, 40, 28, 28, 28. Plain mean 32.8.
	p := Predict(Input{Today: today, Cycles: starts(174, 134, 94, 66, 38, 10)})
	if p.CycleLengthDays >= 32 {
		t.Errorf("weighted length %d should lean to 28", p.CycleLengthDays)
	}
}

func TestSecondarySignalBeforePeriodIsIgnored(t *testing.T) {
	// Day 26 of a ~29 day cycle: breast tenderness is more likely premenstrual.
	p := Predict(Input{Today: today, Cycles: starts(25), Logs: []dailylog.Log{signalLog(0, dailylog.SignalBreastTenderness)}})
	if p.Method != MethodColdStart {
		t.Errorf("method %s, want cold start", p.Method)
	}
}

func TestPrimarySignalWinsOverLaterSecondary(t *testing.T) {
	p := Predict(Input{Today: today, Cycles: starts(18), Logs: []dailylog.Log{
		signalLog(4, dailylog.SignalMucus),
		signalLog(0, dailylog.SignalBreastTenderness),
	}})
	if want := today.AddDays(10); !p.PredictedDate.Equal(want) {
		t.Errorf("predicted %s, want %s", p.PredictedDate, want)
	}
}

func TestSignalDuringBleedingIsIgnored(t *testing.T) {
	log := signalLog(0, dailylog.SignalMucus)
	log.Flow = dailylog.FlowMedium
	p := Predict(Input{Today: today, Cycles: starts(8), Logs: []dailylog.Log{log}})
	if p.Method != MethodColdStart {
		t.Errorf("method %s, want cold start", p.Method)
	}
}

func TestLatePeriodLosesConfidenceAndStaysCautious(t *testing.T) {
	p := Predict(Input{Today: today, Cycles: starts(42)})
	if p.DaysUntil != -13 || p.ConfidencePercent >= coldConfidence || p.FertilityStatus != FertilityCaution {
		t.Errorf("days %d confidence %d status %s", p.DaysUntil, p.ConfidencePercent, p.FertilityStatus)
	}
}

func TestColdStartNeverClaimsLowAfterPeriodDays(t *testing.T) {
	for day := 5; day < 45; day++ {
		p := Predict(Input{Today: today, Cycles: starts(day)})
		if p.FertilityStatus == FertilityLow {
			t.Errorf("cycle day %d reported low fertility without enough data", day+1)
		}
	}
}

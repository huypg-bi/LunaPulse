// Package prediction is layer 1: a pure statistical cycle predictor (no LLM).
package prediction

import (
	"math"

	"lunapulse/server/internal/modules/cycle"
	"lunapulse/server/internal/modules/dailylog"
	"lunapulse/server/internal/platform/dates"
)

const (
	MethodColdStart       = "cold_start"
	MethodOvulationSignal = "ovulation_signal"
	MethodWeightedAverage = "weighted_average"

	FertilityHigh    = "high"
	FertilityCaution = "caution"
	FertilityLow     = "low"

	SafetyDisclaimer = "Chỉ để tham khảo cho chu kỳ thất thường, không dùng để tránh thai. " +
		"Khi gần gũi vẫn nên chủ động dùng “áo giáp” hoặc biện pháp bảo vệ an toàn nhé!"
)

const (
	referenceLength    = 29 // middle of the 28–30 day reference
	lutealDays         = 14 // ovulation to next period, fairly constant
	coldConfidence     = 45
	coldMargin         = 7
	signalMargin       = 2
	minStatCycles      = 2 // completed cycles needed (i.e. from the 3rd cycle on)
	maxStatCycles      = 6
	minPlausibleLength = 15 // gaps outside this range are likely logging mistakes
	maxPlausibleLength = 90
)

// weights, newest cycle first: the last 3–4 cycles dominate.
var weights = []float64{5, 4, 3, 2, 1, 1}

type Input struct {
	Today  dates.Date
	Cycles []cycle.Cycle
	Logs   []dailylog.Log
}

// Result always carries exactly one expected date, a confidence and a margin.
type Result struct {
	PredictedDate     dates.Date  `json:"predicted_date"`
	PredictedLabel    string      `json:"predicted_date_label"`
	ConfidencePercent int         `json:"confidence_percent"`
	MarginDays        int         `json:"margin_days"`
	Method            string      `json:"method"`
	Explanation       string      `json:"explanation"`
	CycleLengthDays   int         `json:"cycle_length_days"`
	CompletedCycles   int         `json:"completed_cycles"`
	StdDevDays        *float64    `json:"std_dev_days"`
	PeakDate          *dates.Date `json:"peak_date"`
	SignalDate        *dates.Date `json:"signal_date"`
	DaysUntil         int         `json:"days_until"` // negative when late
	OvulationDate     dates.Date  `json:"ovulation_date"`
	FertileStart      dates.Date  `json:"fertile_start"`
	FertileEnd        dates.Date  `json:"fertile_end"`
	FertilityStatus   string      `json:"fertility_status"`
	FertilityLabel    string      `json:"fertility_label"`
	SafetyDisclaimer  string      `json:"safety_disclaimer"`
	HasPeriodData     bool        `json:"has_period_data"`
}

// Predict computes the next expected period.
func Predict(in Input) Result {
	last, hasPeriod := cycle.Latest(in.Cycles, in.Today)
	lengths := plausible(cycle.Lengths(in.Cycles))

	res := Result{
		CompletedCycles:  len(lengths),
		SafetyDisclaimer: SafetyDisclaimer,
		HasPeriodData:    hasPeriod,
	}

	// Baseline from history (or the reference length while history is short).
	anchor := in.Today
	if hasPeriod {
		anchor = last.StartDate
	}
	if hasPeriod && len(lengths) >= minStatCycles {
		length, sd := weightedStats(lengths)
		peak := anchor.AddDays(length)
		rounded := math.Round(sd*10) / 10
		res.Method = MethodWeightedAverage
		res.CycleLengthDays = length
		res.StdDevDays = &rounded
		res.PeakDate = &peak
		res.PredictedDate = peak
		res.ConfidencePercent, res.MarginDays = fromDeviation(sd, len(lengths))
		res.Explanation = "Tính từ những mùa dâu gần nhất của bạn; chu kỳ càng đều thì độ tin cậy càng cao."
	} else {
		length := referenceLength
		confidence := coldConfidence
		if len(lengths) == 1 {
			length = clamp(int(math.Round(float64(referenceLength+lengths[0])/2)), 28, 30)
			confidence += 3
		}
		res.Method = MethodColdStart
		res.CycleLengthDays = length
		res.PredictedDate = anchor.AddDays(length)
		res.ConfidencePercent = confidence
		res.MarginDays = coldMargin
		if hasPeriod {
			res.Explanation = "Dữ liệu còn ít nên tạm tính theo chu kỳ tham chiếu 28–30 ngày."
		} else {
			res.Explanation = "Mốc tạm tính từ hôm nay. Ghi thêm mùa dâu gần nhất để dự đoán hợp với bạn hơn nhé."
		}
	}

	// A mid-cycle ovulation signal beats history: the luteal phase is stable.
	if sig, ok := findSignal(in, last, hasPeriod, res.PredictedDate); ok {
		predicted := sig.date.AddDays(lutealDays)
		confidence := sig.confidence
		margin := signalMargin
		if res.Method == MethodWeightedAverage {
			if abs(predicted.Sub(res.PredictedDate)) <= res.MarginDays {
				confidence = min(max(confidence, res.ConfidencePercent)+5, 88)
			} else {
				confidence = max(confidence, min(res.ConfidencePercent, 75))
			}
			margin = min(res.MarginDays, signalMargin)
		}
		date := sig.date
		res.Method = MethodOvulationSignal
		res.SignalDate = &date
		res.PredictedDate = predicted
		res.ConfidencePercent = confidence
		res.MarginDays = margin
		if hasPeriod {
			res.CycleLengthDays = predicted.Sub(last.StartDate)
		}
		res.Explanation = "Tính từ tín hiệu hoa nở ngày " + date.Short() + " + 14 ngày (quãng này khá ổn định)."
	}

	res.DaysUntil = res.PredictedDate.Sub(in.Today)
	if late := -res.DaysUntil; late > res.MarginDays {
		res.ConfidencePercent = max(res.ConfidencePercent-2*(late-res.MarginDays), 25)
	}
	res.PredictedLabel = res.PredictedDate.Short()
	applyFertility(&res, in, last, hasPeriod)
	return res
}

type signal struct {
	date       dates.Date
	confidence int
}

// findSignal picks the latest ovulation sign of the current cycle. Cervical mucus
// and one-sided pain are preferred: breast tenderness and libido also occur
// before a period, so they are ignored in the last week of the expected cycle.
func findSignal(in Input, last cycle.Cycle, hasPeriod bool, baseline dates.Date) (signal, bool) {
	var earliest dates.Date
	if hasPeriod {
		earliest = last.StartDate.AddDays(5) // from cycle day 6
	} else {
		earliest = in.Today.AddDays(-20)
	}

	var primary, secondary *dates.Date
	kinds := map[string]bool{}
	for _, l := range in.Logs {
		if len(l.OvulationSignals) == 0 || l.Bleeding() || l.Date.Before(earliest) || l.Date.After(in.Today) {
			continue
		}
		d := l.Date
		strong := l.HasSignal(dailylog.SignalMucus) || l.HasSignal(dailylog.SignalOneSidePain)
		premenstrual := hasPeriod && d.After(baseline.AddDays(-8))
		if !strong && premenstrual {
			continue
		}
		if strong && (primary == nil || d.After(*primary)) {
			primary = &d
		}
		if !strong && (secondary == nil || d.After(*secondary)) {
			secondary = &d
		}
		for _, k := range l.OvulationSignals {
			kinds[k] = true
		}
	}

	anchor := primary
	if anchor == nil {
		anchor = secondary
	}
	if anchor == nil {
		return signal{}, false
	}
	confidence := 70
	if kinds[dailylog.SignalMucus] {
		confidence += 3
	}
	if len(kinds) >= 2 {
		confidence += 2
	}
	return signal{*anchor, confidence}, true
}

func applyFertility(res *Result, in Input, last cycle.Cycle, hasPeriod bool) {
	res.OvulationDate = res.PredictedDate.AddDays(-lutealDays)
	res.FertileStart = res.OvulationDate.AddDays(-5)
	res.FertileEnd = res.OvulationDate.AddDays(1)

	buffer := max(res.MarginDays, 2)
	within := func(a, b dates.Date) bool { return !in.Today.Before(a) && !in.Today.After(b) }
	strongToday := false
	for _, l := range in.Logs {
		if l.Date.Equal(in.Today) && (l.HasSignal(dailylog.SignalMucus) || l.HasSignal(dailylog.SignalOneSidePain)) {
			strongToday = true
		}
	}

	status := FertilityLow
	switch {
	case strongToday:
		status = FertilityHigh
	case !hasPeriod && res.SignalDate == nil:
		status = FertilityCaution // nothing known: never claim "low"
	case within(res.FertileStart, res.FertileEnd):
		status = FertilityHigh
	case within(res.FertileStart.AddDays(-buffer), res.FertileEnd.AddDays(buffer)):
		status = FertilityCaution
	case res.DaysUntil < 0:
		status = FertilityCaution // late period may mean late ovulation
	case res.Method == MethodColdStart && hasPeriod && in.Today.Sub(last.StartDate) >= 5:
		status = FertilityCaution // not enough data to rule it out
	}

	res.FertilityStatus = status
	res.FertilityLabel = map[string]string{
		FertilityHigh:    "Vùng vàng • Dễ “dính”",
		FertilityCaution: "Vùng chuyển tiếp • Cần cẩn trọng",
		FertilityLow:     "Vùng xanh • Tương đối an toàn",
	}[status]
}

func plausible(lengths []int) []int {
	var out []int
	for _, n := range lengths {
		if n >= minPlausibleLength && n <= maxPlausibleLength {
			out = append(out, n)
		}
	}
	return out
}

// weightedStats returns the weighted moving average and the sample standard
// deviation of the most recent cycles. lengths is ordered oldest first.
func weightedStats(lengths []int) (int, float64) {
	if len(lengths) > maxStatCycles {
		lengths = lengths[len(lengths)-maxStatCycles:]
	}
	var sum, weightSum, plain float64
	for i := range lengths {
		v := float64(lengths[len(lengths)-1-i])
		sum += v * weights[i]
		weightSum += weights[i]
		plain += v
	}
	mean := plain / float64(len(lengths))
	var sq float64
	for _, n := range lengths {
		sq += (float64(n) - mean) * (float64(n) - mean)
	}
	return int(math.Round(sum / weightSum)), math.Sqrt(sq / float64(len(lengths)-1))
}

// fromDeviation maps variability to confidence and margin. Small samples are
// penalised because two or three cycles say little about irregularity.
func fromDeviation(sd float64, n int) (confidence, margin int) {
	confidence = int(math.Round(92 - 6*sd))
	margin = max(int(math.Round(sd)), 1)
	switch n {
	case 2:
		confidence -= 10
		margin = max(margin, 3)
	case 3:
		confidence -= 5
		margin = max(margin, 2)
	}
	return clamp(confidence, 35, 90), min(margin, 14)
}

func clamp(v, lo, hi int) int { return max(lo, min(v, hi)) }

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

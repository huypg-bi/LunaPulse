// Package triage is layer 2: hard medical warning rules (no LLM).
package triage

import (
	"fmt"
	"sort"

	"lunapulse/server/internal/modules/cycle"
	"lunapulse/server/internal/modules/dailylog"
	"lunapulse/server/internal/platform/dates"
)

const (
	RuleAmenorrhea    = "amenorrhea"
	RuleShortCycle    = "short_cycle"
	RuleShortWatch    = "short_cycle_watch" // notice only, not a red flag
	RuleLongPeriod    = "long_period"
	RuleHeavyBleeding = "heavy_bleeding"
	RuleSeverePain    = "severe_pain"
)

const (
	amenorrheaDays    = 45
	minCycleDays      = 21
	veryShortDays     = 17 // a single cycle below this is already a red flag
	veryShortLookback = 90 // days a very short cycle stays relevant
	maxPeriodDays     = 7
	recentDays        = 35 // how long a symptom pattern stays relevant
)

// Finding is one warning: a red flag unless Notice is set. Fingerprint
// identifies the episode so that an acknowledged alert does not pop up again.
type Finding struct {
	RuleCode    string
	Fingerprint string
	Title       string
	Message     string
	TriggeredOn dates.Date
	Notice      bool
}

// Evaluate runs every rule against the user's data.
func Evaluate(today dates.Date, cycles []cycle.Cycle, logs []dailylog.Log) []Finding {
	sorted := cycle.Sorted(cycles)
	logs = append([]dailylog.Log(nil), logs...)
	sort.Slice(logs, func(i, j int) bool { return logs[i].Date.Before(logs[j].Date) })

	var out []Finding
	add := func(code string, anchor dates.Date, title, message string) {
		out = append(out, Finding{
			RuleCode: code, Fingerprint: code + ":" + anchor.String(),
			Title: title, Message: message, TriggeredOn: today,
		})
	}

	last, hasPeriod := cycle.Latest(sorted, today)

	// 1. No period for more than 45 days.
	if hasPeriod {
		if days := today.Sub(last.StartDate); days > amenorrheaDays {
			add(RuleAmenorrhea, last.StartDate, "Chậm kinh trên 45 ngày",
				fmt.Sprintf("Đã %d ngày kể từ kỳ kinh bắt đầu ngày %s. Nếu có khả năng mang thai, hãy thử thai và đi khám phụ khoa.", days, last.StartDate.Short()))
		}
	}

	// 2. Short cycles. Red: two in a row under 21 days, or any under 17.
	// Notice: only the latest one is 17–20 days.
	lengths := cycle.Lengths(sorted) // lengths[i] ends when sorted[i+1] starts
	n := len(lengths)
	latestShort := n >= 1 && lengths[n-1] < minCycleDays && today.Sub(sorted[n].StartDate) <= amenorrheaDays
	veryShort := -1
	for i, length := range lengths {
		if length < veryShortDays && today.Sub(sorted[i+1].StartDate) <= veryShortLookback {
			veryShort = i // keep the most recent
		}
	}
	switch {
	case latestShort && n >= 2 && lengths[n-2] < minCycleDays:
		add(RuleShortCycle, sorted[n].StartDate, "Chu kỳ ngắn liên tiếp",
			fmt.Sprintf("Hai chu kỳ liên tiếp dưới 21 ngày (%d và %d ngày). Bạn nên gặp bác sĩ chuyên khoa phụ sản.", lengths[n-2], lengths[n-1]))
	case veryShort >= 0:
		add(RuleShortCycle, sorted[veryShort+1].StartDate, "Chu kỳ quá ngắn",
			fmt.Sprintf("Chu kỳ kết thúc ngày %s chỉ dài %d ngày (dưới 17 ngày). Bạn nên gặp bác sĩ chuyên khoa phụ sản.",
				sorted[veryShort+1].StartDate.Short(), lengths[veryShort]))
	case latestShort:
		add(RuleShortWatch, sorted[n].StartDate, "Chu kỳ hơi ngắn, nên theo dõi thêm",
			fmt.Sprintf("Chu kỳ gần nhất dài %d ngày. Có thể do căng thẳng nhất thời; nếu kỳ sau vẫn dưới 21 ngày, hãy đi khám.", lengths[n-1]))
		out[len(out)-1].Notice = true
	}

	// 3. Bleeding longer than 7 days.
	if hasPeriod && today.Sub(last.StartDate) <= recentDays {
		if days, ended := last.PeriodDays(); ended {
			if days > maxPeriodDays {
				add(RuleLongPeriod, last.StartDate, "Hành kinh kéo dài",
					fmt.Sprintf("Kỳ kinh bắt đầu ngày %s kéo dài %d ngày (trên 7 ngày).", last.StartDate.Short(), days))
			}
		} else if days := bleedingDay(logs, last.StartDate); days > maxPeriodDays {
			// A missing end date alone proves nothing (it may be backdated or
			// forgotten), so an open period needs a bleeding check-in.
			add(RuleLongPeriod, last.StartDate, "Hành kinh kéo dài",
				fmt.Sprintf("Bạn vẫn ghi nhận ra máu vào ngày thứ %d của kỳ kinh bắt đầu ngày %s.", days, last.StartDate.Short()))
		}
	}
	if !hasFinding(out, RuleLongPeriod) {
		for _, run := range runs(logs, dailylog.Log.Bleeding) {
			if run.days > maxPeriodDays && today.Sub(run.end) <= recentDays {
				add(RuleLongPeriod, run.start, "Ra máu kéo dài",
					fmt.Sprintf("Bạn ghi nhận ra máu %d ngày liên tiếp từ ngày %s.", run.days, run.start.Short()))
			}
		}
	}

	// 4. Very heavy flow on 2+ consecutive days.
	veryHeavy := func(l dailylog.Log) bool { return l.Flow == dailylog.FlowVeryHeavy }
	for _, run := range runs(logs, veryHeavy) {
		if run.days >= 2 && today.Sub(run.end) <= recentDays {
			add(RuleHeavyBleeding, run.start, "Ra máu rất nhiều liên tiếp",
				fmt.Sprintf("Ra máu “Rất nhiều” %d ngày liên tiếp từ ngày %s. Nếu chóng mặt, choáng hoặc thấm ướt băng mỗi giờ, hãy đến cơ sở y tế ngay.", run.days, run.start.Short()))
		}
	}

	// 5. Severe pain that persists or comes with other abnormal signs.
	severe := func(l dailylog.Log) bool { return l.BodyState == dailylog.BodySeverePain }
	for _, run := range runs(logs, severe) {
		if today.Sub(run.end) > recentDays {
			continue
		}
		reason := ""
		if run.days >= 2 {
			reason = fmt.Sprintf("Đau dữ dội %d ngày liên tiếp từ ngày %s.", run.days, run.start.Short())
		} else if companion := abnormalCompanion(run.logs[0], sorted); companion != "" {
			reason = fmt.Sprintf("Đau dữ dội ngày %s kèm %s.", run.start.Short(), companion)
		}
		if reason != "" {
			add(RuleSeverePain, run.start, "Đau dữ dội cần được thăm khám",
				reason+" Nếu đau đột ngột, kèm sốt hoặc ngất, hãy đi cấp cứu.")
		}
	}

	return out
}

func abnormalCompanion(l dailylog.Log, cycles []cycle.Cycle) string {
	switch {
	case l.Flow == dailylog.FlowHeavy || l.Flow == dailylog.FlowVeryHeavy:
		return "ra máu nhiều"
	case l.HasSignal(dailylog.SignalOneSidePain):
		return "đau một bên bụng"
	case l.Flow == dailylog.FlowNone && !inPeriod(l.Date, cycles):
		return "không trong ngày hành kinh"
	}
	return ""
}

func inPeriod(d dates.Date, cycles []cycle.Cycle) bool {
	for _, c := range cycles {
		end := c.StartDate.AddDays(maxPeriodDays - 1)
		if c.EndDate != nil {
			end = *c.EndDate
		}
		if !d.Before(c.StartDate) && !d.After(end) {
			return true
		}
	}
	return false
}

// bleedingDay returns on which day of the period the latest flow entry still
// showed bleeding, or 0 if it did not. logs must be sorted.
func bleedingDay(logs []dailylog.Log, start dates.Date) int {
	day := 0
	for _, l := range logs {
		if l.Flow == "" || l.Date.Before(start) {
			continue
		}
		day = 0
		if l.Bleeding() {
			day = l.Date.Sub(start) + 1
		}
	}
	return day
}

type run struct {
	start, end dates.Date
	days       int
	logs       []dailylog.Log
}

// runs groups matching logs on consecutive calendar days. logs must be sorted.
func runs(logs []dailylog.Log, match func(dailylog.Log) bool) []run {
	var out []run
	for _, l := range logs {
		if !match(l) {
			continue
		}
		if n := len(out); n > 0 && l.Date.Sub(out[n-1].end) == 1 {
			out[n-1].end = l.Date
			out[n-1].days++
			out[n-1].logs = append(out[n-1].logs, l)
			continue
		}
		out = append(out, run{l.Date, l.Date, 1, []dailylog.Log{l}})
	}
	return out
}

func hasFinding(findings []Finding, code string) bool {
	for _, f := range findings {
		if f.RuleCode == code {
			return true
		}
	}
	return false
}

// Package dailylog stores the one-tap daily check-ins.
package dailylog

import (
	"fmt"
	"slices"
	"unicode/utf8"

	"lunapulse/server/internal/platform/dates"
)

// Option codes. The Vietnamese labels live in the client.
const (
	SleepGood       = "sleep_good"
	SleepLate       = "sleep_late"
	Insomnia        = "insomnia"
	Stress          = "stress"
	IrregularEating = "irregular_eating"
	Caffeine        = "caffeine"
	IntenseExercise = "intense_exercise"

	FlowNone      = "none"
	FlowLight     = "light"
	FlowMedium    = "medium"
	FlowHeavy     = "heavy"
	FlowVeryHeavy = "very_heavy"

	SignalMucus            = "mucus"
	SignalOneSidePain      = "one_side_pain"
	SignalBreastTenderness = "breast_tenderness"
	SignalLibido           = "libido"

	BodyGreat        = "great"
	BodyMildPain     = "mild_pain"
	BodyModeratePain = "moderate_pain"
	BodySeverePain   = "severe_pain"
	BodyFatigue      = "fatigue"

	SupplementIronVitamin    = "iron_vitamin"
	SupplementCycleRegulator = "cycle_regulator"
	SupplementPainRelief     = "pain_relief"
)

var (
	lifestyleCodes = []string{SleepGood, SleepLate, Insomnia, Stress, IrregularEating, Caffeine, IntenseExercise}
	flowCodes      = []string{"", FlowNone, FlowLight, FlowMedium, FlowHeavy, FlowVeryHeavy}
	signalCodes    = []string{SignalMucus, SignalOneSidePain, SignalBreastTenderness, SignalLibido}
	bodyCodes      = []string{"", BodyGreat, BodyMildPain, BodyModeratePain, BodySeverePain, BodyFatigue}

	supplementCodes = []string{SupplementIronVitamin, SupplementCycleRegulator, SupplementPainRelief}
)

const maxNoteRunes = 500

type Log struct {
	Date             dates.Date `json:"date"`
	Lifestyle        []string   `json:"lifestyle"`
	Flow             string     `json:"flow"`
	OvulationSignals []string   `json:"ovulation_signals"`
	BodyState        string     `json:"body_state"`
	Note             string     `json:"note"`
	SupplementTaken  bool       `json:"supplement_taken"`
	Supplements      []string   `json:"supplements"` // which kinds; may be empty even when taken
}

// Normalize removes duplicate codes and rejects unknown values.
func (l *Log) Normalize() error {
	var err error
	if l.Lifestyle, err = normalizeSet(l.Lifestyle, lifestyleCodes); err != nil {
		return err
	}
	if l.OvulationSignals, err = normalizeSet(l.OvulationSignals, signalCodes); err != nil {
		return err
	}
	if l.Supplements, err = normalizeSet(l.Supplements, supplementCodes); err != nil {
		return err
	}
	if len(l.Supplements) > 0 {
		l.SupplementTaken = true
	}
	if !slices.Contains(flowCodes, l.Flow) {
		return fmt.Errorf("unknown flow %q", l.Flow)
	}
	if !slices.Contains(bodyCodes, l.BodyState) {
		return fmt.Errorf("unknown body state %q", l.BodyState)
	}
	if utf8.RuneCountInString(l.Note) > maxNoteRunes {
		return fmt.Errorf("note is longer than %d characters", maxNoteRunes)
	}
	return nil
}

func normalizeSet(values, allowed []string) ([]string, error) {
	out := []string{}
	for _, v := range values {
		if !slices.Contains(allowed, v) {
			return nil, fmt.Errorf("unknown option %q", v)
		}
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out, nil
}

// IsEmpty reports a check-in with nothing selected.
func (l Log) IsEmpty() bool {
	return len(l.Lifestyle) == 0 && l.Flow == "" && len(l.OvulationSignals) == 0 && l.BodyState == "" && l.Note == "" &&
		!l.SupplementTaken
}

// Bleeding reports any recorded menstrual flow.
func (l Log) Bleeding() bool { return l.Flow != "" && l.Flow != FlowNone }

func (l Log) Has(lifestyle string) bool { return slices.Contains(l.Lifestyle, lifestyle) }

func (l Log) HasSignal(code string) bool { return slices.Contains(l.OvulationSignals, code) }

// HasSymptoms reports anything worth giving care advice about.
func (l Log) HasSymptoms() bool {
	for _, v := range l.Lifestyle {
		if v != SleepGood {
			return true
		}
	}
	switch l.BodyState {
	case BodyMildPain, BodyModeratePain, BodySeverePain, BodyFatigue:
		return true
	}
	return l.Flow == FlowHeavy || l.Flow == FlowVeryHeavy
}

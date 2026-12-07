package tracking

import (
	"context"
	"errors"
	"strings"
	"testing"

	"lunapulse/server/internal/modules/advisor"
	"lunapulse/server/internal/modules/cycle"
	"lunapulse/server/internal/modules/dailylog"
	"lunapulse/server/internal/platform/dates"
)

var today = dates.New(2026, 12, 7)

func day(back int) dates.Date { return today.AddDays(-back) }

func period(id string, startBack, length int) cycle.Cycle {
	c := cycle.Cycle{ID: id, StartDate: day(startBack)}
	if length > 0 {
		end := c.StartDate.AddDays(length - 1)
		c.EndDate = &end
	}
	return c
}

func TestCheckPeriodEdit(t *testing.T) {
	cycles := []cycle.Cycle{period("a", 60, 5), period("b", 30, 5), period("c", 3, 0)}
	end := func(back int) *dates.Date { d := day(back); return &d }

	cases := []struct {
		name  string
		id    string
		start int
		end   *dates.Date
		ok    bool
	}{
		{"move a few days", "b", 32, end(27), true},
		{"remove the end date", "b", 30, nil, true},
		{"future start", "c", -1, nil, false},
		{"end before start", "b", 30, end(31), false},
		{"end in the future", "c", 3, end(-1), false},
		{"unreasonably long", "a", 100, end(30), false},
		{"on top of another start", "b", 58, end(55), false},
		{"covering a later period", "b", 30, end(2), false},
		{"starting inside another period", "b", 57, nil, false},
	}
	for _, c := range cases {
		err := checkPeriodEdit(cycles, c.id, day(c.start), c.end, today)
		if (err == nil) != c.ok {
			t.Errorf("%s: err = %v", c.name, err)
		}
	}
	if err := checkPeriodEdit(cycles, "zzz", day(10), nil, today); !errors.Is(err, cycle.ErrNotFound) {
		t.Errorf("unknown id: %v", err)
	}
}

func TestBuildReview(t *testing.T) {
	// Earlier cycles of 30 and 30 days, then one of 34 that closed 4 days ago.
	cycles := []cycle.Cycle{period("a", 98, 5), period("b", 68, 5), period("c", 38, 5), period("d", 4, 4)}
	logs := []dailylog.Log{
		{Date: day(39), Lifestyle: []string{dailylog.Stress}},                                      // previous cycle
		{Date: day(36), Lifestyle: []string{dailylog.Insomnia, dailylog.Stress}},                   // one disturbed day
		{Date: day(35), Lifestyle: []string{dailylog.SleepLate}, SupplementTaken: true},            // another
		{Date: day(34), Lifestyle: []string{dailylog.SleepGood}},                                   // calm
		{Date: day(10), Lifestyle: []string{dailylog.Stress}, SupplementTaken: true},               // after ovulation
		{Date: day(4), Lifestyle: []string{dailylog.Stress}, SupplementTaken: true, Flow: "light"}, // next cycle
	}
	r := buildReview(cycles, logs, "d")
	if r == nil {
		t.Fatal("no review")
	}
	want := advisor.ReviewInput{
		CycleDays: 34, UsualCycleDays: 30, LoggedDays: 3,
		InsomniaDays: 1, LateSleepDays: 1, StressDays: 1, DisturbedDays: 2, SupplementDays: 2,
	}
	if r.ReviewInput != want {
		t.Errorf("numbers = %+v, want %+v", r.ReviewInput, want)
	}
	if r.PeriodDays == nil || *r.PeriodDays != 4 || !r.CycleStart.Equal(day(38)) || !r.CycleEnd.Equal(day(5)) {
		t.Errorf("period %v, cycle %s..%s", r.PeriodDays, r.CycleStart, r.CycleEnd)
	}
	if buildReview(cycles, logs, "a") != nil || buildReview(cycles, logs, "zzz") != nil {
		t.Error("the first and unknown periods close no cycle")
	}
}

func TestReviewRules(t *testing.T) {
	say := func(in advisor.ReviewInput) string {
		c, err := advisor.RuleService{}.Review(context.Background(), in)
		if err != nil || c.Source != advisor.SourceRules {
			t.Fatalf("review: %v %q", err, c.Source)
		}
		return c.Text
	}
	late := say(advisor.ReviewInput{CycleDays: 34, UsualCycleDays: 30, LoggedDays: 9, DisturbedDays: 4, SupplementDays: 6})
	if !strings.Contains(late, "muộn hơn 4 ngày") || !strings.Contains(late, "có thể liên quan") || !strings.Contains(late, "6 ngày") {
		t.Errorf("late and disturbed: %q", late)
	}
	short := say(advisor.ReviewInput{CycleDays: 18, UsualCycleDays: 29, LoggedDays: 3, SupplementDays: 2})
	if !strings.Contains(short, "đi khám") || strings.Contains(short, "giỏi") {
		t.Errorf("unusually short cycle: %q", short)
	}
}

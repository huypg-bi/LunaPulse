// Package tracking is the application layer: it combines storage with the three
// logic layers (prediction, triage, advisor) behind the REST API.
package tracking

import (
	"context"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"lunapulse/server/internal/modules/advisor"
	"lunapulse/server/internal/modules/cycle"
	"lunapulse/server/internal/modules/dailylog"
	"lunapulse/server/internal/modules/prediction"
	"lunapulse/server/internal/modules/triage"
	"lunapulse/server/internal/modules/user"
	"lunapulse/server/internal/platform/dates"
)

const (
	historyDays      = 400 // check-ins considered by the engines
	maxBackfillDays  = 365 * 3
	maxPeriodLength  = 60
	minStartDistance = 5  // two period starts closer than this are a mistake
	openPeriodGuard  = 10 // a new start this close to an unfinished period is a mistake
	maxOpenDays      = 20 // after this an unfinished period is assumed forgotten
	summaryPeriods   = 6
)

// Error is a message safe to show to the user.
type Error struct {
	Status  int
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

func invalid(message string) error { return &Error{400, "invalid_request", message} }

type Service struct {
	users       *user.Repository
	cycles      *cycle.Repository
	logs        *dailylog.Repository
	predictions *prediction.Repository
	alerts      *triage.Repository
	ai          advisor.AIService
	location    *time.Location
}

func NewService(db *pgxpool.Pool, ai advisor.AIService, location *time.Location) *Service {
	return &Service{
		users:       user.NewRepository(db),
		cycles:      cycle.NewRepository(db),
		logs:        dailylog.NewRepository(db),
		predictions: prediction.NewRepository(db),
		alerts:      triage.NewRepository(db),
		ai:          ai,
		location:    location,
	}
}

// Today is the current calendar day in the app's timezone.
func (s *Service) Today() dates.Date { return dates.Of(time.Now().In(s.location)) }

type snapshot struct {
	today  dates.Date
	cycles []cycle.Cycle
	logs   []dailylog.Log
}

func (s *Service) load(ctx context.Context, userID string) (snapshot, error) {
	snap := snapshot{today: s.Today()}
	var err error
	if snap.cycles, err = s.cycles.List(ctx, userID); err != nil {
		return snap, err
	}
	snap.logs, err = s.logs.ListSince(ctx, userID, snap.today.AddDays(-historyDays))
	return snap, err
}

func (snap snapshot) predict() prediction.Result {
	return prediction.Predict(prediction.Input{Today: snap.today, Cycles: snap.cycles, Logs: snap.logs})
}

func (snap snapshot) logOn(d dates.Date) *dailylog.Log {
	for i := range snap.logs {
		if snap.logs[i].Date.Equal(d) {
			return &snap.logs[i]
		}
	}
	return nil
}

// ongoing returns the unfinished current period, if any.
func (snap snapshot) ongoing() *cycle.Cycle {
	last, ok := cycle.Latest(snap.cycles, snap.today)
	if !ok || last.EndDate != nil || snap.today.Sub(last.StartDate) >= maxOpenDays {
		return nil
	}
	return &last
}

// needsEnd reports an unfinished period past a week with no recent bleeding:
// most likely the user has not told us when it ended.
func (snap snapshot) needsEnd() bool {
	open := snap.ongoing()
	if open == nil || snap.today.Sub(open.StartDate) < 7 {
		return false
	}
	for _, l := range snap.logs {
		if l.Bleeding() && snap.today.Sub(l.Date) <= 1 {
			return false
		}
	}
	return true
}

func (snap snapshot) cycleDay() *int {
	last, ok := cycle.Latest(snap.cycles, snap.today)
	if !ok {
		return nil
	}
	day := snap.today.Sub(last.StartDate) + 1
	return &day
}

func (snap snapshot) phase(p prediction.Result) string {
	last, ok := cycle.Latest(snap.cycles, snap.today)
	todayLog := snap.logOn(snap.today)
	switch {
	case ok && last.EndDate != nil && !snap.today.After(*last.EndDate):
		return advisor.PhaseMenstrual
	case snap.ongoing() != nil && !snap.needsEnd(), todayLog != nil && todayLog.Bleeding():
		return advisor.PhaseMenstrual
	case !p.HasPeriodData && p.SignalDate == nil:
		return advisor.PhaseUnknown
	case p.DaysUntil < 0:
		return advisor.PhaseLate
	case p.FertilityStatus == prediction.FertilityHigh:
		return advisor.PhaseOvulatory
	case snap.today.After(p.FertileEnd):
		return advisor.PhaseLuteal
	}
	return advisor.PhaseFollicular
}

// refresh recomputes the derived data (prediction snapshot and alerts).
func (s *Service) refresh(ctx context.Context, userID string, snap snapshot) (prediction.Result, []triage.Alert, error) {
	p := snap.predict()
	if err := s.predictions.Save(ctx, userID, snap.today, p); err != nil {
		return p, nil, err
	}
	alerts, err := s.alerts.Sync(ctx, userID, triage.Evaluate(snap.today, snap.cycles, snap.logs))
	return p, alerts, err
}

type Dashboard struct {
	Today         dates.Date        `json:"today"`
	User          user.User         `json:"user"`
	CycleDay      *int              `json:"cycle_day"`
	Phase         string            `json:"phase"`
	OngoingPeriod *cycle.Cycle      `json:"ongoing_period"`
	NeedsEndDate  bool              `json:"period_needs_end_date"`
	RecentPeriods []cycle.Cycle     `json:"recent_periods"` // newest first
	PeriodCount   int               `json:"period_count"`
	TodayLog      *dailylog.Log     `json:"today_log"`
	Prediction    prediction.Result `json:"prediction"`
	Alerts        []triage.Alert    `json:"alerts"`
	IsRedFlag     bool              `json:"is_red_flag"`
}

func (s *Service) Dashboard(ctx context.Context, userID string) (Dashboard, error) {
	var d Dashboard
	u, err := s.users.Get(ctx, userID)
	if err != nil {
		return d, err
	}
	snap, err := s.load(ctx, userID)
	if err != nil {
		return d, err
	}
	p, alerts, err := s.refresh(ctx, userID, snap)
	if err != nil {
		return d, err
	}

	recent := cycle.Sorted(snap.cycles)
	slices.Reverse(recent)
	if len(recent) > summaryPeriods {
		recent = recent[:summaryPeriods]
	}
	if recent == nil {
		recent = []cycle.Cycle{}
	}

	return Dashboard{
		Today:         snap.today,
		User:          u,
		CycleDay:      snap.cycleDay(),
		Phase:         snap.phase(p),
		OngoingPeriod: snap.ongoing(),
		NeedsEndDate:  snap.needsEnd(),
		RecentPeriods: recent,
		PeriodCount:   len(snap.cycles),
		TodayLog:      snap.logOn(snap.today),
		Prediction:    p,
		Alerts:        alerts,
		IsRedFlag:     triage.AnyRedFlag(alerts),
	}, nil
}

type CheckinResult struct {
	Log                dailylog.Log      `json:"log"`
	PreviousPrediction prediction.Result `json:"previous_prediction"`
	Prediction         prediction.Result `json:"prediction"`
	ConfidenceDelta    int               `json:"confidence_delta"`
	DateShiftDays      int               `json:"date_shift_days"`
	HasOvulationSignal bool              `json:"has_ovulation_signal"`
	HasSymptoms        bool              `json:"has_symptoms"`
	Advice             *advisor.Advice   `json:"advice"`
	Alerts             []triage.Alert    `json:"alerts"`
	IsRedFlag          bool              `json:"is_red_flag"`
}

// SaveCheckin stores a day's check-in and reports what it changed.
func (s *Service) SaveCheckin(ctx context.Context, userID string, entry dailylog.Log) (CheckinResult, error) {
	var res CheckinResult
	today := s.Today()
	if entry.Date.After(today) || today.Sub(entry.Date) > maxBackfillDays {
		return res, invalid("Ngày ghi nhận không hợp lệ.")
	}
	if err := entry.Normalize(); err != nil {
		return res, invalid("Dữ liệu check-in không hợp lệ.")
	}
	if entry.IsEmpty() {
		return res, invalid("Hãy chọn ít nhất một mục trước khi lưu.")
	}

	before, err := s.load(ctx, userID)
	if err != nil {
		return res, err
	}
	previous := before.predict()

	if err := s.logs.Upsert(ctx, userID, entry); err != nil {
		return res, err
	}
	after, err := s.load(ctx, userID)
	if err != nil {
		return res, err
	}
	p, alerts, err := s.refresh(ctx, userID, after)
	if err != nil {
		return res, err
	}

	res = CheckinResult{
		Log:                entry,
		PreviousPrediction: previous,
		Prediction:         p,
		ConfidenceDelta:    p.ConfidencePercent - previous.ConfidencePercent,
		DateShiftDays:      p.PredictedDate.Sub(previous.PredictedDate),
		HasOvulationSignal: len(entry.OvulationSignals) > 0,
		HasSymptoms:        entry.HasSymptoms(),
		Alerts:             alerts,
		IsRedFlag:          triage.AnyRedFlag(alerts),
	}
	// Care advice is about how the user feels now, not on a day being corrected.
	if res.HasSymptoms && entry.Date.Equal(today) {
		advice, err := s.advise(ctx, after, p, &entry)
		if err != nil {
			return res, err
		}
		res.Advice = &advice
	}
	return res, nil
}

func (s *Service) advise(ctx context.Context, snap snapshot, p prediction.Result, entry *dailylog.Log) (advisor.Advice, error) {
	in := advisor.Input{
		Phase:     snap.phase(p),
		Lifestyle: []string{},
		Signals:   []string{},
		Trend:     advisor.AnalyzeTrend(snap.cycles, snap.logs),
	}
	if day := snap.cycleDay(); day != nil {
		in.CycleDay = *day
	}
	if entry != nil {
		in.Lifestyle, in.Flow, in.Signals, in.BodyState = entry.Lifestyle, entry.Flow, entry.OvulationSignals, entry.BodyState
	}
	return s.ai.Advise(ctx, in)
}

// Advice returns today's care suggestions.
func (s *Service) Advice(ctx context.Context, userID string) (advisor.Advice, error) {
	snap, err := s.load(ctx, userID)
	if err != nil {
		return advisor.Advice{}, err
	}
	return s.advise(ctx, snap, snap.predict(), snap.logOn(snap.today))
}

// StartPeriod records the first day of a period.
func (s *Service) StartPeriod(ctx context.Context, userID string, date dates.Date) error {
	today := s.Today()
	if date.After(today) || today.Sub(date) > maxBackfillDays {
		return invalid("Ngày bắt đầu không được ở tương lai hoặc quá xa trong quá khứ.")
	}
	cycles, err := s.cycles.List(ctx, userID)
	if err != nil {
		return err
	}
	for i, c := range cycles {
		gap := date.Sub(c.StartDate)
		insidePeriod := c.EndDate != nil && gap >= 0 && !date.After(*c.EndDate)
		if (gap > -minStartDistance && gap < minStartDistance) || insidePeriod {
			return invalid("Đã có mùa dâu ghi quanh ngày " + c.StartDate.Short() + ".")
		}
		if i == len(cycles)-1 && c.EndDate == nil && gap > 0 && gap < openPeriodGuard {
			return invalid("Mùa dâu bắt đầu ngày " + c.StartDate.Short() + " chưa kết thúc. Hãy bấm “Hết mùa dâu” trước.")
		}
	}
	if err := s.cycles.Insert(ctx, userID, date, nil); err != nil {
		return err
	}
	return s.recompute(ctx, userID)
}

// EndPeriod records the last bleeding day of the latest unfinished period.
func (s *Service) EndPeriod(ctx context.Context, userID string, date dates.Date) error {
	if date.After(s.Today()) {
		return invalid("Ngày kết thúc không được ở tương lai.")
	}
	cycles, err := s.cycles.List(ctx, userID)
	if err != nil {
		return err
	}
	last, ok := cycle.Latest(cycles, s.Today())
	if !ok || last.EndDate != nil {
		return invalid("Không có mùa dâu nào đang diễn ra.")
	}
	if date.Before(last.StartDate) {
		return invalid("Ngày kết thúc phải từ ngày " + last.StartDate.Short() + " trở đi.")
	}
	if date.Sub(last.StartDate) >= maxPeriodLength {
		return invalid("Ngày kết thúc cách ngày bắt đầu quá xa.")
	}
	if err := s.cycles.SetEnd(ctx, userID, last.ID, &date); err != nil {
		return err
	}
	return s.recompute(ctx, userID)
}

func (s *Service) DeletePeriod(ctx context.Context, userID, id string) error {
	if err := s.cycles.Delete(ctx, userID, id); err != nil {
		return err
	}
	return s.recompute(ctx, userID)
}

func (s *Service) AcknowledgeAlert(ctx context.Context, userID, id string) error {
	return s.alerts.Acknowledge(ctx, userID, id)
}

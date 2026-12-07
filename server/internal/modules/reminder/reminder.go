// Package reminder sends the evening check-in nudge as a Web Push message, so
// it arrives even when the app is closed.
package reminder

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"

	"lunapulse/server/internal/platform/dates"
)

const (
	DefaultTime = "21:00"
	// The free host is only kept awake in the evening, so no other time could
	// be delivered. Change these together with the keep-awake cron job.
	earliestTime = "19:00"
	latestTime   = "21:00"
	// A reminder older than this is stale (e.g. the server was down) and skipped.
	maxLateness = 2 * time.Hour
	ttlSeconds  = 2 * 60 * 60
)

// The text shows on a lock screen, so it must reveal nothing about health.
var message = struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}{"LunaPulse", "Mèo nhớ bạn rồi, ghé chơi 5 giây nhé."}

var (
	ErrDisabled        = errors.New("push reminders are not configured")
	ErrInvalidTime     = errors.New("time must be HH:MM in the evening window")
	ErrInvalidEndpoint = errors.New("not a known push service")
	ErrNotFound        = errors.New("no reminder")
	errGone            = errors.New("subscription is gone")
)

// Browsers' push services. Only these are ever contacted: the endpoint comes
// from the client, so anything else could point the server at internal hosts.
var pushHosts = []string{
	"fcm.googleapis.com",
	"android.googleapis.com",
	".push.apple.com",
	".push.services.mozilla.com",
	".notify.windows.com",
}

// Subscription is what the browser's PushManager hands out.
type Subscription struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
}

func (s Subscription) validate() error {
	u, err := url.Parse(s.Endpoint)
	if err != nil || u.Scheme != "https" || u.User != nil || (u.Port() != "" && u.Port() != "443") || len(s.Endpoint) > 2000 {
		return ErrInvalidEndpoint
	}
	host := strings.ToLower(u.Hostname())
	known := false
	for _, h := range pushHosts {
		known = known || host == h || (strings.HasPrefix(h, ".") && strings.HasSuffix(host, h))
	}
	if !known {
		return ErrInvalidEndpoint
	}
	for _, key := range []string{s.Keys.P256dh, s.Keys.Auth} {
		raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(key, "="))
		if err != nil || len(raw) < 16 || len(raw) > 100 {
			return ErrInvalidEndpoint
		}
	}
	return nil
}

// Status is what the settings popup shows.
type Status struct {
	Available bool   `json:"available"` // the server has VAPID keys
	PublicKey string `json:"public_key"`
	Enabled   bool   `json:"enabled"`
	Time      string `json:"time"`
}

type Config struct {
	PublicKey  string
	PrivateKey string
	// Subject is how a push service can contact the operator: an e-mail
	// address or an https URL.
	Subject  string
	Location *time.Location
}

type Service struct {
	repo   *Repository
	cfg    Config
	client *http.Client
	now    func() time.Time

	changed  atomic.Bool // a reminder was saved or removed: reload the times
	schedule schedule    // used by Run only
}

func NewService(repo *Repository, cfg Config) *Service {
	cfg.Subject = strings.TrimPrefix(cfg.Subject, "mailto:") // the library adds it
	return &Service{
		repo: repo,
		cfg:  cfg,
		client: &http.Client{
			Timeout: 10 * time.Second,
			// A redirect could leave the allowed hosts.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		now: time.Now,
	}
}

// Enabled reports whether the server can send pushes at all.
func (s *Service) Enabled() bool {
	return s.cfg.PublicKey != "" && s.cfg.PrivateKey != "" && s.cfg.Subject != ""
}

func (s *Service) Status(ctx context.Context, userID string) (Status, error) {
	out := Status{Available: s.Enabled(), PublicKey: s.cfg.PublicKey, Time: DefaultTime}
	at, err := s.repo.timeOf(ctx, userID)
	if errors.Is(err, ErrNotFound) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	out.Enabled, out.Time = true, at
	return out, nil
}

// Save turns the reminder on, or moves it to another time.
func (s *Service) Save(ctx context.Context, userID, at string, sub Subscription) error {
	if !s.Enabled() {
		return ErrDisabled
	}
	clock, err := time.Parse("15:04", at)
	if err != nil || clock.Format("15:04") < earliestTime || clock.Format("15:04") > latestTime {
		return ErrInvalidTime
	}
	if err := sub.validate(); err != nil {
		return err
	}
	// A time already past today starts tomorrow instead of firing at once.
	now := s.now().In(s.cfg.Location)
	var sentOn *dates.Date
	if !clockOn(now, clock).After(now) {
		today := dates.Of(now)
		sentOn = &today
	}
	defer s.changed.Store(true)
	return s.repo.save(ctx, userID, sub, at, sentOn)
}

func (s *Service) Remove(ctx context.Context, userID string) error {
	defer s.changed.Store(true)
	return s.repo.delete(ctx, userID)
}

// Test sends the real notification right now.
func (s *Service) Test(ctx context.Context, userID string) error {
	if !s.Enabled() {
		return ErrDisabled
	}
	sub, err := s.repo.subscriptionOf(ctx, userID)
	if err != nil {
		return err
	}
	err = s.send(ctx, sub)
	if errors.Is(err, errGone) {
		_ = s.Remove(ctx, userID)
		return ErrNotFound
	}
	return err
}

// Run checks every minute for due reminders until ctx ends.
func (s *Service) Run(ctx context.Context) {
	if !s.Enabled() {
		slog.Info("reminder: VAPID keys not set, push reminders are off")
		return
	}
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		if err := s.sendDue(ctx); err != nil && ctx.Err() == nil {
			slog.Warn("reminder: sending failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// window returns the reminder times that are due at now: from two hours ago (but
// not before midnight) up to this minute.
func window(now time.Time) (from, to string) {
	earliest := now.Add(-maxLateness)
	if earliest.YearDay() != now.YearDay() {
		return "00:00", now.Format("15:04")
	}
	return earliest.Format("15:04"), now.Format("15:04")
}

func clockOn(day, clock time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), clock.Hour(), clock.Minute(), 0, 0, day.Location())
}

func (s *Service) sendDue(ctx context.Context) error {
	now := s.now().In(s.cfg.Location)
	if s.changed.Swap(false) || now.Sub(s.schedule.loadedAt) >= reloadEvery {
		times, err := s.repo.times(ctx)
		if err != nil {
			s.changed.Store(true) // try again next minute
			return err
		}
		s.schedule.times, s.schedule.loadedAt = times, now
	}
	day := now.Format(time.DateOnly)
	from, to := window(now)
	if !s.schedule.due(day, from, to) {
		return nil
	}
	due, err := s.repo.claimDue(ctx, dates.Of(now), from, to)
	if err != nil {
		return err
	}
	s.schedule.done(day, to)
	for _, d := range due {
		switch err := s.send(ctx, d.sub); {
		case errors.Is(err, errGone):
			if err := s.Remove(ctx, d.userID); err != nil {
				return err
			}
		case err != nil:
			slog.Warn("reminder: one push failed", "error", err)
		}
	}
	return nil
}

func (s *Service) send(ctx context.Context, sub Subscription) error {
	if err := sub.validate(); err != nil {
		return errGone
	}
	payload, err := json.Marshal(message)
	if err != nil {
		return err
	}
	res, err := webpush.SendNotificationWithContext(ctx, payload,
		&webpush.Subscription{Endpoint: sub.Endpoint, Keys: webpush.Keys{Auth: sub.Keys.Auth, P256dh: sub.Keys.P256dh}},
		&webpush.Options{
			HTTPClient:      s.client,
			Subscriber:      s.cfg.Subject,
			VAPIDPublicKey:  s.cfg.PublicKey,
			VAPIDPrivateKey: s.cfg.PrivateKey,
			TTL:             ttlSeconds,
		})
	if err != nil {
		return err
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone:
		return errGone
	case res.StatusCode >= 300:
		body, _ := io.ReadAll(io.LimitReader(res.Body, 200))
		return fmt.Errorf("push service returned %d: %s", res.StatusCode, body)
	}
	return nil
}

package reminder

import (
	"strings"
	"testing"
	"time"
)

func TestOnlyKnownPushServices(t *testing.T) {
	key := strings.Repeat("A", 87)
	auth := strings.Repeat("B", 22)
	for endpoint, ok := range map[string]bool{
		"https://fcm.googleapis.com/fcm/send/abc":           true,
		"https://web.push.apple.com/QNx":                    true,
		"https://updates.push.services.mozilla.com/wpush/v": true,
		"https://wns2-sg2p.notify.windows.com/w/?token=x":   true,
		"http://fcm.googleapis.com/fcm/send/abc":            false,
		"https://fcm.googleapis.com.evil.test/x":            false,
		"https://evil-push.apple.com.test/x":                false,
		"https://localhost/x":                               false,
		"https://db:5432/x":                                 false,
		"https://169.254.169.254/latest":                    false,
		"https://user@fcm.googleapis.com/x":                 false,
		"https://fcm.googleapis.com:8080/x":                 false,
	} {
		sub := Subscription{Endpoint: endpoint}
		sub.Keys.P256dh, sub.Keys.Auth = key, auth
		if err := sub.validate(); (err == nil) != ok {
			t.Errorf("%s: %v", endpoint, err)
		}
	}
}

// Every "true" here wakes the database, so there must be one per time per day.
func TestScheduleAsksOnlyWhenATimeArrives(t *testing.T) {
	s := schedule{times: []string{"21:00", "22:30"}}
	day := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	queries := []string{}
	for minute := range 2 * 24 * 60 {
		now := day.Add(time.Duration(minute) * time.Minute)
		today := now.Format(time.DateOnly)
		from, to := window(now)
		if s.due(today, from, to) {
			queries = append(queries, now.Format("02 15:04"))
			s.done(today, to)
		}
	}
	want := "07 21:00, 07 22:30, 08 21:00, 08 22:30"
	if got := strings.Join(queries, ", "); got != want {
		t.Errorf("queried at %s, want %s", got, want)
	}
}

func TestScheduleCatchesUpAfterARestart(t *testing.T) {
	s := schedule{times: []string{"21:00"}}
	if !s.due("2026-12-07", "19:40", "21:40") {
		t.Error("40 minutes late must still be sent")
	}
	if s.due("2026-12-07", "21:05", "23:05") {
		t.Error("more than two hours late must be skipped")
	}
}

// Refused times never reach the database (there is none here).
func TestOnlyEveningTimes(t *testing.T) {
	s := NewService(nil, Config{PublicKey: "p", PrivateKey: "k", Subject: "https://example.test", Location: time.UTC})
	for _, at := range []string{"18:59", "21:01", "07:00", "9:00", "", "abc"} {
		if err := s.Save(t.Context(), "u", at, Subscription{}); err != ErrInvalidTime {
			t.Errorf("%q: %v", at, err)
		}
	}
	for _, at := range []string{"19:00", "20:30", "21:00"} {
		// An empty subscription is the next thing to be checked.
		if err := s.Save(t.Context(), "u", at, Subscription{}); err != ErrInvalidEndpoint {
			t.Errorf("%q: %v", at, err)
		}
	}
}

func TestDueWindow(t *testing.T) {
	at := func(hour, minute int) time.Time { return time.Date(2026, 12, 7, hour, minute, 0, 0, time.UTC) }
	if from, to := window(at(21, 30)); from != "19:30" || to != "21:30" {
		t.Errorf("evening: %s..%s", from, to)
	}
	// Just after midnight must not reach back into yesterday evening.
	if from, to := window(at(0, 15)); from != "00:00" || to != "00:15" {
		t.Errorf("after midnight: %s..%s", from, to)
	}
}

package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

type memory struct {
	devices map[string]device // by token hash
	next    int
}

func (m *memory) create(_ context.Context, h []byte) error {
	m.next++
	m.devices[string(h)] = device{userID: fmt.Sprintf("user-%d", m.next)}
	return nil
}

func (m *memory) find(_ context.Context, h []byte) (device, error) {
	d, ok := m.devices[string(h)]
	if !ok {
		return d, ErrNoSession
	}
	return d, nil
}

func (m *memory) setPIN(_ context.Context, userID string, salt, hash []byte) error {
	for key, d := range m.devices {
		if d.userID == userID {
			d.pinSalt, d.pinHash = salt, hash
			m.devices[key] = d
		}
	}
	return nil
}

func (m *memory) setUnlockedUntil(_ context.Context, h []byte, until time.Time) error {
	d := m.devices[string(h)]
	d.unlockedUntil = until
	m.devices[string(h)] = d
	return nil
}

func (m *memory) deleteUser(_ context.Context, userID string) error {
	for key, d := range m.devices {
		if d.userID == userID {
			delete(m.devices, key)
		}
	}
	return nil
}

var ctx = context.Background()

func setup() (*Service, *time.Time) {
	clock := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	store := &memory{devices: map[string]device{}}
	return newService(store, 1, func() time.Time { return clock }), &clock
}

func open(t *testing.T, s *Service) string {
	t.Helper()
	token, status, err := s.Open(ctx, "")
	if err != nil || status.HasPIN || status.Locked {
		t.Fatalf("new visitor: %+v %v", status, err)
	}
	return token
}

func TestAnyoneGetsTheirOwnOpenAccount(t *testing.T) {
	s, _ := setup()
	first, second := open(t, s), open(t, s)
	a, errA := s.Verify(ctx, first)
	b, errB := s.Verify(ctx, second)
	if errA != nil || errB != nil || a == b {
		t.Fatalf("accounts: %q %v / %q %v", a, errA, b, errB)
	}
	if again, _, _ := s.Open(ctx, first); again != first {
		t.Error("a returning browser must keep its account")
	}
	if _, err := s.Verify(ctx, "forged"); !errors.Is(err, ErrNoSession) {
		t.Errorf("forged token: %v", err)
	}
	// Locking without a PIN must not shut anyone out.
	if err := s.Lock(ctx, first); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Verify(ctx, first); err != nil {
		t.Errorf("no PIN, yet locked: %v", err)
	}
}

func TestPINLockAndExpiry(t *testing.T) {
	s, clock := setup()
	token, other := open(t, s), open(t, s)

	for _, bad := range []string{"12345", "1234567", "12345a"} {
		if err := s.SetPIN(ctx, token, bad); !errors.Is(err, ErrInvalidPIN) {
			t.Errorf("%q accepted: %v", bad, err)
		}
	}
	if err := s.SetPIN(ctx, token, "246810"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPIN(ctx, token, "111111"); !errors.Is(err, ErrPINExists) {
		t.Errorf("PIN overwritten: %v", err)
	}
	if _, err := s.Verify(ctx, token); err != nil {
		t.Errorf("setting a PIN should leave the app open: %v", err)
	}
	if _, err := s.Verify(ctx, other); err != nil {
		t.Errorf("another account got locked: %v", err)
	}

	if err := s.Lock(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Verify(ctx, token); !errors.Is(err, ErrLocked) {
		t.Fatalf("after lock: %v", err)
	}
	if err := s.Unlock(ctx, token, "000000"); !errors.Is(err, ErrWrongPIN) {
		t.Errorf("wrong PIN: %v", err)
	}
	if err := s.Unlock(ctx, token, "246810"); err != nil {
		t.Fatal(err)
	}

	*clock = clock.Add(UnlockTTL - time.Minute)
	if _, err := s.Verify(ctx, token); err != nil {
		t.Errorf("should still be open on day 30: %v", err)
	}
	*clock = clock.Add(time.Minute)
	if _, err := s.Verify(ctx, token); !errors.Is(err, ErrLocked) {
		t.Errorf("should ask for the PIN after 30 days: %v", err)
	}
}

func TestForgottenPINDeletesTheAccount(t *testing.T) {
	s, _ := setup()
	token := open(t, s)
	before, _ := s.Verify(ctx, token)
	_ = s.SetPIN(ctx, token, "246810")
	_ = s.Lock(ctx, token)

	fresh, err := s.Reset(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	after, err := s.Verify(ctx, fresh)
	if err != nil || after == before {
		t.Errorf("expected a new open account, got %q %v", after, err)
	}
	if _, err := s.Verify(ctx, token); !errors.Is(err, ErrNoSession) {
		t.Errorf("old token still works: %v", err)
	}
}

func TestGuessingIsBlockedPerAccount(t *testing.T) {
	s, clock := setup()
	token, other := open(t, s), open(t, s)
	for _, tok := range []string{token, other} {
		_ = s.SetPIN(ctx, tok, "246810")
		_ = s.Lock(ctx, tok)
	}

	var blocked TooManyAttempts
	for i := 1; i <= 4; i++ {
		if err := s.Unlock(ctx, token, "000000"); !errors.Is(err, ErrWrongPIN) {
			t.Fatalf("attempt %d: %v", i, err)
		}
	}
	if err := s.Unlock(ctx, token, "000000"); !errors.As(err, &blocked) || blocked.RetryAfter != time.Minute {
		t.Fatalf("5th attempt: %v", err)
	}
	if err := s.Unlock(ctx, token, "246810"); !errors.As(err, &blocked) {
		t.Fatalf("even the right PIN waits while blocked: %v", err)
	}
	if err := s.Unlock(ctx, other, "246810"); err != nil {
		t.Fatalf("someone else must not be blocked: %v", err)
	}
	// The block doubles and is capped.
	for range 10 {
		*clock = clock.Add(maxBlock)
		if err := s.Unlock(ctx, token, "000000"); !errors.As(err, &blocked) || blocked.RetryAfter > maxBlock {
			t.Fatalf("later attempt: %v", err)
		}
	}
	*clock = clock.Add(maxBlock)
	if err := s.Unlock(ctx, token, "246810"); err != nil {
		t.Fatalf("right PIN after waiting: %v", err)
	}
}

func TestCookieAndMiddleware(t *testing.T) {
	s, _ := setup()
	r := chi.NewRouter()
	s.Routes(r)
	r.With(s.RequireSession).Get("/data", func(w http.ResponseWriter, req *http.Request) {
		w.Write([]byte(UserID(req)))
	})
	serve := func(method, path, body string, cookie *http.Cookie, proto string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-Forwarded-Proto", proto)
		if cookie != nil {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	if rec := serve("GET", "/data", "", nil, "http"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("no cookie: %d", rec.Code)
	}
	for proto, wantSecure := range map[string]bool{"http": false, "https": true} {
		c := serve("POST", "/auth/session", "{}", nil, proto).Result().Cookies()[0]
		if !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.MaxAge != 400*24*3600 || c.Secure != wantSecure {
			t.Errorf("%s cookie: %+v", proto, c)
		}
		if rec := serve("GET", "/data", "", c, proto); rec.Code != http.StatusOK {
			t.Errorf("with cookie: %d %q", rec.Code, rec.Body)
		}
		serve("POST", "/auth/pin", `{"pin":"246810"}`, c, proto)
		serve("POST", "/auth/lock", "{}", c, proto)
		if rec := serve("GET", "/data", "", c, proto); rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), `"locked"`) {
			t.Errorf("locked: %d %q", rec.Code, rec.Body)
		}
		if rec := serve("POST", "/auth/reset", `{}`, c, proto); rec.Code != http.StatusBadRequest {
			t.Errorf("reset without confirmation: %d", rec.Code)
		}
	}
}

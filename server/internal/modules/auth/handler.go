package auth

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"lunapulse/server/internal/platform/httpx"
)

// CookieName is also known by the web proxy (client/src/app/api).
const CookieName = "lunapulse_session"

type contextKey struct{}

// UserID returns the user of a request that passed RequireSession.
func UserID(r *http.Request) string {
	id, _ := r.Context().Value(contextKey{}).(string)
	return id
}

// RequireSession protects every data route.
func (s *Service) RequireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, err := s.Verify(r.Context(), token(r))
		if err != nil {
			fail(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), contextKey{}, userID)))
	})
}

// Routes mounts /auth/*. They are reachable without being unlocked.
func (s *Service) Routes(r chi.Router) {
	r.Post("/auth/session", s.handleSession)
	r.Post("/auth/pin", s.handleSetPIN)
	r.Post("/auth/unlock", s.handleUnlock)
	r.Post("/auth/lock", s.handleLock)
	r.Post("/auth/reset", s.handleReset)
}

func (s *Service) handleSession(w http.ResponseWriter, r *http.Request) {
	value, status, err := s.Open(r.Context(), token(r))
	if err != nil {
		fail(w, r, err)
		return
	}
	setCookie(w, r, value) // every visit renews the 400 days
	httpx.JSON(w, http.StatusOK, status)
}

func (s *Service) handleSetPIN(w http.ResponseWriter, r *http.Request) {
	pin, ok := readPIN(w, r)
	if !ok {
		return
	}
	if err := s.SetPIN(r.Context(), token(r), pin); err != nil {
		fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, Status{HasPIN: true})
}

func (s *Service) handleUnlock(w http.ResponseWriter, r *http.Request) {
	pin, ok := readPIN(w, r)
	if !ok {
		return
	}
	if err := s.Unlock(r.Context(), token(r), pin); err != nil {
		fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Service) handleLock(w http.ResponseWriter, r *http.Request) {
	if err := s.Lock(r.Context(), token(r)); err != nil {
		fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Service) handleReset(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Confirm string `json:"confirm"`
	}
	if err := httpx.Decode(w, r, &body); err != nil || body.Confirm != "delete" {
		httpx.Error(w, http.StatusBadRequest, "invalid_request", "Cần xác nhận xóa dữ liệu.")
		return
	}
	value, err := s.Reset(r.Context(), token(r))
	if err != nil {
		fail(w, r, err)
		return
	}
	setCookie(w, r, value)
	httpx.JSON(w, http.StatusOK, Status{})
}

func readPIN(w http.ResponseWriter, r *http.Request) (string, bool) {
	var body struct {
		PIN string `json:"pin"`
	}
	if err := httpx.Decode(w, r, &body); err != nil || body.PIN == "" {
		httpx.Error(w, http.StatusBadRequest, "invalid_request", "Hãy nhập mã PIN.")
		return "", false
	}
	return body.PIN, true
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	var blocked TooManyAttempts
	switch {
	case errors.As(err, &blocked):
		httpx.JSON(w, http.StatusTooManyRequests, map[string]any{"error": map[string]any{
			"code":                "too_many_attempts",
			"message":             "Bạn nhập sai nhiều lần. Hãy đợi một lát rồi thử lại.",
			"retry_after_seconds": int(math.Ceil(blocked.RetryAfter.Seconds())),
		}})
	case errors.Is(err, ErrNoSession):
		httpx.Error(w, http.StatusUnauthorized, "no_session", "Phiên đã hết, hãy tải lại trang.")
	case errors.Is(err, ErrLocked):
		httpx.Error(w, http.StatusUnauthorized, "locked", "Hãy nhập mã PIN để mở khóa.")
	case errors.Is(err, ErrWrongPIN):
		httpx.Error(w, http.StatusUnauthorized, "wrong_pin", "Mã PIN chưa đúng.")
	case errors.Is(err, ErrInvalidPIN):
		httpx.Error(w, http.StatusBadRequest, "invalid_pin", "Mã PIN phải gồm đúng 6 chữ số.")
	case errors.Is(err, ErrPINExists):
		httpx.Error(w, http.StatusConflict, "pin_exists", "Bạn đã có mã PIN rồi.")
	default:
		httpx.Internal(w, r, err)
	}
}

func token(r *http.Request) string {
	c, err := r.Cookie(CookieName)
	if err != nil {
		return ""
	}
	return c.Value
}

// setCookie marks the cookie Secure whenever the visitor reached us over HTTPS.
// Plain HTTP must still work for localhost and a home network.
func setCookie(w http.ResponseWriter, r *http.Request, value string) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    value,
		Path:     "/",
		MaxAge:   int(DeviceTTL / time.Second),
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   r.TLS != nil || strings.HasPrefix(r.Header.Get("X-Forwarded-Proto"), "https"),
	})
}

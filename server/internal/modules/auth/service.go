// Package auth gives every browser its own private account, which its owner may
// protect with a 6 digit PIN.
package auth

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"sync"
	"time"
)

const (
	// UnlockTTL is how long the app stays open after the PIN was entered.
	UnlockTTL = 30 * 24 * time.Hour
	// DeviceTTL is how long a browser is remembered since its last visit
	// (browsers cap cookies at 400 days).
	DeviceTTL = 400 * 24 * time.Hour

	pinIterations = 600_000
)

var (
	ErrNoSession  = errors.New("unknown device")
	ErrLocked     = errors.New("locked")
	ErrWrongPIN   = errors.New("wrong PIN")
	ErrInvalidPIN = errors.New("PIN must be 6 digits")
	ErrPINExists  = errors.New("PIN already set")
)

var sixDigits = regexp.MustCompile(`^[0-9]{6}$`)

// TooManyAttempts reports that PIN entry is temporarily blocked.
type TooManyAttempts struct{ RetryAfter time.Duration }

func (e TooManyAttempts) Error() string { return fmt.Sprintf("blocked for %s", e.RetryAfter) }

// Status is what the web app needs to know about the current browser.
type Status struct {
	HasPIN bool `json:"has_pin"`
	Locked bool `json:"locked"`
}

type device struct {
	userID        string
	unlockedUntil time.Time // zero: locked
	pinSalt       []byte
	pinHash       []byte // empty: no PIN yet
}

type store interface {
	// create adds a new empty user owned by the device with this token.
	create(ctx context.Context, tokenHash []byte) error
	// find returns ErrNoSession for unknown tokens and records the visit.
	find(ctx context.Context, tokenHash []byte) (device, error)
	// setPIN returns ErrPINExists if the user already has one.
	setPIN(ctx context.Context, userID string, salt, hash []byte) error
	setUnlockedUntil(ctx context.Context, tokenHash []byte, until time.Time) error
	deleteUser(ctx context.Context, userID string) error
}

type Service struct {
	store      store
	iterations int
	now        func() time.Time

	mu       sync.Mutex
	limiters map[string]*limiter // by user: one person's typos never block another
}

func NewService(repo *Repository) *Service { return newService(repo, pinIterations, time.Now) }

func newService(s store, iterations int, now func() time.Time) *Service {
	return &Service{store: s, iterations: iterations, now: now, limiters: map[string]*limiter{}}
}

// Open returns the token and status of a returning browser, or creates a new
// account for an unknown one.
func (s *Service) Open(ctx context.Context, token string) (string, Status, error) {
	found, err := s.find(ctx, token)
	if err == nil {
		return token, s.status(found), nil
	}
	if !errors.Is(err, ErrNoSession) {
		return "", Status{}, err
	}
	token, err = s.create(ctx)
	return token, Status{}, err
}

// Verify returns the user behind a token if their data may be shown.
func (s *Service) Verify(ctx context.Context, token string) (string, error) {
	found, err := s.find(ctx, token)
	if err != nil {
		return "", err
	}
	if s.status(found).Locked {
		return "", ErrLocked
	}
	return found.userID, nil
}

// SetPIN protects an account that has no PIN yet.
func (s *Service) SetPIN(ctx context.Context, token, pin string) error {
	if !sixDigits.MatchString(pin) {
		return ErrInvalidPIN
	}
	found, err := s.find(ctx, token)
	if err != nil {
		return err
	}
	if len(found.pinHash) > 0 {
		return ErrPINExists
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	hash, err := s.hashPIN(pin, salt)
	if err != nil {
		return err
	}
	if err := s.store.setPIN(ctx, found.userID, salt, hash); err != nil {
		return err
	}
	return s.store.setUnlockedUntil(ctx, hashToken(token), s.now().Add(UnlockTTL))
}

// Unlock opens a locked account with its PIN.
func (s *Service) Unlock(ctx context.Context, token, pin string) error {
	found, err := s.find(ctx, token)
	if err != nil || len(found.pinHash) == 0 {
		return err
	}
	var hashErr error
	err = s.limiterFor(found.userID).try(func() bool {
		given, err := s.hashPIN(pin, found.pinSalt)
		hashErr = err
		return err == nil && subtle.ConstantTimeCompare(given, found.pinHash) == 1
	})
	if hashErr != nil {
		return hashErr
	}
	if err != nil {
		return err
	}
	return s.store.setUnlockedUntil(ctx, hashToken(token), s.now().Add(UnlockTTL))
}

// Lock hides the data until the PIN is entered again.
func (s *Service) Lock(ctx context.Context, token string) error {
	if _, err := s.find(ctx, token); err != nil {
		return err
	}
	return s.store.setUnlockedUntil(ctx, hashToken(token), time.Time{})
}

// Reset is the way out of a forgotten PIN: the account and all its data are
// deleted, so nothing can be read, and the browser starts over.
func (s *Service) Reset(ctx context.Context, token string) (string, error) {
	found, err := s.find(ctx, token)
	if err != nil {
		return "", err
	}
	if err := s.store.deleteUser(ctx, found.userID); err != nil {
		return "", err
	}
	return s.create(ctx)
}

func (s *Service) status(d device) Status {
	hasPIN := len(d.pinHash) > 0
	return Status{HasPIN: hasPIN, Locked: hasPIN && !s.now().Before(d.unlockedUntil)}
}

func (s *Service) find(ctx context.Context, token string) (device, error) {
	if token == "" {
		return device{}, ErrNoSession
	}
	return s.store.find(ctx, hashToken(token))
}

func (s *Service) create(ctx context.Context) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	return token, s.store.create(ctx, hashToken(token))
}

func (s *Service) limiterFor(userID string) *limiter {
	s.mu.Lock()
	defer s.mu.Unlock()
	l, ok := s.limiters[userID]
	if !ok {
		l = &limiter{now: s.now}
		s.limiters[userID] = l
	}
	return l
}

// hashPIN is deliberately slow: a leaked database should not give up PINs cheaply.
func (s *Service) hashPIN(pin string, salt []byte) ([]byte, error) {
	return pbkdf2.Key(sha256.New, pin, salt, s.iterations, 32)
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

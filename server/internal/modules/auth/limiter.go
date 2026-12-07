package auth

import (
	"sync"
	"time"
)

// A 6 digit PIN has only a million combinations, so guessing must be slow.
const (
	freeAttempts = 5
	firstBlock   = time.Minute
	maxBlock     = 15 * time.Minute
)

// limiter counts one account's wrong PINs.
type limiter struct {
	mu           sync.Mutex
	failures     int
	blockedUntil time.Time
	now          func() time.Time
}

// try runs check unless entry is blocked. Holding the lock while checking stops
// parallel requests from getting extra guesses.
func (l *limiter) try(check func() bool) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if wait := l.blockedUntil.Sub(l.now()); wait > 0 {
		return TooManyAttempts{wait}
	}
	if check() {
		l.failures = 0
		return nil
	}
	l.failures++
	if l.failures < freeAttempts {
		return ErrWrongPIN
	}
	block := firstBlock
	for i := freeAttempts; i < l.failures && block < maxBlock; i++ {
		block *= 2
	}
	block = min(block, maxBlock)
	l.blockedUntil = l.now().Add(block)
	return TooManyAttempts{block}
}

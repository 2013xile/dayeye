// Package auth supplies session, password and identity helpers for HTTP apps.
package auth

import (
	"context"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

// VerifyPassword uses bcrypt's constant-time digest comparison.
func VerifyPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil && len(password) <= 72
}

// DummyHash returns a valid default-cost hash for checking unknown accounts.
// Always reject an unknown account regardless of the comparison result.
func DummyHash() string {
	return "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"
}

type actorKey[T any] struct{}

func WithActor[T any](ctx context.Context, actor T) context.Context {
	return context.WithValue(ctx, actorKey[T]{}, actor)
}
func Actor[T any](ctx context.Context) (T, bool) {
	actor, ok := ctx.Value(actorKey[T]{}).(T)
	return actor, ok
}

// Identity is keyed by the issuer and provider subject, never by email alone.
type Identity struct {
	Issuer, Subject, Email string
	EmailVerified          bool
}

// IdentityProvider adapters own code exchange and verification of provider
// responses. The application binds state, nonce and PKCE verifier to the session.
type IdentityProvider interface {
	AuthorizationURL(state, nonce, challenge string) string
	Exchange(ctx context.Context, code, nonce, verifier string) (Identity, error)
}

// Limiter permits a fixed number of attempts per key in a sliding window.
type Limiter struct {
	mu        sync.Mutex
	limit     int
	window    time.Duration
	attempts  map[string][]time.Time
	nextSweep time.Time
	now       func() time.Time
}

func NewLimiter(limit int, window time.Duration) *Limiter {
	if limit <= 0 || window <= 0 {
		panic("auth: limit and window must be positive")
	}
	return &Limiter{limit: limit, window: window, attempts: make(map[string][]time.Time), now: time.Now}
}
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	cutoff := now.Add(-l.window)
	if !now.Before(l.nextSweep) {
		for k, times := range l.attempts {
			if !times[len(times)-1].After(cutoff) {
				delete(l.attempts, k)
			}
		}
		l.nextSweep = now.Add(l.window)
	}
	times := l.attempts[key]
	for len(times) > 0 && !times[0].After(cutoff) {
		times = times[1:]
	}
	if len(times) >= l.limit {
		return false
	}
	l.attempts[key] = append(times, now)
	return true
}
func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}

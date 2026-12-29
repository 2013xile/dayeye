// Package auth supplies session, password and identity helpers for HTTP apps.
package auth

import (
	"container/list"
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

const maxKeys = 10_000

type attempts struct {
	key   string
	times []time.Time
}

// Limiter permits a fixed number of attempts per key in a sliding window.
type Limiter struct {
	mu       sync.Mutex
	limit    int
	window   time.Duration
	attempts map[string]*list.Element
	recent   list.List // Ordered by last successful attempt, oldest first.
	now      func() time.Time
}

func NewLimiter(limit int, window time.Duration) *Limiter {
	if limit <= 0 || window <= 0 {
		panic("auth: limit and window must be positive")
	}
	return &Limiter{limit: limit, window: window, attempts: make(map[string]*list.Element), now: time.Now}
}
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	cutoff := now.Add(-l.window)
	for oldest := l.recent.Front(); oldest != nil; oldest = l.recent.Front() {
		entry := oldest.Value.(*attempts)
		if entry.times[len(entry.times)-1].After(cutoff) {
			break
		}
		delete(l.attempts, entry.key)
		l.recent.Remove(oldest)
	}
	elem := l.attempts[key]
	if elem == nil {
		if len(l.attempts) >= maxKeys {
			oldest := l.recent.Remove(l.recent.Front()).(*attempts)
			delete(l.attempts, oldest.key)
		}
		elem = l.recent.PushBack(&attempts{key: key})
		l.attempts[key] = elem
	}
	entry := elem.Value.(*attempts)
	times := entry.times
	for len(times) > 0 && !times[0].After(cutoff) {
		times = times[1:]
	}
	if len(times) >= l.limit {
		return false
	}
	entry.times = append(times, now)
	l.recent.MoveToBack(elem)
	return true
}
func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if elem := l.attempts[key]; elem != nil {
		l.recent.Remove(elem)
		delete(l.attempts, key)
	}
}

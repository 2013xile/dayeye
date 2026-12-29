package auth

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/2013xile/dayeye/core/db"
	"github.com/2013xile/dayeye/core/internal/testdb"
	"github.com/alexedwards/scs/v2"
	"golang.org/x/crypto/bcrypt"
)

func TestSQLite(t *testing.T)   { testStore(t, "sqlite:"+t.TempDir()+"/session.db") }
func TestMySQL(t *testing.T)    { testStore(t, testdb.MySQL(t)) }
func TestPostgres(t *testing.T) { testStore(t, testdb.Postgres(t)) }
func testStore(t *testing.T, dsn string) {
	ctx := t.Context()
	open := func() (*scs.SessionManager, *SQLStore) {
		d, err := db.Open(dsn, testdb.Drivers...)
		if err != nil {
			t.Fatal(err)
		}
		s, err := NewSessionStore(ctx, d)
		if err != nil {
			t.Fatal(err)
		}
		m := scs.New()
		m.Store = s
		return m, s
	}
	m, s := open()
	session, err := m.Load(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	m.Put(session, "actor", "test-user")
	token, _, err := m.Commit(session)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.d.Pool().Close(); err != nil {
		t.Fatal(err)
	}

	m, s = open()
	defer s.d.Pool().Close()
	session, err = m.Load(ctx, token)
	if err != nil || m.GetString(session, "actor") != "test-user" {
		t.Fatal("session lost", err)
	}
	if err = s.Commit(token, []byte("updated"), time.Now().Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if b, ok, err := s.Find(token); err != nil || !ok || string(b) != "updated" {
		t.Fatal(ok, err)
	}
	if err = s.Commit("expired", []byte("old"), time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := s.Find("expired"); ok || err != nil {
		t.Fatal(ok, err)
	}
	cleanup, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- s.RunCleanup(cleanup, 5*time.Millisecond) }()
	for {
		var n int
		if err = s.d.Pool().QueryRowContext(cleanup, "SELECT count(*) FROM sessions").Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n == 1 {
			break
		}
		time.Sleep(time.Millisecond * 5)
	}
	cancel()
	if err = <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, ok, err := s.Find(token); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if err = s.Delete(token); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := s.Find(token); ok || err != nil {
		t.Fatal(ok, err)
	}
}

func TestPassword(t *testing.T) {
	hash, err := HashPassword("example")
	if err != nil || !VerifyPassword(hash, "example") || VerifyPassword(hash, "wrong") {
		t.Fatal(err)
	}
	if cost, err := bcrypt.Cost([]byte(DummyHash())); err != nil || cost != bcrypt.DefaultCost {
		t.Fatal(cost, err)
	}
}
func TestActor(t *testing.T) {
	ctx := WithActor(t.Context(), 42)
	if actor, ok := Actor[int](ctx); !ok || actor != 42 {
		t.Fatal(actor, ok)
	}
	if _, ok := Actor[string](ctx); ok {
		t.Fatal("incorrect actor type")
	}
}
func TestLimiter(t *testing.T) {
	l := NewLimiter(2, time.Minute)
	now := time.Now()
	l.now = func() time.Time { return now }
	if !l.Allow("a") {
		t.Fatal("first attempt")
	}
	now = now.Add(30 * time.Second)
	if !l.Allow("a") || l.Allow("a") || !l.Allow("b") {
		t.Fatal("key limit")
	}
	now = now.Add(30 * time.Second)
	if !l.Allow("a") || l.Allow("a") {
		t.Fatal("sliding window")
	}
	l.Reset("a")
	if !l.Allow("a") {
		t.Fatal("reset")
	}
}

func TestLimiterCapacity(t *testing.T) {
	l := NewLimiter(2, time.Minute)
	now := time.Now()
	l.now = func() time.Time { return now }
	for i := range maxKeys {
		if !l.Allow(strconv.Itoa(i)) {
			t.Fatal(i)
		}
	}
	now = now.Add(time.Second)
	if !l.Allow("0") || !l.Allow("overflow") || l.Allow("0") || l.attempts["1"] != nil || len(l.attempts) != maxKeys {
		t.Fatal("full limiter lost existing limits")
	}
	now = now.Add(59 * time.Second)
	if !l.Allow("overflow") || len(l.attempts) != 2 || !l.Allow("0") || l.Allow("0") {
		t.Fatal("incorrect expiry")
	}
	l.Reset("0")
	if l.recent.Len() != 1 {
		t.Fatal("stale key")
	}
}

func TestLimiterFlood(t *testing.T) {
	l := NewLimiter(1, time.Minute)
	for i := range maxKeys + 100 {
		if !l.Allow(strconv.Itoa(i)) {
			t.Fatal(i)
		}
	}
	if !l.Allow("legitimate") || l.Allow("legitimate") || len(l.attempts) != maxKeys || l.recent.Len() != maxKeys {
		t.Fatal("capacity must not reject new keys or bypass existing limits")
	}
}

func TestCleanupRetries(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	d, err := db.Open("sqlite::memory:", testdb.Drivers...)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	s, err := NewSessionStore(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Commit("expired", []byte("old"), time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	// SQLite FAIL preserves the marker written before the first deletion failed.
	for _, stmt := range []string{"CREATE TABLE failures(n INTEGER)",
		`CREATE TRIGGER fail_once BEFORE DELETE ON sessions WHEN NOT EXISTS(SELECT 1 FROM failures)
 BEGIN INSERT INTO failures VALUES(1); SELECT RAISE(FAIL,'transient'); END`} {
		if _, err = d.Exec(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	done := make(chan error, 1)
	go func() { done <- s.RunCleanup(ctx, 5*time.Millisecond) }()
	for {
		n, err := d.SelectOne[int](ctx, "SELECT count(*) FROM sessions")
		if err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			break
		}
		select {
		case err := <-done:
			t.Fatal("cleanup exited early", err)
		case <-time.After(5 * time.Millisecond):
		}
	}
	if n, err := d.SelectOne[int](ctx, "SELECT count(*) FROM failures"); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	cancel()
	if err = <-done; !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

package verify

import (
	"context"
	"crypto/rand"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
)

func check(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("got %v, want %v", err, want)
	}
}

func testStore(t *testing.T, dsn string, driver db.Driver) {
	ctx := t.Context()
	open := func() *db.DB {
		d, err := db.Open(db.Config{URL: dsn}, driver)
		check(t, err, nil)
		t.Cleanup(func() { d.Close() })
		return d
	}
	d := open()
	_, err := (db.Migrator{DB: d, Migrations: []db.Migration{Migration()}}).Migrate(ctx)
	check(t, err, nil)
	now := time.Now()
	s := NewStore(d)
	s.now = func() time.Time { return now }
	const ttl = time.Hour
	const cooldown = time.Minute

	t.Run("Links", func(t *testing.T) {
		old, err := s.IssueLink(ctx, "verify", "a", ttl, cooldown)
		check(t, err, nil)
		stored, err := d.SelectOne[string](ctx, "SELECT token_hash FROM verification_tokens WHERE subject='a'")
		check(t, err, nil)
		if len(old) < 32 || stored != digest(old) {
			t.Fatal("expected a hashed link")
		}
		_, err = s.ConsumeLink(ctx, "reset", old)
		check(t, err, ErrInvalid)
		_, err = s.IssueLink(ctx, "verify", "a", ttl, cooldown)
		check(t, err, ErrCooldown)
		reset, err := s.IssueLink(ctx, "reset", "a", ttl, cooldown)
		check(t, err, nil)
		now = now.Add(cooldown)
		link, err := s.IssueLink(ctx, "verify", "a", ttl, cooldown)
		check(t, err, nil)
		_, err = s.ConsumeLink(ctx, "verify", old)
		check(t, err, ErrInvalid)
		rollback := errors.New("rollback")
		err = db.Transaction(d.Context(ctx), func(ctx context.Context) error {
			if _, err := s.ConsumeLink(ctx, "verify", link); err != nil {
				return err
			}
			return rollback
		})
		check(t, err, rollback)
		for purpose, token := range map[string]string{"reset": reset, "verify": link} {
			sub, err := s.ConsumeLink(ctx, purpose, token)
			check(t, err, nil)
			if sub != "a" {
				t.Fatal("wrong subject")
			}
			_, err = s.ConsumeLink(ctx, purpose, token)
			check(t, err, ErrInvalid)
		}
	})

	t.Run("Codes", func(t *testing.T) {
		code, err := s.IssueOTP(ctx, "login", "a", 0, ttl, cooldown, 3)
		check(t, err, nil)
		if !regexp.MustCompile(`^[0-9]{6}$`).MatchString(code) {
			t.Fatal("invalid format")
		}
		_, err = s.IssueOTP(ctx, "login", "a", 8, ttl, cooldown, 3)
		check(t, err, ErrCooldown)
		check(t, s.VerifyOTP(ctx, "login", "b", code), ErrInvalid)
		check(t, s.VerifyOTP(ctx, "reset", "a", code), ErrInvalid)
		_, err = s.ConsumeLink(ctx, "login", code)
		check(t, err, ErrInvalid)
		for _, want := range []error{ErrInvalid, ErrInvalid, ErrTooManyAttempts} {
			check(t, s.VerifyOTP(ctx, "login", "a", "wrong"), want)
		}
		check(t, s.VerifyOTP(ctx, "login", "a", code), ErrInvalid)
		now = now.Add(cooldown)
		next, err := s.IssueOTP(ctx, "login", "a", 8, ttl, cooldown, 2)
		check(t, err, nil)
		if len(next) != 8 {
			t.Fatal("incorrect digits")
		}
		check(t, s.VerifyOTP(ctx, "login", "a", code), ErrInvalid)
		check(t, s.VerifyOTP(ctx, "login", "a", next), nil)
		check(t, s.VerifyOTP(ctx, "login", "a", next), ErrInvalid)
		// Force identical codes for different scopes, including a leading zero.
		keyed := NewStore(d, WithOTPKey([]byte(rand.Text())))
		for _, sub := range []string{"one", "two"} {
			_, err := keyed.issue(ctx, "sms", sub, "012345", keyed.otpHash(scope("sms", sub), "012345"), ttl, 0, 2)
			check(t, err, nil)
		}
		for _, sub := range []string{"one", "two"} {
			check(t, s.VerifyOTP(ctx, "sms", sub, "012345"), ErrInvalid)
			check(t, keyed.VerifyOTP(ctx, "sms", sub, "012345"), nil)
		}
	})

	t.Run("ExpiryAndCleanup", func(t *testing.T) {
		link, err := s.IssueLink(ctx, "expires", "a", ttl, 0)
		check(t, err, nil)
		check(t, s.VerifyOTP(ctx, "expires", "a", link), ErrInvalid)
		code, err := s.IssueOTP(ctx, "expires", "b", 6, ttl, 0, 1)
		check(t, err, nil)
		active, err := s.IssueLink(ctx, "active", "a", 2*ttl, 0)
		check(t, err, nil)
		now = now.Add(ttl)
		_, err = s.ConsumeLink(ctx, "expires", link)
		check(t, err, ErrInvalid)
		check(t, s.VerifyOTP(ctx, "expires", "b", code), ErrInvalid)
		check(t, s.Cleanup(ctx), nil)
		n, err := d.SelectOne[int](ctx, "SELECT count(*) FROM verification_tokens")
		check(t, err, nil)
		if n != 1 {
			t.Fatal(n)
		}
		_, err = s.ConsumeLink(ctx, "active", active)
		check(t, err, nil)
		check(t, s.Cleanup(ctx), nil)
		n, err = d.SelectOne[int](ctx, "SELECT count(*) FROM verification_tokens")
		check(t, err, nil)
		if n != 0 {
			t.Fatal(n)
		}
	})

	t.Run("Concurrent", func(t *testing.T) {
		stores := []*Store{NewStore(d), NewStore(open())}
		const workers = 16
		run := func(fn func(*Store) error, want map[error]int) {
			t.Helper()
			start := make(chan struct{})
			results := make(chan error, workers)
			for i := range workers {
				go func() { <-start; results <- fn(stores[i%2]) }()
			}
			close(start)
			for range workers {
				err := <-results
				want[err]--
				if want[err] < 0 {
					t.Errorf("unexpected result: %v", err)
				}
			}
		}
		run(func(s *Store) error { _, err := s.IssueLink(ctx, "first", "u", ttl, cooldown); return err }, map[error]int{nil: 1, ErrCooldown: workers - 1})
		link, err := stores[0].IssueLink(ctx, "link", "u", ttl, 0)
		check(t, err, nil)
		run(func(s *Store) error { _, err := s.ConsumeLink(ctx, "link", link); return err }, map[error]int{nil: 1, ErrInvalid: workers - 1})
		code, err := stores[0].IssueOTP(ctx, "code", "u", 6, ttl, 0, 3)
		check(t, err, nil)
		run(func(s *Store) error { return s.VerifyOTP(ctx, "code", "u", code) }, map[error]int{nil: 1, ErrInvalid: workers - 1})
		code, err = stores[0].IssueOTP(ctx, "code", "u", 6, ttl, 0, 3)
		check(t, err, nil)
		run(func(s *Store) error { return s.VerifyOTP(ctx, "code", "u", "bad") }, map[error]int{ErrTooManyAttempts: 1, ErrInvalid: workers - 1})
		n, err := d.SelectOne[int](ctx, "SELECT attempts FROM verification_tokens WHERE purpose='code'")
		check(t, err, nil)
		if n != 3 {
			t.Fatal(n)
		}
		check(t, stores[1].VerifyOTP(ctx, "code", "u", code), ErrInvalid)
	})
}

func TestInvalid(t *testing.T) {
	s := NewStore(nil)
	for _, v := range []string{"", " ", "a\x00b", strings.Repeat("x", 65)} {
		_, err := s.IssueLink(t.Context(), v, "a", time.Hour, 0)
		check(t, err, ErrInvalid)
	}
	for _, digits := range []int{-1, 19} {
		_, err := s.IssueOTP(t.Context(), "p", "a", digits, time.Hour, 0, 3)
		check(t, err, ErrInvalid)
	}
	_, err := s.IssueOTP(t.Context(), "p", "a", 6, time.Hour, 0, 0)
	check(t, err, ErrInvalid)
	_, err = s.IssueLink(t.Context(), "p", "a", 0, 0)
	check(t, err, ErrInvalid)
}

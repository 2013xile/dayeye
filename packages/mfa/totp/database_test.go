package totp

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/2013xile/dayeye/packages/mfa"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
)

func isolated(t *testing.T, key string, driver db.Driver) string {
	t.Helper()
	raw := os.Getenv(key)
	if raw == "" {
		t.Skipf("set %s to run integration tests", key)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.Open(db.Config{URL: raw}, driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	name := fmt.Sprintf("dayeye_%x", rand.Text())
	if _, err := pool.Exec(t.Context(), "CREATE SCHEMA "+name); err != nil {
		t.Fatal(err)
	}
	drop := "DROP SCHEMA " + name
	if pool.Dialect() == db.Postgres {
		drop += " CASCADE"
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(), drop); err != nil {
			t.Error(err)
		}
	})
	if pool.Dialect() == db.MySQL {
		u.Path = "/" + name
		return u.String()
	}
	q := u.Query()
	q.Set("search_path", name)
	u.RawQuery = q.Encode()
	return u.String()
}

func TestSQLite(t *testing.T) { testStore(t, "sqlite:"+t.TempDir()+"/factors.db", sqlite.Driver) }
func TestPostgres(t *testing.T) {
	testStore(t, isolated(t, "TEST_DATABASE_URL", postgres.Driver), postgres.Driver)
}
func TestMySQL(t *testing.T) { testStore(t, isolated(t, "TEST_MYSQL_URL", mysql.Driver), mysql.Driver) }

func testStore(t *testing.T, dsn string, driver db.Driver) {
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	aead, err := mfa.NewAEAD(make([]byte, 32))
	must(err)
	now := time.Unix(1234567890, 0)
	open := func() *Store {
		d, err := db.Open(db.Config{URL: dsn}, driver)
		must(err)
		t.Cleanup(func() { d.Close() })
		s, err := NewStore(d, aead, "Test")
		must(err)
		s.now = func() time.Time { return now }
		return s
	}
	s := open()
	_, err = (db.Migrator{DB: s.d, Migrations: []db.Migration{mfa.Migration()}}).Migrate(ctx)
	must(err)
	const id = "admin:1"
	status := func(want Status) {
		t.Helper()
		got, err := s.Status(ctx, id)
		must(err)
		if got != want {
			t.Fatal(got)
		}
	}
	// A pending factor of another kind must survive the entire TOTP lifecycle.
	_, err = s.d.Exec(ctx, `INSERT INTO mfa_factors
 (subject_id,kind,secret_ciphertext,created_at,updated_at) VALUES (?,?,?,?,?)`,
		id, "other", []byte("untouched"), 1, 1)
	must(err)
	status(Status{})
	for _, v := range []string{"", " test", strings.Repeat("x", 129)} {
		if _, err := s.BeginSetup(ctx, v, "user"); err == nil {
			t.Fatal("invalid subject")
		}
	}
	_, err = s.BeginSetup(ctx, id, "user")
	must(err)
	setup, err := s.BeginSetup(ctx, id, "user")
	must(err)
	status(Status{})
	f, err := s.load(ctx, id)
	must(err)
	if bytes.Contains(f.Blob, []byte(setup.Secret)) || setup.QRSvg == "" || !strings.Contains(setup.URI, setup.Secret) {
		t.Fatal("setup")
	}
	if _, _, err = s.check("other", "123456", f); err == nil {
		t.Fatal("unbound secret")
	}
	key, err := encoding.DecodeString(setup.Secret)
	must(err)
	code := codeAtStep(key, now.Unix()/30)
	if _, ok, err := s.Verify(ctx, id, code); ok || err != nil {
		t.Fatal("pending", err)
	}
	if _, err = s.ConfirmSetup(ctx, id, "bad"); !errors.Is(err, mfa.ErrInvalid) {
		t.Fatal(err)
	}
	codes, err := s.ConfirmSetup(ctx, id, code)
	must(err)
	if len(codes) != 8 {
		t.Fatal(len(codes))
	}
	f, err = s.load(ctx, id)
	must(err)
	if strings.Contains(f.Hashes, codes[0]) {
		t.Fatal("plaintext")
	}
	status(Status{true, 8})
	if _, err = s.ConfirmSetup(ctx, id, code); err == nil {
		t.Fatal("second confirmation")
	}
	if _, err = s.BeginSetup(ctx, id, "user"); err == nil {
		t.Fatal("replaced active factor")
	}
	if _, ok, err := s.Verify(ctx, id, code); ok || err != nil {
		t.Fatal("replay", err)
	}
	rollback := errors.New("rollback")
	err = db.Transaction(s.d.Context(ctx), func(ctx context.Context) error {
		if _, ok, err := s.Verify(ctx, id, codes[0]); !ok || err != nil {
			return mfa.ErrInvalid
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	status(Status{true, 8})
	now = now.Add(30 * time.Second)
	stores := []*Store{s, open()}
	for method, candidate := range map[string]string{"totp": codeAtStep(key, now.Unix()/30), "recovery": codes[0]} {
		results := make(chan bool, 12)
		for i := range cap(results) {
			go func() {
				got, ok, err := stores[i%2].Verify(ctx, id, candidate)
				if err != nil || ok && got != method {
					t.Error(got, err)
				}
				results <- ok
			}()
		}
		wins := 0
		for range cap(results) {
			if <-results {
				wins++
			}
		}
		if wins != 1 {
			t.Fatal(method, wins)
		}
	}
	status(Status{true, 7})
	must(s.Disable(ctx, id))
	untouched, err := s.d.SelectOne[int](ctx, `SELECT COUNT(*) FROM mfa_factors
 WHERE subject_id=? AND kind=? AND secret_ciphertext=? AND enabled=0 AND last_step=0
 AND recovery_hashes IS NULL AND created_at=1 AND updated_at=1`, id, "other", []byte("untouched"))
	must(err)
	if untouched != 1 {
		t.Fatal("TOTP operations changed or removed another factor")
	}
	status(Status{})
	if _, ok, err := s.Verify(ctx, id, codes[1]); ok || err != nil {
		t.Fatal("disabled", err)
	}
}

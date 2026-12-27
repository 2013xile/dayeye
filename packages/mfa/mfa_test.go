package mfa

import (
	"bytes"
	"context"
	"errors"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
)

func TestTOTP(t *testing.T) {
	// Low six digits of RFC 6238 Appendix B SHA-1 values.
	secret := encoding.EncodeToString([]byte("12345678901234567890"))
	for unix, code := range map[int64]string{59: "287082", 1111111109: "081804", 1111111111: "050471", 1234567890: "005924", 2000000000: "279037", 20000000000: "353130"} {
		for d := -2; d <= 2; d++ {
			now := time.Unix(unix+30*int64(d), 0)
			step, ok := VerifyTOTP(secret, code, now, -1)
			if ok != (d >= -1 && d <= 1) || ok && step != unix/30 {
				t.Fatal(unix, d, step)
			}
			if _, ok := VerifyTOTP(secret, code, now, unix/30); ok {
				t.Fatal("replayed")
			}
		}
	}
	for _, v := range []string{"", "!!!", "0"} {
		if _, ok := VerifyTOTP(v, "123456", time.Now(), 0); ok {
			t.Fatal(v)
		}
	}
	s, err := GenerateSecret()
	if err != nil || !regexp.MustCompile("^[A-Z2-7]{32}$").MatchString(s) {
		t.Fatal(err)
	}
	u, err := url.Parse(URI("My Org", "a+b@example.com", s))
	if err != nil || u.Host != "totp" || u.Scheme != "otpauth" || u.Path != "/My Org:a+b@example.com" || u.Query().Get("secret") != s || u.Query().Get("issuer") != "My Org" {
		t.Fatal(u, err)
	}
	svg, err := QRSvg("<script>alert()</script>")
	if err != nil || !strings.HasPrefix(svg, "<svg ") || strings.Contains(svg, "script") {
		t.Fatal(err)
	}
	if _, err = QRSvg(strings.Repeat("a", 5000)); err == nil {
		t.Fatal("oversized QR")
	}
}

func TestRecovery(t *testing.T) {
	if _, _, err := GenerateRecoveryCodes(-1); err == nil {
		t.Fatal("negative count")
	}
	plain, hashes, err := GenerateRecoveryCodes(0)
	if err != nil || len(plain) != 8 || len(hashes) != 8 {
		t.Fatal(err)
	}
	if _, ok := ConsumeRecoveryCode(append(hashes, "invalid"), "wrong"); ok {
		t.Fatal("invalid")
	}
	for _, code := range plain {
		if !regexp.MustCompile("^[A-HJ-NP-Z2-9]{4}-[A-HJ-NP-Z2-9]{4}$").MatchString(code) {
			t.Fatal("format")
		}
		remaining, ok := ConsumeRecoveryCode(hashes, code)
		if !ok || len(remaining) != len(hashes)-1 {
			t.Fatal("consume")
		}
		hashes = remaining
		if _, ok := ConsumeRecoveryCode(hashes, code); ok {
			t.Fatal("reuse")
		}
	}
}

func testStore(t *testing.T, dsn string, driver db.Driver) {
	ctx := t.Context()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := NewAEAD(make([]byte, 16)); err == nil {
		t.Fatal("short key")
	}
	aead, err := NewAEAD(make([]byte, 32))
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
	_, err = (db.Migrator{DB: s.d, Migrations: []db.Migration{Migration()}}).Migrate(ctx)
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
	code := totp(key, now.Unix()/30)
	if _, ok, err := s.Verify(ctx, id, code); ok || err != nil {
		t.Fatal("pending", err)
	}
	if _, err = s.ConfirmSetup(ctx, id, "bad"); !errors.Is(err, ErrInvalid) {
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
			return ErrInvalid
		}
		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	status(Status{true, 8})
	now = now.Add(30 * time.Second)
	stores := []*Store{s, open()}
	for method, candidate := range map[string]string{"totp": totp(key, now.Unix()/30), "recovery": codes[0]} {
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
	status(Status{})
	if _, ok, err := s.Verify(ctx, id, codes[1]); ok || err != nil {
		t.Fatal("disabled", err)
	}
}

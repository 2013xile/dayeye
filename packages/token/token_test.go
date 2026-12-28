package token

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.laravel.com/db"
)

func TestBearerFromRequest(t *testing.T) {
	for header, want := range map[string]string{
		"Bearer de_abc": "de_abc", "  bEaReR   de_a-b_7  ": "de_a-b_7",
		"": "", "Bearer": "", "Bearer  ": "", "Basic abc": "", "Bearer abc def": "", "Bearer a,b": "",
	} {
		r := &http.Request{Header: make(http.Header)}
		r.Header.Set("Authorization", header)
		if got, ok := BearerFromRequest(r); got != want || ok != (want != "") {
			t.Errorf("%q: got %q, %t", header, got, ok)
		}
	}
	r := &http.Request{Header: http.Header{"Authorization": {"Bearer a", "Bearer b"}}}
	if _, ok := BearerFromRequest(r); ok {
		t.Fatal("accepted ambiguous authorization")
	}
}

func TestScopes(t *testing.T) {
	var empty Token
	read := Token{Scopes: []string{"repo:read"}}
	all := Token{Scopes: []string{"*"}}
	if !empty.Unrestricted() || empty.HasScope("read") || read.Unrestricted() ||
		!read.HasScope("repo:read") || read.HasScope("repo") || read.HasScope("repo:Read") ||
		all.Unrestricted() || !all.HasScope("deploy") {
		t.Fatal("unexpected scope grant")
	}
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func testStore(t *testing.T, dsn string, driver db.Driver) {
	ctx := t.Context()
	d, err := db.Open(db.Config{URL: dsn}, driver)
	check(t, err)
	t.Cleanup(func() { d.Close() })
	_, err = (db.Migrator{DB: d, Migrations: []db.Migration{Migration()}}).Migrate(ctx)
	check(t, err)
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	clock := WithNow(func() time.Time { return now })
	s, err := NewStore(d, clock)
	check(t, err)
	base := CreateInput{OwnerType: OwnerUser, OwnerID: "u", Name: "CI"}
	filter := Filter{OwnerType: OwnerUser, OwnerID: "u"}
	create := func(in CreateInput) CreatedToken {
		t.Helper()
		got, err := s.Create(ctx, in)
		check(t, err)
		return got
	}
	list := func(f Filter) []Token {
		t.Helper()
		rows, err := s.List(ctx, f)
		check(t, err)
		return rows
	}
	denied := func(plain string, want error) {
		t.Helper()
		got, err := s.Verify(ctx, plain)
		if !errors.Is(err, want) || got.ID != "" {
			t.Fatalf("expected %v, got %v", want, err)
		}
	}

	if _, err := NewStore(nil); !errors.Is(err, ErrInvalid) {
		t.Fatal("accepted nil pool")
	}
	for _, prefix := range []string{"a_", "AB_", "a-b_", "de", " de_", "abc_\n", strings.Repeat("a", 17) + "_"} {
		if _, err := NewStore(d, WithDefaultPrefix(prefix)); !errors.Is(err, ErrInvalid) {
			t.Errorf("accepted default prefix %q", prefix)
		}
		in := base
		in.Prefix = prefix
		if _, err := s.Create(ctx, in); !errors.Is(err, ErrInvalid) {
			t.Errorf("accepted prefix %q", prefix)
		}
	}
	past := now.Add(-time.Second)
	for _, change := range []func(*CreateInput){
		func(in *CreateInput) { in.OwnerType = "" },
		func(in *CreateInput) { in.OwnerType = strings.Repeat("a", 33) },
		func(in *CreateInput) { in.OwnerID = " " },
		func(in *CreateInput) { in.OwnerID = strings.Repeat("a", 129) },
		func(in *CreateInput) { in.CreatedBy = "u\x00" },
		func(in *CreateInput) { in.Name = "  " },
		func(in *CreateInput) { in.Name = strings.Repeat("a", 256) },
		func(in *CreateInput) { in.ExpiresAt = &now },
		func(in *CreateInput) { in.ExpiresAt = &past },
		func(in *CreateInput) { in.Scopes = []string{"\xff"} },
	} {
		in := base
		change(&in)
		if got, err := s.Create(ctx, in); !errors.Is(err, ErrInvalid) || got.Plaintext != "" {
			t.Errorf("accepted invalid input: %+v", in)
		}
	}
	if _, err := s.List(ctx, Filter{OwnerID: "u"}); !errors.Is(err, ErrInvalid) {
		t.Fatal("accepted partial owner")
	}
	if rows := list(filter); rows == nil || len(rows) != 0 {
		t.Fatal("expected empty list")
	}

	in := base
	in.Name = "  GitHub Actions CI  "
	in.Scopes = []string{" repo:read ", "", "repo:read", "deploy"}
	expiry := now.Add(time.Hour)
	in.ExpiresAt = &expiry
	issued := create(in)
	meta := issued.Token
	body, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(issued.Plaintext, DefaultPrefix))
	check(t, err)
	if !strings.HasPrefix(meta.ID, "tok_") || meta.Prefix != DefaultPrefix || len(body) != 32 ||
		issued.Plaintext != DefaultPrefix+base64.RawURLEncoding.EncodeToString(body) ||
		meta.Last4 != issued.Plaintext[len(issued.Plaintext)-4:] || meta.Name != "GitHub Actions CI" ||
		!slices.Equal(meta.Scopes, []string{"repo:read", "deploy"}) || !meta.CreatedAt.Equal(now) ||
		!meta.ExpiresAt.Equal(expiry) || meta.LastUsedAt != nil {
		t.Fatal("incorrect token metadata")
	}
	hash, err := d.SelectOne[string](ctx, "SELECT token_hash FROM api_tokens WHERE id=?", meta.ID)
	check(t, err)
	sum := sha256.Sum256([]byte(issued.Plaintext))
	if hash != hex.EncodeToString(sum[:]) {
		t.Fatal("incorrect stored digest")
	}
	if !reflect.DeepEqual(list(filter), []Token{meta}) {
		t.Fatal("metadata did not round-trip")
	}
	denied(issued.Plaintext+"x", ErrNotFound)
	denied("", ErrNotFound)
	for _, delta := range []time.Duration{0, DefaultLastUsedInterval - time.Second, time.Second} {
		now = now.Add(delta)
		got, err := s.Verify(ctx, issued.Plaintext)
		check(t, err)
		want := meta.CreatedAt
		if now.Sub(want) >= DefaultLastUsedInterval {
			want = now
		}
		meta.LastUsedAt = &want
		rows := list(filter)
		if !reflect.DeepEqual(got, meta) || !reflect.DeepEqual(rows, []Token{meta}) {
			t.Fatal("incorrect last use or metadata")
		}
		raw, err := json.Marshal(append(rows, got))
		check(t, err)
		if strings.Contains(string(raw), hash) || strings.Contains(string(raw), issued.Plaintext) {
			t.Fatal("secret leaked in metadata")
		}
	}
	for _, interval := range []time.Duration{0, -1} {
		unthrottled, err := NewStore(d, clock, WithLastUsedInterval(interval))
		check(t, err)
		now = now.Add(time.Second)
		_, err = unthrottled.Verify(ctx, issued.Plaintext)
		check(t, err)
		if !list(filter)[0].LastUsedAt.Equal(now) {
			t.Fatal("expected unthrottled update")
		}
	}

	now = expiry
	denied(issued.Plaintext, ErrExpired)
	user := create(base)
	other := create(base)
	rows := list(filter)
	if len(rows) != 3 || rows[0].ID <= rows[1].ID || rows[2].ID != meta.ID ||
		len(list(Filter{OwnerType: OwnerUser, OwnerID: "u", Limit: 1})) != 1 {
		t.Fatal("incorrect order or limit")
	}
	orgStore, err := NewStore(d, clock, WithDefaultPrefix("de_org_"))
	check(t, err)
	org, err := orgStore.Create(ctx, CreateInput{OwnerType: OwnerOrg, OwnerID: "u", CreatedBy: "u", Name: "Deploy"})
	check(t, err)
	if !strings.HasPrefix(org.Plaintext, "de_org_") || len(list(filter)) != 3 {
		t.Fatal("incorrect default prefix or owner isolation")
	}
	for _, owner := range [][2]string{{OwnerOrg, "u"}, {OwnerUser, "U"}, {OwnerUser, "v"}} {
		if err := s.Revoke(ctx, owner[0], owner[1], user.Token.ID); !errors.Is(err, ErrNotFound) {
			t.Fatal("cross-owner revoke", err)
		}
	}
	_, err = s.Verify(ctx, user.Plaintext)
	check(t, err)
	now = now.Add(time.Minute)
	check(t, s.Revoke(ctx, OwnerUser, "u", user.Token.ID))
	if err := s.Revoke(ctx, OwnerUser, "u", user.Token.ID); !errors.Is(err, ErrNotFound) {
		t.Fatal("repeated revoke", err)
	}
	denied(user.Plaintext, ErrRevoked)
	for _, want := range []int64{1, 0} {
		n, err := s.RevokeByOwner(ctx, OwnerUser, "u")
		check(t, err)
		if n != want {
			t.Fatal("bulk revoke count", n)
		}
	}
	denied(other.Plaintext, ErrRevoked)
	got, err := s.Verify(ctx, org.Plaintext)
	check(t, err)
	if got.CreatedBy != "u" || got.Scopes == nil || !got.Unrestricted() || len(list(filter)) != 1 {
		t.Fatal("unexpected owner or scope metadata")
	}
	filter.IncludeRevoked = true
	if rows := list(filter); len(rows) != 3 || !rows[0].RevokedAt.Equal(now) {
		t.Fatal("missing revoked metadata")
	}
	for i, cutoff := range []time.Time{expiry, now, now.Add(time.Nanosecond)} {
		n, err := s.Prune(ctx, cutoff)
		check(t, err)
		if n != int64(i) {
			t.Fatal("prune count", n)
		}
	}
	denied(user.Plaintext, ErrNotFound)
	_, err = s.Verify(ctx, org.Plaintext)
	check(t, err)

	rollback := errors.New("rollback")
	err = db.Transaction(d.Context(ctx), func(tx context.Context) error {
		if _, err := s.Create(tx, base); err != nil {
			return err
		}
		return rollback
	})
	if !errors.Is(err, rollback) || len(list(filter)) != 0 {
		t.Fatal("rollback", err)
	}
	// Revoke after the lookup but before the first last_used_at update.
	racing := create(base)
	interleaved, err := NewStore(d, WithNow(func() time.Time {
		check(t, s.Revoke(ctx, OwnerUser, "u", racing.Token.ID))
		return now
	}))
	check(t, err)
	if _, err := interleaved.Verify(ctx, racing.Plaintext); !errors.Is(err, ErrRevoked) {
		t.Fatal("missed concurrent revocation", err)
	}

	base.Prefix = "de_pat_"
	live := create(base)
	if !strings.HasPrefix(live.Plaintext, base.Prefix) {
		t.Fatal("missing custom prefix")
	}
	var wg sync.WaitGroup
	start := make(chan struct{})
	for range 16 {
		wg.Go(func() {
			<-start
			if _, err := s.Verify(ctx, live.Plaintext); err != nil && !errors.Is(err, ErrRevoked) {
				t.Error(err)
			}
		})
	}
	close(start)
	check(t, s.Revoke(ctx, OwnerUser, "u", live.Token.ID))
	wg.Wait()
	denied(live.Plaintext, ErrRevoked)
}

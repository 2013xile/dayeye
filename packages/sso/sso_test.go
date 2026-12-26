package sso

import (
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
)

func TestSafeNext(t *testing.T) {
	for _, raw := range []string{"//other", "https://other", "/\\other", "/%2fother", "/%5cother", "/%0a/other", "javascript:bad"} {
		if SafeNext(raw) != "/" {
			t.Fatal(raw)
		}
	}
}

func TestMemoryFlowStore(t *testing.T) {
	var store FlowStore = &MemoryFlowStore{}
	f := Flow{Provider: "test", Binding: "cookie", Expires: time.Now().Add(time.Minute)}
	for i := range 10000 {
		if !store.Save(strconv.Itoa(i), f) {
			t.Fatal(i)
		}
	}
	if store.Save("overflow", f) {
		t.Fatal("limit exceeded")
	}
	for _, test := range [][2]string{{"other", "test"}, {"cookie", "other"}} {
		if _, ok := store.Take("0", test[0], test[1]); ok {
			t.Fatal("wrong binding or provider")
		}
	}
	var hits atomic.Int32
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if _, ok := store.Take("0", "cookie", "test"); ok {
				hits.Add(1)
			}
		})
	}
	wg.Wait()
	if hits.Load() != 1 || !store.Save("next", f) {
		t.Fatal("state must be consumed exactly once")
	}
}

func TestMigration(t *testing.T) {
	d, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	ctx := d.Context(t.Context())
	for _, sql := range []string{"CREATE TABLE users(id VARCHAR(64) PRIMARY KEY)", "INSERT INTO users VALUES('local')"} {
		if _, err = d.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	if err = Migration().Run(ctx); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		provider, user string
		ok             bool
	}{
		{"p", "unknown", false}, {"p", "local", true}, {"p", "local", false}, {"other", "local", true},
	} {
		if _, err := d.Exec(ctx, "INSERT INTO user_identities(provider,subject,user_id) VALUES(?,'sub',?)", tc.provider, tc.user); (err == nil) != tc.ok {
			t.Fatal(tc, err)
		}
	}
}

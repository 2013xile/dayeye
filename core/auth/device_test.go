package auth

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/2013xile/dayeye/core/db"
	"github.com/2013xile/dayeye/core/internal/testdb"
)

func TestDeviceLifecycle(t *testing.T) {
	ctx := t.Context()
	var issued atomic.Int32
	f := NewDeviceFlow(func(_ context.Context, id string) (DeviceTokenResult, error) {
		if id != "alice" {
			t.Error("wrong subject")
		}
		issued.Add(1)
		return DeviceTokenResult{"token", "Bearer", 10}, nil
	})
	now := time.Now()
	f.now = func() time.Time { return now }
	start := func() DeviceStart {
		g, err := f.StartDevice("https://app.test")
		if err != nil || g.ExpiresIn != 300 || g.Interval <= 0 || !regexp.MustCompile("^[A-Z2-7]{4}-[A-Z2-7]{4}$").MatchString(g.UserCode) || g.VerificationURI != "https://app.test/oauth/authorize?code="+g.UserCode || strings.Contains(g.VerificationURI, g.DeviceCode) {
			t.Fatal(g, err)
		}
		return g
	}
	poll := func(g DeviceStart, want error) {
		t.Helper()
		if _, err := f.PollDevice(ctx, g.DeviceCode); err != want {
			t.Fatalf("poll: got %v, want %v", err, want)
		}
	}
	g := start()
	poll(g, ErrPending)
	if f.ApproveDevice(ctx, g.UserCode, "") == nil || f.DenyDevice(g.UserCode) != nil || f.ApproveDevice(ctx, g.UserCode, "alice") == nil {
		t.Fatal("decision")
	}
	poll(g, ErrDenied)
	poll(g, ErrExpired)
	g = start()
	now = now.Add(deviceTTL)
	if f.ApproveDevice(ctx, g.UserCode, "alice") != ErrExpired {
		t.Fatal("expired grant")
	}
	poll(g, ErrExpired)
	g = start()
	if f.ApproveDevice(ctx, g.UserCode, "alice") != nil {
		t.Fatal("approval")
	}
	f.RevokeSubject("alice")
	poll(g, ErrExpired)
	g = start()
	if f.ApproveDevice(ctx, g.UserCode, "alice") != nil || f.ApproveDevice(ctx, g.UserCode, "bob") == nil || f.DenyDevice(g.UserCode) == nil {
		t.Fatal("approval must be final")
	}
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			res, err := f.PollDevice(ctx, g.DeviceCode)
			if err != ErrExpired && (err != nil || res.AccessToken != "token") {
				t.Error(res, err)
			}
		})
	}
	wg.Wait()
	if issued.Load() != 1 {
		t.Fatal("duplicate issue", issued.Load())
	}
	for i := range maxGrants {
		f.grants[fmt.Sprint(i)] = deviceGrant{until: now.Add(deviceTTL)}
	}
	if _, err := f.StartDevice("https://app.test"); err != ErrBusy {
		t.Fatal("unbounded grants")
	}
	now = now.Add(deviceTTL)
	start()
	if len(f.grants) != 1 {
		t.Fatal("expired grants retained")
	}
}

func TestDeviceStore(t *testing.T) {
	ctx := t.Context()
	d, err := db.Open("sqlite:"+t.TempDir()+"/session.db", testdb.Drivers...)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	store, err := NewSessionStore(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	result, err := store.IssueDevice(ctx, "alice")
	if err != nil || result.TokenType != "Bearer" || result.ExpiresIn != 30*86400 {
		t.Fatal(err)
	}
	token := result.AccessToken
	var key string
	if err = d.Pool().QueryRow("SELECT token FROM sessions").Scan(&key); err != nil || !strings.HasPrefix(key, "device:") || strings.Contains(key, token) {
		t.Fatal("unscoped or unhashed token", err)
	}
	if id, err := store.DeviceSubject(ctx, token); err != nil || id != "alice" {
		t.Fatal(id, err)
	}
	if err := store.RevokeDevice(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err = store.DeviceSubject(ctx, token); err != ErrDenied {
		t.Fatal(err)
	}
}

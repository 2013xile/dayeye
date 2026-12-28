package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/spf13/cobra"
)

func TestDeviceCommands(t *testing.T) {
	home := t.TempDir()
	for _, key := range []string{"XDG_CONFIG_HOME", "HOME", "AppData"} {
		t.Setenv(key, home)
	}
	t.Setenv("TOKEN", "")
	t.Setenv("API_URL", "")
	var polls atomic.Int32
	var approved atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /oauth/device":
			fmt.Fprintf(w, `{"device_code":"secret","user_code":"ABCD-EFGH","interval":1,"expires_in":300,"verification_uri":"http://%s/oauth/authorize?code=ABCD-EFGH"}`, r.Host)
		case "POST /oauth/token":
			polls.Add(1)
			if r.FormValue("device_code") != "secret" || r.FormValue("grant_type") != "urn:ietf:params:oauth:grant-type:device_code" {
				t.Error("incorrect grant")
			}
			if !approved.Load() {
				w.WriteHeader(400)
				fmt.Fprint(w, `{"error":"authorization_pending"}`)
				return
			}
			fmt.Fprint(w, `{"access_token":"saved","expires_in":3600}`)
		case "GET /me":
			if r.Header.Get("Authorization") != "Bearer saved" {
				t.Error("no bearer token")
			}
			fmt.Fprint(w, `{"id":"alice"}`)
		default:
			t.Error(r.URL)
		}
	}))
	defer server.Close()
	opts := DeviceAuthOptions{AppName: "example"}
	run := func(args ...string) (string, error) {
		root := &cobra.Command{Use: "example", SilenceErrors: true, SilenceUsage: true}
		var out bytes.Buffer
		root.SetOut(&out)
		root.SetArgs(args)
		options := MountDeviceAuth(root, opts)
		err := MountOpenAPI(root, []byte(`{"openapi":"3.1.0","paths":{"/me":{"get":{"tags":["session"],"operationId":"me"}}}}`), options)
		if err != nil {
			t.Fatal(err)
		}
		err = root.ExecuteContext(t.Context())
		return out.String(), err
	}
	start := func() {
		out, err := run("login", "--start", server.URL, "--json")
		if err != nil || !json.Valid([]byte(out)) || !strings.Contains(out, "ABCD-EFGH") || strings.Contains(out, "secret") || opts.ServerURL() != server.URL {
			t.Fatal(out, err)
		}
	}
	start()
	if polls.Load() != 0 {
		t.Fatal("start blocked")
	}
	path, c, err := opts.read(server.URL)
	if err != nil || c.Pending == nil || c.Pending.DeviceCode != "secret" || !c.Pending.ExpiresAt.After(time.Now()) {
		t.Fatal(err)
	}
	if st, err := os.Stat(path); err != nil || runtime.GOOS != "windows" && st.Mode().Perm() != 0600 {
		t.Fatal(st, err)
	}
	if _, err = run("session", "me"); !errors.Is(err, errPending) || polls.Load() != 1 {
		t.Fatal(err)
	}
	approved.Store(true)
	for range 2 {
		out, err := run("session", "me")
		if err != nil || !strings.Contains(out, "alice") || polls.Load() != 2 {
			t.Fatal(out, err)
		}
	}
	if _, c, err = opts.read(server.URL); err != nil || c.Pending != nil || c.Token != "saved" {
		t.Fatal("exchange state", err)
	}
	if token, err := opts.Token(t.Context(), "https://elsewhere.test"); token != "" || err != nil {
		t.Fatal("cross-origin token")
	}
	t.Setenv("TOKEN", "ci")
	if token, err := opts.Token(t.Context(), server.URL); token != "ci" || err != nil {
		t.Fatal(err)
	}
	t.Setenv("TOKEN", "")
	if _, err = run("logout"); err != nil {
		t.Fatal(err)
	}
	start()
	if out, err := run("login", "--wait", "--json"); err != nil || !json.Valid([]byte(out)) || strings.Contains(out, "saved") || polls.Load() != 3 {
		t.Fatal(out, err)
	}
	start()
	if _, err = run("logout"); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("login state survived logout")
	}
	if _, err = run("login", "--wait"); err == nil {
		t.Fatal("expected missing pending login")
	}
	start()
	_, c, _ = opts.read(server.URL)
	c.Pending.ExpiresAt = time.Now().Add(-time.Minute)
	if err = c.write(path); err != nil {
		t.Fatal(err)
	}
	if _, err = run("login", "--wait"); err == nil || err.Error() != "expired_token" || polls.Load() != 3 {
		t.Fatal("expired login", err)
	}
	if runtime.GOOS != "windows" {
		if err = os.Chmod(path, 0644); err != nil {
			t.Fatal(err)
		}
		if _, err = opts.Token(t.Context(), server.URL); err == nil {
			t.Fatal("read exposed login state")
		}
	}
}

func TestLatePollCannotEraseAutoExchange(t *testing.T) {
	t.Setenv("TOKEN", "")
	home := t.TempDir()
	for _, key := range []string{"XDG_CONFIG_HOME", "HOME", "AppData"} {
		t.Setenv(key, home)
	}
	opts := DeviceAuthOptions{AppName: "demo"}
	const server = "https://example.org"
	path, _, err := opts.read(server)
	if err != nil {
		t.Fatal(err)
	}
	stale := credential{Pending: &pendingGrant{URL: server, DeviceCode: "old", ExpiresAt: time.Now().Add(-time.Second)}}
	if err := (credential{Token: "approved"}).write(path); err != nil {
		t.Fatal(err)
	}
	if token, err := opts.exchange(t.Context(), path, &stale); err != nil || token != "approved" {
		t.Fatal("stale waiter", err)
	}
	if token, err := opts.Token(t.Context(), server); err != nil || token != "approved" {
		t.Fatal("lost token", err)
	}
}

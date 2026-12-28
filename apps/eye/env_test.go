package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
)

func envServer(t *testing.T, handle http.HandlerFunc) *atomic.Int32 {
	t.Helper()
	sandbox(t)
	t.Chdir(t.TempDir())
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Authorization") != "Bearer test" {
			t.Error("missing bearer token")
		}
		handle(w, r)
	}))
	t.Cleanup(server.Close)
	t.Setenv("DAYEYE_TOKEN", "test")
	t.Setenv("DAYEYE_CLOUD", server.URL)
	if err := bind(".", Binding{Control: server.URL, ID: "app_test"}); err != nil {
		t.Fatal(err)
	}
	return &calls
}

const secretsPath = "/api/apps/app_test/secrets"

func TestEnvList(t *testing.T) {
	calls := envServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.RequestURI() != secretsPath {
			t.Error(r.Method, r.URL)
		}
		io.WriteString(w, `[{"key":"_API","updatedAt":"2026-12-27T12:30:00Z","value":"hidden"}]`)
	})
	out, err := eye(t, "env")
	if err != nil || !strings.Contains(out, "list") || calls.Load() != 0 {
		t.Fatal(out, err)
	}
	out, err = eye(t, "env", "list")
	if err != nil || strings.Join(strings.Fields(out), " ") != "KEY UPDATED AT _API 2026-12-27T12:30:00Z" {
		t.Fatal(out, err)
	}
	out, err = eye(t, "env", "ls", "--json")
	if err != nil || strings.TrimSpace(out) != `[{"key":"_API","updatedAt":"2026-12-27T12:30:00Z"}]` {
		t.Fatal(out, err)
	}
}

func TestEnvSet(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want []envVariable
	}{
		{"args", []string{"API_KEY=a=b", "_NAME1= Team "}, []envVariable{{"API_KEY", "a=b"}, {"_NAME1", " Team "}}},
		{"file", []string{"--from-file", ".env"}, []envVariable{{"TOKEN", "a=b#c"}, {"NAME", " Team "}, {"EXTRA", "plain"}}},
		{"stdin and args", []string{"API_KEY=private", "--from-file", "-"}, []envVariable{{"API_KEY", "private"}, {"OTHER", "confidential"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := envServer(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "POST" || r.URL.RequestURI() != secretsPath || r.Header.Get("Content-Type") != "application/json" {
					t.Error(r.Method, r.URL)
				}
				var body struct {
					Variables []envVariable `json:"variables"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil || !slices.Equal(body.Variables, tc.want) {
					t.Error("wrong batch")
				}
				w.WriteHeader(http.StatusNoContent)
			})
			if err := os.WriteFile(".env", []byte("  # comment\r\n\r\n export TOKEN = \"a=b#c\"\r\nNAME=' Team ' # name\nEXTRA=plain # ignored"), 0600); err != nil {
				t.Fatal(err)
			}
			out, err := eyeInput(t, "export OTHER=confidential\n", append([]string{"env", "set"}, tc.args...)...)
			var expected string
			for _, v := range tc.want {
				expected += "Updated " + v.Key + "\n"
			}
			if err != nil || calls.Load() != 1 || out != expected {
				t.Fatal("expected one request and key names only", err)
			}
		})
	}
}

func TestEnvUnset(t *testing.T) {
	paths := make(chan string, 3)
	envServer(t, func(w http.ResponseWriter, r *http.Request) {
		paths <- r.Method + " " + r.URL.RequestURI()
		w.WriteHeader(http.StatusNoContent)
	})
	out, err := eye(t, "env", "unset", "ONE", "TWO")
	if err != nil || out != "Removed ONE\nRemoved TWO\n" {
		t.Fatal(out, err)
	}
	out, err = eye(t, "env", "rm", "LD_OLD")
	if err != nil || out != "Removed LD_OLD\n" {
		t.Fatal(out, err)
	}
	for _, key := range []string{"ONE", "TWO", "LD_OLD"} {
		if len(paths) == 0 || <-paths != "DELETE "+secretsPath+"/"+key {
			t.Fatal("wrong delete", key)
		}
	}
}

func TestEnvInvalidInput(t *testing.T) {
	calls := envServer(t, func(http.ResponseWriter, *http.Request) { t.Error("unexpected request") })
	for _, tc := range []struct {
		args, input, problem string
	}{
		{"set", "", "KEY=VALUE"},
		{"set hidden", "", "KEY=VALUE"},
		{"set NAME=hidden bad=hidden", "", "matching"},
		{"set 0KEY=hidden", "", "matching"},
		{"set " + strings.Repeat("A", 65) + "=hidden", "", "matching"},
		{"set DAYEYE_TOKEN=hidden", "", "reserved"},
		{"set LD_PRELOAD=hidden", "", "reserved"},
		{"set DATABASE_URL=hidden", "", "reserved"},
		{"set KEY=", "", "single-line"},
		{"set KEY=" + strings.Repeat("a", 8193), "", "single-line"},
		{"set KEY=hidden --from-file -", "KEY=other", "duplicate"},
		{"set --from-file -", "# commented\n", "at least one"},
		{"set --from-file -", "A=hidden\ninvalid hidden", "line 2"},
		{"set --from-file -", "A='hidden", "unmatched"},
		{"set --from-file -", "A=hidden\x00", "single-line"},
		{"set --from-file missing", "", "cannot open"},
		{"set --from-file KEY=hidden", "", "cannot open"},
		{"set --from-file -", "KEY='hidden' junk", "unexpected text"},
		{"set --bad=hidden", "", "usage"},
		{"unset", "", "requires"},
		{"unset KEY hidden=bad", "", "matching"},
		{"unset KEY KEY", "", "duplicate"},
	} {
		out, err := eyeInput(t, tc.input, append([]string{"env"}, strings.Fields(tc.args)...)...)
		if err == nil || !strings.Contains(err.Error(), tc.problem) || strings.Contains(err.Error()+out, "hidden") || out != "" {
			t.Errorf("expected %s, got %q %v", tc.problem, out, err)
		}
	}
	if calls.Load() != 0 {
		t.Fatal("validation sent a request")
	}
}

func TestEnvBinding(t *testing.T) {
	calls := envServer(t, func(http.ResponseWriter, *http.Request) { t.Error("unexpected request") })
	t.Setenv("DAYEYE_CLOUD", "http://127.0.0.1:1")
	if _, err := eye(t, "env", "list"); err == nil || !strings.Contains(err.Error(), "binding") {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	for _, args := range []string{"list", "set KEY=hidden", "unset KEY"} {
		if _, err := eye(t, append([]string{"env"}, strings.Fields(args)...)...); err == nil || !strings.Contains(err.Error(), "binding") {
			t.Fatal(err)
		}
	}
	if calls.Load() != 0 {
		t.Fatal("unbound request")
	}
}

func TestEnvServerError(t *testing.T) {
	envServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "rejected hidden", 422)
	})
	out, err := eye(t, "env", "set", "KEY=hidden")
	if err == nil || !strings.Contains(err.Error(), "422") || strings.Contains(err.Error(), "hidden") || out != "" {
		t.Fatal("expected sanitized failure")
	}
}

package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/fsnotify/fsnotify"
	"github.com/zalando/go-keyring"
)

func sandbox(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("AppData", dir)
	t.Setenv("EYE_TOKEN", "")
	t.Setenv("EYE_CLOUD", "")
	keyring.MockInit()
	t.Cleanup(keyring.MockRestore)
}

func eye(t *testing.T, args ...string) (string, error) {
	t.Helper()
	root, err := newRoot()
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs(args)
	root.SetIn(strings.NewReader("stdin-value\n"))
	err = root.ExecuteContext(t.Context())
	return out.String(), err
}

func TestCloudTree(t *testing.T) {
	sandbox(t)
	for args, names := range map[string]string{
		"":                    "completion new build dev version login pull deploy logs open cloud",
		"cloud":               "apps admin session",
		"cloud apps":          "list info create check-slug delete wake sleep reset",
		"cloud admin":         "overview instances instance users user templates audit sleep-all login logout get-session",
		"cloud session":       "get login logout signup get-config",
		"cloud apps create":   "--template --slug --json",
		"cloud session login": "--email --password --body-file",
	} {
		out, err := eye(t, append(strings.Fields(args), "--help")...)
		if err != nil {
			t.Fatal(args, err)
		}
		for _, name := range strings.Fields(names) {
			if !slices.Contains(strings.Fields(strings.ReplaceAll(out, "[=true|false]", "")), name) {
				t.Errorf("%s missing %s: %s", args, name, out)
			}
		}
	}
	for _, args := range []string{"cloud apps create", "cloud apps create --template=x", "cloud apps wake", "cloud admin instance a bad", "deploy --new crm --bind app_1"} {
		if _, err := eye(t, strings.Fields(args)...); err == nil {
			t.Fatal(args)
		}
	}
}

func TestCloudHTTP(t *testing.T) {
	sandbox(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := "env-value"
		switch r.Method + " " + r.URL.RequestURI() {
		case "GET /api/apps":
			io.WriteString(w, `[{"id":"app_x","name":"demo"}]`)
		case "GET /api/apps/app_x/info":
			token = "keyring-value"
			io.WriteString(w, `{"id":"app_x"}`)
		case "POST /api/apps/app_x/wake":
			token = "stdin-value"
			w.WriteHeader(204)
		case "POST /api/apps/app_x/sleep":
			token = "override"
			w.WriteHeader(204)
		case "POST /api/apps?slug=demo&template=crm":
			io.WriteString(w, `{"id":"app_x"}`)
		case "POST /api/session":
			body, _ := io.ReadAll(r.Body)
			if string(body) != `{"email":"a@test.invalid","password":"fixture"}` {
				t.Error(string(body))
			}
			io.WriteString(w, `{"id":"user"}`)
		case "GET /api/admin/overview":
			w.WriteHeader(403)
			io.WriteString(w, `{"error":"admin session required"}`)
		default:
			t.Error(r.Method, r.URL)
		}
		if r.Header.Get("Authorization") != "Bearer "+token {
			t.Error("wrong authorization", r.URL)
		}
	}))
	defer server.Close()
	path, err := configPath()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, []byte(server.URL), 0600); err != nil {
		t.Fatal(err)
	}
	if err = saveToken(server.URL, "keyring-value"); err != nil {
		t.Fatal(err)
	}
	out, err := eye(t, "cloud", "apps", "info", "app_x", "--json")
	if err != nil || out != "{\n  \"id\": \"app_x\"\n}\n" {
		t.Fatal(out, err)
	}
	t.Setenv("EYE_CLOUD", server.URL+"/")
	t.Setenv("EYE_TOKEN", "env-value")
	for args, want := range map[string]string{
		"apps list":                              "demo",
		"apps create --template crm --slug demo": "app_x",
		"session login --email a@test.invalid --password fixture": "user",
		"apps sleep app_x --token override":                       "",
	} {
		out, err = eye(t, append([]string{"cloud"}, strings.Fields(args)...)...)
		if err != nil || !strings.Contains(out, want) {
			t.Fatal(args, out, err)
		}
	}
	_, err = eye(t, "cloud", "admin", "overview")
	if err == nil || !strings.Contains(err.Error(), "403") || !strings.Contains(err.Error(), "admin session required") {
		t.Fatal(err)
	}
	t.Setenv("EYE_CLOUD", "http://127.0.0.1:1")
	if _, err = eye(t, "cloud", "--control", server.URL, "--token", "-", "apps", "wake", "app_x"); err != nil {
		t.Fatal(err)
	}
}

func TestCredentials(t *testing.T) {
	sandbox(t)
	keyring.MockInitWithError(errors.New("no D-Bus"))
	for _, control := range []string{"https://one.test", "https://two.test"} {
		if err := saveToken(control, "file-"+control); err != nil {
			t.Fatal(err)
		}
	}
	path, _, err := credentials()
	if err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(path)
	if err != nil || runtime.GOOS != "windows" && st.Mode().Perm() != 0600 {
		t.Fatal(st, err)
	}
	const host = "https://one.test"
	check := func(want string) {
		t.Helper()
		if token, err := loadToken(host); token != want || err != nil {
			t.Fatal("wrong credential", err)
		}
	}
	check("file-" + host)
	keyring.MockInit()
	if err = keyring.Set(service(host), "eye", "keychain"); err != nil {
		t.Fatal(err)
	}
	check("keychain")
	t.Setenv("EYE_TOKEN", "env")
	check("env")
	t.Setenv("EYE_TOKEN", "")
	if err = saveToken(host, "updated"); err != nil {
		t.Fatal(err)
	}
	check("updated")
	_, tokens, err := credentials()
	if err != nil || tokens[host] != "" || len(tokens) != 1 {
		t.Fatal("stale fallback", err)
	}
	if runtime.GOOS != "windows" {
		if err = os.Chmod(path, 0644); err != nil {
			t.Fatal(err)
		}
		if _, err = loadToken("https://two.test"); err == nil {
			t.Fatal("read exposed credentials")
		}
	}
}

func TestEmbeddedTemplates(t *testing.T) {
	sandbox(t)
	t.Chdir(t.TempDir())
	if _, err := source("crm"); err != nil {
		t.Skip("run scripts/build-eye.sh to bundle templates")
	}
	for _, args := range []string{"new --template crm first", "new second --template crm"} {
		if _, err := eye(t, strings.Fields(args)...); err != nil {
			t.Fatal(err)
		}
	}
	v, err := eye(t, "version")
	if err != nil || !strings.HasPrefix(v, fmt.Sprintf("eye %s %s %s\ndefault %s sha256:", version, runtime.GOOS, runtime.GOARCH, version)) {
		t.Fatal(v, err)
	}
	if short, err := eye(t, "-v"); err != nil || short != v {
		t.Fatal(short, err)
	}
}

func TestWatchTree(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, dir := range []string{".git", "node_modules", "data", "bin", "web", "client", "test-results", "server/nested"} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	w, err := fsnotify.NewWatcher()
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if found, err := watchTree(w, "."); found || err != nil {
		t.Fatal(found, err)
	}
	if dirs := w.WatchList(); len(dirs) != 3 {
		t.Fatal(dirs)
	}
	if !goSource("go.sum") || !goSource("go.mod") || !goSource("server/a.go") || goSource("a_test.go") || goSource("README") {
		t.Fatal("source filter")
	}
}

func TestDeviceLoginFallback(t *testing.T) {
	sandbox(t)
	keyring.MockInitWithError(errors.New("headless"))
	t.Chdir(t.TempDir())
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /oauth/device":
			fmt.Fprintf(w, `{"device_code":"device","user_code":"test","verification_uri":"http://%s/verify"}`, r.Host)
		case "POST /oauth/token":
			if r.FormValue("device_code") != "device" {
				t.Error("device code missing")
			}
			io.WriteString(w, `{"access_token":"device-value"}`)
		case "GET /api/apps/app_x/logs", "GET /api/apps":
			if r.Header.Get("Authorization") != "Bearer device-value" {
				t.Error("missing saved credential")
			}
			io.WriteString(w, "[]")
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
	}))
	defer server.Close()
	if _, err := eye(t, "login", server.URL); err != nil {
		t.Fatal(err)
	}
	if err := bind(".", Binding{Control: server.URL, ID: "app_x"}); err != nil {
		t.Fatal(err)
	}
	if _, err := eye(t, "logs"); err != nil {
		t.Fatal(err)
	}
	if _, err := eye(t, "cloud", "apps", "list"); err != nil {
		t.Fatal(err)
	}
}

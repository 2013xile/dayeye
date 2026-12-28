package main

import (
	"bytes"
	"crypto/sha256"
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
	"sync/atomic"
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
	t.Setenv("DAYEYE_TOKEN", "")
	t.Setenv("DAYEYE_CLOUD", "")
	keyring.MockInit()
	t.Cleanup(keyring.MockRestore)
}

func eye(t *testing.T, args ...string) (string, error) {
	t.Helper()
	return eyeInput(t, "stdin-value\n", args...)
}

func eyeInput(t *testing.T, input string, args ...string) (string, error) {
	t.Helper()
	root, err := newRoot()
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs(args)
	root.SetIn(strings.NewReader(input))
	root.SetErr(&out)
	err = root.ExecuteContext(t.Context())
	return out.String(), err
}

func TestCloudTree(t *testing.T) {
	sandbox(t)
	for args, names := range map[string]string{
		"":                    "completion new build dev version login pull deploy env logs open cloud",
		"env":                 "list set unset",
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
		case "GET /admin/api/overview":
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
	if err = eyeAuth().Store.Save(server.URL, "keyring-value"); err != nil {
		t.Fatal(err)
	}
	out, err := eye(t, "cloud", "apps", "info", "app_x", "--json")
	if err != nil || out != "{\n  \"id\": \"app_x\"\n}\n" {
		t.Fatal(out, err)
	}
	t.Setenv("DAYEYE_CLOUD", server.URL+"/")
	t.Setenv("DAYEYE_TOKEN", "env-value")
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
	t.Setenv("DAYEYE_CLOUD", "http://127.0.0.1:1")
	if _, err = eye(t, "cloud", "--control", server.URL, "--token", "-", "apps", "wake", "app_x"); err != nil {
		t.Fatal(err)
	}
}

func TestCredentials(t *testing.T) {
	sandbox(t)
	keyring.MockInitWithError(errors.New("no D-Bus"))
	for _, control := range []string{"https://one.test", "https://two.test"} {
		if err := eyeAuth().Store.Save(control, "file-"+control); err != nil {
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
		if token, err := requireToken(t.Context(), host); token != want || err != nil {
			t.Fatal("wrong credential", err)
		}
	}
	check("file-" + host)
	keyring.MockInit()
	if err = keyring.Set(service(host), "eye", "keychain"); err != nil {
		t.Fatal(err)
	}
	check("keychain")
	t.Setenv("DAYEYE_TOKEN", "env")
	check("env")
	t.Setenv("DAYEYE_TOKEN", "")
	if err = eyeAuth().Store.Save(host, "updated"); err != nil {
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
		if _, err = requireToken(t.Context(), "https://two.test"); err == nil {
			t.Fatal("read exposed credentials")
		}
	}
}

func TestVersion(t *testing.T) {
	sandbox(t)
	v, err := eye(t, "version")
	if err != nil || v != fmt.Sprintf("eye %s %s/%s\n", version, runtime.GOOS, runtime.GOARCH) {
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
	for _, path := range []string{"config.toml", "./config.toml", "go.sum", "./go.mod", "go.mod", "server/a.go"} {
		if !goSource(path) {
			t.Errorf("expected rebuild for %q", path)
		}
	}
	for _, path := range []string{"server/config.toml", "a_test.go", "README"} {
		if goSource(path) {
			t.Errorf("unexpected rebuild for %q", path)
		}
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

func TestDeploy(t *testing.T) {
	sandbox(t)
	t.Chdir(t.TempDir())
	t.Setenv("DAYEYE_TOKEN", "test-token")
	if _, err := eye(t, "deploy"); err == nil || !strings.Contains(err.Error(), "Dayeye project") {
		t.Fatalf("expected a project error, got %v", err)
	}
	for _, dir := range []string{".dayeye", "tools", "web/dist/assets"} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	// Exercise the real build pipeline with small, deterministic tool outputs.
	for path, contents := range map[string]string{
		"go.mod": "", "package.json": "{}", "pnpm-lock.yaml": "",
		"tools/node": "#!/bin/sh\nexit 0\n",
		"tools/pnpm": "#!/bin/sh\ntest ! -f fail-build\n",
		"tools/go": `#!/bin/sh
test "$GOOS/$GOARCH" = linux/arm64 || exit 1
while [ "$#" -gt 0 ]; do
  if [ "$1" = -o ]; then printf binary > "$2"; exit 0; fi
  shift
done
exit 1
`,
		"web/dist/index.html":     `<script src="/assets/main.js"></script>`,
		"web/dist/assets/main.js": "app",
	} {
		if err := os.WriteFile(path, []byte(contents), 0700); err != nil {
			t.Fatal(err)
		}
	}
	tools, err := filepath.Abs("tools")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", tools)
	if _, err := eye(t, "deploy"); err == nil || !strings.Contains(err.Error(), ".dayeye/project.json") {
		t.Fatalf("expected missing project metadata, got %v", err)
	}
	if err := writeJSON(".dayeye/project.json", Project{Name: "demo", Template: "crm"}); err != nil {
		t.Fatal(err)
	}

	var created, uploaded atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/apps", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "template=crm" || r.Header.Get("Authorization") != "Bearer test-token" {
			t.Error("expected authorized create with project template", r.URL)
		}
		fmt.Fprintf(w, `{"id":"app_%d"}`, created.Add(1))
	})
	mux.HandleFunc("GET /api/apps/{id}/info", func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"arch":"arm64","version":3,"template":"crm","url":"https://preview.test"}`)
	})
	mux.HandleFunc("POST /api/apps/{id}/deploy", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil || string(body) != "binary" || r.Header.Get("X-Template") != "crm" ||
			r.Header.Get("X-Version") != "3" || r.Header.Get("X-Arch") != "arm64" ||
			r.Header.Get("X-Sha256") != fmt.Sprintf("%x", sha256.Sum256(body)) {
			t.Error("unexpected deployment", r.URL, err)
		}
		want := []string{"app_1", "app_1", "app_existing", "app_2", "app_3"}
		if n := uploaded.Add(1); int(n) > len(want) || r.PathValue("id") != want[n-1] {
			t.Error("wrong deploy target", n, r.URL)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	t.Setenv("DAYEYE_CLOUD", server.URL)
	check := func(id string, creates, uploads int32, args ...string) {
		t.Helper()
		previous := created.Load()
		out, err := eye(t, append([]string{"deploy"}, args...)...)
		if strings.HasPrefix(out, "Creating new Cloud app (crm)...") != (previous < creates) {
			t.Fatal(out, err)
		}
		if err != nil || !strings.Contains(out, "Deploying "+id+" ") || !strings.Contains(out, "Published https://preview.test") {
			t.Fatal(out, err)
		}
		if created.Load() != creates || uploaded.Load() != uploads {
			t.Fatalf("created %d and uploaded %d", created.Load(), uploaded.Load())
		}
		if b, err := binding(); err != nil || b != (Binding{server.URL, id, true}) {
			t.Fatal(b, err)
		}
	}
	if err := os.WriteFile(".dayeye/cloud.json", []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := eye(t, "deploy"); err == nil || created.Load() != 0 {
		t.Fatalf("invalid binding should block creation, got %v", err)
	}
	if err := os.Remove(".dayeye/cloud.json"); err != nil {
		t.Fatal(err)
	}
	check("app_1", 1, 1)
	check("app_1", 1, 2)
	check("app_existing", 1, 3, "--bind", "app_existing")
	if err := os.Remove(".dayeye/cloud.json"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("fail-build", nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := eye(t, "deploy"); err == nil || created.Load() != 2 || uploaded.Load() != 3 {
		t.Fatalf("expected a failed first build, got %v", err)
	}
	if err := os.Remove("fail-build"); err != nil {
		t.Fatal(err)
	}
	check("app_2", 2, 4)
	check("app_3", 3, 5, "--new", "crm")
}

func TestCloudDeviceStart(t *testing.T) {
	sandbox(t)
	var polls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth/device":
			fmt.Fprintf(w, `{"device_code":"private","user_code":"ABCD-EFGH","verification_uri":"http://%s/oauth/authorize?authorize=ABCD-EFGH"}`, r.Host)
		case "/oauth/token":
			polls.Add(1)
			fmt.Fprint(w, `{"access_token":"granted"}`)
		case "/api/apps":
			if r.Header.Get("Authorization") != "Bearer granted" {
				t.Error("missing credential")
			}
			fmt.Fprint(w, "[]")
		default:
			t.Error(r.URL)
		}
	}))
	defer srv.Close()
	out, err := eye(t, "login", "--start", srv.URL, "--json")
	if err != nil || !strings.Contains(out, "ABCD-EFGH") || strings.Contains(out, "private") || polls.Load() != 0 {
		t.Fatal(out, err)
	}
	if _, err = eye(t, "cloud", "apps", "list"); err != nil || polls.Load() != 1 {
		t.Fatal(err)
	}
	if _, err = eye(t, "logout"); err != nil {
		t.Fatal(err)
	}
	if _, err = requireToken(t.Context(), srv.URL); !errors.Is(err, errNoToken) {
		t.Fatal(err)
	}
}

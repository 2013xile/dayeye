package main

import (
	"bytes"
	"debug/buildinfo"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildStandaloneCLI(t *testing.T) {
	// Exercise the starter entrypoint with a custom export and no frontend.
	dir := t.TempDir()
	read := func(path string) []byte {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	write := func(name string, b []byte) {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	core, err := filepath.Abs("../../core")
	if err != nil {
		t.Fatal(err)
	}
	write("go.mod", bytes.Replace(read("../go.mod"), []byte("../core"), []byte(fmt.Sprintf("%q", core)), 1))
	write("go.sum", read("../go.sum"))
	for _, name := range []string{"cmd/cli/main.go", "cmd/cli/openapi.json", "package.json", "pnpm-lock.yaml"} {
		write(name, read("../../templates/default/"+name))
	}
	write(".dayeye/project.json", []byte(`{"name":"demo"}`))
	const spec = `{"openapi":"3.1.0","paths":{"/api/person":{"get":{"tags":["people"],"operationId":"current"}}}}`
	write("main.go", []byte(fmt.Sprintf(`package main
import ("fmt";"os")
func main() {
 if os.Args[1]!="openapi" {panic("expected openapi")}
 fmt.Println(%q)
}`, spec)))
	t.Setenv("GOWORK", "off")
	t.Setenv("API_URL", "")
	t.Setenv("TOKEN", "")
	t.Chdir(dir)
	before := read("cmd/cli/openapi.json")
	out, err := eye(t, "build", "--cli")
	if err != nil || !strings.Contains(out, "bytes") {
		t.Fatal(out, err)
	}
	binary := filepath.Join(dir, "bin", "demo-cli")
	info, err := buildinfo.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range info.Deps {
		for _, name := range []string{"sqlite", "pgx", "mysql", "laravel", "huma"} {
			if strings.Contains(m.Path, name) {
				t.Fatalf("server dependency %s", m.Path)
			}
		}
	}
	if !bytes.Equal(before, read("cmd/cli/openapi.json")) {
		t.Fatal("embedded placeholder changed")
	}
	original := read(binary)
	write("main.go", []byte("package main\nfunc main(){}"))
	if _, err = eye(t, "build", "--cli"); err == nil || !bytes.Equal(original, read(binary)) {
		t.Fatal("bad export replaced working client")
	}
	isolated := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", isolated)
	t.Setenv("HOME", isolated)
	t.Setenv("AppData", isolated)
	invoke := func(args ...string) string {
		cmd := exec.CommandContext(t.Context(), binary, args...)
		cmd.Dir = isolated
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatal(string(out), err)
		}
		return string(out)
	}
	help := invoke("--help")
	for _, name := range []string{"demo-cli", "login", "logout", "people", "--url"} {
		if !strings.Contains(help, name) {
			t.Fatal(help)
		}
	}
	help = invoke("login", "--help")
	for _, name := range []string{"--start", "--wait", "--json"} {
		if !strings.Contains(help, name) {
			t.Fatal(help)
		}
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/oauth/device":
			fmt.Fprintf(w, `{"device_code":"private","user_code":"ABCD-EFGH","verification_uri":"http://%s/oauth/authorize?code=ABCD-EFGH"}`, r.Host)
		case "/oauth/token":
			if r.FormValue("device_code") != "private" {
				t.Error("missing grant")
			}
			fmt.Fprint(w, `{"access_token":"device"}`)
		case "/api/person":
			if r.Header.Get("Authorization") != "Bearer device" {
				t.Error("missing bearer")
			}
			fmt.Fprint(w, `{"name":"Ada"}`)
		default:
			t.Error(r.URL)
		}
	}))
	defer server.Close()
	start := invoke("login", server.URL, "--start", "--json")
	if !json.Valid([]byte(start)) || strings.Contains(start, "private") {
		t.Fatal(start)
	}
	if out := invoke("people", "current", "--json"); !strings.Contains(out, "Ada") {
		t.Fatal(out)
	}
	invoke("logout")
	if entries, err := os.ReadDir("bin"); err != nil || len(entries) != 1 {
		t.Fatal("build leftovers", entries, err)
	}
}

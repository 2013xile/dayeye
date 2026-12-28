package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"example.com/dayeye-crm/server"
)

func TestCommand(t *testing.T) {
	if os.Getenv("TEST_APP_COMMAND") == "1" {
		if err := run(t.Context(), os.Args[2:]); err != nil {
			t.Fatal(err)
		}
		os.Exit(0)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	invoke := func(args ...string) []byte {
		t.Helper()
		cmd := exec.CommandContext(t.Context(), exe, append([]string{"-test.run=^TestCommand$"}, args...)...)
		cmd.Env = append(os.Environ(), "TEST_APP_COMMAND=1")
		data, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatal(string(data), err)
		}
		return data
	}
	var doc struct {
		OpenAPI string
		Paths   map[string]any
	}
	if err := json.Unmarshal(invoke("openapi"), &doc); err != nil || !strings.HasPrefix(doc.OpenAPI, "3.1.") || doc.Paths["/api/me"] == nil {
		t.Fatal(err, doc)
	}
	d, err := server.Open("sqlite::memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	h, err := server.New(d, "http://localhost", nil, time.Now, true)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(h)
	defer ts.Close()
	t.Setenv("API_URL", ts.URL)
	if !strings.Contains(string(invoke("cli", "system", "health", "--json")), `"ready": true`) {
		t.Fatal("health CLI")
	}

	req, _ := http.NewRequest("POST", ts.URL+"/api/demo/sales", nil)
	req.Header.Set("Origin", "http://localhost")
	res, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	t.Setenv("SESSION", res.Cookies()[0].Value)
	data := invoke("cli", "customers", "list", "--limit", "2", "--json")
	var page struct {
		Items  []any
		Counts struct{ All int }
	}
	if err := json.Unmarshal(data, &page); err != nil || len(page.Items) != 2 || page.Counts.All != 18 {
		t.Fatal(string(data), err)
	}
}

func TestBrandConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("CONFIG", "")
	original := defaultConfig
	t.Cleanup(func() { defaultConfig = original })
	defaultConfig = []byte(`app_name = "Embedded"
app_logo = "/embedded.svg"`)
	for _, key := range []string{"APP_NAME", "APP_LOGO"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	check := func(name, logo string) {
		t.Helper()
		cfg, err := loadSettings()
		if err != nil || cfg.Name != name || cfg.Logo != logo {
			t.Fatal(cfg.Brand, err)
		}
	}
	check("Embedded", "/embedded.svg")
	if err := os.WriteFile("config.toml", []byte(`app_name = "Local"`), 0600); err != nil {
		t.Fatal(err)
	}
	check("Local", "/embedded.svg")
	t.Setenv("CONFIG", "external.toml")
	if _, err := loadSettings(); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected missing CONFIG file, got %v", err)
	}
	if err := os.WriteFile("external.toml", []byte(`app_logo = "/logo.svg"`), 0600); err != nil {
		t.Fatal(err)
	}
	check("Embedded", "/logo.svg")
	if err := os.WriteFile(".env", []byte("APP_NAME='Local override'"), 0600); err != nil {
		t.Fatal(err)
	}
	check("Local override", "/logo.svg")
	t.Setenv("APP_NAME", "Environment name")
	t.Setenv("APP_LOGO", "")
	check("Environment name", "")
}

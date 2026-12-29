package main

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"example.com/dayeye-app/server"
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
	h, err := server.New(d, "http://localhost", nil, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(h)
	defer ts.Close()
	t.Setenv("API_URL", ts.URL)
	if !strings.Contains(string(invoke("cli", "system", "health", "--json")), `"ready": true`) {
		t.Fatal("health CLI")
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
			t.Fatal(cfg.PublicConfig, err)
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

func TestRuntimeSettings(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("CONFIG", "settings.toml")
	if err := os.WriteFile("settings.toml", []byte(`trusted_proxies = ["127.0.0.1", "::1"]`), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadSettings()
	if err != nil || strings.Join(cfg.TrustedProxies, ",") != "127.0.0.1/32,::1/128" {
		t.Fatal(cfg.TrustedProxies, err)
	}
	t.Setenv("TRUSTED_PROXIES", "172.16.0.0/12, 127.0.0.1")
	t.Setenv("DB_MAX_OPEN_CONNS", "5")
	t.Setenv("DB_MAX_IDLE_CONNS", "2")
	t.Setenv("DB_CONN_MAX_LIFETIME", "45m")
	cfg, err = loadSettings()
	if err != nil || strings.Join(cfg.TrustedProxies, ",") != "172.16.0.0/12,127.0.0.1/32" || cfg.MaxOpenConns != 5 || cfg.MaxIdleConns != 2 || cfg.ConnMaxLifetime != 45*time.Minute {
		t.Fatal(cfg.TrustedProxies, err)
	}
	cfg.DatabaseURL = "postgres://user:private@localhost/app"
	cfg.Session = "sensitive"
	msg := cfg.startupError("startup", errors.New("denied "+cfg.DatabaseURL+" private "+cfg.Session)).Error()
	if strings.Contains(msg, "private") || strings.Contains(msg, "sensitive") || !strings.Contains(msg, "denied") {
		t.Fatal("unsafe startup diagnostics")
	}
}

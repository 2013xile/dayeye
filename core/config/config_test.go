package config

import (
	"errors"
	"os"
	"strings"
	"testing"
)

type settings struct {
	DB      struct{ Port int }
	DataDir string `koanf:"data_dir"`
	Debug   bool
}

func (s *settings) Validate() error {
	if s.DB.Port < 1 {
		return errors.New("invalid port")
	}
	return nil
}
func TestLoad(t *testing.T) {
	t.Chdir(t.TempDir())
	opts := Options{File: "config.toml", EnvFile: ".env", Prefix: "TEST_APP_"}
	var defaults settings
	defaults.DB.Port = 1
	check := func(port int) {
		t.Helper()
		got, err := Load(defaults, opts)
		if err != nil || got.DB.Port != port || got.Debug != (port >= 2) || got.DataDir != "" && got.DataDir != "tmp" {
			t.Fatal(got, err)
		}
	}
	check(1)
	write := func(file, data string) {
		if err := os.WriteFile(file, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(opts.File, "debug=true\n[db]\nport=2")
	check(2)
	opts.File = "config.yml"
	write(opts.File, "debug: true\ndb:\n  port: 2")
	check(2)
	write(opts.EnvFile, "TEST_APP_DB_PORT=3\nTEST_APP_DATA_DIR=tmp")
	check(3)
	t.Setenv("TEST_APP_DB_PORT", "4")
	check(4)
	got, err := Load(defaults, opts)
	if err != nil || got.DataDir != "tmp" {
		t.Fatal(got, err)
	}
	for _, v := range []string{"0", "invalid"} {
		t.Setenv("TEST_APP_DB_PORT", v)
		if _, err := Load(defaults, opts); err == nil {
			t.Fatal(v)
		}
	}
	t.Setenv("TEST_APP_DB_PORT", "5")
	write(opts.File, "db: [")
	if _, err := Load(defaults, opts); err == nil {
		t.Fatal("invalid YAML")
	}
}

func TestStrictOverrides(t *testing.T) {
	path := t.TempDir() + "/app.toml"
	opts := Options{Prefix: "DEMO_", Strict: true, File: path, Overrides: map[string]any{"db.port": 42}}
	if _, err := Load(settings{}, opts); err == nil {
		t.Fatal("missing required file")
	}
	if err := os.WriteFile(path, []byte("unknown=true"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(settings{}, opts); err == nil {
		t.Fatal("unexpected setting")
	}
	if err := os.WriteFile(path, []byte("data_dir='temp'"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DEMO_DB_PORT", "23")
	opts.Normalize = func(key string, value any) (any, error) {
		if key == "data_dir" {
			return "tmp", nil
		}
		return value, nil
	}
	got, err := Load(settings{}, opts)
	if err != nil || got.DB.Port != 42 || got.DataDir != "tmp" {
		t.Fatal(got, err)
	}
}

func TestSquashedKeys(t *testing.T) {
	type Policy struct {
		AllowSignup bool `koanf:"allow_signup"`
		Require     bool `koanf:"require_email_verification"`
	}
	type app struct {
		Policy `koanf:",squash"`
	}
	t.Setenv("TEST_APP_ALLOW_SIGNUP", "false")
	path := t.TempDir() + "/app.toml"
	if err := os.WriteFile(path, []byte("allow_signup=true\nrequire_email_verification=true"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := Load(app{Policy{AllowSignup: true}}, Options{File: path, Prefix: "TEST_APP_", Strict: true})
	if err != nil || got.AllowSignup || !got.Require {
		t.Fatal(got, err)
	}
}

func TestEmbeddedTOMLPrecedence(t *testing.T) {
	t.Chdir(t.TempDir())
	var defaults settings
	defaults.DB.Port = 1
	opts := Options{File: "config.toml", EnvFile: ".env", Prefix: "TEST_LAYERS_"}
	check := func(port int) {
		t.Helper()
		got, err := Load(defaults, opts)
		if err != nil || got.DB.Port != port || got.Debug != (port >= 2) {
			t.Fatalf("want port %d, got %+v, err %v", port, got, err)
		}
	}
	check(1)
	opts.EmbeddedTOML = []byte("debug=true\n[db]\nport=2")
	check(2)
	if err := os.WriteFile(opts.File, []byte("db.port=3"), 0600); err != nil {
		t.Fatal(err)
	}
	check(3)
	if err := os.WriteFile(opts.EnvFile, []byte("TEST_LAYERS_DB_PORT=4"), 0600); err != nil {
		t.Fatal(err)
	}
	check(4)
	t.Setenv("TEST_LAYERS_DB_PORT", "5")
	check(5)
	opts.Overrides = map[string]any{"db.port": 6}
	check(6)
}

func TestEmbeddedTOMLErrors(t *testing.T) {
	opts := Options{EmbeddedTOML: []byte("db.port = ["), Prefix: "TEST_EMBEDDED_"}
	if _, err := Load(settings{}, opts); err == nil || !strings.Contains(err.Error(), "embedded TOML") {
		t.Fatalf("expected embedded TOML parse error, got %v", err)
	}
	opts.EmbeddedTOML = []byte("db.port=2\ndb.extra=true")
	if _, err := Load(settings{}, opts); err != nil {
		t.Fatal(err)
	}
	opts.Strict = true
	if _, err := Load(settings{}, opts); err == nil || !strings.Contains(err.Error(), "db.extra") {
		t.Fatalf("expected unknown embedded key, got %v", err)
	}
	opts.EmbeddedTOML = []byte("db.port=2")
	if _, err := Load(settings{}, opts); err != nil {
		t.Fatal(err)
	}
	opts.File = t.TempDir() + "/missing.toml"
	if _, err := Load(settings{}, opts); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected missing required file, got %v", err)
	}
	opts.Strict = false
	opts.File = t.TempDir()
	if _, err := Load(settings{}, opts); err == nil {
		t.Fatal("unreadable file ignored")
	}
}

func TestSecretSafeErrors(t *testing.T) {
	t.Setenv("TEST_SAFE_DB_PORT", "secret-value")
	if _, err := Load(settings{}, Options{Prefix: "TEST_SAFE_"}); err == nil || !strings.Contains(strings.ToLower(err.Error()), "port") || strings.Contains(err.Error(), "secret-value") {
		t.Fatal(err)
	}
	path := t.TempDir() + "/.env"
	if err := os.WriteFile(path, []byte("SESSION='secret-value"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(settings{}, Options{EnvFile: path}); err == nil || !strings.Contains(err.Error(), ".env") || strings.Contains(err.Error(), "secret-value") {
		t.Fatal(err)
	}
}

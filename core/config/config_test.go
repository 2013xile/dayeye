package config

import (
	"errors"
	"os"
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
	opts := Options{File: "config.toml", EnvFile: ".env", Prefix: "TEST_DAYEYE_"}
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
	write(opts.EnvFile, "TEST_DAYEYE_DB_PORT=3\nTEST_DAYEYE_DATA_DIR=tmp")
	check(3)
	t.Setenv("TEST_DAYEYE_DB_PORT", "4")
	check(4)
	got, err := Load(defaults, opts)
	if err != nil || got.DataDir != "tmp" {
		t.Fatal(got, err)
	}
	for _, v := range []string{"0", "invalid"} {
		t.Setenv("TEST_DAYEYE_DB_PORT", v)
		if _, err := Load(defaults, opts); err == nil {
			t.Fatal(v)
		}
	}
	t.Setenv("TEST_DAYEYE_DB_PORT", "5")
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

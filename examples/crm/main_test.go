package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"example.com/dayeye-crm/server"
	"github.com/2013xile/dayeye/core/config"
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
	path := t.TempDir() + "/config.toml"
	if err := os.WriteFile(path, []byte(`app_name = "File name"
app_logo = "/assets/mark.svg"`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"APP_NAME", "APP_LOGO"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	check := func(name, logo string) {
		t.Helper()
		cfg, err := config.Load(settings{}, config.Options{File: path})
		if err != nil || cfg.Name != name || cfg.Logo != logo {
			t.Fatal(cfg.Brand, err)
		}
	}
	check("File name", "/assets/mark.svg")
	t.Setenv("APP_NAME", "Environment name")
	t.Setenv("APP_LOGO", "")
	check("Environment name", "")
}

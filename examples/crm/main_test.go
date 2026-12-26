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
)

func TestCommand(t *testing.T) {
	if os.Getenv("TEST_DAYEYE_COMMAND") == "1" {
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
		cmd.Env = append(os.Environ(), "TEST_DAYEYE_COMMAND=1")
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
	t.Setenv("DAYEYE_API_URL", ts.URL)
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
	t.Setenv("DAYEYE_SESSION", res.Cookies()[0].Value)
	data := invoke("cli", "customers", "list", "--limit", "2", "--json")
	var page struct {
		Items  []any
		Counts struct{ All int }
	}
	if err := json.Unmarshal(data, &page); err != nil || len(page.Items) != 2 || page.Counts.All != 18 {
		t.Fatal(string(data), err)
	}
}

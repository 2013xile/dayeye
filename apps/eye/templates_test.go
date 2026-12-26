package main

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestChecksum(t *testing.T) {
	sum := strings.Repeat("f", 64)
	line := sum + "  crm.zip\n"
	for _, input := range []string{"", line + line, sum + "  default.zip", sum + "  dir/crm.zip", sum + "  crm.zip.extra", line[1:], strings.Repeat("z", 64) + "  crm.zip"} {
		if _, err := checksum([]byte(input), "crm.zip"); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
	got, err := checksum([]byte(sum+"  default.zip\n"+strings.ToUpper(sum)+" *crm.zip\r\n"), "crm.zip")
	if err != nil || got != sum {
		t.Fatal(got, err)
	}
}

func TestTemplateRelease(t *testing.T) {
	sandbox(t)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("DAYEYE_TOKEN", "test")
	const content = "archive"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("credential sent to template mirror")
		}
		switch r.URL.Path {
		case "/v1/SHA256SUMS":
			fmt.Fprintf(w, "%x  crm.zip\n", sha256.Sum256([]byte(content)))
		case "/v1/crm.zip":
			http.Redirect(w, r, "/asset", http.StatusFound)
		case "/asset":
			fmt.Fprint(w, content)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	t.Setenv("DAYEYE_TEMPLATE_URL", server.URL+"/v1/")
	load := func() {
		t.Helper()
		b, err := source(t.Context(), "crm", "")
		if err != nil || string(b) != content {
			t.Fatal(string(b), err)
		}
	}
	load()
	server.Close()
	load()
	dir, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "dayeye", "templates", "v"+version, "crm.zip")
	if err = os.WriteFile(path, []byte("bad"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = source(t.Context(), "crm", ""); err == nil {
		t.Fatal("accepted corrupt cached template")
	}
}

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
	line := sum + "  default.zip\n"
	for _, input := range []string{"", line + line, sum + "  other.zip", sum + "  dir/default.zip", sum + "  default.zip.extra", line[1:], strings.Repeat("z", 64) + "  default.zip"} {
		if _, err := checksum([]byte(input), "default.zip"); err == nil {
			t.Errorf("accepted %q", input)
		}
	}
	got, err := checksum([]byte(sum+"  other.zip\n"+strings.ToUpper(sum)+" *default.zip\r\n"), "default.zip")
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
			fmt.Fprintf(w, "%x  default.zip\n", sha256.Sum256([]byte(content)))
		case "/v1/default.zip":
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
		b, err := source(t.Context(), "default", "")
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
	path := filepath.Join(dir, "dayeye", "templates", "v"+version, "default.zip")
	if err = os.WriteFile(path, []byte("bad"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = source(t.Context(), "default", ""); err == nil {
		t.Fatal("accepted corrupt cached template")
	}
}

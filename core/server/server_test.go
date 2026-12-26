package server

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

func TestRouter(t *testing.T) {
	r, err := NewRouter(RouterOptions{TrustedOrigins: []string{"https://trusted.test"}, BypassPatterns: []string{"POST /device/{id}"}})
	if err != nil {
		t.Fatal(err)
	}
	api := NewAPI(r, huma.DefaultConfig("Test", "1"))
	type input struct {
		Name string `path:"name"`
	}
	type output struct{ Body string }
	huma.Get(api, "/api/hello/{name}", func(_ context.Context, in *input) (*output, error) { return &output{"hello " + in.Name}, nil })
	for _, path := range []string{"/form", "/device/{id}"} {
		r.Post(path, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	}
	if err := MountSPA(r, fstest.MapFS{"index.html": {Data: []byte("<html>shell</html>")}, "assets/test.js": {Data: []byte("script")}}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		method, path, origin string
		status               int
		body, cache          string
	}{
		{"GET", "/api/hello/world", "", 200, "hello world", ""},
		{"GET", "/openapi.json", "", 200, `"openapi":"3.1.`, ""},
		{"POST", "/form", "https://trusted.test", 204, "", ""},
		{"POST", "/form", "https://evil.test", 403, "", ""},
		{"POST", "/device/1", "https://evil.test", 204, "", ""},
		{"GET", "/settings/1", "", 200, "shell", "no-cache"},
		{"GET", "/assets/test.js", "", 200, "script", "immutable"},
		{"GET", "/assets/missing.js", "", 404, "", ""},
		{"GET", "/api/missing", "", 404, "", ""},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.body) || !strings.Contains(w.Header().Get("Cache-Control"), tc.cache) {
			t.Errorf("%s: %d %s %s", tc.path, w.Code, w.Body, w.Header())
		}
	}
}

func TestSocket(t *testing.T) {
	path := t.TempDir() + "/app.sock"
	t.Setenv("DAYEYE_SOCKET", path)
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if ln, err := listen(Config{}); err == nil {
		ln.Close()
		t.Fatal("replaced regular file")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	stale, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	stale.(*net.UnixListener).SetUnlinkOnClose(false)
	stale.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- ListenAndServe(ctx, Config{}, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cancel()
			time.Sleep(20 * time.Millisecond)
			io.WriteString(w, "drained")
		}))
	}()
	client := http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		for {
			conn, err := new(net.Dialer).DialContext(ctx, "unix", path)
			if err == nil || ctx.Err() != nil {
				return conn, err
			}
			time.Sleep(5 * time.Millisecond)
		}
	}}}
	res, err := client.Get("http://localhost/")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil || string(data) != "drained" {
		t.Fatal(string(data), err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("socket remains", err)
	}
}

func TestTCPAndActiveSocket(t *testing.T) {
	t.Setenv("DAYEYE_SOCKET", "")
	t.Setenv("DAYEYE_ADDR", "127.0.0.1:0")
	ln, err := listen(Config{})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if ln.Addr().Network() != "tcp" {
		t.Fatal(ln.Addr())
	}
	cfg := Config{Socket: t.TempDir() + "/live.sock"}
	socket, err := listen(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()
	if other, err := listen(cfg); err == nil {
		other.Close()
		t.Fatal("replaced live socket")
	}
}

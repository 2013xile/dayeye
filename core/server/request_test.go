package server

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClientIP(t *testing.T) {
	trusted := []string{"127.0.0.1", "172.16.0.0/12", "::1"}
	const peer = "127.0.0.1:42"
	for _, tc := range []struct {
		name       string
		proxies    []string
		remote     string
		forwarded  []string
		real, want string
	}{
		{"disabled", nil, peer, []string{"192.0.2.1"}, "192.0.2.2", "127.0.0.1"},
		{"untrusted", trusted, "192.0.2.3:44", []string{"192.0.2.1"}, "192.0.2.2", "192.0.2.3"},
		{"single", trusted, peer, []string{"192.0.2.1"}, "192.0.2.2", "192.0.2.1"},
		{"chain", trusted, peer, []string{"192.0.2.99, 192.0.2.3", "172.20.0.1,172.16.2.1"}, "", "192.0.2.3"},
		{"invalid", trusted, peer, []string{"192.0.2.3, garbage,172.16.2.1"}, "", "192.0.2.3"},
		{"ipv6", trusted, "[::1]:80", []string{"2001:db8::a, ::1"}, "", "2001:db8::a"},
		{"all trusted", trusted, peer, []string{"172.16.0.5"}, "192.0.2.1", "192.0.2.1"},
		{"none valid", trusted, peer, []string{"unknown"}, "bad", "127.0.0.1"},
		{"real", trusted, peer, nil, "2001:db8::f", "2001:db8::f"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := NewRouter(RouterOptions{TrustedProxies: tc.proxies})
			if err != nil {
				t.Fatal(err)
			}
			r.Get("/", func(w http.ResponseWriter, req *http.Request) {
				req.Header.Del("X-Forwarded-For")
				io.WriteString(w, ClientIP(req))
			})
			req := httptest.NewRequest("GET", "/", nil)
			req.RemoteAddr = tc.remote
			for _, v := range tc.forwarded {
				req.Header.Add("X-Forwarded-For", v)
			}
			req.Header.Set("X-Real-IP", tc.real)
			if ClientIP(req) != peerIP(tc.remote) {
				t.Fatal("trusted headers outside router")
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Body.String() != tc.want {
				t.Fatalf("got %q, want %q", w.Body.String(), tc.want)
			}
		})
	}
	for _, bad := range []string{"127.0.0.1/33", "hostname", "", "::1/129"} {
		if _, err := NewRouter(RouterOptions{TrustedProxies: []string{bad}}); err == nil || !strings.Contains(err.Error(), "trusted_proxies") {
			t.Fatal(bad, err)
		}
	}
}

func TestRequestDefaults(t *testing.T) {
	for _, tc := range []struct {
		limit        int64
		size, status int
		hsts         bool
	}{
		{0, 1 << 20, 200, false}, {0, 1<<20 + 1, 413, true}, {3, 4, 413, false}, {-1, 1<<20 + 1, 200, true},
	} {
		r, err := NewRouter(RouterOptions{HSTS: tc.hsts, MaxBodyBytes: tc.limit})
		if err != nil {
			t.Fatal(err)
		}
		r.Post("/", func(w http.ResponseWriter, req *http.Request) {
			_, err := io.Copy(io.Discard, req.Body)
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				w.WriteHeader(413)
			} else if err != nil {
				t.Fatal(err)
			}
		})
		r.Get("/login", func(w http.ResponseWriter, _ *http.Request) { w.Header().Set("Referrer-Policy", "no-referrer") })
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("POST", "/", strings.NewReader(strings.Repeat("x", tc.size))))
		h := w.Header()
		if w.Code != tc.status || h.Get("X-Content-Type-Options") != "nosniff" || h.Get("X-Frame-Options") != "DENY" || h.Get("Referrer-Policy") != "strict-origin-when-cross-origin" || (h.Get("Strict-Transport-Security") == "max-age=31536000") != tc.hsts {
			t.Fatal(tc, w.Code, h)
		}
		w = httptest.NewRecorder()
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		r.ServeHTTP(w, httptest.NewRequest("GET", "/login", nil))
		if w.Header().Get("Referrer-Policy") != "no-referrer" || w.Header().Get("X-Frame-Options") != "SAMEORIGIN" {
			t.Fatal(w.Header())
		}
	}
}

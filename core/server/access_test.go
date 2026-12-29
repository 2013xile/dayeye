package server

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/2013xile/dayeye/core/log"
)

func TestAccessLog(t *testing.T) {
	r, err := NewRouter(RouterOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var ctxID string
	cases := []struct {
		path, id, level string
		status          int
	}{
		{"/ok", "client-1.ok_2", "INFO", 200},
		{"/api/health", "", "DEBUG", 200},
		{"/bad", "invalid id", "WARN", 400},
		{"/fail", strings.Repeat("a", 65), "ERROR", 503},
		{"/panic", "abc", "ERROR", 500},
	}
	for _, tc := range cases {
		r.Get(tc.path, func(w http.ResponseWriter, req *http.Request) {
			ctxID = log.RequestID(req.Context())
			log.FromContext(req.Context()).Info("business")
			if tc.path == "/panic" {
				panic("internal failure")
			}
			w.WriteHeader(tc.status)
			io.WriteString(w, "done")
		})
	}
	for _, tc := range cases {
		var buf bytes.Buffer
		logger, err := log.New(log.Config{Output: &buf, Format: "json", Level: "debug"})
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest("GET", tc.path+"?token=hidden", nil)
		req.Header.Set("X-Request-Id", tc.id)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req.WithContext(log.WithLogger(req.Context(), logger)))
		id := w.Header().Get("X-Request-Id")
		if id != ctxID || w.Code != tc.status || strings.Contains(buf.String(), "hidden") {
			t.Fatal(w.Code, id, buf.String())
		}
		if tc.path == "/ok" || tc.path == "/panic" {
			if id != tc.id {
				t.Fatal(id)
			}
		} else if !regexp.MustCompile("^[0-9a-f]{32}$").MatchString(id) {
			t.Fatal(id)
		}
		lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
		if len(lines) != 2 && tc.path != "/panic" || tc.path == "/panic" && len(lines) != 3 {
			t.Fatal(lines)
		}
		for _, line := range lines {
			var m map[string]any
			if json.Unmarshal([]byte(line), &m) != nil || m["request_id"] != id {
				t.Fatal(line)
			}
			if m["msg"] == "business" {
				continue
			}
			if m["method"] != "GET" || m["path"] != tc.path || m["level"] != tc.level {
				t.Fatal(line)
			}
			if m["msg"] == "panic" {
				if !strings.Contains(m["stack"].(string), "TestAccessLog") || m["panic"] != "internal failure" || w.Body.String() != "Internal Server Error\n" {
					t.Fatal(line, w.Body)
				}
			} else if m["msg"] != "http" || m["status"] != float64(tc.status) || m["bytes"] != float64(w.Body.Len()) || m["duration_ms"] == nil {
				t.Fatal(line)
			}
		}
	}
}

func TestFlusherAndGzip(t *testing.T) {
	r, err := NewRouter(RouterOptions{})
	if err != nil {
		t.Fatal(err)
	}
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", r.Header.Get("Accept"))
		io.WriteString(w, "data: first\n\n")
		w.(http.Flusher).Flush()
		io.WriteString(w, "data: last\n\n")
	})
	for _, mime := range []string{"text/event-stream", "text/plain"} {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Accept", mime)
		req.Header.Set("Accept-Encoding", "gzip")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		var body io.Reader = w.Body
		encoding := w.Header().Get("Content-Encoding")
		if mime == "text/plain" {
			if encoding != "gzip" {
				t.Fatal(encoding)
			}
			z, err := gzip.NewReader(w.Body)
			if err != nil {
				t.Fatal(err)
			}
			defer z.Close()
			body = z
		} else if encoding != "" {
			t.Fatal(encoding)
		}
		b, err := io.ReadAll(body)
		if err != nil || !w.Flushed || string(b) != "data: first\n\ndata: last\n\n" {
			t.Fatal(w.Flushed, string(b), err)
		}
	}
}

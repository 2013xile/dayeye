package server

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestCompression(t *testing.T) {
	r, err := NewRouter(RouterOptions{})
	if err != nil {
		t.Fatal(err)
	}
	const body = "test payload"
	files := fstest.MapFS{"index.html": {Data: []byte(body)}}
	for _, name := range []string{"app.js", "app.css", "logo.svg", "font.woff2", "logo.png"} {
		files["assets/"+name] = &fstest.MapFile{Data: []byte(body)}
	}
	if err := MountSPA(r, files); err != nil {
		t.Fatal(err)
	}
	for path, mime := range map[string]string{
		"/api/data": "application/json", "/js": "application/javascript",
		"/script": "text/javascript", "/download": "application/octet-stream",
	} {
		r.Get(path, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", mime)
			io.WriteString(w, body)
		})
	}
	for path, compressible := range map[string]bool{
		"/": true, "/assets/app.js": true, "/assets/app.css": true, "/assets/logo.svg": true,
		"/api/data": true, "/js": true, "/script": true,
		"/assets/font.woff2": false, "/assets/logo.png": false, "/download": false,
	} {
		for _, accept := range []string{"", "gzip"} {
			t.Run(path+"/"+accept, func(t *testing.T) {
				req := httptest.NewRequest("GET", path, nil)
				if accept != "" {
					req.Header.Set("Accept-Encoding", accept)
				}
				w := httptest.NewRecorder()
				r.ServeHTTP(w, req)
				res := w.Result()
				defer res.Body.Close()
				if res.StatusCode != 200 {
					t.Fatal(res.Status)
				}
				if strings.HasPrefix(path, "/assets/") && res.Header.Get("Cache-Control") != "public, max-age=31536000, immutable" {
					t.Fatal(res.Header)
				}
				var reader io.Reader = res.Body
				if compressible && accept == "gzip" {
					if res.Header.Get("Content-Encoding") != "gzip" || res.Header.Get("Vary") != "Accept-Encoding" {
						t.Fatal(res.Header)
					}
					z, err := gzip.NewReader(reader)
					if err != nil {
						t.Fatal(err)
					}
					defer z.Close()
					reader = z
				} else if res.Header.Get("Content-Encoding") != "" {
					t.Fatal(res.Header)
				}
				if got, err := io.ReadAll(reader); err != nil || string(got) != body {
					t.Fatal(string(got), err)
				}
			})
		}
	}
}

func TestEventStreamFlush(t *testing.T) {
	r, err := NewRouter(RouterOptions{})
	if err != nil {
		t.Fatal(err)
	}
	const event = "data: ready\n\n"
	r.Get("/events", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, event)
		if err := http.NewResponseController(w).Flush(); err != nil {
			t.Error(err)
		}
		<-req.Context().Done()
	})
	ts := httptest.NewServer(r)
	defer ts.Close()
	req, _ := http.NewRequest("GET", ts.URL+"/events", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	client := ts.Client()
	client.Timeout = 3 * time.Second
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.Header.Get("Content-Encoding") != "" {
		t.Fatal(res.Header)
	}
	buf := make([]byte, len(event))
	if _, err := io.ReadFull(res.Body, buf); err != nil || string(buf) != event {
		t.Fatal(string(buf), err)
	}
}

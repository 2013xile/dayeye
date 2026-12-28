package server

import (
	"net/http/httptest"
	"testing"
	"testing/fstest"
	"time"
)

func TestBrandFiles(t *testing.T) {
	web := fstest.MapFS{
		"index.html":  {Data: []byte("<html></html>")},
		"logo.svg":    {Data: []byte("<svg id='logo'/>")},
		"favicon.svg": {Data: []byte("<svg id='icon'/>")},
	}
	h, err := New(probe(t, testURL(t)), origin, web, time.Now)
	check(t, err)
	for _, name := range []string{"logo.svg", "favicon.svg"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/"+name, nil))
		if w.Code != 200 || w.Header().Get("Cache-Control") != "no-cache" ||
			w.Header().Get("Content-Type") != "image/svg+xml" || w.Body.String() != string(web[name].Data) {
			t.Errorf("%s: %d %v %s", name, w.Code, w.Header(), w.Body.String())
		}
	}
}

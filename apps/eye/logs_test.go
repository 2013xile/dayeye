package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFollow(t *testing.T) {
	sandbox(t)
	t.Chdir(t.TempDir())
	t.Setenv("DAYEYE_TOKEN", "test")
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/apps/app_test/logs/stream" || r.Header.Get("Authorization") != "Bearer test" || r.Header.Get("Accept") != "text/event-stream" {
			t.Error("invalid stream request")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, ": ping\n\ndata: started\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer ts.Close()
	t.Setenv("DAYEYE_CLOUD", ts.URL)
	if err := bind(".", Binding{Control: ts.URL, ID: "app_test"}); err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"-f", "--follow"} {
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		root, err := newRoot()
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		var out bytes.Buffer
		root.SetOut(io.MultiWriter(&out, cancelWriter{cancel}))
		root.SetArgs([]string{"logs", flag})
		err = root.ExecuteContext(ctx)
		cancel()
		if err != nil || out.String() != "started\n" {
			t.Fatal(out.String(), err)
		}
	}
}

type cancelWriter struct{ cancel context.CancelFunc }

func (w cancelWriter) Write(b []byte) (int, error) { w.cancel(); return len(b), nil }

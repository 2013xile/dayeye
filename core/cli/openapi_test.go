package cli_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/2013xile/dayeye/core/cli"
	"github.com/spf13/cobra"
)

const spec = `{
 "openapi":"3.1.0","info":{"title":"Example","version":"1"},
 "tags":[{"name":"widgets","description":"Manage widgets"}],
 "paths":{
  "/teams/{team}/widgets":{
   "parameters":[{"name":"team","in":"path","required":true,"schema":{"type":"string"}}],
   "get":{"tags":["widgets"],"operationId":"listWidgets","summary":"List widgets","responses":{"200":{"description":"OK"}}},
   "post":{"tags":["widgets"],"operationId":"create-widget","summary":"Create widget","description":"Create a widget for a team.",
    "parameters":[
     {"name":"limit","in":"query","required":true,"schema":{"type":"integer"}},
     {"name":"dry_run","in":"query","schema":{"type":"boolean"}},
     {"name":"mode","in":"query","schema":{"enum":["fast","safe"],"type":"string"}}
    ],
    "requestBody":{"required":true,"content":{"application/json":{"schema":{"$ref":"#/components/schemas/Widget"}}}},
    "responses":{"201":{"description":"Created"}}
   }
  }
 },
 "components":{"schemas":{
  "Kind":{"type":"string","enum":["a","b"]},
  "Widget":{"type":"object","required":["name","kind"],"properties":{
   "name":{"type":"string"},"kind":{"$ref":"#/components/schemas/Kind"},
   "count":{"type":"integer"},"isReady":{"type":["boolean","null"]},
   "meta":{"type":"object"}
  }}
 }}
}`

func execute(t *testing.T, opts cli.Options, args ...string) (string, error) {
	t.Helper()
	root := &cobra.Command{Use: "tool", SilenceUsage: true, SilenceErrors: true}
	if err := cli.MountOpenAPI(root, []byte(spec), opts); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs(args)
	err := root.ExecuteContext(t.Context())
	return out.String(), err
}
func TestBind(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Key") != "key" || r.Header.Get("Cookie") != "id=42" {
			t.Error(r.Header)
		}
		if r.Method == "GET" {
			io.WriteString(w, `[{"name":"one","n":9007199254740993},{"name":"two","n":2}]`)
			return
		}
		if r.URL.EscapedPath() != "/teams/a%2Fb/widgets" || r.Method != "POST" || r.Header.Get("Content-Type") != "application/json" {
			t.Error(r)
		}
		b, _ := io.ReadAll(r.Body)
		if r.URL.Query().Get("limit") == "0" {
			if r.URL.RawQuery != "dry_run=false&limit=0&mode=fast" || string(b) != `{"count":0,"isReady":false,"kind":"a","name":"test"}` {
				t.Errorf("%s %s", r.URL, b)
			}
		} else if string(b) != `{"name":"nested","kind":"b","meta":{"ok":true}}` {
			t.Error(string(b))
		}
		w.WriteHeader(201)
		io.WriteString(w, `{"id":9007199254740993}`)
	}))
	defer server.Close()
	opts := cli.Options{BaseURL: server.URL, Client: server.Client(), AuthProvider: func(r *http.Request) error {
		r.Header.Set("X-Key", "key")
		r.AddCookie(&http.Cookie{Name: "id", Value: "42"})
		return nil
	}}
	out, err := execute(t, opts, "widgets", "create", "a/b", "--name", "test", "--kind=a", "--count=0", "--is-ready=false", "--mode", "fast", "--limit=0", "--dry-run=false", "--json")
	if err != nil || out != "{\n  \"id\": 9007199254740993\n}\n" {
		t.Fatal(out, err)
	}
	out, err = execute(t, opts, "widgets", "list", "abc")
	if err != nil || !strings.Contains(out, "name") || !strings.Contains(out, "one") || !strings.Contains(out, "9007199254740993") {
		t.Fatal(out, err)
	}
	payload := `{"name":"nested","kind":"b","meta":{"ok":true}}`
	file := t.TempDir() + "/input.json"
	if err := os.WriteFile(file, []byte(payload), 0600); err != nil {
		t.Fatal(err)
	}
	for flag, value := range map[string]string{"--body": payload, "--body-file": file} {
		out, err = execute(t, opts, "widgets", "create", "a/b", "--limit=3", flag, value)
		if err != nil || !strings.Contains(out, "id:") {
			t.Fatal(out, err)
		}
	}
}
func TestHelpAndValidation(t *testing.T) {
	opts := cli.Options{BaseURL: "http://invalid", AuthProvider: func(*http.Request) error { t.Fatal("unexpected request"); return nil }}
	for args, want := range map[string]string{
		"--help":                                 "Manage widgets",
		"widgets --help":                         "Create widget",
		"widgets create --help":                  "Create a widget for a team.",
		"widgets create a":                       "--limit",
		"widgets create a --limit=1 --mode=slow": "fast, safe",
		"widgets create a --limit=1 --kind=c":    "a, b",
		"widgets create a --limit=1 --kind=a":    "--name",
		"widgets create a --limit=q":             "invalid",
		"widgets create a --limit=1 --body=bad":  "invalid JSON",
		"widgets create a --limit=1 --body={}":   "missing required field",
		"widgets list":                           "arg",
	} {
		out, err := execute(t, opts, strings.Fields(args)...)
		if strings.Contains(args, "--help") {
			if err != nil || !strings.Contains(out, want) {
				t.Error(args, out, err)
			}
		} else if err == nil || !strings.Contains(err.Error(), want) {
			t.Error(args, err)
		}
	}
	for _, bad := range []string{"{", `{"openapi":"3.0.0"}`, strings.Replace(spec, "schemas/Widget", "schemas/Unknown", 1)} {
		if cli.MountOpenAPI(&cobra.Command{}, []byte(bad), opts) == nil {
			t.Error("invalid spec accepted")
		}
	}
}
func TestErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(422)
		fmt.Fprint(w, `{"title":"Invalid","detail":"unknown team"}`)
	}))
	defer server.Close()
	opts := cli.Options{BaseURL: server.URL}
	_, err := execute(t, opts, "widgets", "list", "a")
	if err == nil || !strings.Contains(err.Error(), "422") || !strings.Contains(err.Error(), "unknown team") {
		t.Fatal(err)
	}
	opts.AuthProvider = func(*http.Request) error { return context.Canceled }
	if _, err = execute(t, opts, "widgets", "list", "a"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

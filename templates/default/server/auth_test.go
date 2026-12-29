package server

import (
	"encoding/json"
	"go.laravel.com/db"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

const origin = "http://127.0.0.1:5173"

func call(h http.Handler, method, path, body string, c *http.Cookie, source string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "/api/"+path, strings.NewReader(body))
	r.Header.Set("Origin", source)
	if c != nil {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func expect(t *testing.T, h http.Handler, method, path, body string, c *http.Cookie, status int) *httptest.ResponseRecorder {
	t.Helper()
	w := call(h, method, path, body, c, origin)
	if w.Code != status {
		t.Fatalf("%s %s: %d want %d %s", method, path, w.Code, status, w.Body.String())
	}
	return w
}
func testServer(t *testing.T, url string) (*db.DB, http.Handler) {
	d := probe(t, url)
	h, e := New(d, origin, nil, time.Now)
	check(t, e)
	return d, h
}
func TestPasswordOnly(t *testing.T) {
	_, h := testServer(t, testURL(t))
	status := expect(t, h, "GET", "setup", "", nil, 200)
	var fields map[string]any
	check(t, json.Unmarshal(status.Body.Bytes(), &fields))
	if !maps.Equal(fields, map[string]any{"needsSetup": true, "appName": "Dayeye"}) {
		t.Fatalf("unexpected setup response: %v", fields)
	}
	for _, path := range []string{"/oauth/github/start", "/oauth/google/callback", "/oauth/oidc/start"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 404 {
			t.Fatalf("%s: %d", path, w.Code)
		}
	}
}

func TestExistingUsers(t *testing.T) {
	d, _ := testServer(t, testURL(t))
	_, err := d.Exec(t.Context(), "INSERT INTO users(id,display_name,email,password_hash,role) VALUES('legacy','Ada','ada@example.org','!','admin')")
	check(t, err)
	h, err := Start(t.Context(), d, origin, nil, PublicConfig{Name: "Example", Logo: "/logo.svg"}, time.Now)
	check(t, err)
	var status SetupStatus
	check(t, json.Unmarshal(expect(t, h, "GET", "setup", "", nil, 200).Body.Bytes(), &status))
	if status.NeedsSetup || status.AppName != "Example" || status.AppLogo != "/logo.svg" {
		t.Fatal(status)
	}
	expect(t, h, "POST", "setup", `{"displayName":"New","email":"new@example.org","password":"test-only-123"}`, nil, 409)
}

func TestAuth(t *testing.T) {
	u := testURL(t)
	d, h := testServer(t, u)
	account := `{"displayName":"Ada","email":"ada@example.org","password":"test-only-123"}`
	expect(t, h, "POST", "setup", "{}", nil, 422)
	for _, source := range []string{"", "null", "https://invalid.example"} {
		if call(h, "POST", "setup", account, nil, source).Code != 403 {
			t.Fatal(source)
		}
	}
	type attempt struct {
		body string
		code int
	}
	results := make(chan attempt, 2)
	for _, body := range []string{account, strings.Replace(account, "ada@", "other@", 1)} {
		go func() { results <- attempt{body, call(h, "POST", "setup", body, nil, origin).Code} }()
	}
	var pair []int
	for range 2 {
		result := <-results
		pair = append(pair, result.code)
		if result.code == 201 {
			account = result.body
		}
	}
	slices.Sort(pair)
	if !slices.Equal(pair, []int{201, 409}) {
		t.Fatal(pair)
	}
	n, e := d.SelectOne[int](t.Context(), "select count(*) from users")
	check(t, e)
	if n != 1 {
		t.Fatal(n)
	}
	expect(t, h, "POST", "session", strings.Replace(account, "123", "321", 1), nil, 401)
	login := func() *http.Cookie {
		w := expect(t, h, "POST", "session", account, nil, 200)
		c := w.Result().Cookies()[0]
		if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || !c.Expires.After(time.Now()) {
			t.Fatal("cookie flags")
		}
		if expect(t, h, "GET", "me", "", c, 200).Body.String() != w.Body.String() {
			t.Fatal("identity mismatch")
		}
		return c
	}
	old := login()
	if call(h, "DELETE", "session", "", old, "https://invalid.example").Code != 403 {
		t.Fatal("csrf")
	}
	expect(t, h, "DELETE", "session", "", old, 204)
	expect(t, h, "GET", "me", "", old, 401)
	expect(t, h, "DELETE", "session", "", old, 204)
	persisted := login()
	d.Close()
	_, h = testServer(t, u)
	expect(t, h, "GET", "me", "", persisted, 200)
	expect(t, h, "GET", "me", "", old, 401)
	expect(t, h, "POST", "setup", account, nil, 409)
	login()
	for range 12 {
		call(h, "POST", "session", "{}", nil, origin)
	}
	expect(t, h, "POST", "session", account, nil, 429)
}

func TestProblemDetails(t *testing.T) {
	_, h := testServer(t, testURL(t))
	for _, tc := range []struct{ body, field string }{
		{"{}", "password"}, {`{"email":42,"password":"private"}`, "email"}, {`{"email":"a@b.co","password":"private","extra":true}`, "extra"}, {"[", "body"},
	} {
		w := expect(t, h, "POST", "setup", tc.body, nil, 422)
		var p problem
		check(t, json.Unmarshal(w.Body.Bytes(), &p))
		if p.Status != 422 || p.Code != "validation_error" || p.Fields[tc.field] != "invalid" || p.RequestID == "" || p.RequestID != w.Header().Get("X-Request-Id") || strings.Contains(w.Body.String(), "private") {
			t.Fatal(w.Body.String())
		}
	}
	for _, w := range []*httptest.ResponseRecorder{expect(t, h, "GET", "me", "", nil, 401), call(h, "POST", "session", "{}", nil, "https://evil.test")} {
		var p problem
		check(t, json.Unmarshal(w.Body.Bytes(), &p))
		if p.RequestID == "" || p.RequestID != w.Header().Get("X-Request-Id") {
			t.Fatal(w.Body.String())
		}
	}
}

func TestProxyLimitsAndSecureSession(t *testing.T) {
	const public = "https://tenant.example.org"
	d := probe(t, testURL(t))
	h, err := Start(t.Context(), d, public, nil, PublicConfig{}, time.Now, "127.0.0.1")
	check(t, err)
	request := func(path, ip, body string, status int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest("POST", path, strings.NewReader(body))
		r.RemoteAddr = "127.0.0.1:1234"
		r.Header.Set("X-Forwarded-For", ip)
		r.Header.Set("Origin", public)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status || w.Header().Get("Strict-Transport-Security") != "max-age=31536000" {
			t.Fatal(path, w.Code, w.Body)
		}
		return w
	}
	const user = `{"email":"ada@example.org","password":"test-only-123","displayName":"Ada"}`
	request("/api/setup", "192.0.2.1", user, 201)
	for range 12 {
		request("/api/session", "192.0.2.1", "{}", 422)
	}
	request("/api/session", "192.0.2.1", user, 429)
	w := request("/api/session", "192.0.2.2", user, 200)
	if !w.Result().Cookies()[0].Secure {
		t.Fatal("session must be secure")
	}
	for range 60 {
		request("/oauth/device", "192.0.2.1", "", 200)
	}
	request("/oauth/device", "192.0.2.1", "", 503)
	w = request("/oauth/device", "192.0.2.2", "", 200)
	if !strings.Contains(w.Body.String(), public+"/oauth/authorize") {
		t.Fatal("incorrect device origin")
	}
}

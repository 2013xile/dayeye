package server

import (
	"encoding/json"
	"go.laravel.com/db"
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
	var setup SetupStatus
	check(t, json.Unmarshal(status.Body.Bytes(), &setup))
	if !setup.NeedsSetup || setup.AppName != "FarSail CRM" || setup.AppLogo != "" {
		t.Fatal(setup)
	}
	if strings.Contains(status.Body.String(), "providers") {
		t.Fatal("unexpected providers")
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
	h, err := Start(t.Context(), d, origin, nil, Brand{Name: "Example", Logo: "/icon.svg"}, time.Now)
	check(t, err)
	var status SetupStatus
	check(t, json.Unmarshal(expect(t, h, "GET", "setup", "", nil, 200).Body.Bytes(), &status))
	if status.NeedsSetup || status.AppName != "Example" || status.AppLogo != "/icon.svg" {
		t.Fatal(status)
	}
	expect(t, h, "POST", "setup", `{"displayName":"New","email":"new@example.org","password":"test-only-123"}`, nil, 409)
	if _, err := New(d, origin, nil, time.Now, true); err == nil {
		t.Fatal("demo enabled on existing users")
	}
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

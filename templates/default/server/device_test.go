package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/2013xile/dayeye/core/auth"
)

func TestDeviceLogin(t *testing.T) {
	dsn := testURL(t)
	d, h := testServer(t, dsn)
	account := `{"displayName":"Ada","email":"ada@example.org","password":"test-only-123"}`
	code := func(w *httptest.ResponseRecorder, want string) {
		t.Helper()
		var p problem
		check(t, json.Unmarshal(w.Body.Bytes(), &p))
		if p.Code != want || p.Message == "" {
			t.Fatalf("expected %q, got %s", want, w.Body.String())
		}
	}
	code(expect(t, h, "GET", "me", "", nil, 401), "unauthorized")
	code(expect(t, h, "POST", "session", account, nil, 401), "invalid_credentials")
	code(expect(t, h, "POST", "setup", "{}", nil, 422), "validation_error")
	code(expect(t, h, "POST", "setup", "[", nil, 422), "validation_error")
	code(call(h, "POST", "setup", account, nil, "https://foreign.test"), "forbidden")
	expect(t, h, "POST", "setup", account, nil, 201)
	code(expect(t, h, "POST", "setup", account, nil, 409), "setup_complete")
	cookie := expect(t, h, "POST", "session", account, nil, 200).Result().Cookies()[0]
	start := func() auth.DeviceStart {
		r := httptest.NewRequest("POST", "/oauth/device", nil)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		var g auth.DeviceStart
		check(t, json.Unmarshal(w.Body.Bytes(), &g))
		if w.Code != 200 || g.VerificationURI != origin+"/oauth/authorize?code="+g.UserCode || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal(w.Code, g)
		}
		return g
	}
	poll := func(g auth.DeviceStart, grant, want string) string {
		t.Helper()
		form := url.Values{"grant_type": {grant}, "device_code": {g.DeviceCode}}
		r := httptest.NewRequest("POST", "/oauth/token", strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		var result struct {
			auth.DeviceTokenResult
			Error string
		}
		check(t, json.Unmarshal(w.Body.Bytes(), &result))
		if result.Error != want || want != "" && w.Code != 400 || want == "" && (w.Code != 200 || result.AccessToken == "" || result.TokenType != "Bearer") {
			t.Fatal(w.Code, result.Error, want)
		}
		return result.AccessToken
	}
	g := start()
	poll(g, "", "invalid_request")
	poll(g, "password", "unsupported_grant_type")
	poll(g, auth.DeviceGrantType, "authorization_pending")
	body := `{"approve":true,"code":"` + g.UserCode + `"}`
	expect(t, h, "POST", "device/approve", body, nil, 401)
	code(call(h, "POST", "device/approve", body, cookie, ""), "forbidden")
	expect(t, h, "POST", "device/approve", body, cookie, 204)
	code(expect(t, h, "POST", "device/approve", body, cookie, 400), "expired_token")
	token := poll(g, auth.DeviceGrantType, "")
	poll(g, auth.DeviceGrantType, "expired_token")
	bearer := func(method, path, value string, status int) {
		t.Helper()
		r := httptest.NewRequest(method, "/api/"+path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+value)
		r.AddCookie(cookie)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status || status == 200 && !strings.Contains(w.Body.String(), "ada@example.org") {
			t.Fatal(path, w.Code, w.Body.String())
		}
	}
	bearer("GET", "me", cookie.Value, 401)
	expect(t, h, "GET", "me", "", &http.Cookie{Name: cookie.Name, Value: token}, 401)
	bearer("POST", "device/approve", token, 403)
	d.Close()
	_, h = testServer(t, dsn)
	bearer("GET", "me", token, 200)
	bearer("DELETE", "session", token, 204)
	bearer("GET", "me", token, 401)
	expect(t, h, "GET", "me", "", cookie, 200)
	g = start()
	expect(t, h, "POST", "oauth/device/approve", `{"approve":false,"code":"`+g.UserCode+`"}`, cookie, 204)
	poll(g, auth.DeviceGrantType, "access_denied")
}

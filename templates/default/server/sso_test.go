package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/2013xile/dayeye/core/auth"
)

type testProvider struct{ auth.Identity }

func (p *testProvider) AuthorizationURL(state, nonce, challenge string) string {
	return "https://issuer.test/login?state=" + state + "&nonce=" + nonce + "&challenge=" + challenge
}
func (p *testProvider) Exchange(ctx context.Context, code, nonce, verifier string) (auth.Identity, error) {
	if nonce != code || verifier == "" {
		return auth.Identity{}, auth.ErrIdentity
	}
	return p.Identity, nil
}

func TestFederatedLogin(t *testing.T) {
	d := probe(t, testURL(t))
	s := NewSignIn(origin)
	p := &testProvider{auth.Identity{Issuer: "https://issuer.test", Subject: "123", Email: "admin@example.org", EmailVerified: true}}
	for _, name := range []string{"github", "google", "oidc"} {
		s.Add(name, name, p)
	}
	h, err := StartWithSSO(t.Context(), d, origin, nil, s, time.Now)
	check(t, err)
	status := expect(t, h, "GET", "setup", "", nil, 200)
	if !strings.Contains(status.Body.String(), `"id":"oidc"`) {
		t.Fatal("missing providers")
	}
	login := func(name, invalid string, want int) {
		t.Helper()
		path := "/oauth/" + name
		start := httptest.NewRecorder()
		h.ServeHTTP(start, httptest.NewRequest("GET", path+"/start?next="+url.QueryEscape("//evil.test"), nil))
		u, err := start.Result().Location()
		check(t, err)
		q := u.Query()
		if q.Get("challenge") == "" {
			t.Fatal("missing challenge")
		}
		if invalid != "" {
			q.Set(invalid, "wrong")
		}
		r := httptest.NewRequest("GET", path+"/callback?state="+q.Get("state")+"&code="+q.Get("nonce"), nil)
		r.AddCookie(start.Result().Cookies()[0])
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: %d want %d", name, invalid, w.Code, want)
		}
		if want == 303 {
			if w.Header().Get("Location") != "/" {
				t.Fatal("unsafe destination")
			}
			var session *http.Cookie
			for _, c := range w.Result().Cookies() {
				if c.Name == "session" {
					session = c
				}
			}
			if session == nil {
				t.Fatal("missing session")
			}
			me := expect(t, h, "GET", "me", "", session, 200)
			if !strings.Contains(me.Body.String(), `"role":"member"`) {
				t.Fatal("elevated role")
			}
		}
	}
	login("github", "", 403)
	expect(t, h, "POST", "setup", `{"displayName":"Ada","email":"admin@example.org","password":"test-only-123"}`, nil, 201)
	login("github", "", 403)
	p.Email = "first@example.org"
	login("github", "state", 403)
	login("oidc", "nonce", 403)
	login("github", "", 303)
	login("google", "", 403)
	p.Email = "changed@example.org"
	login("github", "", 303)
	login("google", "", 303)
	p.Email = "other@example.org"
	login("oidc", "", 303)
	p.Issuer = "https://other.test"
	login("oidc", "", 403)
	n, err := d.SelectOne[int](t.Context(), "SELECT count(*) FROM user_identities")
	check(t, err)
	if n != 3 {
		t.Fatal(n)
	}
}

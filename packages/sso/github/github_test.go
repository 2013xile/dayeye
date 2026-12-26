package github

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGitHub(t *testing.T) {
	var verified bool
	client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		var body string
		if r.Method == "POST" {
			if r.PostFormValue("code_verifier") != "verifier" {
				t.Error("missing verifier")
			}
			body = `{"access_token":"test"}`
		} else {
			if r.Header.Get("Authorization") != "Bearer test" {
				t.Error("missing token")
			}
			switch r.URL.Path {
			case "/user":
				body = `{"id":42}`
			case "/user/emails":
				body = fmt.Sprintf(`[{"email":"secondary@example.org","verified":true},{"email":"primary@example.org","primary":true,"verified":%t}]`, verified)
			default:
				t.Fatal(r.URL.Path)
			}
		}
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}

	p := New(Config{ClientID: "client", HTTPClient: client, Scopes: []string{"user:email", "repo"}})
	u, err := url.Parse(p.AuthorizationURL("state", "nonce", "challenge"))
	if err != nil || u.Query().Get("scope") != "user:email repo" || u.Query().Get("code_challenge_method") != "S256" || u.Query().Get("code_challenge") != "challenge" || u.Query().Get("state") != "state" {
		t.Fatal(u, err)
	}
	if _, err := p.Exchange(t.Context(), "code", "nonce", "verifier"); err == nil {
		t.Fatal("unverified email accepted")
	}
	verified = true
	id, err := p.Exchange(t.Context(), "code", "nonce", "verifier")
	if err != nil || id.Subject != "42" || id.Email != "primary@example.org" || !id.EmailVerified {
		t.Fatal(id, err)
	}
}

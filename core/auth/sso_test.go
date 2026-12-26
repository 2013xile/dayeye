package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"golang.org/x/oauth2"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestProviders(t *testing.T) {
	for _, name := range []string{"google", "github"} {
		t.Run(name, func(t *testing.T) {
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
					case "/v1/userinfo":
						body = fmt.Sprintf(`{"email":"primary@example.org","sub":"42","email_verified":%t}`, verified)
					default:
						t.Fatal(r.URL.Path)
					}
				}
				return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
			})}
			cfg := OAuthConfig{ClientID: "client", HTTPClient: client}
			p := NewGitHubProvider(cfg)
			if name == "google" {
				p = NewGoogleProvider(cfg)
			}
			if _, err := p.Exchange(t.Context(), "code", "nonce", "verifier"); err == nil {
				t.Fatal("unverified email accepted")
			}
			verified = true
			id, err := p.Exchange(t.Context(), "code", "nonce", "verifier")
			if err != nil || id.Subject != "42" || id.Email != "primary@example.org" || !id.EmailVerified {
				t.Fatal(id, err)
			}
		})
	}
}

func TestDiscoveryAndFlow(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var issuer string
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	defer srv.Close()
	issuer = srv.URL
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"issuer": issuer, "authorization_endpoint": issuer + "/authorize", "token_endpoint": issuer + "/token", "jwks_uri": issuer + "/keys"})
	})
	mux.HandleFunc("/keys", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey}}})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		q, _ := url.ParseQuery(r.PostFormValue("code"))
		if oauth2.S256ChallengeFromVerifier(r.PostFormValue("code_verifier")) != q.Get("code_challenge") {
			t.Error("PKCE mismatch")
		}
		claims, _ := json.Marshal(map[string]any{"iss": issuer, "aud": q.Get("aud"), "exp": time.Now().Add(time.Minute).Unix(), "sub": "123", "nonce": q.Get("nonce"), "email": "a@example.org", "email_verified": true})
		obj, err := signer.Sign(claims)
		if err != nil {
			t.Error(err)
			return
		}
		token, err := obj.CompactSerialize()
		if err != nil {
			t.Error(err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"id_token": token, "access_token": "test"})
	})
	p, err := NewOIDCProvider(t.Context(), issuer, OAuthConfig{ClientID: "client", ClientSecret: rand.Text()})
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"ok", "state", "cookie", "expired", "nonce", "audience", "provider"} {
		t.Run(kind, func(t *testing.T) {
			s := SSO{Providers: map[string]IdentityProvider{"idp": p, "other": p}, Secure: true}
			if kind == "expired" {
				s.TTL = time.Nanosecond
			}
			w := httptest.NewRecorder()
			if err := s.Start(w, httptest.NewRequest("GET", "/", nil), "idp", "/items?id=3"); err != nil {
				t.Fatal(err)
			}
			u, _ := w.Result().Location()
			q := u.Query()
			if q.Get("nonce") == "" || q.Get("code_challenge_method") != "S256" {
				t.Fatal(q)
			}
			ck := w.Result().Cookies()[0]
			if !ck.Secure || !ck.HttpOnly || ck.SameSite != http.SameSiteLaxMode {
				t.Fatal("cookie flags")
			}
			name := "idp"
			q.Set("aud", "client")
			switch kind {
			case "state":
				q.Set("state", "wrong")
			case "cookie":
				ck.Value = "wrong"
			case "nonce":
				q.Set("nonce", "wrong")
			case "audience":
				q.Set("aud", "wrong")
			case "provider":
				name = "other"
			}
			r := httptest.NewRequest("GET", "/?state="+q.Get("state")+"&code="+url.QueryEscape(q.Encode()), nil)
			r.AddCookie(ck)
			id, next, err := s.Callback(httptest.NewRecorder(), r, name)
			if kind != "ok" {
				if err == nil {
					t.Fatal("accepted", kind)
				}
				return
			}
			if err != nil || next != "/items?id=3" || id.Subject != "123" || id.Issuer != issuer {
				t.Fatal(id, next, err)
			}
			if _, _, err = s.Callback(httptest.NewRecorder(), r, name); !errors.Is(err, ErrState) {
				t.Fatal("replayed")
			}
		})
	}
}

func TestSafeNext(t *testing.T) {
	for _, raw := range []string{"//other", "https://other", "/\\other", "/%2fother", "/%5cother", "/%0a/other", "javascript:bad"} {
		if SafeNext(raw) != "/" {
			t.Fatal(raw)
		}
	}
}

func TestMailSink(t *testing.T) {
	path := t.TempDir() + "/mail.log"
	if err := os.WriteFile(path, nil, 0644); err != nil {
		t.Fatal(err)
	}
	m := NewFileMailer(path)
	if err := m.Send(t.Context(), Message{"a@example.org", "Verify", "link"}); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(path)
	if err != nil || st.Mode().Perm() != 0600 {
		t.Fatal(err)
	}
	if err := m.Send(t.Context(), Message{"a@example.org", "Verify\r\nCc: bad", "link"}); err == nil {
		t.Fatal("accepted header injection")
	}
}

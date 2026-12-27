package google

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/2013xile/dayeye/packages/sso"
	"github.com/go-jose/go-jose/v4"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGoogle(t *testing.T) {
	if New(sso.OAuthConfig{}) != nil {
		t.Fatal("accepted empty client ID")
	}
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, nil)
	if err != nil {
		t.Fatal(err)
	}
	secret := rand.Text()
	client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		var body any
		switch r.URL.String() {
		case "https://oauth2.googleapis.com/token":
			if r.Method != "POST" || r.Header.Get("Authorization") != "" || r.PostFormValue("client_id") != "client" || r.PostFormValue("client_secret") != secret || r.PostFormValue("code_verifier") != "verifier" {
				t.Error("expected client credentials and PKCE verifier in form")
			}
			claims := map[string]any{
				"iss": Issuer, "sub": "123", "aud": "client", "nonce": "nonce",
				"exp": time.Now().Add(time.Minute).Unix(), "email": "a@example.org", "email_verified": true,
			}
			if field := r.PostFormValue("code"); field != "ok" {
				claims[field] = "wrong"
			}
			payload, err := json.Marshal(claims)
			if err != nil {
				return nil, err
			}
			signed, err := signer.Sign(payload)
			if err != nil {
				return nil, err
			}
			token, err := signed.CompactSerialize()
			if err != nil {
				return nil, err
			}
			body = map[string]string{"access_token": "test", "id_token": token}
		case "https://www.googleapis.com/oauth2/v3/certs":
			body = jose.JSONWebKeySet{Keys: []jose.JSONWebKey{{Key: &key.PublicKey}}}
		default:
			t.Errorf("unexpected request to %s", r.URL)
			return nil, sso.ErrIdentity
		}
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(bytes.NewReader(data))}, nil
	})}
	p := New(sso.OAuthConfig{ClientID: "client", ClientSecret: secret, HTTPClient: client})
	u, err := url.Parse(p.AuthorizationURL("state", "nonce", "challenge"))
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	u.RawQuery = ""
	if u.String() != "https://accounts.google.com/o/oauth2/v2/auth" || q.Get("scope") != "openid email" || q.Get("state") != "state" || q.Get("nonce") != "nonce" || q.Get("code_challenge") != "challenge" || q.Get("code_challenge_method") != "S256" {
		t.Fatal(u, q)
	}
	id, err := p.Exchange(t.Context(), "ok", "nonce", "verifier")
	if err != nil || id.Issuer != "https://accounts.google.com" || id.Subject != "123" || id.Email != "a@example.org" || !id.EmailVerified {
		t.Fatal(id, err)
	}
	for _, field := range []string{"iss", "aud", "nonce"} {
		if _, err := p.Exchange(t.Context(), field, "nonce", "verifier"); !errors.Is(err, sso.ErrIdentity) {
			t.Errorf("invalid %s returned %v", field, err)
		}
	}
}

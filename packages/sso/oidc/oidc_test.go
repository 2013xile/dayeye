package oidc

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/2013xile/dayeye/packages/sso"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-jose/go-jose/v4"
	"golang.org/x/oauth2"
)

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
		fields := map[string]any{"iss": issuer, "aud": q.Get("aud"), "exp": time.Now().Add(time.Minute).Unix(), "sub": "123", "nonce": q.Get("nonce"), "email": "a@example.org", "email_verified": q.Get("unverified") == "", "azp": q.Get("azp"), "at_hash": q.Get("at_hash")}
		if q.Has("multi") {
			fields["aud"] = []string{"client", "other"}
		}
		claims, _ := json.Marshal(fields)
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
	ctx, cancel := context.WithCancel(t.Context())
	p, err := New(ctx, issuer, Config{ClientID: "client", ClientSecret: rand.Text(), Scopes: []string{"email", "profile"}})
	cancel()
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"ok", "state", "cookie", "expired", "nonce", "audience", "provider", "azp", "at_hash", "unverified", "multi"} {
		t.Run(kind, func(t *testing.T) {
			s := sso.Manager{Providers: map[string]sso.Provider{"idp": p, "other": p}, Secure: true}
			if kind == "expired" {
				s.TTL = time.Nanosecond
			}
			w := httptest.NewRecorder()
			if err := s.Start(w, httptest.NewRequest("GET", "/", nil), "idp", "/items?id=3"); err != nil {
				t.Fatal(err)
			}
			u, _ := w.Result().Location()
			q := u.Query()
			if q.Get("scope") != "openid email profile" || q.Get("nonce") == "" || q.Get("code_challenge_method") != "S256" {
				t.Fatal(q)
			}
			ck := w.Result().Cookies()[0]
			if !strings.HasPrefix(ck.Name, "__Host-") || ck.Path != "/" || ck.Domain != "" || !ck.Secure || !ck.HttpOnly || ck.SameSite != http.SameSiteLaxMode {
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
			case "azp", "at_hash", "unverified", "multi":
				q.Set(kind, "wrong")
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
			if _, _, err = s.Callback(httptest.NewRecorder(), r, name); !errors.Is(err, sso.ErrState) {
				t.Fatal("replayed")
			}
		})
	}
}

func TestNewStatic(t *testing.T) {
	const issuer = "https://id.example.org"
	metadata := oidc.ProviderConfig{
		IssuerURL: issuer,
		AuthURL:   issuer + "/authorize",
		TokenURL:  issuer + "/token",
		JWKSURL:   issuer + "/keys",
	}
	cfg := Config{ClientID: "client"}
	p, err := NewStatic(metadata, cfg, oauth2.AuthStyleInHeader)
	if err != nil || p.client.Config.Endpoint.AuthStyle != oauth2.AuthStyleInHeader {
		t.Fatal("static metadata without UserInfo", err)
	}
	if _, err := NewStatic(metadata, Config{}, oauth2.AuthStyleAutoDetect); !errors.Is(err, sso.ErrIdentity) {
		t.Fatal("empty client ID", err)
	}
	for _, field := range []*string{&metadata.IssuerURL, &metadata.AuthURL, &metadata.TokenURL, &metadata.JWKSURL, &metadata.UserInfoURL} {
		original := *field
		*field = "http://id.example.org"
		if _, err := NewStatic(metadata, cfg, oauth2.AuthStyleAutoDetect); !errors.Is(err, sso.ErrIdentity) {
			t.Errorf("accepted insecure endpoint in %+v", metadata)
		}
		*field = original
	}
}

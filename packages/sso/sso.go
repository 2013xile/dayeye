// Package sso binds single-use browser login flows to provider exchanges.
package sso

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
)

// Identity is keyed by the issuer and provider subject, never by email alone.
type Identity struct {
	Issuer, Subject, Email string
	EmailVerified          bool
}

// Provider adapters own code exchange and verification of provider
// responses. The application binds state, nonce and PKCE verifier to the session.
type Provider interface {
	AuthorizationURL(state, nonce, challenge string) string
	Exchange(ctx context.Context, code, nonce, verifier string) (Identity, error)
}

var ErrState = errors.New("invalid or expired login state")
var ErrIdentity = errors.New("unverified identity")

// Flow contains sensitive login state. Keep it server-side until Expires.
type Flow struct {
	Provider, Binding, Verifier, Nonce, Next string
	Expires                                  time.Time
}

// FlowStore implementations must atomically consume a matching state once.
// Reject expired flows and leave nonmatching bindings and providers untouched.
type FlowStore interface {
	Save(state string, f Flow) bool
	Take(state, binding, provider string) (Flow, bool)
}

// MemoryFlowStore holds single-use, short-lived login challenges for one process.
// Its zero value is ready for use. Share it across requests to the same app.
type MemoryFlowStore struct {
	mu        sync.Mutex
	pending   map[string]Flow
	nextSweep time.Time
}

func (s *MemoryFlowStore) Save(state string, f Flow) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if s.pending == nil {
		s.pending = make(map[string]Flow)
	}
	if !now.Before(s.nextSweep) {
		for k, v := range s.pending {
			if !now.Before(v.Expires) {
				delete(s.pending, k)
			}
		}
		s.nextSweep = now.Add(time.Minute)
	}
	if _, exists := s.pending[state]; exists || len(s.pending) >= 10_000 {
		return false
	}
	s.pending[state] = f
	return true
}

func (s *MemoryFlowStore) Take(state, binding, name string) (Flow, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, ok := s.pending[state]
	if !ok || f.Provider != name || f.Binding != binding {
		return Flow{}, false
	}
	delete(s.pending, state)
	return f, time.Now().Before(f.Expires)
}

// Manager binds provider callbacks to the initiating browser. Use a separate
// instance and cookie name for each application on the same host.
type Manager struct {
	Providers  map[string]Provider
	Flows      FlowStore
	memory     MemoryFlowStore
	CookieName string
	Secure     bool
	TTL        time.Duration
}

func (s *Manager) store() FlowStore {
	if s.Flows != nil {
		return s.Flows
	}
	return &s.memory
}

func (s *Manager) cookie(value string, age int) *http.Cookie {
	name := s.CookieName
	if name == "" {
		name = "dayeye_oauth_state"
	}
	if s.Secure {
		name = "__Host-" + name
	}
	return &http.Cookie{Name: name, Value: value, MaxAge: age, Path: "/", Secure: s.Secure, HttpOnly: true, SameSite: http.SameSiteLaxMode}
}

// SafeNext accepts local absolute paths and preserves their query strings.
func SafeNext(raw string) string {
	u, err := url.ParseRequestURI(raw)
	if err != nil || u.IsAbs() || u.Host != "" || !strings.HasPrefix(u.Path, "/") || strings.HasPrefix(u.Path, "//") || strings.ContainsAny(u.Path, "\\\r\n\t") {
		return "/"
	}
	return u.RequestURI()
}

func (s *Manager) Start(w http.ResponseWriter, r *http.Request, name, next string) error {
	p := s.Providers[name]
	if p == nil {
		return ErrIdentity
	}
	ttl := s.TTL
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	state := rand.Text()
	f := Flow{name, rand.Text(), oauth2.GenerateVerifier(), rand.Text(), SafeNext(next), time.Now().Add(ttl)}
	if !s.store().Save(state, f) {
		return errors.New("too many pending logins")
	}
	http.SetCookie(w, s.cookie(f.Binding, max(1, int(ttl.Seconds()))))
	http.Redirect(w, r, p.AuthorizationURL(state, f.Nonce, oauth2.S256ChallengeFromVerifier(f.Verifier)), http.StatusFound)
	return nil
}

// Callback consumes state before exchanging the code. The destination is
// safe to use on exchange errors. Callers must key accounts by issuer and subject.
func (s *Manager) Callback(w http.ResponseWriter, r *http.Request, name string) (Identity, string, error) {
	p := s.Providers[name]
	ck, err := r.Cookie(s.cookie("", 0).Name)
	if p == nil || err != nil {
		return Identity{}, "/", ErrState
	}
	q := r.URL.Query()
	f, ok := s.store().Take(q.Get("state"), ck.Value, name)
	if !ok {
		return Identity{}, "/", ErrState
	}
	http.SetCookie(w, s.cookie("", -1))
	if q.Get("error") != "" || q.Get("code") == "" {
		return Identity{}, f.Next, ErrIdentity
	}
	id, err := p.Exchange(r.Context(), q.Get("code"), f.Nonce, f.Verifier)
	if err != nil || id.Issuer == "" || id.Subject == "" {
		return Identity{}, f.Next, ErrIdentity
	}
	return id, f.Next, nil
}

// OAuthConfig supplies provider credentials and optional scope and transport overrides.
type OAuthConfig struct {
	ClientID, ClientSecret, RedirectURL string
	Scopes                              []string
	HTTPClient                          *http.Client
}

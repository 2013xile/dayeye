package auth

import (
	"crypto/rand"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2"
)

var ErrState = errors.New("invalid or expired login state")
var ErrIdentity = errors.New("unverified identity")

type flow struct {
	provider, binding, verifier, nonce, next string
	expires                                  time.Time
}

// FlowStore holds single-use, short-lived login challenges for one process.
// Its zero value is ready for use. Share it across requests to the same app.
type FlowStore struct {
	mu        sync.Mutex
	pending   map[string]flow
	nextSweep time.Time
}

func (s *FlowStore) save(state string, f flow) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	if s.pending == nil {
		s.pending = make(map[string]flow)
	}
	if !now.Before(s.nextSweep) {
		for k, v := range s.pending {
			if !now.Before(v.expires) {
				delete(s.pending, k)
			}
		}
		s.nextSweep = now.Add(time.Minute)
	}
	if len(s.pending) >= 10000 {
		return false
	}
	s.pending[state] = f
	return true
}

func (s *FlowStore) take(state, binding, name string) (flow, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, ok := s.pending[state]
	if !ok || f.provider != name || f.binding != binding {
		return flow{}, false
	}
	delete(s.pending, state)
	return f, time.Now().Before(f.expires)
}

// SSO binds provider callbacks to the initiating browser. Use a separate
// instance and cookie name for each application on the same host.
type SSO struct {
	Providers  map[string]IdentityProvider
	Flows      FlowStore
	CookieName string
	Secure     bool
	TTL        time.Duration
}

func (s *SSO) cookie(value string, age int) *http.Cookie {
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

func (s *SSO) Start(w http.ResponseWriter, r *http.Request, name, next string) error {
	p := s.Providers[name]
	if p == nil {
		return ErrIdentity
	}
	ttl := s.TTL
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	state := rand.Text()
	f := flow{name, rand.Text(), oauth2.GenerateVerifier(), rand.Text(), SafeNext(next), time.Now().Add(ttl)}
	if !s.Flows.save(state, f) {
		return errors.New("too many pending logins")
	}
	http.SetCookie(w, s.cookie(f.binding, max(1, int(ttl.Seconds()))))
	http.Redirect(w, r, p.AuthorizationURL(state, f.nonce, oauth2.S256ChallengeFromVerifier(f.verifier)), http.StatusFound)
	return nil
}

// Callback consumes state before exchanging the code. The destination is
// safe to use on exchange errors. Callers must key accounts by issuer and subject.
func (s *SSO) Callback(w http.ResponseWriter, r *http.Request, name string) (Identity, string, error) {
	p := s.Providers[name]
	ck, err := r.Cookie(s.cookie("", 0).Name)
	if p == nil || err != nil {
		return Identity{}, "/", ErrState
	}
	q := r.URL.Query()
	f, ok := s.Flows.take(q.Get("state"), ck.Value, name)
	if !ok {
		return Identity{}, "/", ErrState
	}
	http.SetCookie(w, s.cookie("", -1))
	if q.Get("error") != "" || q.Get("code") == "" {
		return Identity{}, f.next, ErrIdentity
	}
	id, err := p.Exchange(r.Context(), q.Get("code"), f.nonce, f.verifier)
	if err != nil || id.Issuer == "" || id.Subject == "" {
		return Identity{}, f.next, ErrIdentity
	}
	return id, f.next, nil
}

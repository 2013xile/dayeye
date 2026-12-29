package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	DeviceGrantType = "urn:ietf:params:oauth:grant-type:device_code"
	DeviceScope     = "device"
	deviceTTL       = 5 * time.Minute
	maxGrants       = 4096
)

var (
	ErrPending          = errors.New("authorization_pending")
	ErrExpired          = errors.New("expired_token")
	ErrDenied           = errors.New("access_denied")
	ErrBusy             = errors.New("temporarily_unavailable")
	errInvalidRequest   = errors.New("invalid_request")
	errUnsupportedGrant = errors.New("unsupported_grant_type")
)

type DeviceStart struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
}

type DeviceTokenResult struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

// DeviceIssuer persists a revocable session with the application's own policy.
type DeviceIssuer func(context.Context, string) (DeviceTokenResult, error)

type deviceGrant struct {
	code, subject string
	denied        bool
	until         time.Time
}

// DeviceFlow keeps only short-lived, single-use grants in this process.
type DeviceFlow struct {
	mu     sync.Mutex
	grants map[string]deviceGrant
	issue  DeviceIssuer
	now    func() time.Time
	starts *Limiter
}

func NewDeviceFlow(issue DeviceIssuer) *DeviceFlow {
	return &DeviceFlow{grants: make(map[string]deviceGrant), issue: issue, now: time.Now, starts: NewLimiter(60, time.Minute)}
}

// StartDevice accepts an origin or an authorization page URL. A trailing
// empty query parameter selects the app's verification code parameter.
func (f *DeviceFlow) StartDevice(verificationBaseURL string) (DeviceStart, error) {
	u, err := url.Parse(verificationBaseURL)
	if err != nil || u.Host == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return DeviceStart{}, errors.New("invalid verification URL")
	}
	if u.Path == "" || u.Path == "/" {
		u.Path = "/oauth/authorize"
	}
	q := u.Query()
	key := "code"
	if name, ok := strings.CutSuffix(u.RawQuery, "="); ok && name != "" && !strings.ContainsAny(name, "&=") {
		key = name
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	now := f.now()
	maps.DeleteFunc(f.grants, func(_ string, g deviceGrant) bool { return !now.Before(g.until) })
	if len(f.grants) >= maxGrants {
		return DeviceStart{}, ErrBusy
	}
	// Eight random base32 characters give 40 bits of entropy.
	raw := strings.ToUpper(rand.Text()[:8])
	code := raw[:4] + "-" + raw[4:]
	for _, g := range f.grants {
		if g.code == code {
			return DeviceStart{}, ErrBusy
		}
	}
	secret := rand.Text() + rand.Text()
	f.grants[secret] = deviceGrant{code: code, until: now.Add(deviceTTL)}
	q.Set(key, code)
	u.RawQuery = q.Encode()
	return DeviceStart{secret, code, u.String(), int(deviceTTL.Seconds()), 1}, nil
}

func (f *DeviceFlow) ApproveDevice(ctx context.Context, userCode, subjectID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if subjectID == "" {
		return ErrDenied
	}
	return f.decide(userCode, subjectID)
}
func (f *DeviceFlow) DenyDevice(userCode string) error { return f.decide(userCode, "") }
func (f *DeviceFlow) decide(code, subject string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for key, g := range f.grants {
		if g.code == code && g.subject == "" && !g.denied && f.now().Before(g.until) {
			g.subject, g.denied = subject, subject == ""
			f.grants[key] = g
			return nil
		}
	}
	return ErrExpired
}

// RevokeSubject discards approvals that have not been exchanged yet.
func (f *DeviceFlow) RevokeSubject(id string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	maps.DeleteFunc(f.grants, func(_ string, g deviceGrant) bool { return g.subject == id })
}
func (f *DeviceFlow) PollDevice(ctx context.Context, deviceCode string) (DeviceTokenResult, error) {
	f.mu.Lock()
	g, ok := f.grants[deviceCode]
	expired := !ok || !f.now().Before(g.until)
	// Claim before calling the issuer, without holding the lock during I/O.
	if expired || g.denied || g.subject != "" {
		delete(f.grants, deviceCode)
	}
	f.mu.Unlock()
	switch {
	case expired:
		return DeviceTokenResult{}, ErrExpired
	case g.denied:
		return DeviceTokenResult{}, ErrDenied
	case g.subject == "":
		return DeviceTokenResult{}, ErrPending
	default:
		return f.issue(ctx, g.subject)
	}
}

func deviceResponse(w http.ResponseWriter, data any, err error) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		status := 400
		switch err {
		case ErrBusy:
			status = 503
		case ErrExpired, ErrPending, ErrDenied, errInvalidRequest, errUnsupportedGrant:
		default:
			status = 500
			err = errors.New("server_error")
		}
		w.WriteHeader(status)
		data = map[string]string{"error": err.Error()}
	}
	json.NewEncoder(w).Encode(data)
}

// StartHandler and TokenHandler are POST handlers independent of browser cookies.
func (f *DeviceFlow) StartHandler(base string) http.HandlerFunc {
	return f.StartHandlerWithIP(base, func(r *http.Request) string {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			return r.RemoteAddr
		}
		return host
	})
}

// StartHandlerWithIP limits starts by the caller's trusted client IP resolver.
func (f *DeviceFlow) StartHandlerWithIP(base string, clientIP func(*http.Request) string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !f.starts.Allow(clientIP(r)) {
			deviceResponse(w, nil, ErrBusy)
			return
		}
		start, err := f.StartDevice(base)
		deviceResponse(w, start, err)
	}
}
func (f *DeviceFlow) TokenHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := r.ParseForm(); err != nil || len(r.PostForm["grant_type"]) != 1 || len(r.PostForm["device_code"]) != 1 || r.PostForm.Get("grant_type") == "" || r.PostForm.Get("device_code") == "" {
		deviceResponse(w, nil, errInvalidRequest)
		return
	}
	if r.PostForm.Get("grant_type") != DeviceGrantType {
		deviceResponse(w, nil, errUnsupportedGrant)
		return
	}
	token, err := f.PollDevice(r.Context(), r.PostForm.Get("device_code"))
	deviceResponse(w, token, err)
}

func BearerToken(r *http.Request) string {
	scheme, value, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(value)
}

// Namespace the digest so an SCS cookie can never resolve to a device session.
func deviceKey(token string) string {
	digest := sha256.Sum256([]byte(token))
	return DeviceScope + ":" + hex.EncodeToString(digest[:])
}

func (s *SQLStore) IssueDevice(ctx context.Context, subject string) (DeviceTokenResult, error) {
	if subject == "" {
		return DeviceTokenResult{}, ErrDenied
	}
	const lifetime = 30 * 24 * time.Hour
	token := rand.Text() + rand.Text()
	if err := s.CommitCtx(ctx, deviceKey(token), []byte(subject), time.Now().Add(lifetime)); err != nil {
		return DeviceTokenResult{}, err
	}
	return DeviceTokenResult{token, "Bearer", int(lifetime.Seconds())}, nil
}
func (s *SQLStore) DeviceSubject(ctx context.Context, token string) (string, error) {
	if token == "" {
		return "", ErrDenied
	}
	data, ok, err := s.FindCtx(ctx, deviceKey(token))
	if err != nil {
		return "", err
	}
	if !ok {
		return "", ErrDenied
	}
	return string(data), nil
}
func (s *SQLStore) RevokeDevice(ctx context.Context, token string) error {
	return s.DeleteCtx(ctx, deviceKey(token))
}

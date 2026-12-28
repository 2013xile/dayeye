package cli

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// TokenStore lets applications retain their existing keyring. Load returns
// an empty token and nil error when there is no stored credential.
type TokenStore interface {
	Load(server string) (string, error)
	Save(server, token string) error
	Delete(server string) error
}

type DeviceAuthOptions struct {
	AppName    string
	DefaultURL string
	URLFlag    string
	URLEnv     string
	TokenEnv   string
	Store      TokenStore
	Client     *http.Client
}

type pendingGrant struct {
	URL             string    `json:"url"`
	DeviceCode      string    `json:"device_code,omitempty"`
	UserCode        string    `json:"user_code"`
	VerificationURI string    `json:"verification_uri"`
	ExpiresAt       time.Time `json:"expires_at"`
	Interval        int       `json:"interval"`
}
type credential struct {
	Token   string        `json:"token,omitempty"`
	Expires time.Time     `json:"expires,omitzero"`
	Pending *pendingGrant `json:"pending,omitempty"`
}

func (o DeviceAuthOptions) dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	if !filepath.IsLocal(o.AppName) || filepath.Base(o.AppName) != o.AppName || o.AppName == "." {
		return "", errors.New("invalid application name")
	}
	return filepath.Join(base, o.AppName), nil
}

func (o DeviceAuthOptions) ServerURL() string {
	var saved []byte
	if dir, err := o.dir(); err == nil {
		saved, _ = os.ReadFile(filepath.Join(dir, "control"))
	}
	return strings.TrimRight(cmp.Or(os.Getenv(cmp.Or(o.URLEnv, "API_URL")), strings.TrimSpace(string(saved)), o.DefaultURL, "http://127.0.0.1:8080"), "/")
}

func serverOrigin(server string) (string, error) {
	server = strings.TrimRight(server, "/")
	u, err := url.Parse(server)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", errors.New("expected HTTP(S) server origin")
	}
	return server, nil
}

func privateWrite(path string, b []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".login-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if closeErr := f.Close(); err != nil {
		return err
	} else if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
func (o DeviceAuthOptions) read(server string) (string, credential, error) {
	dir, err := o.dir()
	if err != nil {
		return "", credential{}, err
	}
	path := filepath.Join(dir, fmt.Sprintf("auth-%x.json", sha256.Sum256([]byte(server))))
	var c credential
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return path, c, nil
	}
	if err != nil {
		return "", c, err
	}
	if !info.Mode().IsRegular() || runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
		return "", c, errors.New("login state must be a private file (0600)")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", c, err
	}
	if json.Unmarshal(b, &c) != nil || c.Pending != nil && c.Pending.URL != server {
		return "", c, errors.New("invalid login state")
	}
	return path, c, nil
}
func (c credential) write(path string) error {
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return privateWrite(path, b)
}

func (o DeviceAuthOptions) post(ctx context.Context, endpoint string, form url.Values, result any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := http.Client{Timeout: 30 * time.Second}
	if o.Client != nil {
		client = *o.Client
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	if json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(result) != nil {
		return res.StatusCode, fmt.Errorf("invalid authorization response (HTTP %d)", res.StatusCode)
	}
	return res.StatusCode, nil
}

// During local development the browser may be served on a separate Vite port.
func validVerificationURI(server, raw string) bool {
	link, err := url.Parse(raw)
	if err != nil || link.User != nil || link.Path == "" {
		return false
	}
	if link.Scheme+"://"+link.Host == server {
		return true
	}
	base, err := url.Parse(server)
	return err == nil && base.Scheme == link.Scheme && base.Hostname() == link.Hostname() && net.ParseIP(base.Hostname()).IsLoopback()
}

func (o DeviceAuthOptions) start(ctx context.Context, server, path string, c *credential) error {
	var reply struct {
		pendingGrant
		ExpiresIn int `json:"expires_in"`
	}
	status, err := o.post(ctx, server+"/oauth/device", nil, &reply)
	if err != nil {
		return err
	}
	if status != 200 || reply.Interval < 0 || reply.ExpiresIn < 0 || !validVerificationURI(server, reply.VerificationURI) || reply.DeviceCode == "" || reply.UserCode == "" || strings.ContainsAny(reply.UserCode, "\r\n\x1b") {
		return errors.New("invalid device authorization response")
	}
	p := reply.pendingGrant
	p.URL = server
	p.Interval = cmp.Or(p.Interval, 5)
	p.ExpiresAt = time.Now().Add(time.Duration(cmp.Or(reply.ExpiresIn, 300)) * time.Second)
	c.Pending = &p
	if err := c.write(path); err != nil {
		return err
	}
	return privateWrite(filepath.Join(filepath.Dir(path), "control"), []byte(server))
}

var errPending = errors.New("authorization_pending")

func (o DeviceAuthOptions) exchange(ctx context.Context, path string, c *credential) (string, error) {
	p := c.Pending
	if p == nil {
		return "", errors.New("no pending login")
	}
	var reply struct {
		Access    string `json:"access_token"`
		Error     string `json:"error"`
		ExpiresIn int    `json:"expires_in"`
	}
	status := 400
	if time.Now().Before(p.ExpiresAt) {
		form := url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:device_code"}, "device_code": {p.DeviceCode}}
		var err error
		status, err = o.post(ctx, p.URL+"/oauth/token", form, &reply)
		if err != nil {
			return "", err
		}
	} else {
		reply.Error = "expired_token"
	}
	// Another command can finish the grant while login --wait is sleeping.
	// Never replace that token, a newer login, or an explicit logout with a
	// late response for this device code.
	_, latest, err := o.read(p.URL)
	if err != nil {
		return "", err
	}
	if latest.Pending == nil || latest.Pending.DeviceCode != p.DeviceCode {
		if latest.Pending == nil {
			if token, err := o.saved(p.URL, latest); err != nil || token != "" {
				return token, err
			}
		}
		return "", errors.New("pending login changed")
	}
	switch reply.Error {
	case "authorization_pending":
		return "", errPending
	case "slow_down":
		p.Interval += 5
		if err := c.write(path); err != nil {
			return "", err
		}
		return "", errPending
	case "expired_token", "access_denied":
		c.Pending = nil
		if err := c.write(path); err != nil {
			return "", err
		}
		return "", errors.New(reply.Error)
	}
	if status != 200 || reply.Access == "" || reply.Error != "" {
		return "", fmt.Errorf("token exchange failed (HTTP %d)", status)
	}
	next := credential{Token: reply.Access}
	if reply.ExpiresIn > 0 {
		next.Expires = time.Now().Add(time.Duration(reply.ExpiresIn) * time.Second)
	}
	if o.Store != nil {
		if err := o.Store.Save(p.URL, reply.Access); err != nil {
			return "", err
		}
		next.Token = ""
	}
	if err := next.write(path); err != nil {
		return "", err
	}
	return reply.Access, nil
}

// Token makes at most one exchange for an unfinished login. Public endpoints
// can still be used when no credentials or pending grant exist.
func (o DeviceAuthOptions) Token(ctx context.Context, server string) (string, error) {
	server, err := serverOrigin(server)
	if err != nil {
		return "", err
	}
	if token := os.Getenv(cmp.Or(o.TokenEnv, "TOKEN")); token != "" {
		return token, nil
	}
	path, c, err := o.read(server)
	if err != nil {
		return "", err
	}
	if token, err := o.saved(server, c); err != nil || token != "" {
		return token, err
	}
	if c.Pending == nil {
		return "", nil
	}
	return o.exchange(ctx, path, &c)
}

func (o DeviceAuthOptions) saved(server string, c credential) (string, error) {
	if !c.Expires.IsZero() && !time.Now().Before(c.Expires) {
		return "", nil
	}
	if o.Store != nil {
		return o.Store.Load(server)
	}
	return c.Token, nil
}

func (o DeviceAuthOptions) AuthProvider(r *http.Request) error {
	if r.URL.User != nil {
		return errors.New("unexpected URL credentials")
	}
	token, err := o.Token(r.Context(), r.URL.Scheme+"://"+r.URL.Host)
	if err != nil {
		return err
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	} else if r.Method != "GET" && r.Method != "HEAD" {
		r.Header.Set("Origin", r.URL.Scheme+"://"+r.URL.Host)
	}
	return nil
}

// MountDeviceAuth returns options for MountOpenAPI. Both command sets share
// the same persistent URL override and per-origin credentials.
func MountDeviceAuth(root *cobra.Command, o DeviceAuthOptions) Options {
	flag := cmp.Or(o.URLFlag, "url")
	base := o.ServerURL()
	current := func(cmd *cobra.Command, args []string) (string, error) {
		server := base
		if f := cmd.Flag(flag); f != nil {
			server = f.Value.String()
		}
		if len(args) > 0 {
			server = args[0]
		}
		return serverOrigin(server)
	}
	login := &cobra.Command{Use: "login [server-url]", Short: "Authorize this device in the browser", Args: cobra.MaximumNArgs(1)}
	start := login.Flags().Bool("start", false, "Print the verification link and exit immediately")
	wait := login.Flags().Bool("wait", false, "Finish a saved device login")
	machine := login.Flags().Bool("json", false, "Print JSON without credentials")
	login.MarkFlagsMutuallyExclusive("start", "wait")
	login.RunE = func(cmd *cobra.Command, args []string) error {
		server, err := current(cmd, args)
		if err != nil {
			return err
		}
		path, c, err := o.read(server)
		if err != nil {
			return err
		}
		out, ctx := cmd.OutOrStdout(), cmd.Context()
		if !*wait {
			if err = o.start(ctx, server, path, &c); err != nil {
				return err
			}
			info := *c.Pending
			info.DeviceCode = ""
			if *machine {
				writer := out
				if !*start {
					writer = cmd.ErrOrStderr()
				}
				err = json.NewEncoder(writer).Encode(info)
			} else {
				_, err = fmt.Fprintf(out, "Authorize in your browser. Check code %s\n%s\n", info.UserCode, info.VerificationURI)
			}
			if err != nil || *start {
				return err
			}
		}
		if c.Pending == nil {
			return errors.New("no pending login")
		}
		for first := true; ; first = false {
			if !*wait || !first {
				delay := min(time.Duration(max(1, c.Pending.Interval))*time.Second, time.Until(c.Pending.ExpiresAt))
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(delay):
				}
			}
			_, err = o.exchange(ctx, path, &c)
			if errors.Is(err, errPending) {
				continue
			}
			if err != nil {
				return err
			}
			if *wait {
				if err := privateWrite(filepath.Join(filepath.Dir(path), "control"), []byte(server)); err != nil {
					return err
				}
			}
			if *machine {
				return json.NewEncoder(out).Encode(map[string]string{"authorized": server})
			}
			_, err = fmt.Fprintln(out, "Authorized", server)
			return err
		}
	}
	logout := &cobra.Command{Use: "logout [server-url]", Short: "Remove local credentials and pending login", Args: cobra.MaximumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		server, err := current(cmd, args)
		if err != nil {
			return err
		}
		path, _, err := o.read(server)
		if err != nil {
			return err
		}
		if o.Store != nil {
			if err = o.Store.Delete(server); err != nil {
				return err
			}
		}
		if err = os.Remove(path); os.IsNotExist(err) {
			return nil
		}
		return err
	}}
	root.AddCommand(login, logout)
	client := o.Client
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	return Options{BaseURL: base, BaseURLFlag: flag, AuthProvider: o.AuthProvider, Client: client}
}

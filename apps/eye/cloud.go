package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type Binding struct {
	Control, ID string
	Demo        bool
}
type Target struct {
	ID, Template, Arch, Digest, URL string
	Version                         int
}

var appID = regexp.MustCompile("^app_[A-Za-z0-9]+$")
var httpClient = &http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func binding() (Binding, error) {
	var b Binding
	raw, e := os.ReadFile(".dayeye/cloud.json")
	if e != nil {
		return b, e
	}
	if json.Unmarshal(raw, &b) != nil || !appID.MatchString(b.ID) {
		return b, errors.New("invalid binding")
	}
	return b, nil
}
func configPath() (string, error) {
	dir, e := os.UserConfigDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(dir, "dayeye", "control"), nil
}
func controlURL() string {
	path, _ := configPath()
	raw, _ := os.ReadFile(path)
	return strings.TrimRight(cmp.Or(os.Getenv("DAYEYE_CLOUD"), strings.TrimSpace(string(raw)), "http://127.0.0.1:9200"), "/")
}
func login(ctx context.Context, host string) error {
	host = strings.TrimRight(host, "/")
	u, e := url.Parse(host)
	if e != nil || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https") {
		return errors.New("expected control URL")
	}
	path, e := configPath()
	if e != nil {
		return e
	}
	req, e := http.NewRequestWithContext(ctx, "POST", host+"/oauth/device", nil)
	if e != nil {
		return e
	}
	res, e := httpClient.Do(req)
	if e != nil {
		return e
	}
	defer res.Body.Close()
	var d struct {
		Device string `json:"device_code"`
		Code   string `json:"user_code"`
		URL    string `json:"verification_uri"`
	}
	if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&d) != nil || d.Device == "" || !strings.HasPrefix(d.URL, host+"/") {
		return errors.New("pilot authorization unavailable")
	}
	fmt.Println("Authorize in your browser. Check code", d.Code)
	fmt.Println(d.URL)
	for range 300 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
		form := url.Values{"device_code": {d.Device}, "grant_type": {"urn:ietf:params:oauth:grant-type:device_code"}}
		poll, e := http.NewRequestWithContext(ctx, "POST", host+"/oauth/token", strings.NewReader(form.Encode()))
		if e != nil {
			return e
		}
		poll.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		res, e := httpClient.Do(poll)
		if e != nil {
			return e
		}
		var token struct {
			Access string `json:"access_token"`
			Error  string `json:"error"`
		}
		e = json.NewDecoder(res.Body).Decode(&token)
		res.Body.Close()
		if token.Error == "authorization_pending" {
			continue
		}
		if e != nil || token.Access == "" {
			return errors.New("authorization expired")
		}
		if e = saveToken(host, token.Access); e != nil {
			return e
		}
		if e = os.MkdirAll(filepath.Dir(path), 0700); e != nil {
			return e
		}
		fmt.Println("Authorized", host)
		return os.WriteFile(path, []byte(host), 0600)
	}
	return errors.New("authorization timed out")
}
func request(ctx context.Context, method, control, path string, body io.Reader, h map[string]string) ([]byte, error) {
	token, e := loadToken(control)
	if e != nil {
		return nil, e
	}
	req, e := http.NewRequestWithContext(ctx, method, control+"/api/apps"+path, body)
	if e != nil {
		return nil, e
	}
	req.Header.Set("Authorization", "Bearer "+token)
	for k, v := range h {
		req.Header.Set(k, v)
	}
	res, e := httpClient.Do(req)
	if e != nil {
		return nil, e
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNoContent && method != "GET" {
		return nil, nil
	}
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("cloud %d: %s", res.StatusCode, http.StatusText(res.StatusCode))
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, 64<<20+1))
	if len(b) > 64<<20 {
		return nil, errors.New("download too large")
	}
	return b, e
}
func bind(dir string, b Binding) error {
	if err := os.MkdirAll(filepath.Join(dir, ".dayeye"), 0700); err != nil {
		return err
	}
	return writeJSON(filepath.Join(dir, ".dayeye/cloud.json"), b)
}
func projectCloud(ctx context.Context, out io.Writer, action, id, dest, template string) error {
	host := controlURL()
	var p Project
	var e error
	if action == "deploy" {
		p, e = project()
		if e != nil {
			return fmt.Errorf("cannot load Dayeye project: %w", e)
		}
		if p.Template == "" {
			return errors.New("expected a Dayeye project with a template in .dayeye/project.json")
		}
		if template != "" && template != p.Template {
			return errors.New("template mismatch")
		}
	}
	b := Binding{Control: host, ID: id}
	explicit := id != "" || template != ""
	if !explicit {
		b, e = binding()
		if action == "deploy" && errors.Is(e, os.ErrNotExist) {
			template = p.Template
		} else if e != nil {
			return fmt.Errorf("check .dayeye/cloud.json or use eye pull or eye deploy: %w", e)
		}
	}
	if template != "" {
		fmt.Fprintf(out, "Creating new Cloud app (%s)...\n", template)
		data, err := request(ctx, "POST", host, "?template="+url.QueryEscape(template), nil, nil)
		if err != nil {
			return err
		}
		var created Target
		if err := json.Unmarshal(data, &created); err != nil {
			return err
		}
		b = Binding{Control: host, ID: created.ID, Demo: template == "crm"}
	}
	if host != b.Control || !appID.MatchString(b.ID) {
		return errors.New("check login and binding")
	}
	// Keep the new ID across build or upload failures so a retry reuses it.
	if !explicit && template != "" {
		if err := bind(".", b); err != nil {
			return fmt.Errorf("created %s but could not save binding: %w", b.ID, err)
		}
	}
	endpoint := "/" + b.ID + "/"
	if action == "logs" {
		data, e := request(ctx, "GET", host, endpoint+"logs", nil, nil)
		if e == nil {
			fmt.Fprint(out, string(data))
		}
		return e
	}
	data, e := request(ctx, "GET", host, endpoint+"info", nil, nil)
	if e != nil {
		return e
	}
	var info Target
	if e = json.Unmarshal(data, &info); e != nil {
		return e
	}
	b.Demo = info.Template == "crm"
	if action == "open" {
		u, err := url.Parse(info.URL)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return errors.New("invalid preview URL")
		}
		fmt.Fprintln(out, info.URL)
		if runtime.GOOS == "darwin" {
			return exec.CommandContext(ctx, "open", info.URL).Run()
		}
		if os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != "" {
			return exec.CommandContext(ctx, "xdg-open", info.URL).Run()
		}
		return nil
	}
	if action == "pull" {
		if info.Version > 1 {
			fmt.Fprintln(out, "Warning: initial template only; deployed custom source is not stored in Cloud. Keep your Git history.")
		}
		dest = filepath.Clean(dest)
		name := filepath.Base(dest)
		if !validName.MatchString(name) {
			return errors.New("choose a lowercase project directory")
		}
		if st, err := os.Lstat(dest); err == nil {
			items, err := os.ReadDir(dest)
			if !st.IsDir() || err != nil || len(items) != 0 {
				return errors.New("destination must be empty")
			}
		}
		src, e := request(ctx, "GET", host, endpoint+"source", nil, nil)
		if e != nil {
			return e
		}
		if fmt.Sprintf("%x", sha256.Sum256(src)) != info.Digest {
			return errors.New("template digest mismatch")
		}
		db, e := request(ctx, "GET", host, endpoint+"snapshot", nil, nil)
		if e != nil {
			return e
		}
		if !bytes.HasPrefix(db, []byte("SQLite format 3\x00")) {
			return errors.New("invalid snapshot")
		}
		if st, e := os.Lstat(dest); e == nil {
			if !st.IsDir() {
				return errors.New("not a directory")
			}
			if e = os.Remove(dest); e != nil {
				return e
			}
		}
		e = unpack(dest, Project{name, info.Template, version, info.Digest}, src, func(dir string) error {
			if e := bind(dir, b); e != nil {
				return e
			}
			if e := os.Mkdir(dir+"/data", 0700); e != nil {
				return e
			}
			return os.WriteFile(dir+"/data/app.sqlite", db, 0600)
		})
		if e == nil {
			fmt.Fprintln(out, "Snapshot and initial source ready:", dest, "→ eye dev")
		}
		return e
	}
	if p.Template != info.Template {
		return errors.New("template mismatch")
	}
	fmt.Fprintln(out, "Deploying", b.ID, "linux/"+info.Arch, "from v"+strconv.Itoa(info.Version), info.URL)
	file, e := build(ctx, "linux", info.Arch)
	if e != nil {
		return e
	}
	data, e = os.ReadFile(file)
	if e != nil {
		return e
	}
	_, e = request(ctx, "POST", host, endpoint+"deploy", bytes.NewReader(data), map[string]string{"X-Version": strconv.Itoa(info.Version), "X-Template": p.Template, "X-Arch": info.Arch, "X-Sha256": fmt.Sprintf("%x", sha256.Sum256(data))})
	if e != nil {
		return e
	}
	if explicit {
		if err := bind(".", b); err != nil {
			return fmt.Errorf("deployed %s but could not save binding: %w", b.ID, err)
		}
	}
	fmt.Fprintln(out, "Published", info.URL)
	return nil
}

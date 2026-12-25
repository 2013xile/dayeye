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
func vault(control, save string) (string, error) {
	key := fmt.Sprintf("dayeye-%x", sha256.Sum256([]byte(control)))
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "linux":
		if save != "" {
			cmd = exec.Command("keyctl", "session", "-", "sh", "-ec", `keyctl link @u @s; exec keyctl padd user "$1" @u`, "eye", key)
			cmd.Stdin = strings.NewReader(save)
		} else {
			id, e := exec.Command("keyctl", "search", "@u", "user", key).Output()
			if e != nil {
				return "", errors.New("run eye login first (Linux needs keyctl)")
			}
			cmd = exec.Command("keyctl", "session", "-", "sh", "-ec", `keyctl link @u @s; exec keyctl pipe "$1"`, "eye", strings.TrimSpace(string(id)))
		}
	case "darwin":
		if save != "" {
			cmd = exec.Command("security", "add-generic-password", "-U", "-s", key, "-a", "eye", "-w", save)
		} else {
			cmd = exec.Command("security", "find-generic-password", "-s", key, "-a", "eye", "-w")
		}
	default:
		return "", errors.New("credential store requires Linux keyctl or macOS Keychain")
	}
	b, e := cmd.Output()
	if e != nil {
		return "", errors.New("system credential store unavailable")
	}
	return strings.TrimSpace(string(b)), nil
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
		res, e := httpClient.PostForm(host+"/oauth/token", url.Values{"device_code": {d.Device}, "grant_type": {"urn:ietf:params:oauth:grant-type:device_code"}})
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
		if _, e = vault(host, token.Access); e != nil {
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
func request(ctx context.Context, control, path string, body io.Reader, h map[string]string) ([]byte, error) {
	token, e := vault(control, "")
	if e != nil {
		return nil, e
	}
	method := "GET"
	if body != nil {
		method = "POST"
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
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("cloud %s: %s", res.Status, http.StatusText(res.StatusCode))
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
func cloudCommand(ctx context.Context, args []string) error {
	path, e := configPath()
	if e != nil {
		return e
	}
	raw, _ := os.ReadFile(path)
	host := cmp.Or(os.Getenv("EYE_CLOUD"), string(raw), "http://127.0.0.1:9200")
	if args[0] == "login" {
		if len(args) == 2 {
			host = args[1]
		}
		return login(ctx, host)
	}
	var b Binding
	var info Target
	switch {
	case args[0] == "pull" && len(args) == 3:
		b = Binding{host, args[1], false}
	case args[0] == "deploy" && len(args) == 3 && args[1] == "--bind":
		b = Binding{host, args[2], false}
	case args[0] == "deploy" && len(args) == 3 && args[1] == "--new":
		p, e := project()
		if e != nil {
			return e
		}
		if p.Template != args[2] {
			return errors.New("template mismatch")
		}
		data, e := request(ctx, host, "?template="+url.QueryEscape(args[2]), bytes.NewReader(nil), nil)
		if e != nil {
			return e
		}
		if e = json.Unmarshal(data, &info); e != nil {
			return e
		}
		b = Binding{host, info.ID, false}
	case args[0] != "pull" && len(args) == 1:
		b, e = binding()
		if e != nil {
			return errors.New("use eye pull, eye deploy --new TEMPLATE or eye deploy --bind APP_ID")
		}
	default:
		return errors.New("eye pull APP_ID ./name | logs | open | deploy [--new TEMPLATE | --bind APP_ID]")
	}
	if host != b.Control || !appID.MatchString(b.ID) {
		return errors.New("check login and binding")
	}
	endpoint := "/" + b.ID + "/"
	if args[0] == "logs" {
		data, e := request(ctx, host, endpoint+"logs", nil, nil)
		if e == nil {
			fmt.Print(string(data))
		}
		return e
	}
	data, e := request(ctx, host, endpoint+"info", nil, nil)
	if e != nil {
		return e
	}
	if e = json.Unmarshal(data, &info); e != nil {
		return e
	}
	b.Demo = info.Template == "crm"
	if args[0] == "open" {
		u, err := url.Parse(info.URL)
		if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return errors.New("invalid preview URL")
		}
		fmt.Println(info.URL)
		if runtime.GOOS == "darwin" {
			return exec.CommandContext(ctx, "open", info.URL).Run()
		}
		if os.Getenv("DISPLAY") != "" || os.Getenv("WAYLAND_DISPLAY") != "" {
			return exec.CommandContext(ctx, "xdg-open", info.URL).Run()
		}
		return nil
	}
	if args[0] == "pull" {
		if info.Version > 1 {
			fmt.Println("Warning: initial template only; deployed custom source is not stored in Cloud. Keep your Git history.")
		}
		dest := filepath.Clean(args[2])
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
		src, e := request(ctx, host, endpoint+"source", nil, nil)
		if e != nil {
			return e
		}
		if fmt.Sprintf("%x", sha256.Sum256(src)) != info.Digest {
			return errors.New("template digest mismatch")
		}
		db, e := request(ctx, host, endpoint+"snapshot", nil, nil)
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
			fmt.Println("Snapshot and initial source ready:", dest, "→ eye dev")
		}
		return e
	}
	p, e := project()
	if e != nil {
		return e
	}
	if p.Template != info.Template {
		return errors.New("template mismatch")
	}
	fmt.Println("Deploying", b.ID, "linux/"+info.Arch, "from v"+strconv.Itoa(info.Version), info.URL)
	file, e := build(ctx, "linux", info.Arch)
	if e != nil {
		return e
	}
	data, e = os.ReadFile(file)
	if e != nil {
		return e
	}
	_, e = request(ctx, host, endpoint+"deploy", bytes.NewReader(data), map[string]string{"X-Version": strconv.Itoa(info.Version), "X-Template": p.Template, "X-Arch": info.Arch, "X-Sha256": fmt.Sprintf("%x", sha256.Sum256(data))})
	if e != nil {
		return e
	}
	fmt.Println("Published", info.URL)
	return bind(".", b)
}

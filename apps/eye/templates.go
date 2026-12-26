package main

import (
	"cmp"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const releaseURL = "https://github.com/2013xile/dayeye/releases/download/v" + version
const maxArchive = 16 << 20

func source(ctx context.Context, name, from string) ([]byte, error) {
	if name != "default" && name != "crm" {
		return nil, errors.New("unknown template")
	}
	if from != "" {
		return readTemplateFile(from, maxArchive)
	}
	base := strings.TrimRight(cmp.Or(os.Getenv("DAYEYE_TEMPLATE_URL"), releaseURL), "/")
	u, err := url.Parse(base)
	if err != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
		!(u.Scheme == "file" && u.Host == "" && filepath.IsAbs(u.Path) || (u.Scheme == "http" || u.Scheme == "https") && u.Host != "") {
		return nil, errors.New("expected an HTTP(S) or absolute file URL in DAYEYE_TEMPLATE_URL")
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	file := name + ".zip"
	path := filepath.Join(cache, "dayeye", "templates", "v"+version, file)
	// Never reuse a mirror's checksum for a different release source.
	stamp := func(data []byte) string {
		return fmt.Sprintf("%x %x\n", sha256.Sum256([]byte(base)), sha256.Sum256(data))
	}
	if saved, err := readTemplateFile(path+".sha256", 256); err == nil {
		if b, err := readTemplateFile(path, maxArchive); err == nil && string(saved) == stamp(b) {
			return b, nil
		}
	}
	sums, err := fetch(ctx, u, "SHA256SUMS", 1<<20)
	if err != nil {
		return nil, err
	}
	want, err := checksum(sums, file)
	if err != nil {
		return nil, err
	}
	b, err := fetch(ctx, u, file, maxArchive)
	if err != nil {
		return nil, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(b)) != want {
		return nil, fmt.Errorf("SHA-256 mismatch for %s", file)
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	if err = saveCache(path, b); err != nil {
		return nil, err
	}
	if err = saveCache(path+".sha256", []byte(stamp(b))); err != nil {
		return nil, err
	}
	return b, nil
}

var sumLine = regexp.MustCompile(`^([0-9a-fA-F]{64}) [ *](.+)$`)

func checksum(sums []byte, file string) (string, error) {
	var want string
	for line := range strings.Lines(string(sums)) {
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			continue
		}
		m := sumLine.FindStringSubmatch(line)
		if m == nil {
			return "", errors.New("invalid SHA256SUMS")
		}
		if m[2] == file {
			if want != "" {
				return "", fmt.Errorf("duplicate SHA256SUMS entry for %s", file)
			}
			want = strings.ToLower(m[1])
		}
	}
	if want == "" {
		return "", fmt.Errorf("missing SHA256SUMS entry for %s", file)
	}
	return want, nil
}

func fetch(ctx context.Context, base *url.URL, file string, limit int64) ([]byte, error) {
	u := base.JoinPath(file)
	if u.Scheme == "file" {
		return readTemplateFile(u.Path, limit)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	// GitHub release assets redirect to object storage. Never send Cloud credentials.
	client := http.Client{Timeout: time.Minute}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch %s: %s", file, res.Status)
	}
	return readLimited(res.Body, limit)
}

func readTemplateFile(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readLimited(f, limit)
}

func readLimited(r io.Reader, limit int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if int64(len(b)) > limit {
		return nil, errors.New("template release file too large")
	}
	return b, err
}

func saveCache(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".download-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if closeErr := f.Close(); err != nil {
		return err
	} else if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

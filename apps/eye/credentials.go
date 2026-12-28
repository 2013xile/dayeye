package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/2013xile/dayeye/core/cli"
	"github.com/zalando/go-keyring"
)

var errNoToken = errors.New("run eye login first or set DAYEYE_TOKEN")

func service(control string) string { return fmt.Sprintf("dayeye-%x", sha256.Sum256([]byte(control))) }

func credentials() (string, map[string]string, error) {
	control, err := configPath()
	if err != nil {
		return "", nil, err
	}
	path := filepath.Join(filepath.Dir(control), "credentials.json")
	tokens := map[string]string{}
	st, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return path, tokens, nil
	}
	if err != nil {
		return "", nil, err
	}
	if !st.Mode().IsRegular() || runtime.GOOS != "windows" && st.Mode().Perm()&0077 != 0 {
		return "", nil, errors.New("credentials.json must be a private file (0600)")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", nil, err
	}
	if json.Unmarshal(b, &tokens) != nil || tokens == nil {
		return "", nil, errors.New("invalid credentials.json")
	}
	return path, tokens, nil
}

type eyeStore struct{}

func eyeAuth() cli.DeviceAuthOptions {
	return cli.DeviceAuthOptions{AppName: "dayeye", DefaultURL: "http://127.0.0.1:9200", URLEnv: "DAYEYE_CLOUD", TokenEnv: "DAYEYE_TOKEN", URLFlag: "control", Client: httpClient, Store: eyeStore{}}
}

func requireToken(ctx context.Context, control string) (string, error) {
	token, err := eyeAuth().Token(ctx, control)
	if err == nil && token == "" {
		err = errNoToken
	}
	return token, err
}

func (eyeStore) Load(control string) (string, error) {
	if token, err := keyring.Get(service(control), "eye"); err == nil && token != "" {
		return token, nil
	}
	_, tokens, err := credentials()
	if err != nil {
		return "", err
	}
	return tokens[control], nil
}

func (eyeStore) Save(control, token string) error {
	if keyring.Set(service(control), "eye", token) == nil {
		token = ""
	}
	return updateFallback(control, token)
}

func (eyeStore) Delete(control string) error {
	err := keyring.Delete(service(control), "eye")
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		if token, _ := keyring.Get(service(control), "eye"); token != "" {
			return err
		}
	}
	return updateFallback(control, "")
}

func updateFallback(control, token string) error {
	path, tokens, err := credentials()
	if err != nil {
		return err
	}
	if token == "" {
		if _, ok := tokens[control]; !ok {
			return nil
		}
		delete(tokens, control)
	} else {
		tokens[control] = token
	}
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".credentials-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = json.NewEncoder(tmp).Encode(tokens)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp.Name(), path)
}

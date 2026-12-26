package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/zalando/go-keyring"
)

var errNoToken = errors.New("run eye login first or set DAYEYE_TOKEN")

// Keep the existing macOS service and account names.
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

func loadToken(control string) (string, error) {
	if token := os.Getenv("DAYEYE_TOKEN"); token != "" {
		return token, nil
	}
	if token, err := keyring.Get(service(control), "eye"); err == nil && token != "" {
		return token, nil
	}
	_, tokens, err := credentials()
	if err != nil {
		return "", err
	}
	if tokens[control] == "" {
		return "", errNoToken
	}
	return tokens[control], nil
}

func saveToken(control, token string) error {
	stored := keyring.Set(service(control), "eye", token) == nil
	path, tokens, err := credentials()
	if err != nil {
		return err
	}
	if stored {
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

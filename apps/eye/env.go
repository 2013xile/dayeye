package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"text/tabwriter"
	"unicode/utf8"

	"github.com/spf13/cobra"
)

func envCommand() *cobra.Command {
	env := &cobra.Command{Use: "env", Short: "Manage Cloud environment variables for the bound app"}
	list := &cobra.Command{Use: "list", Aliases: []string{"ls"}, Short: "List names and update times", Args: cobra.NoArgs}
	asJSON := list.Flags().Bool("json", false, "Print a JSON array")
	list.RunE = func(cmd *cobra.Command, _ []string) error {
		b, err := envBinding()
		if err != nil {
			return err
		}
		data, err := request(cmd.Context(), "GET", b.Control, "/"+b.ID+"/secrets", nil, nil)
		if err != nil {
			return err
		}
		// Only expose metadata, even if Cloud adds fields to the response.
		var keys []struct {
			Key       string `json:"key"`
			UpdatedAt string `json:"updatedAt"`
		}
		if json.Unmarshal(data, &keys) != nil || keys == nil {
			return errors.New("invalid Cloud environment listing")
		}
		if *asJSON {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(keys)
		}
		w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "KEY\tUPDATED AT")
		for _, k := range keys {
			fmt.Fprintf(w, "%s\t%s\n", k.Key, k.UpdatedAt)
		}
		return w.Flush()
	}

	set := &cobra.Command{Use: "set [KEY=VALUE ...]", Short: "Save variables together and restart a running app once"}
	file := set.Flags().String("from-file", "", "Read .env entries from a file or - for stdin")
	set.SetFlagErrorFunc(func(*cobra.Command, error) error {
		return errors.New("usage: eye env set [KEY=VALUE ...] [--from-file PATH]")
	})
	set.RunE = func(cmd *cobra.Command, args []string) error {
		b, err := envBinding()
		if err != nil {
			return err
		}
		var input io.Reader
		if *file == "-" {
			input = cmd.InOrStdin()
		} else if cmd.Flags().Changed("from-file") {
			f, err := os.Open(*file)
			if err != nil {
				return errors.New("cannot open --from-file input, check the path and permissions")
			}
			defer f.Close()
			input = f
		}
		variables, err := parseEnv(args, input)
		if err != nil {
			return err
		}
		body, err := json.Marshal(map[string][]envVariable{"variables": variables})
		if err != nil {
			return err
		}
		_, err = request(cmd.Context(), "POST", b.Control, "/"+b.ID+"/secrets", bytes.NewReader(body), map[string]string{"Content-Type": "application/json"})
		if err != nil {
			return err
		}
		for _, v := range variables {
			fmt.Fprintln(cmd.OutOrStdout(), "Updated", v.Key)
		}
		return nil
	}

	unset := &cobra.Command{Use: "unset KEY [KEY ...]", Aliases: []string{"rm"}, Short: "Remove Cloud environment variables", Args: cobra.MinimumNArgs(1)}
	unset.RunE = func(cmd *cobra.Command, keys []string) error {
		b, err := envBinding()
		if err != nil {
			return err
		}
		// Cloud permits removal of old keys that are now reserved.
		seen := make(map[string]bool)
		for _, key := range keys {
			if !envName.MatchString(key) {
				return fmt.Errorf("expected a key matching %s", envName)
			}
			if seen[key] {
				return fmt.Errorf("duplicate key %s", key)
			}
			seen[key] = true
		}
		for _, key := range keys {
			if _, err := request(cmd.Context(), "DELETE", b.Control, "/"+b.ID+"/secrets/"+key, nil, nil); err != nil {
				return fmt.Errorf("remove %s: %w", key, err)
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Removed", key)
		}
		return nil
	}
	env.AddCommand(list, set, unset)
	return env
}

func envBinding() (Binding, error) {
	b, err := binding()
	if err != nil || b.Control != controlURL() {
		return Binding{}, errors.New("check login and project binding (.dayeye/cloud.json) with eye pull or eye deploy")
	}
	return b, nil
}

type envVariable struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

var envName = regexp.MustCompile("^[A-Z_][A-Z0-9_]{0,63}$")

// Match Cloud's reserved names and the shared environment editor.
func reservedEnvName(key string) bool {
	switch key {
	case "SOCKET", "DATA_DIR", "ORIGIN", "DEMO_MODE", "ADDR", "CONFIG", "LOG_FORMAT",
		"PATH", "HTTP_PROXY", "HTTPS_PROXY", "NO_PROXY", "ALL_PROXY", "GODEBUG",
		"SSL_CERT_FILE", "SSL_CERT_DIR", "DATABASE_URL", "RES_OPTIONS", "HOSTALIASES":
		return true
	}
	return strings.HasPrefix(key, "DAYEYE_") || strings.HasPrefix(key, "LD_")
}

// A hash inside quotes or attached to an unquoted word is part of the value.
func envFileValue(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if strings.HasPrefix(value, "'") || strings.HasPrefix(value, `"`) {
		end := strings.LastIndexByte(value, value[0])
		if end == 0 {
			return "", errors.New("unmatched quote")
		}
		if rest := strings.TrimSpace(value[end+1:]); rest != "" && !strings.HasPrefix(rest, "#") {
			return "", errors.New("unexpected text after closing quote")
		}
		return value[1:end], nil
	}
	for i, c := range value {
		if c == '#' && i > 0 && (value[i-1] == ' ' || value[i-1] == '\t') {
			return strings.TrimSpace(value[:i]), nil
		}
	}
	return value, nil
}

func parseEnv(args []string, input io.Reader) ([]envVariable, error) {
	var variables []envVariable
	seen := make(map[string]bool)
	add := func(pair string, fromFile bool) error {
		key, value, ok := strings.Cut(pair, "=")
		if !ok {
			return errors.New("expected KEY=VALUE")
		}
		if fromFile {
			key = strings.TrimSpace(key)
			var err error
			value, err = envFileValue(value)
			if err != nil {
				return err
			}
		}
		if !envName.MatchString(key) {
			return fmt.Errorf("expected a key matching %s", envName)
		}
		if reservedEnvName(key) {
			return fmt.Errorf("%s is reserved by Cloud", key)
		}
		if seen[key] {
			return fmt.Errorf("duplicate key %s", key)
		}
		if value == "" || !utf8.ValidString(value) || utf8.RuneCountInString(value) > 8192 || strings.ContainsAny(value, "\r\n\x00") {
			return fmt.Errorf("%s requires a single-line value of 1–8192 characters without NUL", key)
		}
		seen[key] = true
		variables = append(variables, envVariable{key, value})
		return nil
	}
	for i, arg := range args {
		if err := add(arg, false); err != nil {
			return nil, fmt.Errorf("argument %d: %w", i+1, err)
		}
	}
	if input != nil {
		scanner := bufio.NewScanner(input)
		for line := 1; scanner.Scan(); line++ {
			text := strings.TrimSpace(scanner.Text())
			if text == "" || strings.HasPrefix(text, "#") {
				continue
			}
			if strings.HasPrefix(text, "export ") || strings.HasPrefix(text, "export\t") {
				text = strings.TrimSpace(text[len("export"):])
			}
			if err := add(text, true); err != nil {
				return nil, fmt.Errorf("line %d: %w", line, err)
			}
		}
		if err := scanner.Err(); err != nil {
			return nil, fmt.Errorf("read --from-file: %w", err)
		}
	}
	if len(variables) == 0 {
		return nil, errors.New("provide KEY=VALUE or --from-file with at least one variable")
	}
	return variables, nil
}

package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
)

func (o *Options) send(cmd *cobra.Command, method, path string, query url.Values, headers map[string]string, payload []byte, pretty bool) error {
	endpoint := strings.TrimRight(o.BaseURL, "/") + path
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(cmd.Context(), method, endpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if o.AuthProvider != nil {
		if err := o.AuthProvider(req); err != nil {
			return err
		}
	}
	client := o.Client
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
		return responseError(res.Status, data)
	}
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return nil
	}
	out := cmd.OutOrStdout()
	if !json.Valid(data) {
		if pretty {
			return fmt.Errorf("HTTP %s: expected a JSON response", res.Status)
		}
		_, err = fmt.Fprintln(out, string(data))
		return err
	}
	if pretty {
		var buf bytes.Buffer
		if err := json.Indent(&buf, data, "", "  "); err != nil {
			return err
		}
		_, err = fmt.Fprintln(out, buf.String())
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var value any
	if err := dec.Decode(&value); err != nil {
		return err
	}
	return human(out, value)
}

func responseError(status string, b []byte) error {
	var obj map[string]any
	if json.Unmarshal(b, &obj) == nil {
		for _, key := range []string{"detail", "message", "error", "title"} {
			if msg, ok := obj[key].(string); ok && msg != "" {
				return fmt.Errorf("HTTP %s: %s", status, msg)
			}
		}
	}
	if len(b) == 0 {
		return fmt.Errorf("HTTP %s", status)
	}
	return fmt.Errorf("HTTP %s: %s", status, bytes.TrimSpace(b))
}

var cleanCell = strings.NewReplacer("\t", " ", "\r", " ", "\n", " ")

func cell(value any) string {
	if s, ok := value.(string); ok {
		return cleanCell.Replace(s)
	}
	b, _ := json.Marshal(value)
	return string(b)
}

func human(out io.Writer, value any) error {
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	switch v := value.(type) {
	case map[string]any:
		for _, key := range slices.Sorted(maps.Keys(v)) {
			if items, ok := v[key].([]any); ok && len(v) == 1 {
				return human(out, items)
			}
			fmt.Fprintf(w, "%s:\t%s\n", key, cell(v[key]))
		}
	case []any:
		if len(v) == 0 {
			fmt.Fprintln(w, "(empty)")
		}
		keys := map[string]bool{}
		for _, item := range v {
			row, ok := item.(map[string]any)
			if !ok {
				keys = nil
				break
			}
			for key := range row {
				keys[key] = true
			}
		}
		columns := slices.Sorted(maps.Keys(keys))
		if len(columns) > 8 {
			// A wide record is easier to scan vertically on a terminal.
			for i, item := range v {
				if i > 0 {
					if _, err := fmt.Fprintln(out); err != nil {
						return err
					}
				}
				if err := human(out, item); err != nil {
					return err
				}
			}
			return nil
		}
		if len(columns) > 0 {
			fmt.Fprintln(w, strings.Join(columns, "\t"))
		}
		for _, item := range v {
			if len(columns) == 0 {
				fmt.Fprintln(w, cell(item))
				continue
			}
			row := item.(map[string]any)
			cells := make([]string, len(columns))
			for i, key := range columns {
				if val, ok := row[key]; ok {
					cells[i] = cell(val)
				}
			}
			fmt.Fprintln(w, strings.Join(cells, "\t"))
		}
	default:
		fmt.Fprintln(w, cell(value))
	}
	return w.Flush()
}

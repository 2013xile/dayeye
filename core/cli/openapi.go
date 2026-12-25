// Package cli maps OpenAPI 3.1 JSON operations to Cobra commands.
package cli

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

// AuthProvider may set headers or cookies immediately before sending a request.
// The command context is available via req.Context().
type AuthProvider func(req *http.Request) error

type Options struct {
	BaseURL string
	// BaseURLFlag optionally exposes a persistent URL override on the parent.
	BaseURLFlag  string
	AuthProvider AuthProvider
	Client       *http.Client
}

type document struct {
	OpenAPI    string
	Paths      map[string]map[string]json.RawMessage
	Tags       []struct{ Name, Description string }
	Components struct{ Schemas map[string]schema }
}
type schema struct {
	Ref         string `json:"$ref"`
	Type        any
	Description string
	Enum        []any
	Properties  map[string]schema
	Required    []string
	ReadOnly    bool
}
type parameter struct {
	In, Name, Description string
	Required              bool
	Schema                schema
}
type operation struct {
	OperationID, Summary, Description string
	Tags                              []string
	Parameters                        []parameter
	RequestBody                       *struct {
		Required bool
		Content  map[string]struct{ Schema schema }
	}
}

func (d *document) resolve(s schema) (schema, error) {
	const prefix = "#/components/schemas/"
	seen := map[string]bool{}
	for s.Ref != "" {
		key, ok := strings.CutPrefix(s.Ref, prefix)
		next, exists := d.Components.Schemas[key]
		if !ok || !exists || seen[key] {
			return schema{}, fmt.Errorf("unresolved schema %q", s.Ref)
		}
		seen[key] = true
		s = next
	}
	return s, nil
}

var (
	wordBreak   = regexp.MustCompile(`([a-z0-9])([A-Z])`)
	separator   = regexp.MustCompile(`[^a-zA-Z0-9]+`)
	placeholder = regexp.MustCompile(`\{([^{}]+)\}`)
)

func kebab(name string) string {
	name = wordBreak.ReplaceAllString(name, "${1}-${2}")
	return strings.Trim(strings.ToLower(separator.ReplaceAllString(name, "-")), "-")
}

func operationName(group, id string) string {
	name := kebab(id)
	for _, noun := range []string{group, strings.TrimSuffix(group, "s")} {
		if rest, ok := strings.CutPrefix(name, noun+"-"); ok {
			return rest
		}
		if rest, ok := strings.CutSuffix(name, "-"+noun); ok {
			return rest
		}
	}
	return name
}

// MountOpenAPI groups operations by their first tag. All validation and tree
// construction happens before attaching commands to parent.
func MountOpenAPI(parent *cobra.Command, specJSON []byte, opts Options) error {
	var d document
	if err := json.Unmarshal(specJSON, &d); err != nil {
		return err
	}
	if !strings.HasPrefix(d.OpenAPI, "3.1.") || len(d.Paths) == 0 {
		return fmt.Errorf("expected OpenAPI 3.1 with paths")
	}
	groups := map[string]*cobra.Command{}
	existing := map[string]bool{}
	for _, c := range parent.Commands() {
		existing[c.Name()] = true
	}

	for _, path := range slices.Sorted(maps.Keys(d.Paths)) {
		item := d.Paths[path]
		var params []parameter
		if raw := item["parameters"]; raw != nil {
			if err := json.Unmarshal(raw, &params); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
		}
		for _, method := range []string{"get", "post", "put", "patch", "delete", "head", "options", "trace"} {
			raw := item[method]
			if raw == nil {
				continue
			}
			var op operation
			if err := json.Unmarshal(raw, &op); err != nil {
				return fmt.Errorf("%s %s: %w", method, path, err)
			}
			tag := "default"
			if len(op.Tags) > 0 {
				tag = op.Tags[0]
			}
			group := kebab(tag)
			name := operationName(group, cmp.Or(op.OperationID, method+"-"+path))
			if name == "" || group == "" || !strings.HasPrefix(path, "/") {
				return fmt.Errorf("invalid operation %s %s", method, path)
			}
			if existing[group] {
				return fmt.Errorf("group %q already exists", group)
			}
			if groups[group] == nil {
				g := &cobra.Command{Use: group, Short: tag + " operations"}
				for _, t := range d.Tags {
					if t.Name == tag && t.Description != "" {
						g.Short = t.Description
					}
				}
				groups[group] = g
			}
			g := groups[group]
			for _, other := range g.Commands() {
				if other.Name() == name {
					return fmt.Errorf("duplicate command %s %s", group, name)
				}
			}
			op.Parameters = slices.Concat(params, op.Parameters)
			cmd, err := d.command(&opts, strings.ToUpper(method), path, name, op)
			if err != nil {
				return fmt.Errorf("%s %s: %w", group, name, err)
			}
			g.AddCommand(cmd)
		}
	}
	if len(groups) == 0 {
		return fmt.Errorf("no HTTP operations")
	}
	if opts.BaseURLFlag != "" {
		if parent.PersistentFlags().Lookup(opts.BaseURLFlag) != nil {
			return fmt.Errorf("duplicate flag --%s", opts.BaseURLFlag)
		}
		parent.PersistentFlags().StringVar(&opts.BaseURL, opts.BaseURLFlag, opts.BaseURL, "API base URL")
	}
	for _, key := range slices.Sorted(maps.Keys(groups)) {
		parent.AddCommand(groups[key])
	}
	return nil
}

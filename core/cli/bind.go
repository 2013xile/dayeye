package cli

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

func (s schema) kind() string {
	switch typ := s.Type.(type) {
	case string:
		return typ
	case []any:
		for _, v := range typ {
			if name, ok := v.(string); ok && name != "null" {
				return name
			}
		}
	}
	if s.Properties != nil {
		return "object"
	}
	return "string"
}

func (s schema) choices() []string {
	var choices []string
	for _, v := range s.Enum {
		choices = append(choices, fmt.Sprint(v))
	}
	return choices
}

func (s schema) validate(name, value string) error {
	if choices := s.choices(); len(choices) > 0 && !slices.Contains(choices, value) {
		return fmt.Errorf("%s must be one of %s", name, strings.Join(choices, ", "))
	}
	return nil
}

type field struct {
	parameter
	flag  string
	value func() any
}

func bind(cmd *cobra.Command, p parameter) (field, error) {
	flags := cmd.Flags()
	key := kebab(p.Name)
	if key == "" {
		return field{}, fmt.Errorf("invalid field %q", p.Name)
	}
	if flags.Lookup(key) != nil || key == "help" {
		key = p.In + "-" + key
	}
	if flags.Lookup(key) != nil {
		return field{}, fmt.Errorf("duplicate flag --%s", key)
	}
	help := cmp.Or(p.Description, p.Schema.Description, p.Name)
	if choices := p.Schema.choices(); len(choices) > 0 {
		help += " (" + strings.Join(choices, " | ") + ")"
	}
	if p.Required {
		help += " (required)"
	}
	f := field{parameter: p, flag: key}
	switch p.Schema.kind() {
	case "integer":
		v := flags.Int64(key, 0, help)
		f.value = func() any { return *v }
	case "boolean":
		v := flags.Bool(key, false, help)
		f.value = func() any { return *v }
	case "number":
		v := flags.Float64(key, 0, help)
		f.value = func() any { return *v }
	default:
		v := flags.String(key, "", help)
		f.value = func() any { return *v }
	}
	return f, nil
}

func (d *document) command(opts *Options, method, path, name string, op operation) (*cobra.Command, error) {
	cmd := &cobra.Command{Use: name, Short: cmp.Or(op.Summary, method+" "+path), Long: op.Description}
	flags := cmd.Flags()
	pretty := flags.Bool("json", false, "Print the response as formatted JSON")
	var raw, file string
	if op.RequestBody != nil {
		flags.StringVar(&raw, "body", "", "JSON request body")
		flags.StringVar(&file, "body-file", "", "Read JSON from a file or - for stdin")
		cmd.MarkFlagsMutuallyExclusive("body", "body-file")
	}

	params := map[string]parameter{}
	for _, p := range op.Parameters {
		s, err := d.resolve(p.Schema)
		if err != nil {
			return nil, err
		}
		p.Schema = s
		params[p.In+":"+p.Name] = p
	}
	slots := placeholder.FindAllStringSubmatch(path, -1)
	for _, slot := range slots {
		cmd.Use += " <" + slot[1] + ">"
		if choices := params["path:"+slot[1]].Schema.choices(); len(choices) > 0 {
			cmd.Long = cmp.Or(cmd.Long, cmd.Short) + "\n\n" + slot[1] + ": " + strings.Join(choices, ", ")
		}
	}
	cmd.Args = cobra.ExactArgs(len(slots))
	var fields []field
	for _, key := range slices.Sorted(maps.Keys(params)) {
		p := params[key]
		if p.In != "query" && p.In != "header" {
			continue
		}
		f, err := bind(cmd, p)
		if err != nil {
			return nil, err
		}
		fields = append(fields, f)
	}
	bodySchema, bodyFields, err := d.bindBody(cmd, op)
	if err != nil {
		return nil, err
	}
	fields = append(fields, bodyFields...)

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		route, err := expandPath(path, slots, params, args)
		if err != nil {
			return err
		}
		override := flags.Changed("body") || flags.Changed("body-file")
		query := url.Values{}
		headers := map[string]string{}
		obj := map[string]any{}
		for _, f := range fields {
			if override && f.In == "body" {
				continue
			}
			if !flags.Changed(f.flag) {
				if f.Required && (f.In != "body" || op.RequestBody.Required) {
					return fmt.Errorf("required flag --%s is missing", f.flag)
				}
				continue
			}
			v := f.value()
			str := fmt.Sprint(v)
			if err := f.Schema.validate("--"+f.flag, str); err != nil {
				return err
			}
			switch f.In {
			case "query":
				query.Set(f.Name, str)
			case "header":
				headers[f.Name] = str
			case "body":
				obj[f.Name] = v
			}
		}
		var payload []byte
		if override {
			payload, err = bodySchema.readBody(cmd, raw, file)
		} else if op.RequestBody != nil && (len(obj) > 0 || op.RequestBody.Required) {
			for _, key := range bodySchema.Required {
				if _, ok := obj[key]; !ok && !bodySchema.Properties[key].ReadOnly {
					return fmt.Errorf("provide %s with --body or --body-file", key)
				}
			}
			if bodySchema.kind() != "object" {
				return fmt.Errorf("provide --body or --body-file")
			}
			payload, err = json.Marshal(obj)
		}
		if err != nil {
			return err
		}
		return opts.send(cmd, method, route, query, headers, payload, *pretty)
	}
	return cmd, nil
}

func (d *document) bindBody(cmd *cobra.Command, op operation) (schema, []field, error) {
	var fields []field
	var bodySchema schema
	if op.RequestBody != nil {
		var err error
		bodySchema, err = d.resolve(op.RequestBody.Content["application/json"].Schema)
		if err != nil {
			return schema{}, nil, err
		}
		bodySchema.Properties = maps.Clone(bodySchema.Properties)
		for _, key := range slices.Sorted(maps.Keys(bodySchema.Properties)) {
			s, err := d.resolve(bodySchema.Properties[key])
			if err != nil {
				return schema{}, nil, err
			}
			bodySchema.Properties[key] = s
			if s.ReadOnly || s.kind() == "object" || s.kind() == "array" {
				continue
			}
			f, err := bind(cmd, parameter{In: "body", Name: key, Required: slices.Contains(bodySchema.Required, key), Schema: s})
			if err != nil {
				return schema{}, nil, err
			}
			fields = append(fields, f)
		}
	}

	return bodySchema, fields, nil
}

func expandPath(path string, slots [][]string, params map[string]parameter, args []string) (string, error) {
	route := path
	for i, slot := range slots {
		value := args[i]
		if value == "" || value == "." || value == ".." {
			return "", fmt.Errorf("invalid path argument %s", slot[1])
		}
		s := params["path:"+slot[1]].Schema
		if err := s.validate(slot[1], value); err != nil {
			return "", err
		}
		if s.kind() == "integer" {
			if _, err := strconv.ParseInt(value, 10, 64); err != nil {
				return "", fmt.Errorf("%s must be an integer", slot[1])
			}
		}
		route = strings.Replace(route, slot[0], url.PathEscape(value), 1)
	}
	return route, nil
}

func (s schema) readBody(cmd *cobra.Command, raw, file string) ([]byte, error) {
	b := []byte(raw)
	var err error
	if file == "-" {
		b, err = io.ReadAll(cmd.InOrStdin())
	} else if file != "" {
		b, err = os.ReadFile(file)
	}
	if err != nil {
		return nil, err
	}
	if !json.Valid(b) {
		return nil, fmt.Errorf("invalid JSON request body")
	}
	if s.kind() == "object" {
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(b, &obj); err != nil || obj == nil {
			return nil, fmt.Errorf("expected JSON object")
		}
		for _, name := range s.Required {
			if obj[name] == nil && !s.Properties[name].ReadOnly {
				return nil, fmt.Errorf("missing required field %s", name)
			}
		}
		for name, property := range s.Properties {
			if raw, ok := obj[name]; ok && len(property.Enum) > 0 {
				var value any
				if err := json.Unmarshal(raw, &value); err != nil {
					return nil, err
				}
				if err := property.validate(name, fmt.Sprint(value)); err != nil {
					return nil, err
				}
			}
		}
	}
	return b, nil
}

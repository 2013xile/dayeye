// Package config loads typed configuration without changing the process environment.
package config

import (
	"encoding"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/joho/godotenv"
	"github.com/knadh/koanf/parsers/toml"
	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/rawbytes"
	"github.com/knadh/koanf/v2"
)

// Parser and decoder errors may quote the entire input, including secrets.
// Keep the cause for errors.Is/As but expose only the source or field in logs.
type inputError struct {
	source string
	cause  error
}

func (e *inputError) Error() string { return "invalid configuration in " + e.source }
func (e *inputError) Unwrap() error { return e.cause }

type Options struct {
	// EmbeddedTOML holds optional TOML defaults embedded in the binary.
	// It overrides struct defaults before File, EnvFile, process environment
	// variables and finally Overrides are applied.
	EmbeddedTOML []byte
	File         string
	EnvFile      string
	Prefix       string
	// Strict requires File to exist when specified and rejects unknown keys.
	Strict bool
	// Overrides are explicit final values (for example, command-line flags).
	Overrides map[string]any
	// Normalize converts application-specific values before typed decoding.
	Normalize func(key string, value any) (any, error)
}

// Load overlays optional files and process variables on a defaults struct.
// Use koanf tags for key names. Nested keys such as db.port map to DB_PORT.
func Load[T any](defaults T, opts Options) (T, error) {
	var zero T
	typ := reflect.TypeFor[T]()
	if typ.Kind() != reflect.Struct {
		return zero, errors.New("config: expected struct defaults")
	}
	k := koanf.New(".")
	if len(opts.EmbeddedTOML) > 0 {
		if err := k.Load(rawbytes.Provider(opts.EmbeddedTOML), toml.Parser()); err != nil {
			return zero, &inputError{"embedded TOML", err}
		}
	}
	if opts.File != "" {
		raw, err := os.ReadFile(opts.File)
		if err == nil {
			var p koanf.Parser
			switch strings.ToLower(filepath.Ext(opts.File)) {
			case ".yml", ".yaml":
				p = yaml.Parser()
			case ".toml":
				p = toml.Parser()
			default:
				return zero, fmt.Errorf("unsupported config file %q", opts.File)
			}
			if err = k.Load(rawbytes.Provider(raw), p); err != nil {
				return zero, &inputError{opts.File, err}
			}
		} else if opts.Strict || !errors.Is(err, os.ErrNotExist) {
			return zero, err
		}
	}
	var env map[string]string
	if opts.EnvFile != "" {
		var err error
		env, err = godotenv.Read(opts.EnvFile)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			if _, ok := err.(*os.PathError); ok {
				return zero, err
			}
			return zero, &inputError{opts.EnvFile, err}
		}
	}
	keys := make(map[string]string)
	envKeys(typ, "", keys, make(map[reflect.Type]bool))
	for name, key := range keys {
		value, ok := os.LookupEnv(opts.Prefix + name)
		if !ok {
			value, ok = env[opts.Prefix+name]
		}
		if ok {
			if err := k.Set(key, value); err != nil {
				return zero, err
			}
		}
	}
	for key, value := range opts.Overrides {
		if err := k.Set(key, value); err != nil {
			return zero, err
		}
	}
	if opts.Strict || opts.Normalize != nil {
		known := make(map[string]bool, len(keys))
		for _, key := range keys {
			known[key] = true
		}
		for _, key := range k.Keys() {
			if opts.Strict && !known[key] {
				return zero, fmt.Errorf("unknown configuration key %q", key)
			}
			if opts.Normalize != nil {
				value, err := opts.Normalize(key, k.Get(key))
				if err != nil {
					return zero, err
				}
				if err = k.Set(key, value); err != nil {
					return zero, err
				}
			}
		}
	}
	if err := k.Unmarshal("", &defaults); err != nil {
		source := "typed settings"
		var field interface{ Name() string }
		if errors.As(err, &field) && field.Name() != "" {
			source = field.Name()
		}
		return zero, &inputError{source, err}
	}
	if v, ok := any(&defaults).(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			return zero, fmt.Errorf("validate config: %w", err)
		}
	}
	return defaults, nil
}

// Use the field tree to distinguish nested paths from keys with underscores.
func envKeys(t reflect.Type, prefix string, keys map[string]string, visiting map[reflect.Type]bool) {
	if visiting[t] {
		return
	}
	visiting[t] = true
	defer delete(visiting, t)
	for f := range t.Fields() {
		tag, options, _ := strings.Cut(f.Tag.Get("koanf"), ",")
		if !f.IsExported() || tag == "-" {
			continue
		}
		if tag == "" {
			tag = strings.ToLower(f.Name)
		}
		path := prefix + tag
		typ := f.Type
		if typ.Kind() == reflect.Pointer {
			typ = typ.Elem()
		}
		if typ.Kind() == reflect.Struct && !reflect.PointerTo(typ).Implements(reflect.TypeFor[encoding.TextUnmarshaler]()) {
			if strings.Contains(","+options+",", ",squash,") {
				envKeys(typ, prefix, keys, visiting)
			} else {
				envKeys(typ, path+".", keys, visiting)
			}
		} else {
			keys[strings.ToUpper(strings.ReplaceAll(path, ".", "_"))] = path
		}
	}
}

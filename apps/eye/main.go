package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"
)

//go:embed catalog
var catalog embed.FS

const version = "0.1.0"

var validName = regexp.MustCompile("^[a-z][a-z0-9-]*$")

type Project struct {
	Name     string `json:"name"`
	Template string `json:"template"`
	Version  string `json:"version"`
	Digest   string `json:"digest"`
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	os.Setenv("CGO_ENABLED", "0")
	os.Setenv("GOWORK", "off")
	if err := command(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "eye:", err)
		os.Exit(1)
	}
}
func command(ctx context.Context, args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "login", "pull", "deploy", "logs", "open":
			return cloudCommand(ctx, args)
		case "version":
			fmt.Println("eye", version, runtime.GOOS, runtime.GOARCH)
			for _, name := range []string{"default", "crm"} {
				b, e := source(name)
				if e != nil {
					return e
				}
				fmt.Printf("%s %s sha256:%x\n", name, version, sha256.Sum256(b))
			}
			return nil
		case "new":
			if len(args) < 2 || !validName.MatchString(args[1]) {
				return errors.New("expected name matching [a-z][a-z0-9-]*")
			}
			f := flag.NewFlagSet("new", flag.ContinueOnError)
			tpl := f.String("template", "default", "default | crm")
			if e := f.Parse(args[2:]); e != nil {
				return e
			}
			if f.NArg() != 0 {
				return errors.New("unexpected argument")
			}
			b, e := source(*tpl)
			if e != nil {
				return e
			}
			if e = unpack(args[1], Project{args[1], *tpl, version, fmt.Sprintf("%x", sha256.Sum256(b))}, b, nil); e != nil {
				return e
			}
			fmt.Printf("Created ./%s with %s. Requires Go, Node and pnpm.\ncd %s && eye dev\n", args[1], *tpl, args[1])
			return nil
		case "build":
			f := flag.NewFlagSet("build", flag.ContinueOnError)
			target := f.String("os", runtime.GOOS, "OS")
			arch := f.String("arch", runtime.GOARCH, "architecture")
			if e := f.Parse(args[1:]); e != nil {
				return e
			}
			if f.NArg() != 0 {
				return errors.New("unexpected argument")
			}
			_, err := build(ctx, *target, *arch)
			return err
		case "dev":
			return dev(ctx)
		}
	}
	return errors.New("usage: eye login [CONTROL] | pull APP_ID DIR | deploy | logs | open | new NAME [--template crm] | dev | build [--os linux --arch amd64|arm64] | version")
}
func source(name string) ([]byte, error) {
	if name != "crm" && name != "default" {
		return nil, errors.New("unknown template")
	}
	b, err := catalog.ReadFile("catalog/" + name + ".zip")
	if err != nil {
		return nil, errors.New("missing template: run scripts/build-eye.sh")
	}
	return b, nil
}
func writeJSON(path string, value any) error {
	b, e := json.MarshalIndent(value, "", "  ")
	if e != nil {
		return e
	}
	return os.WriteFile(path, b, 0600)
}
func unpack(dest string, p Project, b []byte, extra func(string) error) error {
	if _, e := os.Lstat(dest); !errors.Is(e, fs.ErrNotExist) {
		return errors.New("destination exists or inaccessible")
	}
	dir, e := os.MkdirTemp(filepath.Dir(dest), ".eye-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(dir)
	z, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if e != nil {
		return e
	}
	for _, f := range z.File {
		if !fs.ValidPath(f.Name) || !filepath.IsLocal(f.Name) || strings.ContainsAny(f.Name, `\:#`) || !f.Mode().IsRegular() || f.UncompressedSize64 > 8<<20 {
			return fmt.Errorf("invalid entry %q", f.Name)
		}
		name := filepath.Join(dir, f.Name)
		if e = os.MkdirAll(filepath.Dir(name), 0755); e != nil {
			return e
		}
		r, e := f.Open()
		if e != nil {
			return e
		}
		data, e := io.ReadAll(io.LimitReader(r, 8<<20+1))
		r.Close()
		if e != nil || len(data) > 8<<20 {
			return errors.New("corrupt entry")
		}
		out, e := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if e != nil {
			return e
		}
		_, e = out.Write(data)
		err := out.Close()
		if e != nil {
			return e
		}
		if err != nil {
			return err
		}
	}
	for _, path := range []string{"go.mod", "go.sum", "AGENTS.md", ".agents/skills/develop/SKILL.md", "pnpm-lock.yaml", "tests/e2e.mjs", "main.go"} {
		if info, e := os.Stat(filepath.Join(dir, path)); e != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return fmt.Errorf("missing %s", path)
		}
	}
	if e = os.Mkdir(filepath.Join(dir, ".dayeye"), 0700); e != nil {
		return e
	}
	if e = writeJSON(filepath.Join(dir, ".dayeye/project.json"), p); e != nil {
		return e
	}
	if extra != nil {
		if e = extra(dir); e != nil {
			return e
		}
	}
	return os.Rename(dir, dest)
}
func project() (Project, error) {
	var p Project
	data, e := os.ReadFile(".dayeye/project.json")
	if errors.Is(e, fs.ErrNotExist) {
		p.Name = "app"
	} else if e != nil {
		return p, e
	} else if e = json.Unmarshal(data, &p); e != nil {
		return p, e
	}
	if !validName.MatchString(p.Name) {
		return p, errors.New("invalid project name")
	}
	for _, f := range []string{"go.mod", "pnpm-lock.yaml", "package.json"} {
		if _, e = os.Stat(f); e != nil {
			return p, errors.New("run in a project root")
		}
	}
	return p, nil
}
func run(ctx context.Context, env []string, args ...string) error {
	fmt.Println("+", strings.Join(args, " "))
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if e := cmd.Run(); e != nil {
		return fmt.Errorf("%s: %w", strings.Join(args, " "), e)
	}
	return nil
}
func install(ctx context.Context) error {
	for _, tool := range []string{"go", "node", "pnpm"} {
		if _, e := exec.LookPath(tool); e != nil {
			return e
		}
	}
	return run(ctx, nil, "pnpm", "install", "--frozen-lockfile")
}
func checkWeb() error {
	html, e := os.ReadFile("web/dist/index.html")
	if e != nil || !bytes.Contains(html, []byte("<script")) {
		return errors.New("missing web/dist/index.html or entry script")
	}
	matches := regexp.MustCompile(`(?:src|href)="/(assets/[^"]+)"`).FindAllSubmatch(html, -1)
	js := false
	for _, m := range matches {
		file := string(m[1])
		fi, e := os.Stat(filepath.Join("web/dist", file))
		if !fs.ValidPath(file) || e != nil || !fi.Mode().IsRegular() || fi.Size() == 0 {
			return fmt.Errorf("missing asset %s", file)
		}
		if strings.HasSuffix(file, ".js") {
			js = true
		}
	}
	if !js {
		return errors.New("missing JavaScript assets")
	}
	return nil
}
func build(ctx context.Context, target, arch string) (string, error) {
	p, e := project()
	if e != nil {
		return "", e
	}
	if e = install(ctx); e != nil {
		return "", e
	}
	if e = run(ctx, nil, "pnpm", "typecheck"); e != nil {
		return "", e
	}
	if e = run(ctx, nil, "pnpm", "build"); e != nil {
		return "", e
	}
	if e = checkWeb(); e != nil {
		return "", e
	}
	if e = os.MkdirAll("bin", 0755); e != nil {
		return "", e
	}
	tmp, e := os.MkdirTemp("bin", ".candidate-")
	if e != nil {
		return "", e
	}
	defer os.RemoveAll(tmp)
	out := filepath.Join("bin", p.Name)
	file := filepath.Join(tmp, "app")
	if e = run(ctx, []string{"GOOS=" + target, "GOARCH=" + arch}, "go", "build", "-trimpath", "-o", file, "."); e != nil {
		return "", e
	}
	if e = os.Rename(file, out); e != nil {
		return "", e
	}
	fmt.Println("Built", out, target, arch)
	return out, nil
}

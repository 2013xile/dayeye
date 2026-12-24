package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

type process struct {
	cmd  *exec.Cmd
	done chan error
}

func start(env []string, args ...string) (*process, error) {
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p := &process{cmd, make(chan error, 1)}
	go func() { p.done <- cmd.Wait(); close(p.done) }()
	return p, nil
}
func (p *process) stop() {
	if p == nil {
		return
	}
	p.cmd.Process.Signal(os.Interrupt)
	select {
	case <-p.done:
	case <-time.After(10 * time.Second):
		p.cmd.Process.Kill()
		<-p.done
	}
}
func fingerprint() string {
	h := sha256.New()
	filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "node_modules", "data", "bin", "web", "client", "test-results":
				return filepath.SkipDir
			}
			return nil
		}
		if path == "go.mod" || path == "go.sum" || strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
			b, _ := os.ReadFile(path)
			fmt.Fprintf(h, "%s:%x\n", path, sha256.Sum256(b))
		}
		return nil
	})
	return fmt.Sprintf("%x", h.Sum(nil))
}
func dev(ctx context.Context) error {
	if b, e := binding(); e == nil && b.Demo && os.Getenv("APP_DEMO_MODE") == "" {
		os.Setenv("APP_DEMO_MODE", "true")
	}
	if _, e := project(); e != nil {
		return e
	}
	if e := install(ctx); e != nil {
		return e
	}
	dir, e := os.MkdirTemp("", "eye-dev-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(dir)
	vite, e := start(nil, "node", "node_modules/vite/bin/vite.js", "--host", "127.0.0.1", "--port", "5173", "--strictPort")
	if e != nil {
		return e
	}
	defer vite.stop()
	var backend *process
	defer func() { backend.stop() }()
	fmt.Println("http://127.0.0.1:5173 → 127.0.0.1:8080 | backend briefly restarts on successful compile")
	if os.Getenv("DATABASE_URL") != "" {
		fmt.Println("Using external database")
	} else {
		data := os.Getenv("APP_DATA_DIR")
		if data == "" {
			data = "./data"
		}
		fmt.Println("Data:", data)
	}
	ticker := time.NewTicker(400 * time.Millisecond)
	defer ticker.Stop()
	last := ""
	var stopped <-chan error
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-vite.done:
			return fmt.Errorf("Vite stopped (%v)", err)
		case err := <-stopped:
			fmt.Println("backend stopped; edit Go to recover:", err)
			stopped = nil
		case <-ticker.C:
			hash := fingerprint()
			if hash == last {
				continue
			}
			last = hash
			file := filepath.Join(dir, "next")
			if err := run(ctx, nil, "go", "build", "-o", file, "."); err != nil {
				fmt.Fprintln(os.Stderr, "compile failed; keeping previous server", err)
				continue
			}
			if ctx.Err() != nil {
				return nil
			}
			backend.stop()
			backend, e = start([]string{"APP_ADDR=127.0.0.1:8080", "APP_ORIGIN=http://127.0.0.1:5173"}, file)
			if e != nil {
				return e
			}
			stopped = backend.done
		}
	}
}

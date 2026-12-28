package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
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

func goSource(path string) bool {
	// Directory watchers may report root files with a leading "./".
	switch filepath.Clean(path) {
	case "config.toml", "go.mod", "go.sum":
		return true
	}
	return strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go")
}

// Register every source directory, including trees moved into the project.
// A creation event can arrive after the first files in a directory were saved.
func watchTree(w *fsnotify.Watcher, root string) (bool, error) {
	found := false
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if !d.IsDir() {
			found = found || goSource(path)
			return nil
		}
		switch d.Name() {
		case ".git", "node_modules", "data", "bin", "web", "client", "test-results":
			return filepath.SkipDir
		}
		return w.Add(path)
	})
	return found, err
}

func dev(ctx context.Context) error {
	if b, e := binding(); e == nil && b.Demo && os.Getenv("DEMO_MODE") == "" {
		os.Setenv("DEMO_MODE", "true")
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
		data := os.Getenv("DATA_DIR")
		if data == "" {
			data = "./data"
		}
		fmt.Println("Data:", data)
	}
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer watcher.Close()
	if _, err := watchTree(watcher, "."); err != nil {
		return err
	}
	rebuild := time.NewTimer(0)
	defer rebuild.Stop()
	var stopped <-chan error
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-vite.done:
			return fmt.Errorf("Vite stopped (%v)", err)
		case err := <-stopped:
			fmt.Println("backend stopped; edit Go or config.toml to recover:", err)
			stopped = nil
		case err, ok := <-watcher.Errors:
			if !ok {
				return errors.New("file watcher closed")
			}
			return fmt.Errorf("watch sources: %w", err)
		case ev, ok := <-watcher.Events:
			if !ok {
				return errors.New("file watcher closed")
			}
			if !ev.Has(fsnotify.Create | fsnotify.Write | fsnotify.Remove | fsnotify.Rename) {
				continue
			}
			changed := goSource(ev.Name)
			if ev.Has(fsnotify.Create) {
				found, err := watchTree(watcher, ev.Name)
				if err != nil {
					return err
				}
				changed = changed || found
			}
			if changed {
				rebuild.Reset(150 * time.Millisecond)
			}
		case <-rebuild.C:
			file := filepath.Join(dir, "next")
			if err := run(ctx, nil, "go", "build", "-o", file, "."); err != nil {
				fmt.Fprintln(os.Stderr, "compile failed; keeping previous server", err)
				continue
			}
			if ctx.Err() != nil {
				return nil
			}
			backend.stop()
			backend, e = start([]string{"ADDR=127.0.0.1:8080", "ORIGIN=http://127.0.0.1:5173"}, file)
			if e != nil {
				return e
			}
			stopped = backend.done
		}
	}
}

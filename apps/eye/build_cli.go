package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/2013xile/dayeye/core/cli"
	"github.com/spf13/cobra"
)

// Supply the exported spec through a Go overlay. Concurrent builds never
// overwrite the checked-in placeholder or another target's embedded spec.
func buildCLI(ctx context.Context, out io.Writer, target, arch string) error {
	p, err := project()
	if err != nil {
		return err
	}
	placeholder, err := filepath.Abs("cmd/cli/openapi.json")
	if err != nil {
		return err
	}
	if _, err = os.Stat(placeholder); err != nil {
		return fmt.Errorf("missing CLI entrypoint: %w", err)
	}
	if err = os.MkdirAll("bin", 0755); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("bin", ".candidate-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	export := exec.CommandContext(ctx, "go", "run", ".", "openapi")
	export.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS="+runtime.GOOS, "GOARCH="+runtime.GOARCH)
	export.Stderr = os.Stderr
	spec, err := export.Output()
	if err != nil {
		return fmt.Errorf("export OpenAPI: %w", err)
	}
	root := &cobra.Command{}
	opts := cli.MountDeviceAuth(root, cli.DeviceAuthOptions{AppName: p.Name})
	if err := cli.MountOpenAPI(root, spec, opts); err != nil {
		return fmt.Errorf("invalid OpenAPI export: %w", err)
	}
	file, err := filepath.Abs(filepath.Join(dir, "openapi.json"))
	if err != nil {
		return err
	}
	if err = os.WriteFile(file, spec, 0600); err != nil {
		return err
	}
	overlay := filepath.Join(dir, "overlay.json")
	if err = writeJSON(overlay, map[string]any{"Replace": map[string]string{placeholder: file}}); err != nil {
		return err
	}
	candidate := filepath.Join(dir, "client")
	if err = run(ctx, []string{"CGO_ENABLED=0", "GOOS=" + target, "GOARCH=" + arch}, "go", "build", "-overlay="+overlay, "-trimpath", "-ldflags=-s -w -X main.appName="+p.Name, "-o", candidate, "./cmd/cli"); err != nil {
		return err
	}
	info, err := os.Stat(candidate)
	if err != nil {
		return err
	}
	name := filepath.Join("bin", p.Name+"-cli")
	if err = os.Rename(candidate, name); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Built %s (%d bytes) %s/%s\n", name, info.Size(), target, arch)
	return err
}

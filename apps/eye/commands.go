package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"strings"

	"github.com/2013xile/dayeye/core/cli"
	"github.com/spf13/cobra"
)

func command(ctx context.Context, args []string) error {
	root, err := newRoot()
	if err != nil {
		return err
	}
	// The old flag package accepted single-dash long options as well.
	args = append([]string{}, args...)
	if len(args) > 0 && (args[0] == "build" || args[0] == "new") {
		for i, arg := range args {
			key, _, _ := strings.Cut(arg, "=")
			if key == "-os" || key == "-arch" || key == "-template" {
				args[i] = "-" + arg
			}
		}
	}
	root.SetArgs(args)
	return root.ExecuteContext(ctx)
}

func newRoot() (*cobra.Command, error) {
	root := &cobra.Command{Use: "eye", Short: "Create, develop and deploy Dayeye applications", SilenceErrors: true, SilenceUsage: true, Args: cobra.NoArgs}
	showVersion := root.Flags().BoolP("version", "v", false, "Print Eye and template versions")
	root.RunE = func(cmd *cobra.Command, args []string) error {
		if *showVersion {
			return printVersion(cmd, args)
		}
		return cmd.Help()
	}
	root.AddCommand(newProjectCommand(), buildCommand(),
		&cobra.Command{Use: "version", Short: "Print Eye and template versions", Args: cobra.NoArgs, RunE: printVersion},
		&cobra.Command{Use: "dev", Short: "Start the frontend and watch Go sources", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error { return dev(cmd.Context()) }},
		&cobra.Command{Use: "login [control-url]", Short: "Authorize this device in the browser", Args: cobra.MaximumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
			host := controlURL()
			if len(args) > 0 {
				host = args[0]
			}
			return login(cmd.Context(), host)
		}},
		&cobra.Command{Use: "pull <app_id> <dir>", Short: "Download the initial template and database snapshot", Args: cobra.ExactArgs(2), RunE: func(cmd *cobra.Command, args []string) error {
			if !appID.MatchString(args[0]) {
				return errors.New("invalid application ID")
			}
			return projectCloud(cmd.Context(), "pull", args[0], args[1], "")
		}},
	)
	root.AddCommand(deployCommand())
	logs := &cobra.Command{Use: "logs", Short: "Read application logs", Args: cobra.NoArgs}
	follow := logs.Flags().BoolP("follow", "f", false, "Stream logs until interrupted")
	logs.RunE = func(cmd *cobra.Command, _ []string) error {
		if *follow {
			return followLogs(cmd.Context(), cmd.OutOrStdout())
		}
		return projectCloud(cmd.Context(), "logs", "", "", "")
	}
	root.AddCommand(logs, &cobra.Command{Use: "open", Short: "Open the preview URL", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		return projectCloud(cmd.Context(), "open", "", "", "")
	}})
	cloud, err := cloudTree()
	if err != nil {
		return nil, err
	}
	root.AddCommand(cloud)
	return root, nil
}

func newProjectCommand() *cobra.Command {
	create := &cobra.Command{Use: "new <name>", Short: "Create a project from an embedded template", Args: cobra.ExactArgs(1)}
	tpl := create.Flags().String("template", "default", "Project template (default | crm)")
	create.RunE = func(cmd *cobra.Command, args []string) error {
		name := args[0]
		if !validName.MatchString(name) {
			return errors.New("expected name matching [a-z][a-z0-9-]*")
		}
		b, err := source(*tpl)
		if err != nil {
			return err
		}
		if err = unpack(name, Project{name, *tpl, version, fmt.Sprintf("%x", sha256.Sum256(b))}, b, nil); err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Created ./%s with %s. Requires Go, Node and pnpm.\ncd %s && eye dev\n", name, *tpl, name)
		return nil
	}
	return create
}

func buildCommand() *cobra.Command {
	compile := &cobra.Command{Use: "build", Short: "Build a standalone executable", Args: cobra.NoArgs}
	target := compile.Flags().String("os", runtime.GOOS, "Target operating system")
	arch := compile.Flags().String("arch", runtime.GOARCH, "Target architecture")
	compile.RunE = func(cmd *cobra.Command, _ []string) error {
		_, err := build(cmd.Context(), *target, *arch)
		return err
	}
	return compile
}

func deployCommand() *cobra.Command {
	deploy := &cobra.Command{Use: "deploy", Short: "Build and deploy the current project", Args: cobra.NoArgs}
	template := deploy.Flags().String("new", "", "Create an application from this template")
	id := deploy.Flags().String("bind", "", "Bind to this application ID")
	deploy.MarkFlagsMutuallyExclusive("new", "bind")
	deploy.RunE = func(cmd *cobra.Command, _ []string) error {
		if cmd.Flags().Changed("bind") && !appID.MatchString(*id) {
			return errors.New("invalid application ID")
		}
		if cmd.Flags().Changed("new") && *template == "" {
			return errors.New("expected template")
		}
		return projectCloud(cmd.Context(), "deploy", *id, "", *template)
	}
	return deploy
}

func printVersion(cmd *cobra.Command, _ []string) error {
	fmt.Fprintf(cmd.OutOrStdout(), "eye %s %s %s\n", version, runtime.GOOS, runtime.GOARCH)
	for _, name := range []string{"default", "crm"} {
		b, err := source(name)
		if err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "%s %s sha256:%x\n", name, version, sha256.Sum256(b))
	}
	return nil
}

func cloudTree() (*cobra.Command, error) {
	spec, err := catalog.ReadFile("catalog/cloud-openapi.json")
	if err != nil {
		return nil, err
	}
	cloud := &cobra.Command{Use: "cloud", Short: "Call the Dayeye Cloud API"}
	token := cloud.PersistentFlags().String("token", "", "Override the bearer token (use - to read from stdin)")
	auth := func(req *http.Request) error {
		if req.URL.Host == "" || req.URL.User != nil || (req.URL.Scheme != "https" && req.URL.Scheme != "http") {
			return errors.New("expected control URL")
		}
		value := *token
		if value == "-" {
			raw, err := io.ReadAll(cloud.InOrStdin())
			if err != nil {
				return err
			}
			value = strings.TrimSpace(string(raw))
			if value == "" {
				return errors.New("empty token")
			}
		} else if value == "" {
			var err error
			value, err = loadToken(req.URL.Scheme + "://" + req.URL.Host)
			if err != nil && !errors.Is(err, errNoToken) {
				return err
			}
		}
		if value != "" {
			req.Header.Set("Authorization", "Bearer "+value)
		}
		return nil
	}
	err = cli.MountOpenAPI(cloud, spec, cli.Options{BaseURL: controlURL(), BaseURLFlag: "control", Client: httpClient, AuthProvider: auth})
	for _, group := range cloud.Commands() {
		switch group.Name() {
		case "apps":
			group.Short = "Create and manage applications"
		case "admin":
			group.Short = "Inspect and administer the platform"
		case "session":
			group.Short = "Manage accounts and sign-in sessions"
		}
	}
	return cloud, err
}

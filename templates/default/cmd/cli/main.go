package main

import (
	_ "embed"
	"fmt"
	"os"

	"github.com/2013xile/dayeye/core/cli"
	"github.com/spf13/cobra"
)

//go:embed openapi.json
var spec []byte
var appName = "app"

func main() {
	root := &cobra.Command{Use: appName + "-cli", SilenceUsage: true, SilenceErrors: true}
	opts := cli.MountDeviceAuth(root, cli.DeviceAuthOptions{AppName: appName})
	err := cli.MountOpenAPI(root, spec, opts)
	if err == nil {
		err = root.Execute()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

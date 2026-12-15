// NestNAS: turn any laptop into a NAS. Open source, one binary, no dependencies.
package main

import (
	"fmt"
	"os"
	"runtime"

	"github.com/Saransh-Jainbu/nestnas/internal/cli"
)

var version = "0.1.0-dev"

// versionString is the text printed by `nestnas version`: the NestNAS version,
// then the Go version and the system it was built for, e.g.
// "nestnas 0.1.0-dev (go1.27, linux/amd64)".
func versionString() string {
	return fmt.Sprintf("nestnas %s (%s, %s/%s)", version, runtime.Version(), runtime.GOOS, runtime.GOARCH)
}

func main() {
	cmd := "serve"
	args := os.Args[1:]
	if len(args) > 0 && (args[0] == "--help" || args[0] == "-h") {
		cmd = "help"
	} else if len(args) > 0 && len(args[0]) > 0 && args[0][0] != '-' {
		cmd, args = args[0], args[1:]
	}
	switch cmd {
	case "help":
		printHelp()
	case "serve":
		cli.Serve(args, version)
	case "setup":
		cli.Setup(args)
	case "user":
		cli.User(args)
	case "service":
		cli.Service(args)
	case "version", "-v", "--version":
		fmt.Println(versionString())
	default:
		fmt.Fprintf(os.Stderr, "usage: nestnas [serve [--port N] [--home DIR]] | setup | user reset-password [--home DIR] <name> | service install|uninstall|status | version\n")
		os.Exit(2)
	}
}
func printHelp() {
	fmt.Println(`NestNAS - Turn any laptop into a NAS.

Usage:
  nestnas [command] [flags]

Commands:
  help                  Show this help message
  serve                 Start the NestNAS server
  user reset-password   Reset a user's password
  service install       Install NestNAS as a background service
  service uninstall    Remove the background service
  service status       Show the service status
  version              Show the NestNAS version

Run "nestnas serve -h" for server options.`)
}

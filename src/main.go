// Crossler exposes the packaging CLI; configuration processing is not implemented yet.
package main

import (
	"fmt"
	"io"
	"os"
)

// Version identifies the build and can be set with -ldflags.
var Version = "0.0.0"

// printHelp writes the supported command syntax to stdout.
func printHelp(stdout io.Writer) {
	fmt.Fprintln(stdout, "Usage:")
	fmt.Fprintln(stdout, "  crossler                        Show version and status")
	fmt.Fprintln(stdout, "  crossler --version              Show version number")
	fmt.Fprintln(stdout, "  crossler --help                 Show this help message")
	fmt.Fprintln(stdout, "  crossler <config> [key=value]   Build packages from config")
}

// run handles arguments without the executable name and returns the process exit code.
// Output streams are supplied by the caller so the CLI can be tested without exiting.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "--version":
			fmt.Fprintln(stdout, Version)
			return 0
		case "--help":
			printHelp(stdout)
			return 0
		}
	}

	if len(args) == 0 {
		fmt.Fprintf(stdout, "Crossler %s\n", Version)
		fmt.Fprintln(stdout, "Cross-platform packaging tool")
		fmt.Fprintln(stdout, "Run 'crossler --help' for usage information.")
		return 0
	}

	// TODO(crossler): Load the configuration from the first argument and build packages.
	fmt.Fprintln(stderr, "Not implemented yet")
	return 1
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

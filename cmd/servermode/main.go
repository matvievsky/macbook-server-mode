// Command servermode is a thin entry point; all logic lives in internal/cli.
package main

import (
	"os"

	"github.com/matvievsky/macbook-server-mode/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}

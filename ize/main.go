// Command ize generates projects and code from templates.
package main

import (
	"os"

	"github.com/samderlust/izetool/ize/command"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if err := command.RootCommand(version).Execute(); err != nil {
		os.Exit(1)
	}
}

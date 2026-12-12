package main

import (
	"os"

	"github.com/meop/golie/ui"
	"github.com/meop/goup/internal/cli"
)

var version = "dev"

func main() {
	cli.SetVersion(version)
	root := cli.NewRootCmd()
	cmd, err := root.ExecuteC()
	if err != nil {
		if err.Error() != "" {
			// a subcommand reports its own failures; this is cobra's, not shown yet
			ui.Fail("%v", err)
			_ = cmd.Help()
		}
		os.Exit(1)
	}
}

package cli

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/meop/golie/ui"
)

var errSilent = errors.New("")

const msgNoneInstalled = "no toolchains installed"

const msgAllUpToDate = "all toolchains are up to date"

const msgGoupUpToDate = "goup is up to date"

const msgCannotUpgradeItself = "goup: cannot upgrade itself, running from %s: upgrade it with what installed it"

var longNames, shortNames bool

func addNameFormatFlags(cmd *cobra.Command) {
	cmd.Flags().BoolVarP(&longNames, "long-names", "l", false, "Print pins only, one per line")
	cmd.Flags().BoolVarP(&shortNames, "short-names", "s", false, "Print pins only, space-separated on one line")
}

// closing lists failures in the order they were typed, or by name when nothing
// was.
func closing(failed []ui.Failure, order ...string) error {
	ui.Failures("toolchain", failed, order, nil)
	if len(failed) > 0 {
		return errSilent
	}
	return nil
}

// fail reports the failure and returns an error that is not reported again.
func fail(format string, args ...any) error {
	ui.Fail(format, args...)
	return errSilent
}

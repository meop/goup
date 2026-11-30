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

// msgCannotUpgradeItself is upgrade's whole answer to a goup its installer
// did not place: the path it runs from is what says who does upgrade it.
const msgCannotUpgradeItself = "goup: cannot upgrade itself, running from %s: upgrade it with what installed it"

var longNames, shortNames bool

func addNameFormatFlags(cmd *cobra.Command) {
	cmd.Flags().BoolVarP(&longNames, "long-names", "l", false, "Print pins only, one per line")
	cmd.Flags().BoolVarP(&shortNames, "short-names", "s", false, "Print pins only, space-separated on one line")
}

// closing ends a command that reported its failures as it met them, with
// them in the order the user typed what they failed on, or by name when
// nothing was typed.
func closing(failed []ui.Failure, order ...string) error {
	ui.Failures("toolchain", failed, order, nil)
	if len(failed) > 0 {
		return errSilent
	}
	return nil
}

// fail reports err and returns the error a command ends with once it has
// said what went wrong itself.
func fail(format string, args ...any) error {
	ui.Fail(format, args...)
	return errSilent
}

package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/meop/golie/sig"
	"github.com/meop/golie/ui"
	"github.com/meop/golie/upgrade"

	"github.com/meop/goup/internal/store"
)

// self's SHA256SUMS is checked against its signature by the meop release key.
var self = upgrade.Self{Name: "goup", ReleasesURL: "https://github.com/meop/goup/releases/", Key: sig.ReleaseKey}

// installedSelf refuses a goup outside ~/.goup/bin: replacing it would leave
// whatever put it there describing a binary it did not install.
func installedSelf() (upgrade.Self, error) {
	l, err := store.Layout()
	if err != nil {
		return upgrade.Self{}, err
	}
	binDir, err := l.BinDir()
	if err != nil {
		return upgrade.Self{}, err
	}
	s := self
	s.Dir = binDir
	return s, nil
}

func newUpgradeCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "upgrade",
		Aliases: []string{"upg"},
		Short:   "Upgrade goup to its latest release",
		Args:    cobra.NoArgs,
		RunE:    runUpgrade,
	}
}

func runUpgrade(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	failed := func(err error) error {
		ui.Fail("goup: %v", err)
		ui.Failures("component", []ui.Failure{{Name: "goup", Reason: err.Error()}}, nil, nil)
		return errSilent
	}

	// before the network: a goup that will not be replaced need not ask
	self, err := installedSelf()
	if err != nil {
		return failed(err)
	}
	if err := self.Check(); err != nil {
		if elsewhere, ok := errors.AsType[*upgrade.NotSelfInstalledError](err); ok {
			return fail(msgCannotUpgradeItself, elsewhere.Running)
		}
		return failed(err)
	}

	tag, err := self.LatestTag(ctx)
	if err != nil {
		return failed(err)
	}
	latest := strings.TrimPrefix(tag, "v")
	if latest == strings.TrimPrefix(version, "v") {
		ui.Out(msgGoupUpToDate)
		return nil
	}
	if !ui.Gate(
		[]string{"name", "version", "update"},
		[][]string{{"goup", version, latest}},
		[]func(string) string{nil, colorfn("old"), colorfn("new")},
		fmt.Sprintf("upgrade goup to %s", latest),
	) {
		return nil
	}
	if err := self.Install(ctx, tag, func(asset string) { ui.Out("goup: asset fetching [%s]...", asset) }); err != nil {
		return failed(err)
	}
	ui.Pass("upgraded goup to %s", latest)
	return nil
}

package cli

import (
	"context"

	"github.com/spf13/cobra"

	"github.com/meop/golie/layout"
	"github.com/meop/golie/ui"
	"github.com/meop/golie/vendored"
	"github.com/meop/golie/wedge"

	"github.com/meop/goup/internal/config"
	"github.com/meop/goup/internal/store"
)

func newPullCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "pull",
		Aliases: []string{"p", "pu", "refresh", "ref"},
		Short:   "Pull the wedge goup stamps its shims with to its latest",
		Args:    cobra.NoArgs,
		RunE:    runPull,
	}
}

func runPull(cmd *cobra.Command, args []string) error {
	unlock, err := config.AcquireLock()
	if err != nil {
		return fail("%v", err)
	}
	defer unlock()
	l, err := store.Layout()
	if err != nil {
		return fail("%v", err)
	}
	dir, r, err := wedgeRelease(l)
	if err != nil {
		return fail("wedge: %v", err)
	}
	from, to, err := r.Refresh(context.Background(), dir, vendored.Options{Fetching: fetchingWedge})
	if err != nil {
		return fail("%s: %v", vendored.Label("wedge"), err)
	}
	ui.Pass("%s", vendored.Said(vendored.Label("wedge"), from, to))
	if from != "" && from != to {
		ui.Out("%s: shims keep the wedge that stamped them until [goup sync --reinstall]", vendored.Label("wedge"))
	}
	return nil
}

// syncWedge fetches wedge's latest only when none is vendored, so it needs no
// network otherwise.
func syncWedge(ctx context.Context, l layout.Layout) error {
	dir, r, err := wedgeRelease(l)
	if err != nil {
		return err
	}
	_, err = r.Ensure(ctx, dir, vendored.Options{Fetching: fetchingWedge})
	return err
}

func wedgeRelease(l layout.Layout) (string, vendored.Release, error) {
	dir, err := l.ShimDir()
	if err != nil {
		return "", vendored.Release{}, err
	}
	r, err := wedge.Here()
	return dir, r, err
}

func fetchingWedge(archive string) {
	ui.Out("%s: asset fetching [%s]...", vendored.Label("wedge"), archive)
}

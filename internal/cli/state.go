package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/meop/golie/manifest"
	"github.com/meop/golie/shim"

	"github.com/meop/goup/internal/config"
	"github.com/meop/goup/internal/godl"
	"github.com/meop/goup/internal/store"
)

// parsePin returns what an argument pins to: nothing for latest, a line
// ("1.26") or one release ("1.26.4").
func parsePin(arg string) (string, error) {
	typed := strings.ToLower(strings.TrimSpace(arg))
	pin := strings.TrimPrefix(strings.TrimPrefix(typed, pkgGo), "@")
	if typed == pkgGo || pin == config.PinLatest {
		return "", nil
	}
	if pin == "" || pin[0] < '0' || pin[0] > '9' {
		return "", errors.New("invalid version: expected latest, a line like 1.26, or a release like 1.26.4")
	}
	return pin, nil
}

// keyOf is the manifest key of the toolchain pinned to pin: "go", "go@1.26".
func keyOf(pin string) string { return manifest.Key(pkgGo, pin) }

// stamper takes a shim that runs something under the extract dir as goup's.
func stamper() (shim.Stamper, error) {
	l, err := store.Layout()
	if err != nil {
		return shim.Stamper{}, err
	}
	binDir, err := l.BinDir()
	if err != nil {
		return shim.Stamper{}, err
	}
	malletDir, err := l.ShimDir()
	if err != nil {
		return shim.Stamper{}, err
	}
	return shim.Stamper{Tool: "goup", BinDir: binDir, MalletDir: malletDir, Owned: l.ExtractsDir()}, nil
}

func isShim(path string) bool {
	s, err := stamper()
	return err == nil && s.IsShim(path)
}

// treeBins lists the commands a go tree ships as bin keys ("bin/go",
// "bin/go.exe").
func treeBins(tree string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(tree, "bin"))
	if err != nil {
		return nil, err
	}
	var keys []string
	for _, e := range entries {
		if !e.IsDir() {
			keys = append(keys, "bin/"+e.Name())
		}
	}
	slices.Sort(keys)
	return keys, nil
}

// cached reports whether path is already the file sha256 names.
func cached(path, sha string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return false
	}
	return strings.EqualFold(hex.EncodeToString(h.Sum(nil)), sha)
}

// entryRows appends a row per shim of e, after prefix.
func entryRows(rows [][]string, prefix []string, e config.Entry) [][]string {
	names := make([]string, 0, len(e.Bin))
	for name := range e.Bin {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		rows = append(rows, append(slices.Clone(prefix), "bin", name))
	}
	return rows
}

// resolver fetches each of go.dev's two release lists at most once.
type resolver struct {
	short, all []godl.Release
}

func (r *resolver) resolve(ctx context.Context, pin string) (godl.Release, error) {
	list := &r.short
	if godl.NeedsAll(pin) {
		list = &r.all
	}
	if *list == nil {
		releases, err := godl.List(ctx, godl.NeedsAll(pin))
		if err != nil {
			return godl.Release{}, err
		}
		*list = releases
	}
	return godl.Resolve(*list, pin)
}

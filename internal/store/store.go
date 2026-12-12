// Package store names ~/.goup.
package store

import (
	"path/filepath"

	"github.com/meop/golie/home"
	"github.com/meop/golie/layout"
)

const testHomeEnv = "GOUP_TEST_HOME"

// UserHomeDir returns the user's real home, or an isolated one in tests.
func UserHomeDir() (string, error) { return home.Dir(testHomeEnv) }

// Layout is ~/.goup: bin, vendor, extract and download, with the manifest and
// the lock beside them.
func Layout() (layout.Layout, error) {
	home, err := UserHomeDir()
	if err != nil {
		return layout.Layout{}, err
	}
	return layout.Layout{Root: filepath.Join(home, ".goup")}, nil
}

# AGENTS.md

goup keeps one go on the channel it was installed with. It is gitbin cut down to the one package `go`, and most of its
code is shared with gitbin through [golie](https://github.com/meop/golie). Read `docs/DESIGN.md` before changing what it
covers: it holds the invariants, the flows and the decisions with their reasons. For anything that looks unexplained,
gitbin's AGENTS.md and design doc have the reasoning.

## After every code change

```sh
go build -o goup ./cmd/goup
go test ./...
gofmt -w .
dprint fmt
golangci-lint run ./...
```

Tests that access goup state must set `GOUP_TEST_HOME` to a fresh temporary directory (`withHome(t)` in
`internal/config`). The store package deliberately refuses to resolve the real user home from a Go test binary when it
is absent. Never weaken or bypass this guard: `add`, `sync`, `remove` and `tidy` delete toolchains.

`GOUP_TEST_HOME` also redirects the real binary, which is how to try a change by hand without touching `~/.goup`.

## Cross-compile

```sh
export CGO_ENABLED=0

GOOS=darwin  GOARCH=arm64 go build -o goup-darwin-arm64      ./cmd/goup
GOOS=linux   GOARCH=arm64 go build -o goup-linux-arm64       ./cmd/goup
GOOS=linux   GOARCH=amd64 go build -o goup-linux-amd64       ./cmd/goup
GOOS=windows GOARCH=arm64 go build -o goup-windows-arm64.exe ./cmd/goup
GOOS=windows GOARCH=amd64 go build -o goup-windows-amd64.exe ./cmd/goup
```

CI and GoReleaser set `CGO_ENABLED=0` for every target, so Linux release binaries are fully static on both
architectures. Keep tests and release builds on the same cgo setting.

CI uses `ubuntu-latest` and `windows-latest` for the native x64 jobs. Linux ARM64 uses `ubuntu-26.04-arm`, and Windows
ARM64 uses `windows-11-arm`, because these architectures have no standard floating latest label. CI runs the tests on
Linux and Windows on x86_64 and arm64. No code runs on macOS alone, so macOS gets no runner: Validate vets the code and
builds its tests for darwin/arm64 instead. Code that branches on macOS brings a macOS test job back. The dev skill
covers running the tests on another os.

## Publishing

Releases follow the `git` skill: the version bump goes in the commit with the change, CI tags and publishes a version
that has no tag yet, a stable version from `main` and a pre-release version only from its `rc-<version>` branch. Here
the version is in `VERSION`, and a release is GoReleaser's archives, as gitbin's.

## Where the code misleads

- **The code in `internal/cli` and `internal/config` is mostly thin.** The manifest, layout, journal, tidy, output,
  fetch, shims, self upgrade and lock are golie's. A change to any of them is made in golie, released there (bump its
  `VERSION`), and taken here with `go get github.com/meop/golie@v<VERSION>`. What is only goup's stays here: go.dev
  (`internal/godl`), what an argument is, the commands and what they print.
- **Versions are goup's own.** Order and pin lines with `godl.Compare`, never golie's version comparison, which reads
  `go1.28rc1` as `1.0.0`.
- **There is one manifest entry, and its key is the channel.** `list` shows it; there is no `default` command, and `add`
  of another channel replaces it.
- **The package is always `go`.** Where gitbin passes a package name, goup passes `go`; `goup add 1.26` is `gitbin add
  go@1.26`.
- **`apply` commits at the manifest write.** The steps before it are journalled and roll back; the replaced release's
  extract dir is removed only after it. Do not reorder them. `dropAll` (uninstall) is ordered shims, extract dir,
  manifest entry, because it cannot roll back.
- **Never have `apply` look for a newer wedge, and never make wedge part of `upgrade`.** `pull` is the one command that
  moves it.
- **Names mode prints names and nothing else.** `--long-names` and `--short-names` silence every status line, and an
  empty result is empty output, never `no toolchains installed`.
- **`--reinstall` and `--force` are two flags and neither implies the other.** `--force` is the only way a shim replaces
  a file that `shim.IsShim` does not say goup stamped.

## Conventions

- Before adding a flag or a message, find gitbin's and use its shape and its words, with `toolchain` for `package`. A
  flag means the same on every command that has it and is gitbin's when gitbin has it. Do not copy a flag from uv,
  rustup or anything else because it is there; take what is cleanest, and change both tools together. The decisions in
  `docs/DESIGN.md` that differ from gitbin are meant to stay few.
- Output is gitbin's, word for word where the thing said is the same, and table colours are gitbin's roles: `new` on the
  version an install or update goes to, `old` on the one it leaves, `info` on the version in `list` and `remove`.
- go's releases and checksums come from go.dev only. No GitHub API call anywhere.

## CLI output

Everything prints through golie's `ui`, with no wrapper of goup's between: the root command hands `ui` what `--yes`,
`--dry-run`, `--verbose` and the name flags set. The steps are gitbin's: what was asked for, the gate (`ui.Gate`), the
work and the `✓` line that closes it, and what failed (`ui.Failures`, by name).

## Docs

Update `docs/DESIGN.md` in the commit that changes the design. Update the README when what a user sees changes
(commands, flags, output, files, setup).

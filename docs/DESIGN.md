# goup design

## Purpose and scope

goup keeps one go, on the channel it was installed with, the way rustup keeps rust's default toolchain. go itself picks
a project's toolchain (`GOTOOLCHAIN`, from `go.mod`), so goup is only the go you run everywhere else. It needs no go to
start with and nothing but itself: go's release list and checksums come from go.dev, with no GitHub or git call.

Underneath it is a stripped down gitbin for the one package `go`. The pinning, the manifest, the disk layout, the output
and the conventions are gitbin's on purpose, and most of the code behind them is shared with it through
[golie](https://github.com/meop/golie). Read gitbin's design for the reasoning behind anything here that looks
unexplained.

Not in scope: several go versions side by side, switching between them, and anything a project's `go.mod` already
decides.

## What is goup's and what is golie's

golie is a separate module that goup and gitbin both build on: the manifest's format, keys, pin levels and shim names;
the directory layout under `~/.goup`; the journal (commit and rollback); tidy; the output and prompts (`ui`); the
checked download and extraction; the vendored wedge and its signature check; shims; self upgrade; the lock; the home
directory. golie knows nothing of go: where gitbin passes a package name, goup passes `go`.

A change to any of those is made in golie, released there (bump its `VERSION`), and taken here with `go get
github.com/meop/golie@v<VERSION>`. What is only goup's stays here: go.dev (`internal/godl`), what an argument is, the
commands, and what they print.

Versions are goup's own, not golie's. golie's version comparison reads `go1.28rc1` as `1.0.0` and its constraint parsing
does not know go's names, so `godl.Compare` orders go's names (a release above its own `rc` and `beta`, `rc10` above
`rc9`) and the line pin (`1`, `1.26`) is read with the same order. go.dev marks each release stable or not: `latest` and
a line pin take the newest stable, and a name go.dev lists is taken as given.

## Invariants

- **One go.** The manifest holds one entry, whose key is the channel (`go` or `go@<pin>`) and so where the pin is kept.
  A manifest with more than one entry is read as it is, and the next install of another channel drops the rest. The
  shims are always `go` and `gofmt`, never `go@1.26`.
- **go's releases and checksums come from go.dev only.** No GitHub API call anywhere: wedge and goup's own upgrade are
  plain release downloads. An archive is checked against the sha256 go.dev states before it is unpacked.
- **The manifest is the commit point.** Every step before it is journalled and rolled back on failure, to the release
  the manifest still names. The replaced release's extract dir is deleted only after the commit, because the rollback
  restores from it.
- **A go tree keeps one path while a shim runs from it.** The shims are stamped through a pointer file, so they are the
  same files from one release to the next and GOROOT is found without a symlink or a junction.
- **Uninstall is ordered, because it cannot be rolled back.** A toolchain's shims go first, then its extract dir, then
  its manifest entry, so a shim that will not delete leaves the toolchain fully described for the retry. The cached
  archive is left for tidy.
- **Names mode prints names and nothing else.** Under `--long-names` and `--short-names` every status line is silent and
  an empty result is empty output, never `no toolchains installed`, which a script would have to recognise by its
  wording. `list` and `outdated` print keys and `find` prints versions, since those are what every other command takes.
- **Tests never reach the real home.** The store package refuses to resolve the user's home from a Go test binary when
  `GOUP_TEST_HOME` is absent, because `add`, `sync`, `remove` and `tidy` delete toolchains. The guard is never weakened.

## Disk layout

`~/.goup/manifest.json` holds `source` (`go` to `go.dev/dl`) and `extract`, one entry keyed by channel with `pin` (the
level it is held to: `latest`, `major`, `minor`, `fixed`), `version` (without go.dev's `go` prefix), `assets` and `bin`
(each shim, named as it sits on disk, to the command's path inside the extract dir).

- `bin/`: goup and the shims; the one directory that goes on `PATH`.
- `extract/<key>/<version>/`: a go tree, its GOROOT. `extract/<key>/version` is a pointer file naming it.
- `download/go.dev/dl/<version>/`: the archive, kept while an install is on that release and removed by tidy once none
  is.
- `vendor/wedge/`: `mallet` and its templates; never on `PATH`.

## Flows

The flow model is gitbin's: resolve what was asked, a gate table and a confirm, progress lines and a closing `✓ N` line,
with a `✗ N toolchain(s) failed` name and reason table whenever anything failed.

**Arguments.** `add` takes a pin whole: `latest`, a line, or one release, spelled bare (`1.26`) or as its key
(`go@1.26`; `go` is `latest`). `find` takes the start of a version (`godl.StartsWith`: `1.2` starts `1.2.1` and
`1.2rc1`, never `1.26`). `list`, `outdated`, `sync` and `remove` take nothing.

**Install.** One argument at most, none being `latest`. Already installed on that channel says so unless `--reinstall`.
Otherwise: resolve the pin against go.dev, gate table (name, version, pin, uri, and `replaces` naming the channel it
replaces) and confirm, `apply`, then drop every other key, keeping the shims the new one stamped under the same names.

**Update.** Moves what was installed and nothing else; with nothing installed it says so. A `fixed` install is said and
skipped. The rest: resolve, a newer release or any with `--reinstall`, gate table and confirm, `apply`.

**apply (one toolchain).** Make sure there is a vendored wedge, once per command; fetch the archive into the download
cache unless a copy with the right sha256 is there; unpack it into `extract/<key>/.<version>.new`; place it and move the
pointer; stamp a shim for every command in the tree's `bin`; write the manifest entry; then remove shims the new release
no longer has and the old extract dir.

**Find.** go.dev's full release list, kept to releases with an archive for this machine, which are the ones `add` can
put here. With no term, the newest stable release of each line. With a term, every release it starts, newest first,
candidates and betas included, since naming one is how it is installed. A `name` column shows the installs on a release
and is dropped when there are none.

**List and outdated.** gitbin's tables: a row per shim, with an `update` column for `outdated`, which leaves fixed
installs out. `uri` is always `go.dev/dl`; it is kept so the tables are the ones gitbin prints.

**Tidy.** golie's: broken installs, orphaned shims, orphaned extract dirs (a crashed unpack's `.<version>.new` among
them, and a release a running go kept from removal) and orphaned downloads, each shown and confirmed on its own. `--all`
empties the download cache.

**Upgrade.** goup and nothing else. The newest release is read from where `releases/latest` redirects, the archive is
checked against that release's `SHA256SUMS`, and that against its signature by the release key, and the running binary
is replaced (moved aside first on Windows, which will not overwrite a running executable). Only the goup in
`~/.goup/bin`, where the install script puts it, is replaced, reached directly or through a symlink. One that runs from
anywhere else (gitbin's, `go install`'s, a build) was put there by something else, which is what upgrades it: it is
refused in one line before the release page is asked anything. Everything else such a goup does is unchanged: its state
is still `~/.goup` and its shims still go in `~/.goup/bin`.

**Vendored wedge.** wedge stamps the shims. It is wedge's latest release, kept by golie's `vendored`, never pinned.
`apply` uses whatever is there with no network, and only where there is none (a new machine) fetches the latest, said in
the same `asset fetching` line as any download. `pull` is the one command that moves it, for the user to run when they
mean "get what's new". A release is checked before any of it is used: its archive against its `SHA256SUMS`, and that
against its signature by the release key golie carries. Shims keep the wedge that stamped them until `sync --reinstall`.
`apply` never looks for a newer release, and wedge is never part of `upgrade`.

## Decisions

- **One go, not toolchains side by side.** goup began (0.1 to 0.6) as gitbin cut down to one package, with go kept at
  several pins and shims named `go@1.26`. Since go picks a project's toolchain itself, side-by-side installs had no use
  left, and 0.7 dropped them. Installing another channel replaces the installed one once the new one is in place. The
  manifest format did not change: the one entry's key still names its channel.
- **Verbs are gitbin's.** goup took rustup's and dotnetup's verbs first (0.8, no aliases), then in 0.11 gitbin's: `add`,
  `sync`, `remove`, `outdated`, `list`, `find`, `tidy`, `pull`, `upgrade`, `doctor`, with gitbin's aliases. goup shares
  golie with gitbin and a user moves between the two, so the same word does the same thing in both. Where gitbin has a
  flag, goup uses its shape and its words, with `toolchain` for `package`; a flag is not copied from uv or rustup
  because it is there, and a change to one tool's flag is made in both. `sync` and `remove` take no argument, since
  there is one go. There is no `default`: `list` shows the channel, and `add` of another replaces it.
- **No package argument.** The package is always `go`, so `goup add 1.26` is `gitbin add go@1.26`, and the key is
  `go@1.26` either way. The key itself is accepted too, since `list` prints it.
- **A bare `add` follows latest.** gitbin's `add` needs a name; goup's has the only one there is, so with no argument it
  installs the toolchain that follows the newest release, as a bare `uv python install` does. `latest` says the same
  thing aloud.
- **`find` searches releases, not packages.** gitbin's registry is a list of packages; goup's one package has a list of
  releases, which is what there is to find. No argument lists the newest release of each line, as `uv python list` does.
- **Nothing is chosen during an install.** A go release has one archive per platform and a fixed `bin`, so there is no
  asset prompt, no bin prompt, no second gate, and nothing recorded as declined.
- **No GitHub for go.** There is no `gh`, no `info` or `download`, and no `--skip-hash-check`. `pull` is gitbin's verb
  for the one thing goup takes from GitHub: wedge.
- **`doctor` is gitbin's, for goup's own state:** its lock, its vendored wedge, the go each version pointer names,
  `~/.goup/bin` on `PATH`, and the cache. Its lines are golie's: a vendored tool is `vendor - wedge`, with the version
  it holds, as `pull` names it.
- **`--reinstall` and `--force` stay two flags.** They are two things to ask for and neither implies the other.
  `--reinstall` redoes goup's own work, an install already there or a toolchain already at the newest release, and
  touches nothing that is not goup's. `--force` is the only way a shim replaces a file in `~/.goup/bin` that
  `shim.IsShim` does not say goup stamped, the one destructive thing either command can do. Both mean the same on `add`
  and `sync`, and the same in gitbin.
- **go trees live in version directories behind a pointer file.** 0.5 installed to `extract/<key>` with no version in
  it, so GOROOT and the shims stayed the same across syncs, and swapped the tree in with `journal.Swap`. 0.6 moved to
  `extract/<key>/<version>` with a pointer file naming the current one (`latest` at first, `version` from 0.6.1): a sync
  places the next release beside the old one and moves the pointer, so the old release can be left to tidy while a go
  still runs from it. This matters on Windows, where a running program holds its files.
- **The vendored wedge is moved only by `pull`.** wedge was once pinned. 0.9 removed the pin: it is fetched only where
  there is none, which keeps every other command off the network for it, and `pull` is the one place the user asks for
  something new. Earlier it synced silently, since the stamper is goup's internals, not a toolchain anyone asked for.
- **Releases and checksums are verified by signature, not by checksum alone.** wedge's and goup's own releases are
  checked against `SHA256SUMS` and that against its GPG signature (0.9). go's archives are checked against the sha256
  go.dev states.
- **Static release builds.** Release binaries are built with `CGO_ENABLED=0` for every target, so the Linux ones are
  fully static with no libc dependency (0.14.2). CI and tests use the same cgo setting.
- **Releases.** A release is a bump of `VERSION` pushed to `main`; a prerelease version (one with a `-`) publishes from
  an `rc-` branch instead. macOS x86_64 is not built.
- **Renamed from gotm.** 0.7.0 renamed the module, binary, `~/.goup`, `GOUP_TEST_HOME` and the install scripts to match
  rustup's and dotnetup's pattern of name. goup reads nothing from `~/.gotm`, and a 0.1 manifest is not migrated.

## Limits

- A shim keeps the wedge that stamped it until `sync --reinstall`, so `pull` alone changes no existing shim.
- A release candidate or beta is installed only when named (`goup add 1.28rc1`); no channel follows one.
- A `fixed` pin never moves, and `outdated` leaves it out.
- A running go can keep an old release's directory from removal (Windows holds it); the next tidy takes it.
- A goup that runs from anywhere but `~/.goup/bin` cannot upgrade itself.
- A project's `go.mod` may make go download another toolchain on its own; goup neither manages nor sees it.

## Direction

No planned change is recorded in the code, its history or the notes repo. A change to what is shared with gitbin is made
in golie first, and a change to a verb or flag is made in gitbin as well.

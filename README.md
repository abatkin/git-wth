# git-wth

`git-wth` is Git What The Heck: a Go rewrite of `git-wtf`.

It displays the state of a Git repository in a readable, easy-to-scan format.
It's useful for getting a summary of how a branch relates to a remote, and for
wrangling many topic branches.

git-wth can show you:
- How a branch relates to the remote repo, if it's a tracking branch.
- How a branch relates to integration branches, if it's a feature branch.
- How a branch relates to the feature branches, if it's an integration
  branch.

git-wth is best used before a git push, or between a git fetch and a git
merge. Be sure to set color.ui to auto or yes for maximum viewing pleasure.

## Usage

```sh
git wth [branch+] [options]
```

If no branch is specified, `git-wth` uses the current branch.

Options:

- `-l`, `--long`: include author info and date for each commit
- `-a`, `--all`: show all branches across all remotes, not just `origin`
- `-A`, `--all-commits`: show all commits, not just the configured maximum
- `-s`, `--short`: do not show commits
- `-k`, `--key`: show the output key
- `-r`, `--relations`: show relation to feature and integration branches
- `-h`, `--help`: show usage and exit
- `--version`: print the version and exit
- `--dump-config`: print the current configuration and exit

Short flags may be combined, so `-lk` is equivalent to `-l -k`. Flags and
branch arguments can be interspersed in any order. A bare `--` terminates
option parsing; anything after it is treated as a branch name even if it
starts with `-`.

## Configuration

`git-wth` looks for a config file in the following order, and uses the first
one that exists:

1. Walking up from the current directory to the filesystem root, checking
   `.git-wthrc` and then the legacy `.git-wtfrc` at each level.
2. The XDG config directory:
   - `$XDG_CONFIG_HOME/git-wth/config` when `$XDG_CONFIG_HOME` is set,
     otherwise `~/.config/git-wth/config`.
   - The legacy `git-wtf/config` in the same directory.
3. Home directory dotfiles: `~/.git-wthrc`, then `~/.git-wtfrc`.

This differs from `git-wtf`, which only walks up from the current directory.

To start a configuration file:

```sh
git wth --dump-config > .git-wthrc
```

The config file is a small YAML file with these keys:

- `integration-branches`: branches treated as integration branches
- `ignore`: branches to hide
- `max_commits`: number of commits to display when `--all-commits` is not used

Local branches referenced in config files must be prefixed with `heads/`, for
example `heads/main`. Remote branches must use `remotes/<remote>/<branch>`.

`versions` is also accepted as a legacy alias for `integration-branches`.

## History and Licensing

git-wth is a Go port of `git-wtf`, originally written in Ruby by
William Morgan (2008–2009). This project continues under the original
GPL-3.0-or-later license.

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU General Public License as published by
the Free Software Foundation, either version 3 of the License, or
(at your option) any later version.

## Compatibility With git-wtf

This project aims to be usable as a drop-in replacement for `git-wtf` where
practical. Compatibility support currently includes:

- fallback loading of `.git-wtfrc` when `.git-wthrc` is not present
- fallback reading of `color.wtf` when `color.wth` is not set
- support for the legacy `versions` config key
- discovery of legacy `git-wtf/config` and `~/.git-wtfrc` global config files

Unlike `git-wtf`, `git-wth` also looks in `$XDG_CONFIG_HOME` (or
`~/.config`) and in the user's home directory for a global config file when
nothing is found via the directory walk. See [Configuration](#configuration)
for the full lookup order.

Backwards-incompatible behavior changes, command-line differences, config key
changes, and other functionality differences from `git-wtf` should be
documented in this README.

## Building

To build `git-wth` with custom version information:

```sh
go build -ldflags="-X main.Version=1.0.0 -X main.BuildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ)" -o git-wth .
```

- `Version`: The version string to display.
- `BuildTime`: The build timestamp (RFC3339 format recommended).

If these are not provided, `git-wth` will attempt to use information from the Go build system (VCS revision and time).

## Development

Run the test suite:

```sh
go test ./...
```

Build the CLI:

```sh
go build -o git-wth .
```

Check help output:

```sh
./git-wth --help
```

### Taskfile

A [Taskfile](https://taskfile.dev) is provided with common development steps.
Run `task --list` to see all tasks. Highlights:

- `task` (default): format, vet, test, and build
- `task build` / `task build:version`: build the CLI (the latter injects
  `Version` from `git describe --tags --always --dirty` and a UTC `BuildTime`
  via `-ldflags`)
- `task test` / `task test:cover`: run tests, optionally with coverage
- `task fmt` / `task vet`: format sources / run `go vet`
- `task help`: build and print `--help`
- `task clean`: remove the built binary
- `task release VERSION=vX.Y.Z [SKIP_TESTS=true]`: validate the version
  (semver `vX.Y.Z`, not already tagged, clean working tree), run tests
  (unless skipped), create an annotated tag, and build with version info.
  The tag is **not** pushed automatically.

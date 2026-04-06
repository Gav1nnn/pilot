# pilot

`pilot` is a Go CLI that reduces setup friction when starting development work.
It combines project discovery, task running, session restore, and environment checks.
It also records usage history to rank results by recency/frequency.

## Install (local build)

```bash
make build
make install
```

Default install path is `~/.local/bin/pilot`.

## Quick start

```bash
pilot init
pilot open api
pilot run dev
pilot session
pilot doctor
pilot version
```

## Shell integration (`cd` support)

`pilot open` returns a path. To directly `cd` in your current shell, source this helper:

```bash
source /absolute/path/to/pilot/scripts/pilot.zsh
pilot-open api
```

## Commands

- `pilot open [query]`
  - discover projects from configured roots and `zoxide`, then print path/open shell/start tmux session.
- `pilot run [query]`
  - discover tasks from `.pilot.yaml`, `Taskfile`, `Makefile`, `package.json`, `justfile`, `README.md` shell code blocks.
- `pilot session`
  - run configured session command, or attach/create tmux session based on folder name.
- `pilot doctor`
  - check required commands, env vars, files, and Go version requirements.
- `pilot init`
  - create `.pilot.yaml` template in current directory.
- `pilot version`
  - print build version information (`--short` and `--json` available).

## Config

`pilot` merges config in this order:

1. Defaults
2. Global config: `<UserConfigDir>/pilot/config.yaml` (if exists)
3. Local config: nearest `.pilot.yaml` from current directory upward (or `--config` path)

See [`examples/pilot.yaml`](./examples/pilot.yaml).

Usage history is stored at `<UserConfigDir>/pilot/history.json`.
On macOS this is typically `~/Library/Application Support/pilot/history.json`.

## Notes

- `pilot open` cannot change the parent shell directory directly. Use `pilot-open` helper or `pilot open --shell`.
- In non-interactive mode, if multiple results match, provide a more specific query.

## Build metadata

`pilot version` uses build-time metadata injected with `ldflags`:

- `Version`
- `Commit`
- `Date`

For local development, default values are used (`dev/none/unknown`) unless built with `make build`.

## Release

This repository includes a [`goreleaser`](./.goreleaser.yaml) config.

```bash
goreleaser release --snapshot --clean
```

Tag-based release is automated with GitHub Actions:

- CI workflow: [`.github/workflows/ci.yml`](./.github/workflows/ci.yml)
- Release workflow: [`.github/workflows/release.yml`](./.github/workflows/release.yml)

Create a tag to publish:

```bash
git tag v0.1.0
git push origin v0.1.0
```

For Homebrew tap publishing, configure `TAP_GITHUB_TOKEN` in repository secrets.
Formula template reference: [`packaging/homebrew/pilot.rb.tmpl`](./packaging/homebrew/pilot.rb.tmpl).

Versioning/changelog references:

- [`docs/versioning.md`](./docs/versioning.md)
- [`CHANGELOG.md`](./CHANGELOG.md)

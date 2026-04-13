# pilot

<p align="center">
  <strong>One CLI to start work faster across all your repos.</strong><br/>
  Discover project → run task → restore session → verify environment.
</p>

<p align="center">
  <a href="https://github.com/Gav1nnn/pilot/actions/workflows/ci.yml"><img src="https://github.com/Gav1nnn/pilot/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/Gav1nnn/pilot/actions/workflows/release.yml"><img src="https://github.com/Gav1nnn/pilot/actions/workflows/release.yml/badge.svg" alt="Release"></a>
  <a href="https://github.com/Gav1nnn/pilot/releases"><img src="https://img.shields.io/github/v/release/Gav1nnn/pilot?sort=semver" alt="Release Version"></a>
  <a href="https://github.com/Gav1nnn/pilot/blob/main/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/Gav1nnn/pilot" alt="Go Version"></a>
</p>

## Why pilot

`pilot` is a workspace orchestrator CLI built with Go.
It focuses on the highest-friction part of daily development: getting into the right repo, finding the right command, restoring context, and validating environment readiness.
Current support target is macOS and Linux.

If you frequently switch between multiple projects, `pilot` helps you stop memorizing paths and task commands.

## Core capabilities

- Project discovery with ranking by query relevance and usage history.
- Task discovery from `.pilot.yaml`, `Taskfile`, `Makefile`, `package.json`, `justfile`, and `README` shell blocks.
- One-command bootstrap with `pilot up` (env checks, services, install, main task, optional session).
- Session recovery with tmux (or custom session command).
- Readiness checks for required commands, env vars, files, and Go minimum version.
- Build metadata support (`version`, `commit`, `date`) for reproducible releases.

## Quickstart (60 seconds)

```bash
# 1) Build and install
make build
make install

# 2) (Optional) enable "pilot-open" to auto-cd in current shell
source /absolute/path/to/pilot/scripts/pilot.zsh

# 3) Initialize local project config
cd /path/to/your/repo
pilot init

# 4) Typical daily flow
pilot-open api
pilot up
pilot run dev
pilot doctor
pilot session
```

`make install` installs binary to `~/.local/bin/pilot`.

## Real-world flow example

```bash
pilot-open payment
pilot run test
pilot run lint
pilot doctor
pilot session
```

This is the common value loop:
find project quickly, run the right command quickly, then resume working context.

## Command reference

| Command | Purpose |
|---|---|
| `pilot open [query]` | Find a project path and print it, or open shell / run command / start session in target project |
| `pilot up` | Bootstrap current project (check env, start services, install deps, run main task) |
| `pilot run [query]` | Discover tasks from known sources and run selected task |
| `pilot session` | Restore or create project session (`tmux` or configured command) |
| `pilot doctor` | Check command/env/file prerequisites and Go version requirements |
| `pilot init` | Generate `.pilot.yaml` template for current repository |
| `pilot version` | Print build metadata (`--short`, `--json`) |

## Configuration

`pilot` loads configuration in this order:

1. Built-in defaults
2. Global config: `<UserConfigDir>/pilot/config.yaml`
3. Nearest local config: `.pilot.yaml` (searching upward from current directory)

Example config: [`examples/pilot.yaml`](./examples/pilot.yaml)

Usage history is stored at `<UserConfigDir>/pilot/history.json`.
On macOS this is typically `~/Library/Application Support/pilot/history.json`.

## Shell integration

`pilot open` returns a path and cannot directly change parent shell `cwd` by itself.
Use helper function:

```bash
source /absolute/path/to/pilot/scripts/pilot.zsh
pilot-open my-repo
```

## Project architecture

```text
cmd/pilot            # entrypoint
internal/cli         # command layer (cobra)
internal/bootstrap   # project bootstrap planner/executor (pilot up)
internal/discover    # project/task discovery
internal/doctor      # environment and toolchain checks
internal/session     # tmux session orchestration
internal/workflow    # shared orchestration helpers
internal/history     # usage history persistence and ranking signal
internal/meta        # build metadata (version/commit/date)
docs/                # design/release/versioning docs
```

## Build and release

Local build:

```bash
make test
make build
pilot version --json
```

Snapshot release:

```bash
goreleaser release --snapshot --clean
```

Tag-based release:

```bash
git tag v0.1.0
git push origin v0.1.0
```

Current default pipeline publishes GitHub Release artifacts (archives + checksums).
Homebrew publishing is optional and should be enabled only after creating a tap repository.

Related files:

- CI workflow: [`.github/workflows/ci.yml`](./.github/workflows/ci.yml)
- Release workflow: [`.github/workflows/release.yml`](./.github/workflows/release.yml)
- GoReleaser config: [`.goreleaser.yaml`](./.goreleaser.yaml)
- Homebrew formula template: [`packaging/homebrew/pilot.rb.tmpl`](./packaging/homebrew/pilot.rb.tmpl)
- Release guide: [`docs/release.md`](./docs/release.md)

## Roadmap

- Better fuzzy ranking and interactive TUI selection.
- Task aliasing and custom ranking per repository.
- Richer doctor checks (ports, processes, language runtimes).
- Plugin extension model.

## Contributing

Contributions are welcome.
For versioning and release conventions, see:

- [`docs/versioning.md`](./docs/versioning.md)
- [`CHANGELOG.md`](./CHANGELOG.md)

## FAQ

**Q: Why doesn't `pilot open` directly change my terminal directory?**  
A: Child processes cannot mutate parent shell `cwd`. Use `pilot-open` helper or `cd "$(pilot open <query>)"`.

**Q: How are candidates ranked?**  
A: Query match score + recency/frequency from usage history.

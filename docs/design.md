# pilot design (MVP)

## Goal

Reduce startup overhead for daily development by providing one CLI entrypoint for:

- project selection
- task execution
- session restore
- readiness checks

## Sources of truth

- Project discovery:
  - configured roots (`project_roots`)
  - `zoxide query -l` (if installed)
- Task discovery:
  - `.pilot.yaml` `tasks`
  - `Taskfile.yml` / `Taskfile.yaml`
  - `Makefile`
  - `package.json` scripts
  - `justfile`
  - `README.md` shell code blocks
- Readiness checks:
  - `.pilot.yaml` `doctor` section
- Ranking:
  - usage history (`<UserConfigDir>/pilot/history.json`)
  - query match score + recency/frequency

## Tradeoffs

- MVP uses simple interactive prompts for multi-match cases instead of full TUI.
- `pilot open` prints target path and can open a subshell, but it cannot change the parent shell directory directly.
- Task parsing is intentionally shallow and safe for speed.

## Future work

- shell integration (`eval "$(pilot env ...)"`) for seamless `cd`
- better ranking/fuzzy scoring
- bookmarks and recent history
- richer doctor checks (ports, process probes, language-specific checks)
- plugin API

## Distribution

- `pilot version` exposes embedded build metadata.
- Release artifacts are generated with `.goreleaser.yaml`.
- CI and tag-based release workflows live under `.github/workflows/`.

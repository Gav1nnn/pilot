# Release guide

## Prerequisites

- `goreleaser` installed locally (optional for local snapshots)
- GitHub repository configured for this project
- Repository secrets:
  - `GITHUB_TOKEN` (provided by GitHub Actions)
  - `TAP_GITHUB_TOKEN` (PAT with write access to Homebrew tap repo)

## CI and release automation

- CI workflow: `.github/workflows/ci.yml`
  - Runs format check, tests and build on push/PR.
- Release workflow: `.github/workflows/release.yml`
  - Triggers on tags matching `v*`.
  - Runs tests and publishes artifacts via goreleaser.
  - Updates Homebrew tap via goreleaser `brews` config.

## Local snapshot build

```bash
goreleaser release --snapshot --clean
```

Artifacts are generated under `dist/`.

## Recommended release flow

1. Ensure tests pass (`go test ./...`).
2. Tag a version, for example `v0.1.0`.
3. Run goreleaser in CI with repository credentials.
4. Publish archives and checksums from `dist/`.

## Version metadata

The binary embeds:

- semantic version
- short git commit
- build date

Check with:

```bash
pilot version
pilot version --json
```

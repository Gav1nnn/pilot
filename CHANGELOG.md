# Changelog

All notable changes to this project are documented in this file.

The format is based on Keep a Changelog and this project follows Semantic Versioning.

## [Unreleased]

### Added
- `open/run` ranking with usage history (recency + frequency).
- README shell command discovery for `pilot run`.
- Go version checks in `pilot doctor`.
- `pilot version` command with plain, short and JSON output.
- Build metadata injection in release builds (`Version`, `Commit`, `Date`).
- `goreleaser` config and release guide.
- CI and tag-based release workflows.

### Changed
- Local install/build docs now use `make build` and `make install`.
- History/config path docs now use OS-specific user config directory semantics.

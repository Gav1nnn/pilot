# Versioning policy

This project follows Semantic Versioning (`MAJOR.MINOR.PATCH`).

## Rules

- Increment `MAJOR` for backward-incompatible CLI changes.
- Increment `MINOR` for backward-compatible new features.
- Increment `PATCH` for bug fixes and internal improvements.

## Tag format

Use `v` prefixed tags:

- `v0.1.0`
- `v0.1.1`
- `v1.0.0`

The release workflow triggers on tags matching `v*`.

## Changelog discipline

- Keep user-facing entries in [`CHANGELOG.md`](../CHANGELOG.md).
- Prefer concise, action-oriented entries under:
  - Added
  - Changed
  - Fixed

# Changelog

## Unreleased

### Changed

- Requires Ochazuke v1.31.0 (was v1.1.0) and oden v1.1.0 (was v1.0.0).
- The version string is set at build time (`-ldflags "-X main.Version=..."`); a plain `go build` reports the module version, the VCS revision (`-dirty` when modified) or `dev`. It was the constant `0.2.0`.
- Ochazuke's standard motions now include `ctrl+e`/`ctrl+y` (viewport scroll). The grid does not scroll by line and `ctrl+e` stays `edit.toggle` in normal mode, so those two rows are left out there; the help window answers both.

### Fixed

- `binding check` no longer reports `ctrl+e` as a duplicate of `edit.toggle` after the upgrade.
- The help window scrolls with `ctrl+e`/`ctrl+y` as well as `j`/`k`, `g g`/`G`, `ctrl+d`/`ctrl+u` and the page keys. (o-csv draws help as text it scrolls itself, so it did not have the dead-window bug o-json had; a test now covers the keys.)

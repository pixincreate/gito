# Changelog

All notable changes to this project will be documented in this file.

## [Unreleased]

## [0.2.0] - 2026-12-21

### Breaking changes

- Builds from source require Go 1.25 or later.
- If you import the `cmd` package, replace `cmd.SetVersion(version)` and `cmd.Execute()` with `cmd.New(version).Execute()`.
  The existing pull request commands and flags keep their names.

### Added

- `gito contributions collect` archives commits, pushes, pull requests, and issues across repositories.
  You can use `gito contrib` as a shorter command.
  The archive includes assignments, comments, reviews, review requests you sent, and merges.
- GitHub collection uses Git and an authenticated `gh` account.
  To collect only Git history, specify an `ssh://` URL and your commit email.
- You can select repositories and identities through prompts, flags, or a JSON file with `--config`.
  Use `--dry-run` to check access without saving an archive.
- Repeat the collection command to resume from saved checkpoints.
  Use `--refresh` to move the previous archive to `previous-<timestamp>` and start again.
- `gito contrib verify` checks archived files against checkpoints and reports known gaps offline.
- Collection writes `summary.json` and `report.md`.
  Use `gito contrib report` to regenerate them offline and group activity by repository or keyword theme.
  The `--since` and `--until` filters include both UTC dates and use the date of each activity, so a review on an older pull request can still count.
- Reports separate uncertain identity matches from confirmed contributions.
  They count submitted reviews and distinct pull requests reviewed separately.

### Changed

- The `gh` and `curl` backends share the same GitHub REST client.
  Gito checks repository names from `--repo` and `origin` before it sends a request.
- The default license changes from CC0 1.0 Universal to Apache-2.0.
  Material previously published under CC0 remains available under CC0.
  Individual files and third-party material can specify different terms.

### Fixed

- Gito starts on macOS 26 with the required `LC_UUID` load command.
- `gito pr diff` preserves whitespace and the final newline with the `curl` backend.
- Gito reports output errors, including failures to close the file specified by `gito pull comments --output`.

## [0.1.0] - 2026-03-06

### Added

- `gito pr` creates, lists, displays, merges, and closes pull requests.
  You can inspect a diff or list pending review requests.
  With `gh`, you can specify labels, assignees, and reviewers when you create a pull request.
- `gito pull comments` shows inline review comments with the diff hunk, author, author association, timestamp, and URL.
  Use `--output` to save the comments to a file.
- `gito pull replies` posts a reply to a review comment.
- Gito detects the repository from `origin` or accepts `--repo owner/repo`.
  It uses `gh` by default and falls back to `curl` with `GITHUB_PAT` if `gh` is unavailable.
  Use `--backend` to select a backend explicitly.
- Release binaries include SHA-256 checksums for Linux and macOS on AMD64 and ARM64, and Windows on AMD64.

# Changelog

## Unreleased

- Text output: show Unicode line and paragraph separators in names and messages as codes.
- Reduce disk writes during sync by keeping unchanged search entries. The first sync aligns older index entries with their message IDs.

## 0.3.6 - 2026-12-22

**Highlights:** A blank `--archive` path could let `sync --restore` overwrite the default archive. The command now rejects it before opening the archive. Long messages also wrap faster.

- Reject blank or missing paths and chat IDs before reading or replacing an archive. Reject blank transcript options and show usage for `help --help` and `version --help`.
- Wrap long message text without repeatedly measuring the entire remaining message.
- Wait seven days before Dependabot proposes new Go module and GitHub Actions versions.

## 0.3.5 - 2026-12-21

**Highlights:** Sync can continue without a restore when Messages recreates a handle. Group chat lists load faster, and builds include Go 1.27.5 security fixes.

- Keep merging when Messages recreates a handle under a new row ID, moving its archived participants and messages instead of requiring `sync --restore`. Thanks @ahalekelly for the report and fix (#76, #77).
- Speed up group chat summaries and message lists by counting participants once for each relevant chat.
- Reject typedstream floating-point markers as message string lengths instead of misreading them as 64-bit integers. Thanks @ReagentX for the report (#73).
- Refresh CrawlKit, SQLite, terminal-width and system dependencies, and use the patched Go 1.27.5 toolchain while retaining the Go 1.27.0 source minimum.

## 0.3.4 - 2026-12-05

**Highlights:** Release binaries use Go 1.27.4 to address the GO-2026-6859 security advisory.

- Security: use Go 1.27.4 for source builds, CI, advisory scans, and releases to address GO-2026-6859, retaining the Go 1.27.0 source minimum.

- Build all packages and the smoke-test CLI in one CI invocation, avoiding a second build with different path-trimming flags.

## 0.3.3 - 2026-11-06

**Highlights:** Preserve literal SQLite paths when opening archives and checking freshness.

- Update CrawlKit to v0.17.4 to preserve literal SQLite paths when opening archives, taking snapshots, and checking freshness; reject ambiguous Windows paths.

- Give native race-test jobs separate Go caches so faster vulnerability scans cannot reserve their immutable cache entries first.

- Check the Go source floor in the existing native test matrix instead of repeating macOS setup, module checks, builds, and tests in a separate job.

- Batch main CodeQL analysis weekly while preserving PR and manual scans.

## 0.3.2 - 2026-10-26

**Highlights:** SQLite lock waits now honor cancellation deadlines, and releases include the Go certificate-validation security fix.

- Update CrawlKit to v0.17.3 so SQLite lock waits honor context deadlines, with SQLite 3.54.1.
- Security: build source, CI, advisory scans, and releases with Go 1.27.3 for the GO-2026-6809 certificate-validation fix, retaining the Go 1.27.0 source minimum.
- Move macOS CI and release verification to macOS 27, preserve the macOS 13 and Go 1.27.0 source floors, and use patched Go 1.27.2 for builds and advisory scans.
- Update CrawlKit to v0.16.6, retaining SQLite v1.59.0 and libc v1.75.7.

## 0.3.1 - 2026-09-22

**Highlights:** Source text cannot execute terminal controls, and malformed attributed bodies no longer replace archived text with truncated or substituted content.

- Escape terminal control characters in message text, conversation names, contacts, and status paths while preserving the original strings in JSON output.
- Preserve leading NUL bytes in attributed message bodies, reject malformed UTF-8 instead of silently truncating it, and retain previously archived text when an unedited body becomes unreadable.
- Reject incomplete UTF-16 attributed bodies and unpaired surrogates instead of overwriting archived text with truncated or substituted content.

## 0.3.0 - 2026-09-13

**Highlights:** Legacy Messages timestamps display correctly, smoke transcripts stay private, and `--out-dir` now refuses existing directories.

- Display legacy Messages timestamps stored in seconds correctly, using the same Apple-epoch conversion for CLI dates and archive retention.
- Keep smoke-transcript artifacts private (0700 directories, 0600 files). **Compatibility:** `--out-dir` must name a new directory; existing paths are refused to prevent overwrites and stale output.
- Report archive availability and byte size from the same normalized filename used by sync and reads, including archive paths with trailing whitespace.
- Preserve literal search queries after `--` and show top-level help when it follows global database/archive flags.
- Update CrawlKit to v0.16.2 and refresh the devenv/Nixpkgs development shell inputs.
- Update the SQLite libc runtime to v1.75.7 and verify macOS/Linux builds with race detection, synthetic CLI smoke tests, and complete frozen advisory scans; pin CI and release Actions to reviewed commits.

## 0.2.1 - 2026-09-11

**Highlights:** Safer archive access and lower temporary snapshot allocation on supported macOS filesystems.

- Protect Messages sources by rejecting foreign archives, source/sidecar aliases, orphaned or hardlinked sidecars, and hardlinked sync outputs before writable archive access; thanks @vincentkoc (#16).
- Reduce macOS snapshot allocation with private copy-on-write clones on supporting same-volume filesystems while retaining generation hashes, private recovery, and portable byte copies (#19); thanks @vincentkoc for the report (#18).
- Validate and lock the filename SQLite actually opens, including symlink/`..` paths and trailing-whitespace normalization, without changing literal Messages source filenames; thanks @vincentkoc (#16).
- Verify snapshot generations without opening or repairing the Messages source, honor cancellation, and serialize complete syncs so older extractions cannot overwrite newer imports; thanks @vincentkoc (#16).
- Require Go 1.27.0 and macOS 13 for new source builds, preferring the Go 1.27.1 toolchain; previously released binaries retain their original requirements.
- Update CrawlKit to v0.16.1, SQLite to v1.58.0, go-runewidth to v0.0.30, and x/sys to v0.48.0; refresh SQLite runtime dependencies and CI checkout/setup-go, deadcode, vulnerability scanner, and artifact-upload actions.
- Verify both supported Go compiler versions and complete frozen-database vulnerability results in macOS CI.
- Add the MIT license and correct the README license reference; thanks @vincentkoc (#13).

## v0.2.0 - 2026-08-14

### Archive and retention

- Make sync merge by default, bind archives to one Messages source, add explicit `sync --restore` replacement, and retain source-attributed tombstones for chats, messages, and subordinate relationships
- Preserve iMessage edits and unsends as stable append-only message events, reconstruct current non-retracted message bodies, and keep tombstoned rows out of normal reads and search
- Migrate v0.1 archives in place to the revision-aware tombstone schema

### Dependencies

- Add `howett.net/plist` to distinguish iMessage per-part edit and unsend metadata in binary property lists
- Update terminal and system dependencies to `go-runewidth` v0.0.27, `go-isatty` v0.0.24, and `x/sys` v0.47.0
## 0.1.1 - 2026-07-18

### Highlights

- Publish platform archives with clean, stable filenames that match the crawler family convention

### Release engineering

- Place GoReleaser binaries in target-only output directories so the unified packager omits internal build IDs and architecture variant suffixes from asset names

## 0.1.0 - 2026-07-18

### Highlights

- Introduce a local-first iMessage crawler with source-native archive synchronization, bounded reading, and privacy-safe read-only Messages snapshots
- Provide human-readable and JSON interfaces for status, chats, messages, search, and phone-only contact export
- Ship official macOS binaries signed by the OpenClaw Foundation and notarized by Apple

### Archive and search

- Synchronize handles, chats, participants, messages, and full-text search into a source-native SQLite archive
- Decode attributed iMessage bodies when plain-text message content is unavailable
- Keep list and search output bounded, terminal-aware, and explicit about follow-up commands

### Automation and privacy

- Expose CrawlKit control metadata and stable JSON output for agents and local automation
- Add context-safe smoke transcripts and fake-data documentation without publishing private Messages content
- Preserve the narrow contact-export contract with deduplicated phone values and no source-specific fields

### Dependencies

- Update CrawlKit to v0.14.3, modernc SQLite to v1.54.0, go-isatty to v0.0.23, and Go to 1.26.5

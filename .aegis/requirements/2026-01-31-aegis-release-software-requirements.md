# Aegis Release (v0) Software Requirements

**Date:** 2026-01-31
**Scope:** Homebrew distribution + SemVer

## Functional Requirements
SR-REL-001: The project shall use SemVer tags (`vX.Y.Z`) on `main` for production releases.
SR-REL-002: Release artifacts shall be published to GitHub Releases.
SR-REL-003: The repo shall include a Homebrew tap under `homebrew/`.
SR-REL-004: The tap shall include `homebrew/Formula/aegis.rb` for production releases.
SR-REL-005: The tap shall include `homebrew/Formula/aegis@<branch>.rb` for pre-release branches.
SR-REL-006: GoReleaser shall build the `aegis` binary from `.aegis/src/cmd/aegis`.
SR-REL-007: GoReleaser shall update Homebrew formula files on release.

## Non-Functional Requirements
NFR-REL-001: Homebrew install paths shall follow standard CLI conventions (`bin/aegis`).
NFR-REL-002: Pre-release formulas shall be deterministic and tied to branch + commit SHA.

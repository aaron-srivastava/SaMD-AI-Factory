# Aegis Release + Homebrew (v0) Design

**Date:** 2026-01-31
**Status:** Draft (validated)
**Scope:** Versioning, GoReleaser, Homebrew distribution

## Goal
Provide a standard CLI installation experience via Homebrew using SemVer tags on `main` and branch-specific pre-release formulas.

## Versioning
- **Main branch:** SemVer tags (`vX.Y.Z`) represent production releases.
- **Branches:** Pre-release versions derived from branch name + short SHA.
- **Source of truth:** Git tags on `main`.

## Release Artifacts
- Release artifacts are published to GitHub Releases.
- Homebrew formulas reference the release tarballs.

## Homebrew Layout (in-repo tap)
- Tap lives in this repo under `homebrew/`.
- Formulas:
  - `homebrew/Formula/aegis.rb` for main releases.
  - `homebrew/Formula/aegis@<branch>.rb` for branch releases.

## GoReleaser
- GoReleaser configuration is placed at `.aegis/src/.goreleaser.yaml`.
- GoReleaser builds the `aegis` binary from `.aegis/src/cmd/aegis`.
- GoReleaser updates Homebrew formula files under `homebrew/Formula/`.

## Install Experience
- Main release: `brew install <tap>/aegis`
- Branch pre-release: `brew install <tap>/aegis@<branch>`

## Out of Scope (v0)
- Other package managers (apt, scoop, pkg, etc.)
- Auto-publishing pre-release formulas from all branches without explicit intent

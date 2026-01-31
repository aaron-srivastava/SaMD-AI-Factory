# Aegis Open (v0) Design

**Date:** 2026-01-28
**Status:** Draft (validated)
**Scope:** `aegis open` and `aegis reload` commands

## Goal
Provide a minimal orchestration entrypoint that opens a per-repo tmux workspace, connects an Opencode TUI running inside a Docker container, and supports reload for dogfooding.

## Architecture Summary
- **CLI:** Go-based `aegis` with commands `aegis open` and `aegis reload`.
- **Workspace identity:** Derived from repo root (git), producing session/container names like `aegis-<repo-name>`.
- **Execution model:** Opencode server runs inside a per-repo Docker container; local tmux pane runs `opencode attach` to connect.
- **Determinism:** Simple, predictable behavior with explicit error handling; no pass-through flags in v0.

## Core Behavior (`aegis open`)
1. Resolve repo root by walking upward from CWD to find `.git`.
   - If found, use repo root and set session name `aegis-<repo-name>`.
   - If not found, use CWD and set session name `aegis-<cwd-basename>`.
2. Require Docker to be available and running.
3. Ensure a per-repo container exists (create if missing) and start Opencode server inside it.
4. Allocate a local port dynamically by scanning from a base (e.g., 42000) until free.
5. Publish the Opencode server to `127.0.0.1:<port>`.
6. Ensure tmux session exists (create if missing, attach if present).
7. In the tmux pane, run `opencode attach http://127.0.0.1:<port>`.

## Reload Behavior (`aegis reload`)
1. Resolve repo root and workspace identity in the same way as `aegis open`.
2. Rebuild the Docker image `aegis-opencode:latest` from `.aegis/src/`.
3. Restart the per-repo container.
4. Allocate a free local port by scanning from a base (e.g., 42000) until free.
5. Publish the Opencode server to `127.0.0.1:<port>`.
6. Ensure tmux session exists (create if missing, attach if present).
7. In the tmux pane, run `opencode attach http://127.0.0.1:<port>`.

## Tmux Behavior
- One session per repo; running `aegis open` from any subfolder reuses the same session.
- v0 uses a single pane for Opencode; future panes reserved for orchestration tasks.

## Docker Behavior
- One container per repo (name derived from repo root).
- Fixed image name `aegis-opencode:latest`; build automatically if missing.
- Fixed workspace mount path inside container (e.g., `/workspace`).
- Opencode server launched inside the container (`opencode serve`).
- If container exists and server is running, reuse it.

## Source Layout
- The Go module and Docker build context live in `.aegis/src/`.
- `.aegis/src/` uses a standard Go layout: `cmd/aegis`, `internal/`, optional `pkg/`.
- The `Dockerfile` lives in `.aegis/src/` and builds `aegis-opencode:latest`.

## Error Handling
- Missing Docker or tmux results in clear, actionable error messages.
- Port allocation failures produce a non-zero exit with a deterministic error.
- If Opencode server fails to start, tmux session still attaches but indicates failure.

## Out of Scope (v0)
- Custom flags for `aegis open` or `aegis reload`
- Multiple panes
- Configurable images or ports
- Non-Docker local Opencode execution

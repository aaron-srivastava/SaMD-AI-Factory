# Aegis Open (v0) Software Requirements

**Date:** 2026-01-28
**Scope:** `aegis open`, `aegis reload`

## Functional Requirements
SR-001: The CLI shall provide a command named `aegis open`.
SR-001a: The CLI shall provide a command named `aegis reload`.
SR-002: The command shall resolve the repo root by walking up from CWD to find `.git`.
SR-003: If no `.git` is found, the command shall use the CWD as the project root.
SR-004: The command shall derive a tmux session name as `aegis-<repo-name>` or `aegis-<cwd-basename>`.
SR-005: The command shall reuse the same tmux session when run from any subfolder of the same repo root.
SR-006: The command shall require Docker to be running and error if it is not available.
SR-007: The command shall ensure a per-repo Docker container exists and is running.
SR-008: The command shall start an Opencode server inside the container if not already running.
SR-009: The command shall allocate a free local port by scanning from a base until an available port is found.
SR-010: The command shall publish the Opencode server to `127.0.0.1:<port>`.
SR-011: The command shall ensure a tmux session exists (create if missing, attach if present).
SR-012: The command shall run `opencode attach http://127.0.0.1:<port>` in the tmux pane.
SR-013: The command shall use the Docker image `aegis-opencode:latest`.
SR-014: If the image is missing, the command shall build it automatically before starting the container.
SR-015: The `aegis reload` command shall rebuild `aegis-opencode:latest` before restarting the container.
SR-016: The tool source and Docker build context shall reside under `.aegis/src/`.

## Non-Functional Requirements
NFR-001: The command shall provide explicit, actionable error messages for missing dependencies (Docker, tmux, opencode).
NFR-002: The command shall exit non-zero on failure conditions.
NFR-003: The command shall be deterministic with minimal side effects (no hidden configuration).

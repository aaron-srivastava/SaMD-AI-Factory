# AEGIS CLI

AEGIS will provide a `aegis` CLI (inspired by tools like Gas Town) to make setup, configuration, and day-to-day workflows repeatable across projects.

## Goals

- Initialize AEGIS in a repository with predictable defaults.
- Configure AI tooling “linking” (providers, endpoints, model selection) without embedding secrets in git.
- Manage multiple projects in a single workspace.
- Convert PDFs (standards, policies) to Markdown/YAML using local-only tooling.
- Keep all agentic assets versioned and reviewable under `.aegis/`.

## Non-Goals

- Replacing the underlying issue tracker or VCS (AEGIS should integrate with them).
- Running proprietary conversions in the cloud (PDF processing is local-only).

## Core Concepts

- **Workspace**: a directory that can contain one or more AEGIS-managed projects.
- **Project**: a project container that points at a git repository and its AEGIS configuration.
- **Aegis Home**: `.aegis/` in a repository, containing agents/skills/templates/utilities.

## Command Overview (Proposed)

### Initialization

- `aegis init`
  - Create `.aegis/` scaffolding (agents/skills/templates/utilities/schemas).
  - Create baseline config (paths, defaults, version metadata).
  - Optionally generate `.devcontainer/` (if requested) to standardize tooling.

### AI Tooling Linking

- `aegis ai link`
  - Configure provider type (local, hosted, OpenAI-compatible).
  - Configure base URL(s), model(s), timeouts.
  - Write non-secret config to `.aegis/config.yaml`.
  - Write secrets to `.env` or OS keychain integration (never committed).

- `aegis ai status`
  - Validate configuration presence (without leaking secrets).
  - Optionally run a connectivity self-check (explicitly opt-in).

### Workflow Management (Beads)

AEGIS workflow state is intended to be backed by a durable, git-backed ledger (beads). The CLI will expose that model using AEGIS terms:

- Tasks: atomic work items
- Releases: collections of tasks planned and executed together
- Triggers: persistent work queues used to assign tasks to agents/roles

Proposed commands:

- `aegis release create|list|show|close`
- `aegis task create|list|show|assign|close`
- `aegis trigger list|run`

### Project Management

- `aegis project add <name> <git-url-or-path>`
  - Register a project in the workspace.
  - Create any required worktree/layout conventions.

- `aegis project list`
- `aegis project remove <name>`
- `aegis project open <name>` (optional convenience)

### Standards/Policies Ingestion (PDF → Markdown/YAML)

- `aegis ingest pdf <input.pdf> --out docs/standards/<name>/`
  - Convert PDF to:
    - `*.md` for human-readable text
    - `*.yaml` for structured extraction (where feasible)
  - Use Docling CLI locally.
  - Capture provenance metadata (source filename, conversion tool version, conversion date).

- `aegis ingest batch <dir> --out docs/standards/`
  - Batch conversion with consistent naming rules.

### Documentation Templates and Export

- `aegis template init <template> --out <path>`
  - Scaffold a document from a standardized template (e.g., RDM-derived templates).

- `aegis export docx <input.md> --out <output.docx>`
  - Convert Markdown to Word for submission workflows where `.docx` is required.

## Files and Conventions

### `.aegis/` (repo-local)

- `.aegis/config.yaml`: non-secret configuration (paths, defaults, feature toggles).
- `.aegis/agents/`, `.aegis/skills/`, `.aegis/templates/`: operational assets.
- `.aegis/utilities/`: helper tools used by workflows (prefer Go for utilities).

### `.env` (local-only)

- Store tokens/keys and any sensitive endpoints here.
- Ensure `.env` is excluded from version control.

## Design Notes

- Prefer explicit subcommands over “magic” auto-detection.
- Make output deterministic and auditable (especially for standards/policies ingestion).
- Fail safely: if configuration is incomplete, provide actionable errors and a “next command” hint.

## Open Questions

- Do projects map 1:1 with git repos, or can a project represent a monorepo subproject?
- Should the CLI manage devcontainers, or just validate they exist?
- What is the minimum viable ingestion metadata required for traceability?

## Related Documents

- [Quick Reference](../quick-reference.md) - CLI command cheat sheet
- [Technical Architecture](technical-architecture.md) - CLI layer implementation details
- [Implementation Roadmap](implementation-roadmap.md) - Phase 1 includes CLI foundation
- [Factory](../concepts/Factory.md) - Workspace concept managed by CLI
- [Factory Initialization Example](../examples/example-factory-init.md) - Step-by-step CLI usage

## References

[1] steveyegge, “gastown,” GitHub repository, https://github.com/steveyegge/gastown (accessed Jan. 17, 2026).

[2] steveyegge, “beads,” GitHub repository, https://github.com/steveyegge/beads (accessed Jan. 17, 2026).

[3] Docling, “docling,” GitHub repository, https://github.com/DS4SD/docling (accessed Jan. 17, 2026).

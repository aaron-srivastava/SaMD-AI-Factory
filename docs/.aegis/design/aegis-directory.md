# `.aegis/` Directory

AEGIS keeps “agentic tooling” in a single, well-known location: `.aegis/`.

## Goals

- Make agent/skill configuration discoverable and reviewable in git.
- Keep prompts, templates, and utilities close to the product they govern.
- Separate “product code” from “delivery/orchestration tooling”.

## Intended Contents

This repository will use `.aegis/` for items like:

- `agents/`: agent definitions (roles, tool permissions, defaults)
- `skills/`: reusable workflows (e.g., doc patterns, code review checklists)
- `templates/`: PRDs, design docs, checklists, release notes, etc.
- `utilities/`: small scripts and helper programs used by agents/humans
- `schemas/`: JSON/YAML schemas for structured artifacts produced by agents

Example layout:

```ascii
.aegis/
├── agents/
├── skills/
├── templates/
├── utilities/
└── schemas/
```

## Conventions

- Prefer small, composable assets over monolithic “do everything” prompts.
- Treat `.aegis/` content as production-critical: changes should be reviewable, tested where possible, and versioned.
- Avoid embedding secrets or environment-specific values.

## Relationship To `docs/`

- `docs/` explains the system and how to use it.
- `.aegis/` contains the operational assets (skills, templates, utilities) that implement the process.

## References

[1] mitkox, “ai-coding-factory,” GitHub repository, https://github.com/mitkox/ai-coding-factory (accessed Jan. 17, 2026).

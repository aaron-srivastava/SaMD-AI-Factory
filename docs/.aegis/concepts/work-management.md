# Work Management (Beads)

AEGIS adopts the workflow management model from Gas Town: work is tracked as small, durable units stored in a git-backed ledger (beads). This makes multi-agent work auditable and resilient to restarts.

## Core Objects

- **Task**: the atomic work item (stored as a bead).
- **Release**: a bundle of tasks planned and executed together.
- **Trigger**: a persistent work queue used to assign tasks to agents/roles.

## Why Beads

- **Durable**: work state persists across crashes and session resets.
- **Auditable**: changes are versioned in git and can be reviewed like code.
- **Composable**: tasks can be grouped into releases and routed through triggers.

## Lifecycle

A typical task lifecycle:

`PENDING → ASSIGNED → IN_PROGRESS → REVIEW → VERIFIED → COMPLETED`

For safety-critical work, tasks can also enter:

`BLOCKED → ESCALATED` (human-in-the-loop)

## Relationship To Roles

- **CTO**: creates releases, decomposes work into tasks, and assigns tasks to triggers.
- **Technicians**: execute tasks pulled from their trigger and produce artifacts/evidence.
- **Observer/Supervisor** (optional): monitors progress, detects stalled work, and initiates recovery.

## Commands (Conceptual)

AEGIS CLI commands will wrap or integrate with beads (`bd`) to provide a consistent UX:

- `aegis release create|list|show|close`
- `aegis task create|list|show|assign|close`
- `aegis trigger list|run`

The exact persistence backend can evolve, but the invariant is that task state is stored durably and is reviewable.

## References

[1] steveyegge, “gastown,” GitHub repository, https://github.com/steveyegge/gastown (accessed Jan. 17, 2026).

[2] steveyegge, “beads,” GitHub repository, https://github.com/steveyegge/beads (accessed Jan. 17, 2026).

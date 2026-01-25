# Upstream Inspirations and Adaptations

AEGIS intentionally combines ideas from existing agentic development systems, adapted for safety-critical SaMD workflows and governance needs.

## Sources

### AI Coding Factory (`mitkox/ai-coding-factory`)

What we adopt:

- “Delivery platform” framing: treat AI-assisted development as a governed system, not ad-hoc prompting.
- Explicit governance and traceability as first-class artifacts.
- A repo-local place for agent assets (agents, skills, templates), adapted to `.aegis/` in this repo.

How we adapt it:

- Apply the patterns to regulated SaMD delivery and documentation expectations.
- Prefer minimal, auditable automation over complex magic.

### Gas Town (`steveyegge/gastown`)

What we adopt:

- Multi-agent orchestration with persistent work tracking.
- Beads-style work items as the “source of truth” for agent coordination.

How we adapt it:

- Use beads (`bd`) as the issue/work ledger for AEGIS work planning and handoffs.
- Expose the model via the AEGIS CLI (`aegis task`, `aegis release`, `aegis trigger`) so humans and agents share the same workflow surface.

### Superpowers (`obra/superpowers`)

What we adopt:

- A “capabilities + tools + prompts” mindset: keep agent power explicit, composable, and reviewable.

How we adapt it:

- Use `.aegis/` to make capabilities auditable and to keep templates/utilities versioned alongside the repo.

### RDM (`innolitics/rdm`)

What we adopt:

- Documentation templates intended for regulated development contexts.

How we adapt it:

- Use RDM templates as the baseline for AEGIS document templates under `.aegis/templates/`.

### Anthropic Skills (`anthropics/skills`)

What we adopt:

- Reusable, tool-oriented skills for automating common tasks.

How we adapt it:

- Use the `docx` skill to support Markdown-first documentation with optional `.docx` export for submission workflows.

### Microsoft Agent Framework (`microsoft/agent-framework`)

What we evaluated:

- MAF's structured workflow model with typed agents and tools.
- AG-UI integration for generative user interfaces.
- C#/.NET implementation patterns.
- Cross-repo orchestration patterns from beads documentation.

What we learned:

- MAF provides strong workflow orchestration capabilities suitable for enterprise scenarios.
- AG-UI offers sophisticated dashboard and visualization capabilities.
- The framework excels at centralized, workflow-driven coordination.

Why we chose a different direction:

- **Language alignment**: Go matches Gastown upstream, enabling direct adaptation.
- **Deployment simplicity**: Single binary over .NET runtime requirements.
- **Offline-first**: SQLite + Git over database server dependencies.
- **Decentralization**: Trigger-based DOIT principle over centralized workflows.

See [Architecture Decision](architecture-decision.md) for detailed rationale on the MAF vs Gastown choice.

Concepts retained from MAF exploration:

- **Skills library pattern**: Provider-agnostic reusable capabilities.
- **Phase-based progression**: Ideation → Prototype → PoC → Pilot → Product.
- **Policies as code**: QMS governance embedded in repository.
- **Multi-repo awareness**: Factory as coordination hub across Products.

The original MAF exploration is documented in [drafts/initial.md](../drafts/initial.md).

## Design Principles

- Governance by default: traceable work items, reviewable artifacts, and explicit acceptance criteria.
- Reproducible tooling: development environment parity via devcontainers.
- Separation of concerns: docs explain; `.aegis/` executes; product code ships.

## Related Documents

- [Architecture Decision](architecture-decision.md) - Why Gastown over MAF
- [Technical Architecture](technical-architecture.md) - System components
- [Orchestration](Orchestration.md) - Agent coordination patterns
- [Glossary](../glossary.md) - Terminology mapping

## References

[1] mitkox, "ai-coding-factory," GitHub repository, https://github.com/mitkox/ai-coding-factory (accessed Jan. 17, 2026).

[2] obra, "superpowers," GitHub repository, https://github.com/obra/superpowers (accessed Jan. 17, 2026).

[3] steveyegge, "gastown," GitHub repository, https://github.com/steveyegge/gastown (accessed Jan. 17, 2026).

[4] innolitics, "rdm," GitHub repository, https://github.com/innolitics/rdm (accessed Jan. 17, 2026).

[5] Anthropic, "skills," GitHub repository, https://github.com/anthropics/skills (accessed Jan. 17, 2026).

[6] Microsoft, "agent-framework," GitHub repository, https://github.com/microsoft/agent-framework (accessed Jan. 17, 2026).

[7] Microsoft Learn, "AG-UI integration with Agent Framework," https://learn.microsoft.com/en-us/agent-framework/integrations/ag-ui/ (accessed Jan. 17, 2026).

# Architecture Decision Record

This document explains the architectural decisions made for AEGIS, including the rationale for choosing Gastown patterns over Microsoft Agent Framework (MAF), and how concepts from various sources were adapted for regulated medical device software development.

## Historical Context

AEGIS architecture was informed by two primary approaches documented in draft materials:

1. **`docs/.aegis/drafts/initial.md`** - Explored Microsoft Agent Framework (MAF) with AG-UI dashboard
2. **`docs/.aegis/drafts/claude_plan.md`** - Proposed Gastown-based decentralized orchestration

After evaluation, the Gastown approach was selected as the foundation, with selected concepts retained from the MAF exploration.

## Decision Summary

| Aspect | MAF Approach | Gastown Approach | **AEGIS Decision** |
|--------|--------------|------------------|-------------------|
| Language | C# / .NET | Go | **Go** |
| Architecture | Centralized workflows | Decentralized agents | **Decentralized** |
| Persistence | EF Core / Postgres | Git-backed ledger | **SQLite + Git** |
| UI | AG-UI (React) | Terminal + IDE | **TUI + VSCode** |
| Orchestration | MAF workflows | Triggers + DOIT | **Triggers + DOIT** |
| Task Model | Beads (C#) | Beads (Go) | **Tasks (Go)** |

## Detailed Rationale

### 1. Language: Go over C#/.NET

**Decision:** Use Go as the primary implementation language.

**Rationale:**
- **Gastown compatibility:** Direct alignment with upstream Gastown codebase enables easier adaptation
- **Single binary deployment:** Go compiles to a single binary, simplifying distribution for regulated environments
- **CLI tooling:** Go has excellent CLI ecosystem (Cobra, Bubble Tea)
- **Cross-platform:** Native cross-compilation without runtime dependencies
- **Performance:** Fast compilation and execution suitable for interactive CLI

**Trade-offs:**
- MAF's C# ecosystem offers richer enterprise integrations
- .NET has more mature medical device industry adoption
- AG-UI provides more sophisticated generative UI capabilities

### 2. Architecture: Decentralized over Centralized

**Decision:** Use decentralized agent orchestration with Triggers and DOIT principle.

**Rationale:**
- **Resilience:** No single point of failure; work continues if individual agents fail
- **Scalability:** Agents can be added without central bottleneck
- **Auditability:** Each agent's work is independently traceable
- **Offline-first:** Works without network connectivity
- **Regulatory fit:** Distributed responsibility aligns with IEC 62304 role separation

**Trade-offs:**
- MAF's centralized workflows provide stronger consistency guarantees
- Centralized orchestration simplifies debugging and monitoring
- AG-UI integration is more natural with MAF workflows

### 3. Persistence: SQLite + Git over EF Core/Postgres

**Decision:** Use SQLite for operational state with Git for versioned persistence.

**Rationale:**
- **Local-first:** No external database server required
- **Auditability:** Git provides complete history of all state changes
- **Portability:** SQLite databases are single files, easily backed up
- **Reproducibility:** Any historical state can be reconstructed from Git
- **Regulatory fit:** Complete audit trail inherent in version control

**Trade-offs:**
- Postgres offers better concurrent write performance
- EF Core provides richer query capabilities
- Git-based persistence adds complexity for high-frequency updates

### 4. UI: TUI + VSCode over AG-UI

**Decision:** Use terminal UI (Bubble Tea) and VSCode extension instead of AG-UI dashboard.

**Rationale:**
- **Developer workflow:** Engineers already work in terminals and IDEs
- **Simplicity:** No separate web application to deploy and maintain
- **Accessibility:** Terminal works over SSH, in containers, everywhere
- **Integration:** VSCode extension provides rich IDE experience where needed

**Trade-offs:**
- AG-UI provides more sophisticated visualizations
- Web dashboard offers easier stakeholder access
- Generative UI capabilities lost without AG-UI

### 5. Orchestration: Triggers + DOIT over MAF Workflows

**Decision:** Use Trigger-based work distribution with DOIT principle.

**Rationale:**
- **Autonomy:** Agents operate independently, reducing coordination overhead
- **Simplicity:** Work appears on queue, agent processes it—no complex routing
- **Resilience:** Persistent triggers survive agent restarts
- **Auditability:** Each trigger operation is a discrete, traceable event

**Trade-offs:**
- MAF workflows encode complex multi-step logic declaratively
- Workflow-based approaches provide better visualization
- Trigger model requires more explicit coordination logic

## Retained MAF Concepts

While Gastown patterns form the foundation, several concepts from the MAF exploration were retained:

### Agent Skills Library
From MAF's structured agent capabilities, AEGIS adopts:
- Skills as reusable, provider-agnostic modules
- Skills stored in `.aegis/skills/` directory
- Skills referenced by agent definitions

### Phase-Based Progression
From MAF's workflow stages, AEGIS adopts:
- Phase Agents (Ideation, Prototype, PoC, Pilot, Product)
- Product lifecycle progression model
- Phase-appropriate Technician activation

### Policies as Code
From MAF's governance patterns, AEGIS adopts:
- QMS policies stored in `.aegis/policies/`
- Definition of Done templates
- Compliance rules as code

### Multi-Repository Coordination
From MAF's cross-repo patterns (via beads documentation), AEGIS adopts:
- Factory as orchestration hub across Products
- Shared protocol registry
- Cross-product traceability

## Concept Mapping

### Gastown → AEGIS Terminology

| Gastown Term | AEGIS Term | Rationale |
|--------------|------------|-----------|
| Town | Factory | Clearer industrial metaphor for regulated manufacturing |
| Mayor | CTO | Reflects real organizational role |
| Rigs | Products | Standard regulated device terminology |
| Crew Members | Team Members | Clearer role designation |
| Polecats | Technicians | Emphasizes specialized worker function |
| Hooks | Triggers | More intuitive for event-driven work |
| Convoys | Releases | Standard release management terminology |
| Beads | Tasks | More intuitive work unit term |
| Deacon | Supervisor | Clearer oversight function |
| Witness | Observer | Standard monitoring terminology |
| Refinery | Integrator | Clearer merge/integration function |
| Dogs | Helpers | Simpler terminology |
| Formulas | Protocols | Emphasizes procedural nature |
| Molecules | Workflows | Standard workflow terminology |
| MEOW | SPEC | More descriptive acronym |
| GUPP | DOIT | Clearer imperative |

### MAF → AEGIS Adaptation

| MAF Concept | AEGIS Adaptation |
|-------------|------------------|
| `*Workflow.cs` files | TOML Protocol templates |
| `*Agent.cs` classes | Markdown agent definitions + Go implementations |
| `Bead.cs` / `BeadThread.cs` | Task schema (JSONL) + SQLite persistence |
| AG-UI components | Bubble Tea TUI views |
| MCP servers | Direct tool integration in agents |
| EF Core persistence | SQLite + Git-backed state |

## Alternative Architectures Considered

### 1. Pure MAF Implementation

**Approach:** Implement AEGIS entirely using Microsoft Agent Framework in C#/.NET.

**Pros:**
- Enterprise-grade framework support
- AG-UI for sophisticated dashboards
- Strong typing and tooling

**Cons:**
- Heavier runtime requirements
- Less alignment with Gastown patterns
- More complex deployment

**Decision:** Rejected in favor of Go-based approach for simplicity and Gastown alignment.

### 2. Hybrid MAF + Gastown

**Approach:** Use MAF for workflow orchestration with Gastown-style persistence.

**Pros:**
- Best of both worlds
- Richer UI capabilities
- Structured workflows

**Cons:**
- Integration complexity
- Two technology stacks to maintain
- Unclear responsibility boundaries

**Decision:** Rejected due to integration complexity.

### 3. Cloud-Native Architecture

**Approach:** Deploy AEGIS as cloud services with Kubernetes orchestration.

**Pros:**
- Scalability
- Team collaboration
- Centralized management

**Cons:**
- Connectivity dependency
- More complex deployment
- Regulatory concerns about cloud data

**Decision:** Rejected for initial implementation; cloud sync available as optional feature.

## Open Questions

### 1. Scrum Integration
Should AEGIS add sprint-based workflow on top of IEC 62304 phases?

**Considerations:**
- Many teams use Scrum for development cadence
- IEC 62304 phases don't map cleanly to sprints
- Adding sprint concept may complicate the model

**Current position:** Defer; Releases can be sprint-scoped without explicit sprint modeling.

### 2. MAF Future Integration
Should AEGIS support MAF as an alternative orchestration backend?

**Considerations:**
- Organizations with .NET investment may prefer MAF
- AG-UI provides capabilities not available in TUI
- Maintaining two backends increases complexity

**Current position:** Design agent interface to allow future MAF backend without current implementation.

## Migration Considerations

For teams evaluating MAF vs AEGIS:

### When to Choose MAF
- Existing .NET/C# codebase
- Need for AG-UI dashboard capabilities
- Enterprise integration requirements
- Team familiarity with .NET ecosystem

### When to Choose AEGIS
- Preference for lightweight, offline-first tooling
- Alignment with Gastown patterns
- Go/CLI-centric development workflow
- Emphasis on auditability and git-based persistence

## References

[1] Microsoft, "agent-framework," GitHub repository, https://github.com/microsoft/agent-framework (accessed Jan. 17, 2026).

[2] steveyegge, "gastown," GitHub repository, https://github.com/steveyegge/gastown (accessed Jan. 17, 2026).

[3] Microsoft Learn, "AG-UI integration with Agent Framework," https://learn.microsoft.com/en-us/agent-framework/integrations/ag-ui/ (accessed Jan. 17, 2026).

[4] steveyegge, "beads," GitHub repository, https://github.com/steveyegge/beads (accessed Jan. 17, 2026).

## Related Documents

- [Technical Architecture](technical-architecture.md) - System components
- [Orchestration](Orchestration.md) - Coordination principles
- [Upstream Inspirations](upstream-inspirations.md) - Source attribution
- [Implementation Roadmap](implementation-roadmap.md) - Development phases

# AEGIS Documentation

**Automated Engineering & Governance for Intelligent SaMD**

A decentralized multi-agent orchestration layer for IEC 62304 compliant medical device software development.

---

## Quick Start

- **New to AEGIS?** Start with the [Glossary](glossary.md) to understand key terms
- **Want to dive in?** See the [Quick Reference](quick-reference.md) for CLI commands
- **Setting up?** Follow the [Factory Initialization Example](examples/example-factory-init.md)

---

## Documentation Structure

High-level folders under `docs/` are intended for end users. AEGIS framework internals (concepts, design notes, and historical drafts) live under `.aegis/docs/`.

```
docs/
├── .aegis/docs/         # AEGIS framework internals
│   ├── concepts/        # Core concepts and mental models
│   ├── design/          # Technical architecture and design decisions
│   └── drafts/          # Working documents (historical reference)
├── examples/           # Sample files and walkthroughs
├── policies/           # QMS policies (company-specific)
├── standards/          # Regulatory standards (company-specific)
├── glossary.md         # Term definitions
├── quick-reference.md  # CLI cheat sheet
├── architecture-diagrams.md  # Visual diagrams
└── references.md       # Global reference index
```

---

## For Users

### Getting Started

| Document | Description |
|----------|-------------|
| [Quick Reference](quick-reference.md) | CLI commands, agent types, safety classes at a glance |
| [Factory Initialization](examples/example-factory-init.md) | Step-by-step setup guide |
| [Glossary](glossary.md) | Definitions of all AEGIS terms |

### Core Concepts

| Document | Description |
|----------|-------------|
| [Factory](.aegis/docs/concepts/Factory.md) | Root workspace containing Products |
| [Technicians](.aegis/docs/concepts/Technicians.md) | Ephemeral worker agents (8 types) |
| [Workflows](.aegis/docs/concepts/Workflows.md) | IEC 62304 lifecycle phases |
| [Releases](.aegis/docs/concepts/Releases.md) | Work tracking and delivery units |
| [Work Management](.aegis/docs/concepts/work-management.md) | Tasks, Triggers, and state |

### Examples

| Document | Description |
|----------|-------------|
| [Factory Initialization](examples/example-factory-init.md) | Complete setup walkthrough |
| [Release Structure](examples/example-release-structure.md) | Sample release with tasks |
| [Agent Definition](examples/example-agent-definition.md) | Technician configuration |
| [Protocol Template](examples/example-protocol-class-b.toml) | Class B workflow template |
| [Task Data](examples/example-task.jsonl) | Raw task JSONL format |

---

## For Developers

### Architecture & Design

| Document | Description |
|----------|-------------|
| [Technical Architecture](.aegis/docs/design/technical-architecture.md) | System components and technology stack |
| [Orchestration](.aegis/docs/design/Orchestration.md) | Agent coordination (SPEC, DOIT, NDI) |
| [Architecture Decision](.aegis/docs/design/architecture-decision.md) | Why Gastown over MAF |
| [Architecture Diagrams](architecture-diagrams.md) | Visual representations |

### Implementation

| Document | Description |
|----------|-------------|
| [Implementation Roadmap](.aegis/docs/design/implementation-roadmap.md) | 6-phase development plan |
| [AEGIS CLI](.aegis/docs/design/aegis-cli.md) | CLI command design |
| [AEGIS Directory](.aegis/docs/design/aegis-directory.md) | `.aegis/` folder structure |
| [Development Environment](.aegis/docs/design/development-environment.md) | Devcontainer setup |

### Background

| Document | Description |
|----------|-------------|
| [Upstream Inspirations](.aegis/docs/design/upstream-inspirations.md) | Source projects and adaptations |
| [Documentation Templates](.aegis/docs/design/documentation-templates-and-export.md) | RDM templates, DOCX export |
| [AI Tooling Compatibility](.aegis/docs/design/ai-tooling-compatibility.md) | Align AGENTS/skills/MCP across agent runtimes |

---

## Reference Materials

### Standards & Compliance

| Resource | Location |
|----------|----------|
| IEC 62304 compliance guidance | [Drafts: Safety Classification](.aegis/docs/drafts/safety_classification.md) |
| Standards (company-specific) | [standards/](standards/) |
| Policies (company-specific) | [policies/](policies/) |

### Global References

All IEEE-formatted citations used in documentation are indexed in [references.md](references.md).

---

## Navigation by Role

### Quality/Regulatory

- [Safety Classification](.aegis/docs/drafts/safety_classification.md) - Class A/B/C rigor
- [Workflows](.aegis/docs/concepts/Workflows.md) - Compliance gates
- [Protocol Template](examples/example-protocol-class-b.toml) - Gate definitions

### Architects

- [Technical Architecture](.aegis/docs/design/technical-architecture.md) - System design
- [Orchestration](.aegis/docs/design/Orchestration.md) - Agent coordination
- [Architecture Decision](.aegis/docs/design/architecture-decision.md) - Design rationale

### Developers

- [Quick Reference](quick-reference.md) - CLI commands
- [Implementation Roadmap](.aegis/docs/design/implementation-roadmap.md) - Build phases
- [Agent Definition](examples/example-agent-definition.md) - Technician format

### Project Managers

- [Releases](.aegis/docs/concepts/Releases.md) - Work tracking
- [Release Structure](examples/example-release-structure.md) - Example release
- [Factory](.aegis/docs/concepts/Factory.md) - Multi-product management

---

## Document Conventions

### Writing Style

- Technical accuracy over brevity
- Examples for all complex concepts
- Cross-references to related documents
- IEEE citations in references.md

### Diagrams

Text-based ASCII diagrams are used throughout for:
- Markdown compatibility
- Terminal rendering
- Version control friendliness

See [Architecture Diagrams](architecture-diagrams.md) for all visual representations.

### Terminology

AEGIS uses specific terminology mapped from Gastown:

| AEGIS Term | Gastown Term | Meaning |
|------------|--------------|---------|
| Factory | Town | Root workspace |
| CTO | Mayor | Global coordinator |
| Product | Rig | SaMD project |
| Technician | Polecat | Ephemeral worker |
| Release | Convoy | Work bundle |
| Task | Bead | Atomic work unit |

See [Glossary](glossary.md) for complete definitions.

---

## Contributing to Documentation

1. Follow the AGENTS.md standards in [docs/AGENTS.md](AGENTS.md)
2. Add new references to [references.md](references.md)
3. Update this README when adding new documents
4. Use cross-links to related content

---

## Drafts (Historical Reference)

These documents contain working notes and explorations that informed the official documentation:

| Document | Description |
|----------|-------------|
| [claude_plan.md](.aegis/docs/drafts/claude_plan.md) | Original Gastown-based AEGIS plan |
| [initial.md](.aegis/docs/drafts/initial.md) | MAF exploration (alternative approach) |
| [safety_classification.md](.aegis/docs/drafts/safety_classification.md) | Class A/B/C rigor analysis |
| [fast_development.md](.aegis/docs/drafts/fast_development.md) | Rapid development considerations |
| [submissions.md](.aegis/docs/drafts/submissions.md) | Regulatory submission notes |

---

## Quick Links

- [Glossary](glossary.md) | [Quick Reference](quick-reference.md) | [Examples](examples/)
- [Factory](.aegis/docs/concepts/Factory.md) | [Technicians](.aegis/docs/concepts/Technicians.md) | [Workflows](.aegis/docs/concepts/Workflows.md) | [Releases](.aegis/docs/concepts/Releases.md)
- [Architecture](.aegis/docs/design/technical-architecture.md) | [Orchestration](.aegis/docs/design/Orchestration.md) | [Roadmap](.aegis/docs/design/implementation-roadmap.md)

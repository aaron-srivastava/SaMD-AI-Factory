# AEGIS: Automated Engineering & Governance for Intelligent SaMD

## System Overview

AEGIS is a **decentralized multi-agent orchestration layer** for IEC 62304 compliant medical device software development. It treats AI-assisted development as a governed manufacturing system rather than ad-hoc prompting, providing full traceability, compliance automation, and audit trails for Software as a Medical Device (SaMD) products.

## Value Proposition

**Problem:** Developing Class A/B/C medical device software requires strict IEC 62304 compliance—requirements traceability, risk analysis, verification evidence, Design History Files (DHF), and safety-class-appropriate rigor. Traditional manual processes are slow, error-prone, and difficult to audit. LLM-assisted development lacks governance and traceability.

**Solution:** AEGIS automates compliance while enabling AI-accelerated development:

- **Automatic compliance**: Tasks auto-link to requirements, risks, and tests; phase gates enforce IEC 62304 progression
- **Traceable by default**: Every decision captured in git-backed audit trails with event sourcing
- **Safety-class aware**: Class A (minimal), B (standard), C (rigorous with human sign-off) workflows parameterized automatically
- **Autonomous agents**: Specialized Technicians (Architect, Developer, Tester, Risk, etc.) execute work with appropriate rigor
- **Offline-first**: No cloud dependency; works in regulated air-gapped environments

## High-Level Design

### Architecture Pattern: Decentralized Multi-Agent Orchestration

```
                Factory (Root Workspace)
                        │
        ┌───────────────┼───────────────┐
        │               │               │
   Product A       Product B       Product C
   (Class B)       (Class C)       (Class A)
        │               │               │
    Observer        Observer        Observer
        │               │               │
   Technicians     Technicians     Technicians
```

**Three Core Principles:**

1. **SPEC** (Standard Protocol for Executing Compliance): Break work into IEC 62304-compliant units with full traceability
2. **DOIT** (Distributed Orchestration of Immediate Tasks): "If work is on your Trigger, YOU MUST RUN IT"—autonomous agent execution
3. **NDI** (Nondeterministic Idempotence): Useful outcomes despite unreliable processes—persistent tasks guarantee eventual compliant completion

### Agent Categories

**Infrastructure Agents** (long-running):
- **CTO**: Global coordinator, initiates Releases, distributes work
- **Supervisor**: Health monitoring, stall detection, recovery
- **Observer**: Per-product oversight, compliance gate monitoring
- **Integrator**: Merge queue processing with compliance verification

**Phase Agents** (per-IEC-62304-phase):
- **Ideation/Prototype/PoC/Pilot/Product**: Manage lifecycle progression from concept to production

**Technician Agents** (ephemeral workers):
- 8 types aligned with IEC 62304 roles: Architect, Developer, Tester, Risk, Regulatory, Documentation, Configuration, Release
- Defined as **Markdown with YAML frontmatter** (no coding required)
- Safety-class-appropriate Definition of Done templates

### Technology Stack

| Component | Technology | Why |
|-----------|------------|-----|
| Language | **Go** | Single binary, Gastown alignment, excellent CLI |
| Persistence | **SQLite + Git** | Offline-first, auditable, complete history |
| Messaging | **NATS JetStream** | Durable, exactly-once delivery |
| UI | **tmux CLI + VS Code** | tmux for interactions, VS Code for dashboard/evidence |
| LLM | **Pluggable** | Claude/OpenAI/local via symlink switching |

### Work Model

```
Release (Work Bundle)
└── Workflow (IEC 62304 Phase: Requirements → Architecture → Design → Implementation → Test → Release)
    └── Task (Atomic Unit with traceability)
        └── Trigger (Git-backed work queue)
            └── Agent executes
```

**Class-Parameterized Gates:**
- **Class A**: Automated approval, basic tests
- **Class B**: Quality review, bidirectional traceability
- **Class C**: Human sign-off required (Quality + Regulatory + PM), full risk→test trace

### Data Flow

```
User Request
    ↓
CTO decomposes via Protocol template
    ↓
Tasks created (JSONL format in Git)
    ↓
Assigned to Triggers (by role)
    ↓
Technicians execute (DOIT principle)
    ↓
Artifacts produced (Git LFS/MinIO)
    ↓
Audit events logged (event sourcing)
    ↓
Compliance gates check evidence
    ↓
Release completed
```

## Key Differentiators

1. **Compliance-First Design**: IEC 62304 and ISO 14971 encoded into the system, not bolted on
2. **Offline Operation**: No cloud dependency; SQLite + Git for regulated environments
3. **Reproducible Everywhere**: Dev containers + VS Code settings ensure identical behavior across clones
4. **Readable Agent Definitions**: YAML frontmatter (model/tools/instructions) instead of code
5. **Safety-Class Parameterization**: Rigor automatically scales from Class A (minimal) to Class C (formal signatures)
6. **NDI Resilience**: Agents can crash, tasks persist; Supervisor recovers stalled work
7. **Full Traceability**: Every artifact links to requirements, risks, tests, and approvals

## Use Cases

- **Class B cardiac monitoring software**: Automated requirements→code→test traceability, 80% coverage enforcement
- **Class C diagnostic imaging AI**: Human sign-off gates, 95% test coverage, FMEA integration
- **Multi-product medical device company**: Factory manages multiple SaMD products with shared compliance protocols
- **Regulatory submissions**: Auto-generate DHF, RTM, and audit trails for FDA/EU MDR submissions

## Getting Started

```bash
aegis init                                    # Create factory
aegis ai link claude                          # Configure LLM
aegis project add cardiac-monitor ~/repo      # Register product (Class B)
aegis start "Add patient data export"         # Decompose → Tasks
aegis run                                     # Agents execute
aegis status                                  # Monitor progress
aegis approve <task-id>                       # Human gate (Class C)
aegis release close REL-2024-001              # Complete release
aegis report dhf                              # Generate submission docs
```

**Result:** Compliant medical device software with full traceability, automated compliance, and auditable AI assistance—at the speed of modern development.

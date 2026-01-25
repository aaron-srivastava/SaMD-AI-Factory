# Factory

The **Factory** is the root workspace for AEGIS operations. It provides a centralized location for managing multiple SaMD Products, shared configuration, and orchestration infrastructure.

## Definition

A Factory is a directory (typically `~/aegis/`) that contains:
- One or more **Products** (SaMD project repositories)
- Shared configuration in `.aegis/`
- Infrastructure for agent coordination
- Factory-level state and audit logs

The Factory concept is adapted from Gastown's "Town" model, specialized for regulated medical device software development.

## Factory Structure

```
~/aegis/                           # Factory root
├── .aegis/                        # Factory-level configuration
│   ├── config.yaml                # Global settings + external system configs
│   ├── agents/                    # Shared agent definitions
│   │   ├── infrastructure/        # CTO, Supervisor, Observer, Integrator
│   │   ├── phase/                 # Ideation, Prototype, PoC, Pilot, Product
│   │   └── technicians/           # Role-based worker agents
│   ├── skills/                    # Reusable agent capabilities
│   │   ├── integration-git.md         # Version control skill
│   │   ├── integration-cicd.md        # Build/CI skill
│   │   ├── integration-feature-flags.md  # Feature flag management
│   │   ├── integration-deployment.md # Deployment to environments
│   │   ├── integration-observability.md  # Monitoring/logging
│   │   ├── integration-infrastructure.md # Infrastructure as code
│   │   ├── integration-document-storage.md # DHF archival
│   │   ├── integration-qms-review.md  # Quality management system
│   │   ├── integration-ticket-tracking.md # Requirements linking
│   │   ├── integration-regulatory-submission.md  # Regulatory packages
│   │   └── samd-*.md              # Domain knowledge skills
│   ├── prompts/                   # Shared prompt templates
│   ├── policies/                  # Governance as code (QMS policies)
│   └── protocols/                 # IEC 62304 workflow templates
│
├── products/                      # Product repositories
│   ├── cardiac-monitor-sw/        # Product A (Class B SaMD)
│   │   ├── .aegis/                # Product-specific overrides
│   │   ├── src/
│   │   └── ...
│   └── imaging-analysis-sw/       # Product B (Class C SaMD)
│       ├── .aegis/
│       └── ...
│
├── state/                         # Factory state (SQLite + Git)
│   ├── tasks.db                   # Task persistence
│   ├── releases.db                # Release tracking
│   └── audit.db                   # Audit trail
│
└── logs/                          # Operational logs
    └── ...
```

### Skills Directory

The `.aegis/skills/` directory contains pluggable skills that connect AEGIS to external systems and encode domain knowledge. Teams configure which providers they use (GitHub vs GitLab, Datadog vs Prometheus, etc.).

See [Skills and External Integrations](../design/skills-and-external-integrations.md) for details.

## Initialization

Initialize a new Factory using the AEGIS CLI:

```bash
# Create a new factory
aegis init ~/aegis

# Or initialize in current directory
cd ~/aegis && aegis init
```

This creates the `.aegis/` structure with default configuration, agent definitions, and protocol templates.

## Work Hierarchy

The Factory organizes work in a strict hierarchy:

```
Factory
└── Product (git repository)
    └── Release (work tracking unit)
        └── Workflow (IEC 62304 phase)
            └── Task (atomic work item)
                └── Trigger (agent work queue)
```

### Relationships

| Entity | Contains | Managed By |
|--------|----------|------------|
| **Factory** | Products, shared config | CTO, Supervisor |
| **Product** | Releases, product config | Observer |
| **Release** | Workflows, bundled Tasks | CTO |
| **Workflow** | Ordered Tasks for a phase | Protocol engine |
| **Task** | Artifacts, evidence | Technicians |
| **Trigger** | Pending work queue | Assigned agent |

## Multi-Product Management

A Factory can manage multiple Products simultaneously. Each Product:
- Has its own git repository
- Maintains its own safety classification
- Can have Product-specific agent overrides in `.aegis/`
- Shares the Factory's protocol templates and policies

### Adding Products

```bash
# Register an existing repository
aegis project add cardiac-monitor ~/repos/cardiac-monitor-sw

# Clone and register
aegis project add imaging-analysis git@github.com:org/imaging-analysis-sw.git
```

### Listing Products

```bash
aegis project list

# Output:
# NAME                 CLASS   RELEASES   STATUS
# cardiac-monitor-sw   B       3          active
# imaging-analysis-sw  C       1          active
```

## Factory-Level Configuration

The Factory's `.aegis/config.yaml` contains global settings:

```yaml
# .aegis/config.yaml
factory:
  name: "Acme Medical Devices"
  version: "1.0.0"

defaults:
  safety_class: "B"
  protocol: "iec62304-class-b"

ai:
  provider: "claude"
  model: "claude-sonnet-4-20250514"

storage:
  type: "sqlite+git"
  path: "./state"

messaging:
  type: "nats"
  url: "nats://localhost:4222"
```

## Product Configuration Override

Products can override Factory defaults in their local `.aegis/config.yaml`:

```yaml
# products/cardiac-monitor-sw/.aegis/config.yaml
product:
  name: "Cardiac Monitor Software"
  safety_class: "B"
  protocol: "iec62304-class-b"

# Override specific settings
defaults:
  test_coverage_threshold: 90
```

## Infrastructure Agents

The Factory runs several infrastructure agents:

| Agent | Scope | Responsibility |
| --- | --- | --- |
| **CTO** | Factory-wide | Global coordination, Release initiation, work decomposition, **skill allocation to Phase Agents** |
| **Supervisor** | Factory-wide | Health monitoring, recovery, patrol cycles |
| **Observer** | Per-Product | Technician oversight, compliance gate monitoring |
| **Integrator** | Per-Product | Merge queue processing, conflict resolution |

**CTO Skill Allocation Role**: Before work begins, the CTO analyzes requirements, selects a Protocol template, and allocates the correct integration skills to each Phase Agent. This ensures agents have access to required external systems (git, CI/CD, feature flags, observability, etc.). See [CTO Responsibilities](../design/cto-responsibilities.md) and [Skills and External Integrations](../design/skills-and-external-integrations.md) for details.

See [Orchestration](../design/Orchestration.md) for details on agent coordination.

## Factory Lifecycle

### 1. Initialization
```bash
aegis init
```
Creates Factory structure and default configuration.

### 2. Product Registration
```bash
aegis project add <name> <path-or-url>
```
Registers Products for AEGIS management.

### 3. Active Development
```bash
aegis start "Feature description"  # Create Release with Tasks
aegis run                          # Execute pending work
aegis status                       # View progress
```

### 4. Release Management
```bash
aegis release list                 # View all Releases
aegis release show REL-2024-03     # Release details
aegis approve aegis-x7k2m          # Human approval gate
aegis release close REL-2024-03    # Complete Release
```

### 5. Reporting
```bash
aegis report dhf                   # Generate Design History File
aegis report rtm                   # Requirements Traceability Matrix
aegis report audit                 # Audit trail export
```

## Offline-First Architecture

The Factory operates in an offline-first mode:
- All state is persisted locally (SQLite + Git)
- Work continues without network connectivity
- Cloud synchronization is optional and explicit
- Audit trails remain complete regardless of connectivity

## Visual Diagram

```
                    ┌─────────────────────────────────────┐
                    │            FACTORY                   │
                    │         (~/aegis/)                   │
                    ├─────────────────────────────────────┤
                    │  CTO Agent      Supervisor Agent    │
                    │      │               │              │
                    │      ▼               ▼              │
                    │  ┌───────┐      ┌─────────┐        │
                    │  │Releases│      │ Health  │        │
                    │  └───┬───┘      │Monitor  │        │
                    │      │          └─────────┘        │
                    └──────┼──────────────────────────────┘
                           │
         ┌─────────────────┼─────────────────┐
         ▼                 ▼                 ▼
   ┌───────────┐    ┌───────────┐    ┌───────────┐
   │ Product A │    │ Product B │    │ Product C │
   │ (Class B) │    │ (Class C) │    │ (Class A) │
   ├───────────┤    ├───────────┤    ├───────────┤
   │ Observer  │    │ Observer  │    │ Observer  │
   │     │     │    │     │     │    │     │     │
   │     ▼     │    │     ▼     │    │     ▼     │
   │Technicians│    │Technicians│    │Technicians│
   └───────────┘    └───────────┘    └───────────┘
```

## Related Concepts

- [Products](../glossary.md#product) - SaMD project containers
- [Releases](Releases.md) - Work tracking units
- [Workflows](Workflows.md) - Lifecycle phase execution
- [Technicians](Technicians.md) - Worker agents
- [Orchestration](../design/Orchestration.md) - Agent coordination
- [CTO Responsibilities](../design/cto-responsibilities.md) - Skill allocation and release planning
- [Skills and External Integrations](../design/skills-and-external-integrations.md) - Pluggable external systems

## References

[1] steveyegge, "gastown," GitHub repository, https://github.com/steveyegge/gastown (accessed Jan. 17, 2026).

[2] mitkox, "ai-coding-factory," GitHub repository, https://github.com/mitkox/ai-coding-factory (accessed Jan. 17, 2026).

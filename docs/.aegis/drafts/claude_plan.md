# AEGIS Implementation Plan
## Automated Engineering & Governance for Intelligent SaMD

A decentralized multi-agent orchestration layer for IEC 62304 compliant medical device software development, based on [Gastown](https://github.com/steveyegge/gastown) architecture patterns.

---

## 1. Concept Mapping: Gastown → AEGIS

| Gastown | AEGIS | Description |
|---------|-------|-------------|
| Mayor | **CTO** | Chief coordinator with full factory visibility |
| Town | **Factory** | Root workspace directory (`~/aegis/`) |
| Rigs | **Projects** | SaMD project containers (git repos) |
| Crew Members | **Team Members** | Persistent workspaces for ongoing development |
| Polecats | **Technicians** | Ephemeral worker agents for discrete tasks |
| Hooks | **Triggers** | Git-backed persistent work queues |
| Convoys | **Releases** | Work tracking units bundling tasks |
| Beads | **Tasks** | Atomic work items stored in git-backed ledgers |
| Deacon | **Supervisor** | Background daemon for system health |
| Witness | **Observer** | Per-project lifecycle manager |
| Refinery | **Integrator** | Merge queue processor with compliance checks |
| Dogs | **Helpers** | Maintenance agents for background tasks |
| Formulas | **Protocols** | TOML-defined IEC 62304 workflow templates |
| Molecules | **Workflows** | Durable chained task sequences |
| Mol Mall | **Protocol Registry** | Shareable compliance workflow templates |
| MEOW | **SPEC** | Standard Protocol for Executing Compliance |
| GUPP | **DOIT** | Distributed Orchestration of Immediate Tasks |

---

## 2. Core Principles

### SPEC (Standard Protocol for Executing Compliance)
Breaking large goals into IEC 62304-compliant work units with full traceability. Every task links to requirements, risk analysis, and verification evidence.

### DOIT (Distributed Orchestration of Immediate Tasks)
"If there is work on your Trigger, YOU MUST RUN IT." Autonomous agent operation with compliance gates.

### NDI (Nondeterministic Idempotence)
Useful outcomes despite unreliable processes - persistent Tasks and oversight agents guarantee eventual compliant completion.

---

## 3. Agent Architecture

Three agent categories work together (inspired by ai-coding-factory's stage/scrum model):

### Infrastructure Agents
| Agent | Role | Responsibilities |
|-------|------|------------------|
| **CTO** | Global Coordinator | Initiates Releases, distributes work, notifies users |
| **Supervisor** | Background Daemon | Monitors health, triggers recovery, runs patrol cycles |
| **Observer** | Per-Product Manager | Oversees Technicians, monitors compliance gates |
| **Integrator** | Merge Processor | Handles conflicts, runs compliance verification |

### Stage Agents (Product Lifecycle)
| Agent | Stage | Purpose |
|-------|-------|---------|
| **IdeationAgent** | Ideation | Requirement gathering, feasibility analysis, safety class determination |
| **PrototypeAgent** | Prototype | Rapid prototyping, architecture exploration |
| **PoCAgent** | PoC | Proof of concept, risk identification, SOUP evaluation |
| **PilotAgent** | Pilot | Limited deployment, clinical validation prep |
| **ProductAgent** | Product | Production readiness, regulatory submission prep |

### Technician Agents (IEC 62304 Roles)
| Agent | Safety Class | Primary Capabilities |
|-------|--------------|---------------------|
| **ArchitectTechnician** | B, C | Software architecture, SOUP analysis, decomposition |
| **DeveloperTechnician** | A, B, C | Code generation, unit implementation |
| **TesterTechnician** | A, B, C | Test generation, execution, coverage analysis |
| **RiskTechnician** | B, C | Hazard analysis, FMEA, risk controls (ISO 14971) |
| **RegulatoryTechnician** | A, B, C | Compliance checking, safety classification |
| **DocumentationTechnician** | A, B, C | DHF generation, RTM maintenance |
| **ConfigurationTechnician** | A, B, C | Version control, baseline management |
| **ReleaseTechnician** | A, B, C | Release packaging, deployment validation |

### Agent Definition Format (Markdown)
Each agent is defined in `.aegis/agents/` as a Markdown file:

```markdown
# Developer Technician Agent

## Role
Implements software units according to detailed design specifications.

## Safety Classes
- Class A, B, C

## Skills Required
- samd-architecture
- code-review
- test-generation

## Triggers
- Receives tasks from CTO or Observer
- Activates on `detailed_design` phase completion

## Outputs
- Source code with traceability annotations
- Unit tests with coverage report
- Code review requests

## Definition of Done
- [ ] Code implements requirements from SDD
- [ ] Traceability links added (@requirement, @risk)
- [ ] Unit tests pass with >80% coverage
- [ ] Static analysis clean
- [ ] Peer review requested
```

---

## 4. Work Unit Hierarchy

```
Release (🚀)
└── Workflow (📋) - IEC 62304 lifecycle phase
    └── Task (📌) - Atomic work unit
        └── Trigger (⚡) - Agent's work queue
```

### Task States
```
PENDING → ASSIGNED → IN_PROGRESS → REVIEW → VERIFIED → COMPLETED
                         ↓
                      BLOCKED → ESCALATED (human-in-the-loop)
```

### Task Schema (JSONL)
```json
{
  "id": "aegis-x7k2m",
  "type": "implementation",
  "safety_class": "B",
  "phase": "detailed_design",
  "requirements": ["REQ-042", "REQ-043"],
  "risks": ["HAZ-007"],
  "assigned_to": "dev-technician-3",
  "verification": {
    "method": "unit_test",
    "evidence": "tests/unit/test_feature.py"
  }
}
```

---

## 5. IEC 62304 Lifecycle Integration

### Protocols (TOML Workflow Templates)
```toml
# protocols/iec62304-class-b.toml
[protocol]
name = "IEC 62304 Class B Development"
version = "1.0.0"
safety_class = "B"

[[phases]]
name = "requirements"
required_artifacts = ["SRS", "hazard_analysis"]
gate = { approvals = ["regulatory"], coverage = 100 }

[[phases]]
name = "architecture"
required_artifacts = ["SAD", "soup_list"]
gate = { approvals = ["architect", "regulatory"] }

[[phases]]
name = "detailed_design"
required_artifacts = ["SDD", "unit_specs"]
depends_on = ["architecture"]

[[phases]]
name = "implementation"
required_artifacts = ["source_code", "unit_tests"]
gate = { test_coverage = 80, static_analysis = "pass" }

[[phases]]
name = "verification"
required_artifacts = ["test_reports", "RTM"]
gate = { approvals = ["qa", "regulatory"], trace_complete = true }
```

### Compliance Gates (Class-Parameterized)

Gate rigor scales with safety class (per `docs/.aegis/drafts/safety_classification.md`):

| Gate Type | Class A | Class B | Class C |
|-----------|---------|---------|---------|
| **Artifact Check** | Automated | Automated | Automated + Quality review |
| **Traceability** | Basic links | Bidirectional | Full risk→test trace |
| **Code Review** | Standard | Architecture verification | Safety-trained reviewers, strict DoD |
| **Testing** | Basic correctness | Risk-based testing | Extensive V&V, fault injection |
| **Approval** | Automated | Quality present | **Human sign-off required** |
| **Release Gate** | Lightweight | Formal review | **Regulatory gate** with signatures |

**Class C Hard Gates** (always require human approval):
- Pre-development design input approval
- Quarterly Design Review (regulatory gate)
- Release Readiness Review (DHF check, formal signatures)
- Post-market surveillance events (CAPA loop)

---

## 6. Technology Stack

| Component | Technology | Rationale |
|-----------|------------|-----------|
| Language | **Go** | Matches Gastown, excellent CLI tooling, fast |
| LLM Integration | **Pluggable via symlinks** | AI folder with provider implementations, switched via `aegis ai link` |
| Message Bus | **NATS JetStream** | Durable, exactly-once delivery |
| Persistence | **SQLite + Git** | Local-first, auditable, crash-resilient |
| Artifact Storage | **Git LFS / MinIO** | Versioned, immutable |
| CLI Framework | **Cobra** | Standard Go CLI, completions |
| TUI | **Bubble Tea** | Rich terminal UI for guided workflows |
| IDE Extension | **VSCode Extension API** | Broad adoption |

### LLM Provider Architecture

All AI-related code lives in the `ai/` folder with provider-specific implementations. A Go utility creates symbolic links based on user selection:

```
ai/
├── providers/
│   ├── claude/           # Anthropic Claude implementation
│   │   ├── client.go
│   │   ├── prompts/
│   │   └── tools/
│   ├── openai/           # OpenAI GPT-4 implementation
│   │   ├── client.go
│   │   ├── prompts/
│   │   └── tools/
│   └── local/            # Local model (Ollama, etc.)
│       ├── client.go
│       ├── prompts/
│       └── tools/
├── active/ → providers/claude/  # Symlink to selected provider
├── skills/               # Shared agent skills (provider-agnostic)
├── agents/               # Agent definitions
└── config.go             # Provider switching logic
```

**Provider Switching:**
```bash
aegis ai link claude    # Select provider (implementation may use symlinks)
aegis ai link openai    # Select provider (implementation may use symlinks)
aegis ai link local     # Select provider (implementation may use symlinks)
```

The main codebase imports from `ai/active/`, making the provider transparent.

---

## 7. UX Improvements

### 7.1 Simpler CLI Commands

**Gastown style:**
```bash
gt convoy create --rig myproject --beads "feat-123,feat-124"
gt sling feat-123 myproject
gt mayor attach
```

**AEGIS simplified:**
```bash
# Single command to start work
aegis start "Add patient data export feature"

# Automatic decomposition into tasks
aegis plan                    # Interactive planning
aegis run                     # Execute current release
aegis status                  # Show progress

# Shorthand aliases
aegis s    # status
aegis r    # run
aegis p    # plan
```

**Command Structure:**
```
aegis
├── init                      # Initialize factory
├── project <add|list|show>   # Manage projects
├── start <description>       # Start new work (creates release + tasks)
├── plan                      # Interactive planning mode
├── run                       # Execute pending tasks
├── status                    # Show current state
├── release <list|show|close> # Manage releases
├── task <list|show|assign>   # Manage tasks
├── approve <task-id>         # Human approval gate
├── report <dhf|rtm|audit>    # Generate compliance reports
└── config                    # Configuration
```

### 7.2 Guided Workflows (TUI)

**Interactive Planning:**
```
┌─────────────────────────────────────────────────────────┐
│  AEGIS - New Feature Planning                           │
├─────────────────────────────────────────────────────────┤
│                                                         │
│  Feature: Add patient data export                       │
│                                                         │
│  Safety Classification:                                 │
│  ○ Class A - No injury possible                        │
│  ● Class B - Non-serious injury possible               │
│  ○ Class C - Death/serious injury possible             │
│                                                         │
│  [↑↓ Navigate] [Enter Select] [Tab Next] [Esc Cancel]  │
└─────────────────────────────────────────────────────────┘
```

**Progress Dashboard:**
```
┌─────────────────────────────────────────────────────────┐
│  AEGIS Factory Status                      [Q]uit       │
├─────────────────────────────────────────────────────────┤
│  Project: cardiac-monitor-sw    Class: B                │
│  Release: REL-2024-03          Phase: Implementation    │
├─────────────────────────────────────────────────────────┤
│  TASKS                                                  │
│  ✓ aegis-a1b2c  Architecture design         COMPLETED   │
│  ✓ aegis-d3e4f  Risk analysis               COMPLETED   │
│  ⟳ aegis-g5h6i  Implement data export       IN_PROGRESS │
│  ○ aegis-j7k8l  Unit tests                  PENDING     │
│  ○ aegis-m9n0p  Integration tests           PENDING     │
├─────────────────────────────────────────────────────────┤
│  TECHNICIANS                                            │
│  🤖 dev-tech-1    Working on aegis-g5h6i    [View Log]  │
│  💤 test-tech-1   Idle                                  │
│  💤 doc-tech-1    Idle                                  │
└─────────────────────────────────────────────────────────┘
```

### 7.3 IDE Integration (VSCode Extension)

**Features:**
- **Status Bar**: Current release, phase, active tasks
- **Tree View**: Product → Release → Tasks hierarchy
- **Inline Annotations**: Traceability links in code comments
- **Command Palette**: All AEGIS commands accessible
- **Notifications**: Task completion, gate failures, approvals needed

**Traceability Annotations:**
```python
# @requirement REQ-042: Patient data must be exportable in CSV format
# @risk HAZ-007: Data corruption during export
# @test TEST-089: test_csv_export_integrity
def export_patient_data(patient_id: str, format: str = "csv") -> bytes:
    ...
```

---

## 8. Project Structure

Inspired by [ai-coding-factory](https://github.com/mitkox/ai-coding-factory)'s `.opencode` folder pattern for agent/skill organization:

```
aegis/
├── cmd/
│   └── aegis/
│       └── main.go              # CLI entry point
├── internal/
│   ├── engine/                  # Core orchestration engine
│   │   ├── workflow.go          # Workflow execution
│   │   ├── protocol.go          # TOML protocol parsing
│   │   └── gates.go             # Phase gate logic
│   ├── storage/
│   │   ├── tasks.go             # Task persistence (JSONL)
│   │   ├── artifacts.go         # Artifact storage
│   │   └── audit.go             # Audit trail
│   ├── messaging/
│   │   ├── bus.go               # NATS integration
│   │   └── triggers.go          # Trigger management
│   ├── tui/
│   │   ├── app.go               # Bubble Tea app
│   │   ├── dashboard.go         # Status dashboard
│   │   └── wizard.go            # Planning wizard
│   └── config/
│       └── symlink.go           # AI provider symlinking utility
│
├── .aegis/                      # Configuration folder (like .opencode)
│   ├── agents/                  # Agent definitions (Markdown)
│   │   ├── infrastructure/
│   │   │   ├── cto-agent.md
│   │   │   ├── supervisor-agent.md
│   │   │   ├── observer-agent.md
│   │   │   └── integrator-agent.md
│   │   ├── stage/               # Stage progression agents
│   │   │   ├── ideation-agent.md
│   │   │   ├── prototype-agent.md
│   │   │   ├── poc-agent.md
│   │   │   ├── pilot-agent.md
│   │   │   └── product-agent.md
│   │   └── technicians/         # IEC 62304 role agents
│   │       ├── architect-agent.md
│   │       ├── developer-agent.md
│   │       ├── tester-agent.md
│   │       ├── risk-agent.md
│   │       ├── regulatory-agent.md
│   │       ├── documentation-agent.md
│   │       ├── configuration-agent.md
│   │       └── release-agent.md
│   │
│   ├── skills/                  # Reusable agent skills (provider-agnostic)
│   │   ├── samd-architecture.md
│   │   ├── samd-risk-analysis.md
│   │   ├── samd-verification.md
│   │   ├── samd-traceability.md
│   │   ├── samd-soup-analysis.md
│   │   ├── samd-dhf-generation.md
│   │   ├── code-review.md
│   │   ├── test-generation.md
│   │   ├── security-audit.md
│   │   └── documentation.md
│   │
│   ├── prompts/                 # Prompt templates
│   │   └── ...
│   │
│   ├── policies/                # Governance as code
│   │   ├── CORPORATE_QMS_POLICY.md
│   │   ├── IEC62304_COMPLIANCE.md
│   │   └── DEFINITION_OF_DONE.md
│   │
│   └── aegis.json               # Main configuration
│
├── ai/                          # LLM provider implementations
│   ├── providers/
│   │   ├── claude/
│   │   │   ├── client.go
│   │   │   ├── prompts/
│   │   │   └── tools/
│   │   ├── openai/
│   │   │   ├── client.go
│   │   │   ├── prompts/
│   │   │   └── tools/
│   │   └── local/
│   │       ├── client.go
│   │       ├── prompts/
│   │       └── tools/
│   ├── active/ → providers/claude/  # Symlink
│   └── interface.go             # Common AI interface
│
├── protocols/                   # IEC 62304 workflow templates
│   ├── iec62304-class-a.toml
│   ├── iec62304-class-b.toml
│   └── iec62304-class-c.toml
│
├── compliance/                  # Compliance engine
│   ├── iec62304.go
│   ├── iso14971.go
│   └── traceability.go
│
├── vscode-extension/
│   ├── package.json
│   └── src/
│       └── extension.ts
│
├── docs/
│   ├── concepts/
│   ├── compliance/
│   ├── design/
│   └── roadmap/
│
└── tests/
```

### Key Design Patterns from ai-coding-factory

1. **Agent definitions as Markdown** - Version-controlled, human-readable agent configs
2. **Skills as reusable modules** - Provider-agnostic capabilities that agents can invoke
3. **Stage-based progression** - ideation → prototype → poc → pilot → product
4. **Policies as code** - QMS governance embedded in repository
5. **Definition of Done templates** - Explicit traceability requirements per phase

---

## 9. Implementation Phases

### Phase 1: Foundation (Core CLI + Task Management)
1. Initialize Go project with Cobra CLI
2. Implement Task storage (SQLite + JSONL)
3. Create basic commands: `init`, `project`, `task`, `status`
4. Build Trigger system for work queues
5. Implement git-backed persistence

### Phase 2: Agent Framework + LLM Integration
1. Build base agent interface with Anthropic Claude
2. Implement CTO agent for work coordination
3. Create DeveloperTechnician with code generation
4. Create TesterTechnician with test generation
5. Add Supervisor daemon for background monitoring

### Phase 3: IEC 62304 Compliance Engine
1. Implement Protocol parser (TOML)
2. Build phase gate verification
3. Create traceability engine (RTM)
4. Add safety classification logic
5. Implement audit trail with event sourcing

### Phase 4: UX Layer
1. Build TUI dashboard with Bubble Tea
2. Create interactive planning wizard
3. Implement guided workflows
4. Add rich status displays

### Phase 5: IDE Integration
1. Create VSCode extension scaffold
2. Implement status bar + tree view
3. Add command palette integration
4. Build inline traceability annotations

### Phase 6: Advanced Features
1. Protocol Registry for sharing workflows
2. Cross-project references
3. Federation support
4. Compliance report generation (DHF, RTM)

---

## 10. Verification Plan

### Testing the Implementation
1. **Unit tests**: Each agent, compliance rule, workflow step
2. **Integration tests**: End-to-end task flow
3. **Compliance tests**: Verify IEC 62304 gate logic
4. **CLI tests**: Command execution and output

### Manual Verification
1. Create a sample Project with Class B classification
2. Run `aegis start "Add vital signs monitoring"`
3. Verify CTO decomposes into appropriate tasks
4. Watch Technicians execute with audit logging
5. Verify phase gates block non-compliant transitions
6. Generate RTM and DHF reports
7. Test VSCode extension integration

---

## 11. Key Files to Create First

1. `cmd/aegis/main.go` - CLI entry point
2. `internal/agent/base.go` - Agent interface
3. `internal/storage/tasks.go` - Task persistence
4. `internal/workflow/protocol.go` - Protocol parsing
5. `internal/compliance/iec62304.go` - Compliance rules
6. `protocols/iec62304-class-b.toml` - Sample protocol

---

## Resolved Decisions

1. **Protocol Registry**: Local-only initially (protocols stored in project)
2. **LLM Providers**: Pluggable via `ai/` folder with symlinks for provider switching
3. **Naming Theme**: CTO, Factory, Projects, Team Members, Technicians, Triggers, Releases, Tasks
4. **Offline Mode**: Offline-first architecture; cloud available as option
5. **Class C Gates**: Class-parameterized rigor per `docs/.aegis/drafts/safety_classification.md`; Class C requires human sign-off at critical gates

## Open Questions

1. **Scrum Integration**: Should we add sprint-based workflow on top of IEC 62304 phases?

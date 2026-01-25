# AEGIS Quick Reference

A one-page cheat sheet for common AEGIS operations.

---

## CLI Commands

### Initialization & Setup

```bash
aegis init                          # Initialize factory in current directory
aegis init ~/aegis                  # Initialize factory at specific path
aegis ai link claude                # Configure Claude as LLM provider
aegis ai link openai                # Configure OpenAI as LLM provider
aegis ai status                     # Check AI provider configuration
```

### Product Management

```bash
aegis project add <name> <path>     # Register existing repository
aegis project add <name> <git-url>  # Clone and register repository
aegis project list                  # List all products
aegis project show <name>           # Show product details
aegis project remove <name>         # Unregister product
```

### Work Management

```bash
aegis start "description"           # Create release with auto-decomposition
aegis plan                          # Interactive planning mode
aegis run                           # Execute pending tasks
aegis status                        # Show factory status
aegis status --release REL-2024-03  # Show specific release status
```

### Release Management

```bash
aegis release list                  # List all releases
aegis release show <id>             # Show release details
aegis release close <id>            # Complete a release
```

### Task Management

```bash
aegis task list                     # List all tasks
aegis task list --state pending     # Filter by state
aegis task show <id>                # Show task details
aegis task assign <id> <agent>      # Manually assign task
```

### Approvals

```bash
aegis approve list                  # List pending approvals
aegis approve <task-id>             # Approve a gate
aegis approve <task-id> --comment "..." # Approve with comment
```

### Reports

```bash
aegis report dhf                    # Generate Design History File
aegis report rtm                    # Generate Requirements Traceability Matrix
aegis report audit                  # Export audit trail
aegis report audit --from 2024-01-01 --to 2024-03-31  # Date range
```

### Shorthand Aliases

```bash
aegis s     # status
aegis r     # run
aegis p     # plan
```

---

## Agent Types

### Infrastructure Agents (Long-running)

| Agent | Role | Scope |
|-------|------|-------|
| **CTO** | Global coordinator | Factory-wide |
| **Supervisor** | Health monitor | Factory-wide |
| **Observer** | Technician oversight | Per-Product |
| **Integrator** | Merge processor | Per-Product |

### Phase Agents (Per-IEC-62304-Phase)

| Agent | Phase | Purpose |
|-------|-------|---------|
| **Ideation** | Ideation | Requirements, feasibility |
| **Prototype** | Prototype | Rapid prototyping |
| **PoC** | Proof of Concept | Risk identification |
| **Pilot** | Pilot | Clinical validation |
| **Product** | Production | Release readiness |

### Technician Agents (Ephemeral)

| Agent | Classes | Primary Work |
|-------|---------|--------------|
| **Architect** | B, C | Architecture, SOUP |
| **Developer** | A, B, C | Implementation |
| **Tester** | A, B, C | Test generation |
| **Risk** | B, C | Hazard analysis |
| **Regulatory** | A, B, C | Compliance |
| **Documentation** | A, B, C | DHF, RTM |
| **Configuration** | A, B, C | Version control |
| **Release** | A, B, C | Packaging |

---

## Safety Class Comparison

| Aspect | Class A | Class B | Class C |
|--------|---------|---------|---------|
| **Risk Level** | No injury | Non-serious injury | Death/serious injury |
| **Architecture** | Optional | Required | Required + detailed |
| **Detailed Design** | Not required | Optional | Required |
| **Code Review** | Standard | Architecture check | Safety-trained reviewer |
| **Test Coverage** | Basic | Risk-based (80%) | Extensive (95%) |
| **Traceability** | Basic | Bidirectional | Full risk→test |
| **Approval** | Automated | Quality review | **Human sign-off** |
| **Release Gate** | Lightweight | Formal review | **Regulatory gate** |

---

## Phase Gate Requirements

### Class A Gates
- [ ] Tests passing
- [ ] Requirements documented
- [ ] Automated approval

### Class B Gates
- [ ] All Class A requirements
- [ ] Architecture documented
- [ ] Verification records complete
- [ ] Risk file updated
- [ ] Quality representative review

### Class C Gates
- [ ] All Class B requirements
- [ ] Detailed design verified
- [ ] Full traceability (risk→req→test)
- [ ] DHF artifacts complete
- [ ] **Formal signatures required**:
  - Quality lead
  - Regulatory lead
  - Project manager

---

## Task States

```
PENDING → ASSIGNED → IN_PROGRESS → REVIEW → VERIFIED → COMPLETED
                          ↓
                       BLOCKED → ESCALATED
```

| State | Description |
|-------|-------------|
| PENDING | Created, waiting for assignment |
| ASSIGNED | Assigned to agent, not started |
| IN_PROGRESS | Agent actively working |
| REVIEW | Work complete, awaiting review |
| VERIFIED | Review passed |
| COMPLETED | Done |
| BLOCKED | Waiting on dependency |
| ESCALATED | Needs human intervention |

---

## Traceability Annotation Syntax

Use these annotations in code comments:

```python
# @requirement REQ-042: Description of requirement
# @risk HAZ-007: Description of hazard
# @test TEST-089: test_function_name
def my_function():
    pass
```

### Annotation Types

| Annotation | Format | Purpose |
|------------|--------|---------|
| `@requirement` | `REQ-###` | Link to requirement |
| `@risk` | `HAZ-###` | Link to hazard/risk |
| `@test` | `TEST-###` | Link to test case |
| `@soup` | `SOUP-###` | Link to SOUP component |
| `@review` | `REV-###` | Link to review record |

---

## Directory Structure

```
~/aegis/                        # Factory root
├── .aegis/                     # Configuration
│   ├── config.yaml             # Factory config
│   ├── agents/                 # Agent definitions
│   ├── skills/                 # Reusable skills
│   ├── policies/               # QMS policies
│   └── protocols/              # Workflow templates
├── products/                   # Product repos
│   └── <product>/
│       └── .aegis/             # Product overrides
├── state/                      # Persistence
│   ├── tasks.db
│   └── releases.db
└── logs/                       # Operational logs
```

---

## Protocol Template (TOML)

```toml
[protocol]
name = "IEC 62304 Class B"
safety_class = "B"

[[phases]]
name = "requirements"
required_artifacts = ["SRS", "hazard_analysis"]
gate = { approvals = ["regulatory"] }

[[phases]]
name = "implementation"
depends_on = ["requirements"]
gate = { test_coverage = 80 }
```

---

## Troubleshooting

### Common Issues

| Issue | Solution |
|-------|----------|
| `aegis: command not found` | Add AEGIS to PATH or use full path |
| `No factory found` | Run `aegis init` in workspace |
| `AI provider not configured` | Run `aegis ai link <provider>` |
| `Task stuck in ASSIGNED` | Check agent health, may need restart |
| `Gate timeout` | Run `aegis approve list` and approve pending |

### Health Checks

```bash
aegis status                    # Overall health
aegis ai status                 # AI provider status
aegis task list --state blocked # Find stuck tasks
aegis approve list              # Pending approvals
```

### Logs

```bash
# View recent logs
tail -f ~/aegis/logs/aegis.log

# View agent-specific logs
tail -f ~/aegis/logs/cto.log
tail -f ~/aegis/logs/supervisor.log
```

---

## Key Principles

### SPEC (Standard Protocol for Executing Compliance)
Every task links to requirements, risks, and verification evidence.

### DOIT (Distributed Orchestration of Immediate Tasks)
"If there is work on your Trigger, YOU MUST RUN IT."

### NDI (Nondeterministic Idempotence)
Useful outcomes despite unreliable processes—persistent tasks ensure completion.

---

## Quick Links

- [Glossary](glossary.md) - Term definitions
- [Factory](.aegis/docs/concepts/Factory.md) - Workspace concept
- [Technicians](.aegis/docs/concepts/Technicians.md) - Worker agents
- [Workflows](.aegis/docs/concepts/Workflows.md) - Lifecycle phases
- [Releases](.aegis/docs/concepts/Releases.md) - Work tracking
- [Orchestration](.aegis/docs/design/Orchestration.md) - Coordination
- [Examples](examples/) - Sample files

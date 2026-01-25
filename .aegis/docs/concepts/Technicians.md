# Technicians

**Technicians** are ephemeral worker agents that execute discrete Tasks according to IEC 62304 role responsibilities. They are the primary workforce of the AEGIS Factory, performing specialized work under the coordination of Infrastructure and Phase agents.

## Definition

A Technician is an AI agent that:
- Executes atomic Tasks from a Trigger (work queue)
- Operates within a specific IEC 62304 role
- Produces traceable artifacts and evidence
- Terminates after completing assigned work (ephemeral lifecycle)

Technicians are adapted from Gastown's "Polecats" concept, specialized for regulated medical device software development roles.

## Technician Types

AEGIS defines eight Technician types aligned with IEC 62304 roles:

| Technician | Safety Classes | Primary Capabilities |
|------------|----------------|---------------------|
| **ArchitectTechnician** | B, C | Software architecture, SOUP analysis, decomposition |
| **DeveloperTechnician** | A, B, C | Code generation, unit implementation |
| **TesterTechnician** | A, B, C | Test generation, execution, coverage analysis |
| **RiskTechnician** | B, C | Hazard analysis, FMEA, risk controls (ISO 14971) |
| **RegulatoryTechnician** | A, B, C | Compliance checking, safety classification |
| **DocumentationTechnician** | A, B, C | DHF generation, RTM maintenance |
| **ConfigurationTechnician** | A, B, C | Version control, baseline management |
| **ReleaseTechnician** | A, B, C | Release packaging, deployment validation |

### Safety Class Responsibilities

The safety class determines which Technicians are involved and their rigor level:

| Technician | Class A | Class B | Class C |
|------------|---------|---------|---------|
| ArchitectTechnician | - | Required | Required + detailed design |
| DeveloperTechnician | Required | Required | Required + safety training |
| TesterTechnician | Required | Required | Required + V&V focus |
| RiskTechnician | - | Required | Required + FMEA |
| RegulatoryTechnician | Required (light) | Required | Required (extensive) |
| DocumentationTechnician | Required (minimal) | Required | Required (comprehensive) |
| ConfigurationTechnician | Required | Required | Required |
| ReleaseTechnician | Required | Required | Required + formal sign-off |

## Technician Lifecycle

Technicians follow an ephemeral lifecycle:

```
SPAWN → INITIALIZE → EXECUTE → REPORT → TERMINATE
           │
           ▼
    [Load from Trigger]
           │
           ▼
    [Execute Task(s)]
           │
           ▼
    [Produce Artifacts]
           │
           ▼
    [Update Task State]
```

### Lifecycle Phases

1. **Spawn**: Agent instance created when work appears on a Trigger
2. **Initialize**: Load task context, required skills, and relevant artifacts
3. **Execute**: Perform the work according to role and Definition of Done
4. **Report**: Update Task state, produce artifacts, log audit trail
5. **Terminate**: Clean up and release resources

## Agent Definition Format

Technicians are defined as Markdown files with YAML frontmatter in `.aegis/agents/technicians/`. This format follows patterns from Copilot and Claude sub-agent definitions, enabling readable agent configurations without coding.

### Format Structure

```markdown
---
# YAML frontmatter contains structured configuration
agent:
  name: Developer Technician
  type: technician
  id: dev-technician
  version: 1.0.0
  description: Implements software units per detailed design

model:
  provider: claude  # claude | openai | local
  name: claude-sonnet-4-20250514
  temperature: 0.2
  max_tokens: 8192

safety_classes:
  - A
  - B
  - C

tools:
  - name: read_file
    description: Read source files and documentation
  - name: write_file
    description: Create or modify source code files
  - name: run_tests
    description: Execute unit tests and report coverage
  - name: escalate_to_human
    description: Escalate blockers requiring human decision

skills:
  - samd-architecture
  - code-review
  - test-generation

triggers:
  queue: dev-technician
  activates_on:
    - detailed_design.completed
  receives_from:
    - CTO
    - Observer

limits:
  max_execution_time: 2h
  max_file_changes: 50
---

# Developer Technician Agent

## Instructions

You are a Developer Technician in the AEGIS Factory...

## Definition of Done

### Class B
- [ ] Code implements requirements from SDD
- [ ] Traceability links added (@requirement, @risk)
- [ ] Unit tests pass with >80% coverage
...
```

### Frontmatter Sections

| Section | Purpose |
|---------|---------|
| `agent` | Identity and metadata (name, type, id, version) |
| `model` | LLM configuration (provider, model name, parameters) |
| `safety_classes` | Which safety classes this agent operates on |
| `tools` | Available tools with names and descriptions |
| `skills` | Skills loaded from `.aegis/skills/` |
| `triggers` | Work queue and activation conditions |
| `limits` | Resource constraints (time, files, lines) |

### Markdown Body

The body contains human-readable instructions, Definition of Done checklists, and behavioral guidelines. This content is passed directly to the LLM as the system prompt.

See [Example Agent Definition](../examples/example-agent-definition.md) for a complete annotated example.

## Individual Technician Details

### ArchitectTechnician

**Purpose**: Designs software architecture and manages SOUP analysis.

**Inputs**:
- Software requirements specification (SRS)
- Hazard analysis results
- SOUP candidates list

**Outputs**:
- Software Architecture Document (SAD)
- SOUP list with risk assessment
- Component decomposition
- Interface specifications

**Definition of Done**:
- [ ] SAD complete and consistent with SRS
- [ ] All SOUP components identified and evaluated
- [ ] Risk controls mapped to architecture elements
- [ ] Architecture review completed (Class B/C)

---

### DeveloperTechnician

**Purpose**: Implements software units according to specifications.

**Inputs**:
- Detailed design specifications (SDD)
- Unit requirements
- Coding standards

**Outputs**:
- Source code with traceability annotations
- Unit tests
- Code review requests

**Definition of Done**:
- [ ] Code implements requirements from SDD
- [ ] Traceability annotations added (`@requirement`, `@risk`)
- [ ] Unit tests pass with required coverage
- [ ] Static analysis clean
- [ ] Peer review requested

---

### TesterTechnician

**Purpose**: Generates and executes tests, analyzes coverage.

**Inputs**:
- Test requirements
- Software under test
- Risk-based testing priorities

**Outputs**:
- Test cases and test scripts
- Test execution reports
- Coverage analysis
- Defect reports

**Definition of Done**:
- [ ] Test cases cover all requirements in scope
- [ ] Tests executed with documented results
- [ ] Coverage meets threshold for safety class
- [ ] All critical defects addressed or documented
- [ ] Test report generated

---

### RiskTechnician

**Purpose**: Performs hazard analysis and manages risk controls.

**Inputs**:
- Intended use and use context
- Software requirements
- Architecture documentation

**Outputs**:
- Hazard analysis (FMEA, FTA)
- Risk assessment matrices
- Risk control specifications
- Residual risk evaluation

**Definition of Done**:
- [ ] All foreseeable hazards identified
- [ ] Risk levels assessed per ISO 14971
- [ ] Risk controls specified for unacceptable risks
- [ ] Traceability to requirements established
- [ ] Risk review completed (Class B/C)

---

### RegulatoryTechnician

**Purpose**: Ensures compliance with regulatory requirements.

**Inputs**:
- Current project state
- Applicable regulations and standards
- Previous compliance assessments

**Outputs**:
- Safety classification rationale
- Compliance checklists
- Gap analysis reports
- Submission readiness assessment

**Definition of Done**:
- [ ] Safety class determination documented
- [ ] IEC 62304 requirements mapped to artifacts
- [ ] Compliance gaps identified and addressed
- [ ] Regulatory review completed

---

### DocumentationTechnician

**Purpose**: Generates and maintains Design History File (DHF) artifacts.

**Inputs**:
- Engineering artifacts
- Traceability data
- Template requirements

**Outputs**:
- DHF documents
- Requirements Traceability Matrix (RTM)
- Change documentation
- Review records

**Definition of Done**:
- [ ] DHF artifacts complete for current phase
- [ ] RTM updated with bidirectional traces
- [ ] Documents follow template standards
- [ ] Cross-references verified

---

### ConfigurationTechnician

**Purpose**: Manages version control and baseline configuration.

**Inputs**:
- Source artifacts
- Version requirements
- Baseline specifications

**Outputs**:
- Configuration baselines
- Version tags
- Change records
- Build manifests

**Definition of Done**:
- [ ] All artifacts under version control
- [ ] Baseline established with unique identifier
- [ ] SOUP versions documented
- [ ] Build reproducible from baseline

---

### ReleaseTechnician

**Purpose**: Packages releases and validates deployment.

**Inputs**:
- Release candidate artifacts
- Release checklist
- Deployment specifications

**Outputs**:
- Release package
- Deployment validation report
- Release notes
- Installation instructions

**Definition of Done**:
- [ ] All release gate criteria met
- [ ] Package integrity verified
- [ ] Deployment tested in target environment
- [ ] Release documentation complete
- [ ] Human sign-off obtained (Class C)

## Skills Library

Technicians access shared skills defined in `.aegis/skills/`:

| Skill | Description | Used By |
|-------|-------------|---------|
| `samd-architecture` | SaMD architecture patterns | ArchitectTechnician |
| `samd-risk-analysis` | ISO 14971 risk methods | RiskTechnician |
| `samd-verification` | V&V strategies | TesterTechnician |
| `samd-traceability` | Traceability linking | DocumentationTechnician |
| `samd-soup-analysis` | SOUP evaluation | ArchitectTechnician |
| `samd-dhf-generation` | DHF document creation | DocumentationTechnician |
| `code-review` | Code review practices | DeveloperTechnician |
| `test-generation` | Test case creation | TesterTechnician, DeveloperTechnician |
| `security-audit` | Security assessment | ArchitectTechnician, TesterTechnician |
| `documentation` | Technical writing | DocumentationTechnician |

## Comparison: Agent Types

AEGIS uses three categories of agents:

| Category | Lifecycle | Scope | Examples |
|----------|-----------|-------|----------|
| **Infrastructure** | Long-running | Factory/Product | CTO, Supervisor, Observer, Integrator |
| **Phase** | Per-IEC-62304-phase | Product | Ideation, Prototype, PoC, Pilot, Product |
| **Technician** | Ephemeral | Task | Architect, Developer, Tester, Risk, etc. |

### Infrastructure Agents

Long-running agents that manage the Factory and Products:

- **CTO**: Global coordination, Release initiation
- **Supervisor**: Health monitoring, recovery
- **Observer**: Per-Product Technician oversight
- **Integrator**: Merge queue processing

### Phase Agents

Manage specific IEC 62304 lifecycle phases:

- **IdeationAgent**: Requirements gathering, feasibility
- **PrototypeAgent**: Rapid prototyping, exploration
- **PoCAgent**: Proof of concept, risk identification
- **PilotAgent**: Limited deployment, clinical validation
- **ProductAgent**: Production readiness, regulatory submission

### Technicians (This Document)

Ephemeral workers executing discrete tasks.

## Coordination Flow

```
                    CTO
                     │
         ┌───────────┴───────────┐
         ▼                       ▼
      Observer              Observer
     (Product A)           (Product B)
         │                       │
    ┌────┴────┐             ┌────┴────┐
    ▼         ▼             ▼         ▼
Technician Technician  Technician Technician
  (Dev)     (Test)       (Risk)    (Doc)
    │         │             │         │
    ▼         ▼             ▼         ▼
 [Task]    [Task]        [Task]    [Task]
```

## Definition of Done Templates

Each safety class has different DoD requirements:

### Class A DoD (Minimal)
- Code compiles and passes basic tests
- Requirements linked
- Documentation updated

### Class B DoD (Standard)
- All Class A requirements
- Architecture verified
- Risk controls implemented
- Peer review completed
- Verification evidence documented

### Class C DoD (Rigorous)
- All Class B requirements
- Safety-trained reviewer sign-off
- Detailed design verified
- Full risk→requirement→test traceability
- Human approval at critical gates

## Related Concepts

- [Factory](Factory.md) - Workspace containing Products
- [Workflows](Workflows.md) - Lifecycle phase execution
- [Releases](Releases.md) - Work tracking units
- [Tasks](work-management.md) - Atomic work items
- [Orchestration](../design/Orchestration.md) - Agent coordination

## References

[1] steveyegge, "gastown," GitHub repository, https://github.com/steveyegge/gastown (accessed Jan. 17, 2026).

[2] mitkox, "ai-coding-factory," GitHub repository, https://github.com/mitkox/ai-coding-factory (accessed Jan. 17, 2026).

[3] IEC 62304:2006/AMD 1:2015, "Medical device software - Software life cycle processes," International Electrotechnical Commission.

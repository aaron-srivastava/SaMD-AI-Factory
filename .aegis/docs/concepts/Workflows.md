# Workflows

**Workflows** are durable chained task sequences that implement IEC 62304 lifecycle phases. They provide the structure for executing regulated software development processes with appropriate compliance gates.

## Definition

A Workflow is:
- A sequence of Tasks organized to accomplish a lifecycle objective
- Instantiated from a Protocol template
- Bound to a specific Release and Product
- Subject to compliance gates that vary by safety class

Workflows are adapted from Gastown's "Molecules" concept, specialized for IEC 62304 lifecycle management.

## IEC 62304 Lifecycle Phases

AEGIS Workflows map directly to IEC 62304 lifecycle phases:

```
┌─────────────┐   ┌─────────────┐   ┌─────────────┐   ┌─────────────┐
│ Requirements│──▶│ Architecture│──▶│  Detailed   │──▶│Implementation│
│    (5.2)    │   │    (5.3)    │   │Design (5.4) │   │    (5.5)    │
└─────────────┘   └─────────────┘   └─────────────┘   └─────────────┘
                                                              │
┌─────────────┐   ┌─────────────┐   ┌─────────────┐           │
│   Release   │◀──│   System    │◀──│ Integration │◀──────────┘
│    (5.8)    │   │Testing (5.7)│   │Testing (5.6)│
└─────────────┘   └─────────────┘   └─────────────┘
```

### Phase Mapping

| IEC 62304 Clause | Phase Name | Description |
|------------------|------------|-------------|
| 5.2 | Requirements | Software requirements analysis |
| 5.3 | Architecture | Software architectural design |
| 5.4 | Detailed Design | Software detailed design |
| 5.5 | Implementation | Software unit implementation and verification |
| 5.6 | Integration | Software integration and integration testing |
| 5.7 | System Testing | Software system testing |
| 5.8 | Release | Software release |

## Protocols (Workflow Templates)

Workflows are instantiated from **Protocols**—TOML-defined templates that specify:
- Required phases and their order
- Required artifacts per phase
- Compliance gate criteria
- Phase dependencies

### Protocol Example (Class B)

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
depends_on = ["requirements"]

[[phases]]
name = "detailed_design"
required_artifacts = ["SDD", "unit_specs"]
depends_on = ["architecture"]

[[phases]]
name = "implementation"
required_artifacts = ["source_code", "unit_tests"]
gate = { test_coverage = 80, static_analysis = "pass" }
depends_on = ["detailed_design"]

[[phases]]
name = "integration"
required_artifacts = ["integration_tests", "integration_report"]
depends_on = ["implementation"]

[[phases]]
name = "verification"
required_artifacts = ["test_reports", "RTM"]
gate = { approvals = ["qa", "regulatory"], trace_complete = true }
depends_on = ["integration"]

[[phases]]
name = "release"
required_artifacts = ["release_package", "release_notes"]
gate = { approvals = ["qa", "regulatory", "management"] }
depends_on = ["verification"]
```

## Compliance Gates

Gates are checkpoints that verify conditions before allowing phase progression. Gate rigor scales with safety class:

### Gate Types by Safety Class

| Gate Type | Class A | Class B | Class C |
|-----------|---------|---------|---------|
| **Artifact Check** | Automated | Automated | Automated + Quality review |
| **Traceability** | Basic links | Bidirectional | Full risk→test trace |
| **Code Review** | Standard | Architecture verification | Safety-trained reviewers |
| **Testing** | Basic correctness | Risk-based testing | Extensive V&V, fault injection |
| **Approval** | Automated | Quality present | **Human sign-off required** |
| **Release Gate** | Lightweight | Formal review | **Regulatory gate** with signatures |

### Class C Hard Gates

These gates always require human approval for Class C products:

1. **Pre-development Design Input Approval**
   - Before starting detailed design
   - Confirms requirements completeness
   - Risk analysis reviewed

2. **Quarterly Design Review**
   - Formal regulatory gate
   - Architecture and risk control verification
   - Documentation completeness check

3. **Release Readiness Review**
   - DHF completeness verification
   - All traceability confirmed
   - Formal signature collection

4. **Post-market Surveillance Events**
   - CAPA loop integration
   - Adverse event response
   - Field feedback incorporation

## Workflow State Progression

The standard workflow progresses through analysis, development, and testing phases. The release phase includes special states for deployment vs release (per TIR45):

```
┌──────────────┐
│   PENDING    │  ← Workflow created, not started
└──────┬───────┘
       │ start
       ▼
┌──────────────┐
│   ACTIVE     │  ← Tasks being executed
└──────┬───────┘
       │ gate passed
       ▼
┌──────────────┐
│  GATE_REVIEW │  ← Awaiting gate verification
└──────┬───────┘
       │ approved
       ▼
┌──────────────┐
│  COMPLETED   │  ← Phase finished (standard phases)
└──────────────┘
       │
       ▼
   [Next Phase]
```

### Release Phase: Deployment vs Released (TIR45 Alignment)

For teams using feature flags, the **Release** phase can distinguish deployment from release:

```text
DEPLOYED  →  Code in production, feature flag OFF (users can't access)
RELEASED  →  Feature flag enabled, users can access
```

This aligns with FDA TIR45 guidance. Teams without feature flag infrastructure can release directly.

### State Descriptions

| State | Description |
| --- | --- |
| PENDING | Workflow phase created but not yet started |
| ACTIVE | Tasks within the phase are being executed |
| GATE_REVIEW | All tasks complete, awaiting gate verification |
| COMPLETED | Gate passed, phase finished |
| DEPLOYED | Code deployed to production (optional: feature flags OFF) |
| RELEASED | Features available to users |
| BLOCKED | Waiting for external dependency or resolution |
| FAILED | Gate failed, requires remediation |

## Phase Dependencies

Workflows enforce dependencies between phases:

```yaml
# Dependencies for Class B workflow
requirements: []                 # No dependencies, can start immediately
architecture: [requirements]     # Must complete requirements first
detailed_design: [architecture]  # Must complete architecture first
implementation: [detailed_design]
integration: [implementation]
verification: [integration]
release: [verification]
```

### Conditional Progression

Some phases may be skipped based on safety class:

| Phase | Class A | Class B | Class C |
|-------|---------|---------|---------|
| Requirements | Required | Required | Required |
| Architecture | Optional | Required | Required |
| Detailed Design | Not Required | Optional | Required |
| Implementation | Required | Required | Required |
| Integration | Required | Required | Required |
| Verification | Required | Required | Required |
| Release | Required | Required | Required |

## Workflow Persistence

Workflow state is persisted using SQLite + Git:

```sql
-- workflows table
CREATE TABLE workflows (
    id TEXT PRIMARY KEY,
    release_id TEXT NOT NULL,
    protocol TEXT NOT NULL,
    current_phase TEXT,
    state TEXT DEFAULT 'PENDING',
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    FOREIGN KEY (release_id) REFERENCES releases(id)
);

-- workflow_phases table
CREATE TABLE workflow_phases (
    id TEXT PRIMARY KEY,
    workflow_id TEXT NOT NULL,
    phase_name TEXT NOT NULL,
    state TEXT DEFAULT 'PENDING',
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    gate_result TEXT,
    FOREIGN KEY (workflow_id) REFERENCES workflows(id)
);
```

## Protocol Templates

AEGIS includes protocol templates for each safety class:

### Class A Protocol (Minimal)

```toml
[protocol]
name = "IEC 62304 Class A Development"
safety_class = "A"

[[phases]]
name = "requirements"
required_artifacts = ["SRS"]
gate = { automated = true }

[[phases]]
name = "implementation"
required_artifacts = ["source_code", "tests"]
depends_on = ["requirements"]

[[phases]]
name = "release"
required_artifacts = ["release_package"]
depends_on = ["implementation"]
```

### Class C Protocol (Rigorous)

```toml
[protocol]
name = "IEC 62304 Class C Development"
safety_class = "C"

[[phases]]
name = "requirements"
required_artifacts = ["SRS", "hazard_analysis", "risk_assessment"]
gate = {
    approvals = ["regulatory", "quality", "clinical"],
    human_required = true
}

[[phases]]
name = "architecture"
required_artifacts = ["SAD", "soup_list", "security_analysis"]
gate = {
    approvals = ["architect", "regulatory", "quality"],
    human_required = true
}
depends_on = ["requirements"]

[[phases]]
name = "detailed_design"
required_artifacts = ["SDD", "unit_specs", "interface_specs"]
gate = {
    approvals = ["architect", "quality"],
    human_required = true
}
depends_on = ["architecture"]

[[phases]]
name = "implementation"
required_artifacts = ["source_code", "unit_tests", "code_review"]
gate = {
    test_coverage = 95,
    static_analysis = "pass",
    approvals = ["quality"],
    human_required = true
}
depends_on = ["detailed_design"]

[[phases]]
name = "integration"
required_artifacts = ["integration_tests", "integration_report"]
gate = { approvals = ["quality"] }
depends_on = ["implementation"]

[[phases]]
name = "verification"
required_artifacts = ["system_tests", "RTM", "verification_report"]
gate = {
    approvals = ["qa", "regulatory", "clinical"],
    trace_complete = true,
    human_required = true
}
depends_on = ["integration"]

[[phases]]
name = "release"
required_artifacts = ["release_package", "DHF", "release_notes"]
gate = {
    approvals = ["qa", "regulatory", "management", "clinical"],
    human_required = true,
    signatures = ["quality_lead", "regulatory_lead", "project_manager"]
}
depends_on = ["verification"]
```

## Visual Workflow Diagram

```
         ┌─────────────────────────────────────────────────┐
         │                    RELEASE                       │
         │              (Work Tracking Unit)                │
         └─────────────────────────┬───────────────────────┘
                                   │
    ┌──────────────────────────────┼──────────────────────────────┐
    │                              │                              │
    ▼                              ▼                              ▼
┌────────────┐              ┌────────────┐              ┌────────────┐
│ Requirements│              │Architecture│              │  Release   │
│  Workflow  │─────────────▶│  Workflow  │─────────────▶│  Workflow  │
│            │    gate      │            │    gate      │            │
└──────┬─────┘              └──────┬─────┘              └──────┬─────┘
       │                           │                           │
  ┌────┴────┐                ┌────┴────┐                 ┌────┴────┐
  │  Tasks  │                │  Tasks  │                 │  Tasks  │
  ├─────────┤                ├─────────┤                 ├─────────┤
  │ Task 1  │                │ Task 1  │                 │ Task 1  │
  │ Task 2  │                │ Task 2  │                 │ Task 2  │
  │ Task 3  │                │ Task 3  │                 │ Task 3  │
  └─────────┘                └─────────┘                 └─────────┘
```

## Related Concepts

- [Factory](Factory.md) - Contains Products with Workflows
- [Releases](Releases.md) - Work tracking units containing Workflows
- [Technicians](Technicians.md) - Execute Tasks within Workflows
- [Tasks](work-management.md) - Atomic work items
- [Orchestration](../design/Orchestration.md) - Coordination principles

## References

[1] IEC 62304:2006/AMD 1:2015, "Medical device software - Software life cycle processes," International Electrotechnical Commission.

[2] steveyegge, "gastown," GitHub repository, https://github.com/steveyegge/gastown (accessed Jan. 17, 2026).

[3] Johner Institute, "A comprehensive guide to IEC 62304," https://blog.johner-institute.com/iec-62304-medical-software/ (accessed Jan. 17, 2026).

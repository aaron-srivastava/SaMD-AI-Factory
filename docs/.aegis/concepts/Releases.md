# Releases

**Releases** are work tracking units that bundle related Tasks together for planning and execution. They provide the organizational structure for delivering compliant software increments through IEC 62304 lifecycle phases.

## Definition

A Release is:
- A collection of Tasks planned and executed together
- Bound to a specific Product and safety class
- Subject to workflow progression and compliance gates
- The unit of delivery for regulatory and deployment purposes

Releases are adapted from Gastown's "Convoys" concept, specialized for regulated medical device software delivery.

## Work Unit Hierarchy

```
Release (work tracking unit)
└── Workflow (IEC 62304 lifecycle phase)
    └── Task (atomic work unit)
        └── Trigger (agent's work queue)
```

### Relationship to Other Concepts

| Entity | Relationship to Release |
|--------|------------------------|
| **Product** | Parent container; one Product has many Releases |
| **Workflow** | Child; Release contains ordered Workflows for each phase |
| **Task** | Grandchild; Workflows contain atomic Tasks |
| **CTO** | Creates and manages Releases |
| **Observer** | Monitors Release progress per Product |

## Release Lifecycle

```
┌──────────┐   ┌──────────┐   ┌──────────┐   ┌──────────┐   ┌──────────┐
│ PLANNING │──▶│  ACTIVE  │──▶│  REVIEW  │──▶│ APPROVED │──▶│ RELEASED │
└──────────┘   └──────────┘   └──────────┘   └──────────┘   └──────────┘
                    │              │
                    ▼              ▼
              ┌──────────┐   ┌──────────┐
              │  BLOCKED │   │ REJECTED │
              └──────────┘   └──────────┘
```

### State Descriptions

| State | Description |
|-------|-------------|
| **PLANNING** | Release created, Tasks being decomposed |
| **ACTIVE** | Tasks being executed by Technicians |
| **REVIEW** | All Tasks complete, awaiting final gate review |
| **BLOCKED** | Waiting for external dependency or resolution |
| **APPROVED** | All gates passed, ready for deployment |
| **RELEASED** | Deployed to production |
| **REJECTED** | Failed gate review, requires remediation |

## Release Planning

### Initiating a Release

```bash
# Start new work (creates Release + decomposes into Tasks)
aegis start "Add patient data export feature"

# Or create Release explicitly
aegis release create --name "REL-2024-03" --description "Patient data export"
```

### CTO Decomposition

When a Release is initiated, the CTO agent:
1. Analyzes the feature/change request
2. Determines safety impact and required phases
3. Decomposes work into Tasks
4. Assigns Tasks to appropriate Triggers
5. Creates Workflow instances for each required phase

Example decomposition:

```
Release: REL-2024-03 "Patient Data Export"
├── Workflow: Requirements
│   ├── Task: Define export data requirements
│   ├── Task: Identify export format requirements
│   └── Task: Perform hazard analysis for export function
├── Workflow: Architecture
│   ├── Task: Design export module architecture
│   ├── Task: Evaluate SOUP for CSV/PDF libraries
│   └── Task: Define interface specifications
├── Workflow: Implementation
│   ├── Task: Implement CSV export function
│   ├── Task: Implement PDF export function
│   ├── Task: Write unit tests
│   └── Task: Code review
├── Workflow: Verification
│   ├── Task: Execute integration tests
│   ├── Task: Execute system tests
│   └── Task: Update RTM
└── Workflow: Release
    ├── Task: Package release artifacts
    ├── Task: Generate release notes
    └── Task: Validate deployment
```

## Release Gates by Safety Class

Release readiness review rigor varies by safety class:

### Class A Release Gate

- **Automated checks**:
  - All Tasks completed
  - Basic tests passing
  - Requirements documented

- **Human involvement**: Optional review

### Class B Release Gate

- **Automated checks**:
  - All Tasks completed
  - All tests passing
  - Architecture documented
  - Verification records complete

- **Human involvement**: Quality representative review

### Class C Release Gate

- **Automated checks**:
  - All Tasks completed
  - All tests passing (>95% coverage)
  - Full traceability confirmed
  - DHF artifacts complete

- **Human involvement**: **Required formal review**
  - Quality lead sign-off
  - Regulatory lead sign-off
  - Project manager sign-off
  - Clinical representative sign-off (if applicable)

## Release Schema

Releases are stored in the git-backed ledger:

```json
{
  "id": "REL-2024-03",
  "product_id": "cardiac-monitor-sw",
  "name": "Patient Data Export",
  "description": "Add ability to export patient data in CSV and PDF formats",
  "safety_class": "B",
  "state": "ACTIVE",
  "protocol": "iec62304-class-b",
  "created_at": "2024-03-15T10:00:00Z",
  "created_by": "cto-agent",
  "workflows": [
    {
      "phase": "requirements",
      "state": "COMPLETED",
      "task_count": 3
    },
    {
      "phase": "architecture",
      "state": "COMPLETED",
      "task_count": 3
    },
    {
      "phase": "implementation",
      "state": "ACTIVE",
      "task_count": 4
    },
    {
      "phase": "verification",
      "state": "PENDING",
      "task_count": 3
    },
    {
      "phase": "release",
      "state": "PENDING",
      "task_count": 3
    }
  ],
  "artifacts": [],
  "approvals": []
}
```

## Release Commands

### Creating Releases

```bash
# Interactive creation
aegis start "Feature description"

# Explicit creation with options
aegis release create \
  --name "REL-2024-03" \
  --product cardiac-monitor-sw \
  --description "Patient data export" \
  --protocol iec62304-class-b
```

### Managing Releases

```bash
# List all releases
aegis release list

# Show release details
aegis release show REL-2024-03

# View release progress
aegis status --release REL-2024-03

# Close completed release
aegis release close REL-2024-03
```

### Human Approval Gates

```bash
# Approve a task at a gate
aegis approve aegis-x7k2m

# Approve with comment
aegis approve aegis-x7k2m --comment "Reviewed and verified"

# List pending approvals
aegis approve list
```

## Release Versioning

Releases follow semantic versioning with regulatory extensions:

```
<major>.<minor>.<patch>[-<prerelease>][+<build>]

Examples:
1.0.0          # Initial release
1.1.0          # Feature addition
1.1.1          # Bug fix
1.2.0-rc.1     # Release candidate
1.2.0+build.42 # Build metadata
```

### Version Increment Rules

| Change Type | Safety Impact | Version Bump |
|-------------|---------------|--------------|
| Bug fix | None | Patch |
| Bug fix | Safety-related | Minor + documentation |
| New feature | None | Minor |
| New feature | Safety-related | Minor + risk review |
| Breaking change | Any | Major |
| Safety class change | Increased risk | Major + re-classification |

## Artifact Packaging

Release artifacts are packaged with full traceability:

```
release-cardiac-monitor-sw-1.2.0/
├── MANIFEST.json           # Package manifest
├── release-notes.md        # User-facing changes
├── source/                 # Source code snapshot
├── binaries/               # Built artifacts
├── tests/                  # Test evidence
│   ├── unit-tests.xml
│   ├── integration-tests.xml
│   └── coverage-report.html
├── documentation/          # DHF artifacts
│   ├── SRS.md
│   ├── SAD.md
│   ├── SDD.md
│   ├── RTM.md
│   └── risk-analysis.md
├── approvals/              # Sign-off records
│   └── approvals.json
└── audit/                  # Audit trail
    └── audit-log.jsonl
```

## Post-Market Integration

Releases integrate with post-market surveillance:

### Feedback Loop

```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│  Production  │────▶│  Monitoring  │────▶│   Feedback   │
│   Release    │     │              │     │    Triage    │
└──────────────┘     └──────────────┘     └──────┬───────┘
                                                  │
                     ┌────────────────────────────┼────────────────────────────┐
                     │                            │                            │
                     ▼                            ▼                            ▼
              ┌────────────┐              ┌────────────┐              ┌────────────┐
              │   Normal   │              │   Safety   │              │  Adverse   │
              │  Feedback  │              │   Issue    │              │   Event    │
              └──────┬─────┘              └──────┬─────┘              └──────┬─────┘
                     │                           │                           │
                     ▼                           ▼                           ▼
              ┌────────────┐              ┌────────────┐              ┌────────────┐
              │ Next Sprint│              │   CAPA     │              │    MDR     │
              │  Backlog   │              │  Process   │              │  Report    │
              └────────────┘              └────────────┘              └────────────┘
```

### Class-Specific Surveillance

| Aspect | Class A | Class B | Class C |
|--------|---------|---------|---------|
| Feedback intake | Business metrics | + Safety screening | + Mandatory safety screen |
| Triage frequency | As needed | Weekly | Daily review |
| CAPA integration | Ad hoc | Pattern-triggered | Systematic |
| Regulatory reporting | None | Trend reporting | MDR/Vigilance mandatory |

## Release Example Structure

A complete Release for a Class B product:

```
Release: REL-2024-03
├── Product: cardiac-monitor-sw
├── Safety Class: B
├── Protocol: iec62304-class-b
├── State: ACTIVE
│
├── Workflows:
│   ├── requirements (COMPLETED)
│   │   ├── aegis-a1b2c: Define requirements [COMPLETED]
│   │   ├── aegis-d3e4f: Hazard analysis [COMPLETED]
│   │   └── Gate: PASSED (regulatory approval)
│   │
│   ├── architecture (COMPLETED)
│   │   ├── aegis-g5h6i: Architecture design [COMPLETED]
│   │   ├── aegis-j7k8l: SOUP analysis [COMPLETED]
│   │   └── Gate: PASSED (architect + regulatory approval)
│   │
│   ├── implementation (ACTIVE)
│   │   ├── aegis-m9n0p: Implement export [IN_PROGRESS]
│   │   ├── aegis-q1r2s: Write unit tests [PENDING]
│   │   ├── aegis-t3u4v: Code review [PENDING]
│   │   └── Gate: PENDING
│   │
│   ├── verification (PENDING)
│   │   └── Gate: PENDING
│   │
│   └── release (PENDING)
│       └── Gate: PENDING (requires qa + regulatory)
│
├── Artifacts: 12 documents, 4 test reports
├── Approvals: 2/5 required
└── Audit: 47 events logged
```

## Related Concepts

- [Factory](Factory.md) - Contains Products with Releases
- [Workflows](Workflows.md) - Lifecycle phases within Releases
- [Tasks](work-management.md) - Atomic work items
- [Technicians](Technicians.md) - Execute Release Tasks
- [Orchestration](../design/Orchestration.md) - Release coordination

## References

[1] steveyegge, "gastown," GitHub repository, https://github.com/steveyegge/gastown (accessed Jan. 17, 2026).

[2] IEC 62304:2006/AMD 1:2015, "Medical device software - Software life cycle processes," International Electrotechnical Commission.

[3] ISO 13485:2016, "Medical devices - Quality management systems - Requirements for regulatory purposes," International Organization for Standardization.

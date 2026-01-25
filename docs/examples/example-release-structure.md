# Example Release Structure

This document shows a complete example of an AEGIS Release with decomposed Tasks, demonstrating the work hierarchy and state progression.

## Release Overview

```yaml
Release ID: REL-2024-03
Product: cardiac-monitor-sw
Name: "Patient Data Export Feature"
Description: "Add ability to export patient monitoring data in CSV and PDF formats"
Safety Class: B
Protocol: iec62304-class-b
State: ACTIVE
Created: 2024-03-15T09:00:00Z
Created By: cto-agent
```

## Release Visualization

```
REL-2024-03: Patient Data Export
├── Status: ACTIVE
├── Progress: 40% (6/15 tasks complete)
│
├── Workflow: Requirements (COMPLETED)
│   ├── aegis-a1b2c: Define requirements ............... [COMPLETED]
│   ├── aegis-d3e4f: Hazard analysis ................... [COMPLETED]
│   └── Gate: PASSED (regulatory approval: 2024-03-15)
│
├── Workflow: Architecture (COMPLETED)
│   ├── aegis-g5h6i: Design architecture ............... [COMPLETED]
│   ├── aegis-j7k8l: SOUP evaluation ................... [COMPLETED]
│   └── Gate: PASSED (architect + regulatory: 2024-03-16)
│
├── Workflow: Detailed Design (COMPLETED)
│   ├── aegis-m9n0p: Create detailed design ............ [COMPLETED]
│   ├── aegis-q1r2s: Define unit specifications ........ [COMPLETED]
│   └── Gate: PASSED (architect: 2024-03-17)
│
├── Workflow: Implementation (ACTIVE)
│   ├── aegis-t3u4v: Implement CSV export .............. [IN_PROGRESS]
│   ├── aegis-w5x6y: Implement PDF export .............. [PENDING]
│   ├── aegis-z7a8b: Write unit tests .................. [PENDING]
│   ├── aegis-c9d0e: Code review ....................... [PENDING]
│   └── Gate: PENDING
│
├── Workflow: Verification (PENDING)
│   ├── aegis-f1g2h: Integration tests ................. [BLOCKED]
│   ├── aegis-i3j4k: System tests ...................... [PENDING]
│   ├── aegis-l5m6n: Update RTM ........................ [PENDING]
│   └── Gate: PENDING
│
└── Workflow: Release (PENDING)
    ├── aegis-o7p8q: Package release ................... [PENDING]
    ├── aegis-r9s0t: Generate release notes ............ [PENDING]
    └── Gate: PENDING (requires qa + regulatory + management)
```

## Detailed Task Breakdown

### Requirements Workflow (COMPLETED)

#### Task: aegis-a1b2c

```yaml
ID: aegis-a1b2c
Type: requirements
Title: "Define patient data export requirements"
State: COMPLETED
Assigned To: regulatory-technician-1

Requirements Produced:
  - REQ-040: System shall export patient data in CSV format
  - REQ-041: System shall export patient data in PDF format
  - REQ-042: Export shall include configurable date range
  - REQ-043: Export shall maintain data integrity

Artifacts:
  - docs/requirements/export-requirements.md
  - docs/requirements/REQ-040.yaml
  - docs/requirements/REQ-041.yaml
  - docs/requirements/REQ-042.yaml
  - docs/requirements/REQ-043.yaml

Duration: 2.5 hours
Completed: 2024-03-15T11:30:00Z
```

#### Task: aegis-d3e4f

```yaml
ID: aegis-d3e4f
Type: risk_analysis
Title: "Perform hazard analysis for export function"
State: COMPLETED
Assigned To: risk-technician-1

Hazards Identified:
  - HAZ-007: Data corruption during export (Severity: Medium)
    Controls: Checksum validation, transaction logging
  - HAZ-008: Unauthorized data access (Severity: High)
    Controls: Authentication required, audit logging

Artifacts:
  - docs/risk/export-hazard-analysis.md
  - docs/risk/HAZ-007.yaml
  - docs/risk/HAZ-008.yaml

Duration: 2.25 hours
Completed: 2024-03-15T14:00:00Z
```

### Architecture Workflow (COMPLETED)

#### Task: aegis-g5h6i

```yaml
ID: aegis-g5h6i
Type: architecture
Title: "Design export module architecture"
State: COMPLETED
Assigned To: architect-technician-1

Design Decisions:
  - Export module as separate service component
  - Async processing for large datasets
  - Template-based format generation

Artifacts:
  - docs/architecture/export-module-sad.md
  - docs/architecture/export-sequence-diagram.md

Traceability:
  - Addresses: REQ-040, REQ-041, REQ-042, REQ-043
  - Mitigates: HAZ-007 (via async processing)

Duration: 4.5 hours
Completed: 2024-03-16T10:00:00Z
```

#### Task: aegis-j7k8l

```yaml
ID: aegis-j7k8l
Type: soup_analysis
Title: "Evaluate SOUP components for export"
State: COMPLETED
Assigned To: architect-technician-1

SOUP Components Evaluated:
  - csv-parser v2.1.0 (Risk: Low, Status: Approved)
  - pdf-generator v3.0.1 (Risk: Medium, Status: Approved with monitoring)

Artifacts:
  - docs/architecture/soup-list.md
  - docs/architecture/soup-csv-parser-assessment.md
  - docs/architecture/soup-pdf-generator-assessment.md

Duration: 2 hours
Completed: 2024-03-16T12:00:00Z
```

### Implementation Workflow (ACTIVE)

#### Task: aegis-t3u4v (CURRENT)

```yaml
ID: aegis-t3u4v
Type: implementation
Title: "Implement CSV export function"
State: IN_PROGRESS
Assigned To: dev-technician-3
Started: 2024-03-17T09:00:00Z

Requirements Addressed:
  - REQ-040: CSV export format
  - REQ-042: Date range configuration

Risks Mitigated:
  - HAZ-007: Checksum validation implemented

Files Modified:
  - src/export/csv_exporter.py (new)
  - src/export/__init__.py (modified)

Current Progress:
  - Core export logic: Complete
  - Date filtering: In progress
  - Error handling: Pending
  - Unit tests: Pending

Estimated Completion: 2024-03-17T14:00:00Z
```

#### Task: aegis-w5x6y

```yaml
ID: aegis-w5x6y
Type: implementation
Title: "Implement PDF export function"
State: PENDING
Assigned To: null

Requirements Addressed:
  - REQ-041: PDF export format
  - REQ-042: Date range configuration

Blocked By: None (can run in parallel with aegis-t3u4v)
```

### Verification Workflow (PENDING)

#### Task: aegis-f1g2h

```yaml
ID: aegis-f1g2h
Type: integration_test
Title: "Execute integration tests for export"
State: BLOCKED
Assigned To: test-technician-2

Blocked By:
  - aegis-t3u4v (CSV implementation)
  - aegis-w5x6y (PDF implementation)
  - aegis-z7a8b (Unit tests)

Blocked Reason: "Waiting for implementation tasks to complete"

Test Cases Planned:
  - TEST-100: End-to-end CSV export
  - TEST-101: End-to-end PDF export
  - TEST-102: Large dataset export
  - TEST-103: Concurrent export requests
```

## Traceability Matrix (Partial)

| Requirement | Risk | Design | Implementation | Test |
|-------------|------|--------|----------------|------|
| REQ-040 | - | SAD-3.1 | csv_exporter.py | TEST-100 |
| REQ-041 | - | SAD-3.2 | pdf_exporter.py | TEST-101 |
| REQ-042 | - | SAD-3.3 | date_filter.py | TEST-100, TEST-101 |
| REQ-043 | HAZ-007 | SAD-3.4 | checksum.py | TEST-104 |
| - | HAZ-008 | SAD-4.1 | auth_middleware.py | TEST-105 |

## Approvals Log

| Gate | Timestamp | Approver | Decision | Comments |
|------|-----------|----------|----------|----------|
| Requirements | 2024-03-15T15:00:00Z | regulatory-lead | APPROVED | Requirements complete |
| Architecture | 2024-03-16T14:00:00Z | architect-lead | APPROVED | Design acceptable |
| Architecture | 2024-03-16T14:30:00Z | regulatory-lead | APPROVED | Compliance verified |
| Detailed Design | 2024-03-17T08:00:00Z | architect-lead | APPROVED | Ready for implementation |

## Metrics

```
Total Tasks: 15
Completed: 6 (40%)
In Progress: 1 (7%)
Pending: 7 (47%)
Blocked: 1 (7%)

Total Duration (so far): 18.5 hours
Estimated Remaining: 24 hours

Test Coverage (target): 80%
Test Coverage (current): N/A (implementation in progress)
```

## Next Actions

1. Complete CSV export implementation (aegis-t3u4v)
2. Start PDF export implementation (aegis-w5x6y)
3. Write unit tests after implementation complete
4. Unblock integration testing

## Related Files

- [Task JSONL Example](example-task.jsonl) - Raw task data format
- [Protocol Definition](example-protocol-class-b.toml) - Workflow template
- [Agent Definition](example-agent-definition.md) - Technician configuration

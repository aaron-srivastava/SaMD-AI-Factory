# Orchestration

This document describes how AEGIS coordinates multiple agents to execute compliant software development workflows. Orchestration is the core mechanism that enables autonomous operation while maintaining regulatory compliance.

## Core Principles

AEGIS orchestration is built on three foundational principles:

### SPEC (Standard Protocol for Executing Compliance)

Breaking large goals into IEC 62304-compliant work units with full traceability.

**Key aspects:**
- Every Task links to requirements, risk analysis, and verification evidence
- Work decomposition follows Protocol templates
- Compliance gates enforce phase transitions
- Audit trails capture all decisions and state changes

**Example flow:**
```
Feature Request
    │
    ▼
┌───────────────────────────────────────────────┐
│ SPEC Decomposition                            │
│ 1. Identify safety impact                     │
│ 2. Select appropriate Protocol (A/B/C)        │
│ 3. Create Workflows for required phases       │
│ 4. Decompose into atomic Tasks                │
│ 5. Link to requirements/risks                 │
│ 6. Assign to Triggers                         │
└───────────────────────────────────────────────┘
    │
    ▼
[Traceable Task Network]
```

### DOIT (Distributed Orchestration of Immediate Tasks)

**"If there is work on your Trigger, YOU MUST RUN IT."**

This principle ensures autonomous operation:
- Agents continuously poll their Triggers for work
- Work is executed immediately upon availability
- No central scheduler bottleneck
- Compliance gates provide checkpoints

**Agent behavior:**
```
while running:
    work = poll_trigger()
    if work:
        execute(work)
        report_completion()
        update_audit_trail()
    else:
        sleep(interval)
```

### NDI (Nondeterministic Idempotence)

Useful outcomes despite unreliable processes.

**Guarantees:**
- Persistent Tasks survive agent crashes
- Oversight agents detect and recover stalled work
- Eventually consistent compliant completion
- Retry mechanisms with exponential backoff

**Recovery pattern:**
```
┌─────────────────┐
│   Task State    │
│   (Persistent)  │
└────────┬────────┘
         │
    ┌────┴────┐
    │ Normal  │───▶ Complete
    │Execution│
    └────┬────┘
         │ failure
         ▼
    ┌─────────┐
    │ Stalled │───▶ Supervisor detects
    └────┬────┘
         │
         ▼
    ┌─────────┐
    │ Retry   │───▶ New agent assigned
    └─────────┘
```

## Agent Architecture

AEGIS uses three categories of agents:

### Infrastructure Agents (Long-running)

| Agent | Scope | Responsibilities |
|-------|-------|------------------|
| **CTO** | Factory-wide | Global coordination, Release initiation, work distribution, user notification |
| **Supervisor** | Factory-wide | Health monitoring, stall detection, recovery triggering, patrol cycles |
| **Observer** | Per-Product | Technician oversight, compliance gate monitoring, escalation |
| **Integrator** | Per-Product | Merge queue processing, conflict resolution, compliance verification |

### Phase Agents (Per-IEC-62304-Phase)

Phase Agents coordinate work execution within a specific IEC 62304 phase. The CTO allocates skills to each Phase Agent based on workflow requirements and safety class.

| Agent | Phase | Purpose | Typical Skills |
| --- | --- | --- | --- |
| **IdeationAgent** | Ideation | Requirement gathering, feasibility analysis, safety class determination | integration-ticket-tracking, integration-qms-review |
| **PrototypeAgent** | Prototype | Rapid prototyping, architecture exploration | integration-git, integration-cicd, integration-ticket-tracking |
| **PoCAgent** | Proof of Concept | Risk identification, SOUP evaluation | integration-git, integration-cicd, integration-ticket-tracking |
| **PilotAgent** | Pilot | Limited deployment, clinical validation prep | integration-deployment, integration-observability, integration-git |
| **ProductAgent** | Product | Production readiness, regulatory submission prep | integration-deployment, integration-feature-flags, integration-regulatory-submission, integration-observability |

**Note**: Skill allocation is dynamic—the CTO assigns skills per-release based on requirements. See [Skills and External Integrations](skills-and-external-integrations.md) for details.

### Technician Agents (Ephemeral)

See [Technicians](../concepts/Technicians.md) for full details.

| Agent | Safety Classes | Primary Capabilities |
|-------|----------------|---------------------|
| **ArchitectTechnician** | B, C | Software architecture, SOUP analysis |
| **DeveloperTechnician** | A, B, C | Code generation, implementation |
| **TesterTechnician** | A, B, C | Test generation, execution |
| **RiskTechnician** | B, C | Hazard analysis, FMEA |
| **RegulatoryTechnician** | A, B, C | Compliance checking |
| **DocumentationTechnician** | A, B, C | DHF generation, RTM |
| **ConfigurationTechnician** | A, B, C | Version control, baselines |
| **ReleaseTechnician** | A, B, C | Release packaging |

## Coordination Patterns

### CTO Skill Allocation

The CTO ensures Phase Agents have the skills they need before work begins. If a required external system is unavailable, the CTO escalates to a human to configure it.

See [Skills and External Integrations](skills-and-external-integrations.md) for details.

### Hierarchical Delegation

The primary execution pattern is hierarchical delegation:

```
                         CTO
                          │
        ┌─────────────────┼─────────────────┐
        │                 │                 │
        ▼                 ▼                 ▼
    Observer          Observer          Observer
   (Product A)       (Product B)       (Product C)
        │                 │                 │
   ┌────┴────┐       ┌────┴────┐       ┌────┴────┐
   │         │       │         │       │         │
   ▼         ▼       ▼         ▼       ▼         ▼
 Tech      Tech    Tech      Tech    Tech      Tech
```

**Flow:**
1. CTO receives work request
2. CTO decomposes into Tasks per SPEC
3. CTO distributes to Product Observers
4. Observers assign to appropriate Technicians
5. Technicians execute and report back

### Peer Collaboration

Technicians can collaborate peer-to-peer when needed:

```
┌──────────────┐     request     ┌──────────────┐
│   Developer  │────────────────▶│    Tester    │
│  Technician  │                 │  Technician  │
└──────────────┘◀────────────────└──────────────┘
                     response
```

**Use cases:**
- DeveloperTechnician requests test review
- TesterTechnician queries implementation details
- RiskTechnician requests architecture clarification

### Supervisor Patrol

The Supervisor runs patrol cycles to maintain Factory health:

```
┌─────────────────────────────────────────┐
│           Supervisor Patrol             │
├─────────────────────────────────────────┤
│ 1. Check agent heartbeats               │
│ 2. Scan for stalled Tasks               │
│ 3. Verify queue depths                  │
│ 4. Check gate timeout conditions        │
│ 5. Trigger recovery if needed           │
│ 6. Update health metrics                │
│ 7. Notify on anomalies                  │
└─────────────────────────────────────────┘
         │
         │ every N seconds
         │
         ▼
    [Next Cycle]
```

### Integrator Merge Queue

The Integrator processes the merge queue with compliance checks:

```
┌──────────────┐
│ Merge Queue  │
├──────────────┤
│ PR #123      │───┐
│ PR #124      │   │
│ PR #125      │   │
└──────────────┘   │
                   ▼
         ┌─────────────────┐
         │   Integrator    │
         ├─────────────────┤
         │ 1. Conflict     │
         │    resolution   │
         │ 2. Compliance   │
         │    verification │
         │ 3. Test         │
         │    execution    │
         │ 4. Gate check   │
         └────────┬────────┘
                  │
         ┌────────┴────────┐
         ▼                 ▼
    ┌─────────┐       ┌─────────┐
    │  Merge  │       │ Reject  │
    │(success)│       │(failure)│
    └─────────┘       └─────────┘
```

## Event-Driven Communication

Agents communicate via NATS JetStream for durable, exactly-once delivery.

### Message Types

| Message Type | Publisher | Subscribers | Purpose |
|--------------|-----------|-------------|---------|
| `task.created` | CTO | Observer, Supervisor | New Task available |
| `task.assigned` | Observer | Technician | Task assigned to agent |
| `task.completed` | Technician | Observer, CTO | Task finished |
| `task.failed` | Technician | Observer, Supervisor | Task execution failed |
| `gate.pending` | Workflow Engine | Observer, CTO | Gate ready for review |
| `gate.passed` | Observer | Workflow Engine | Gate approved |
| `gate.failed` | Observer | Workflow Engine, CTO | Gate rejected |
| `health.heartbeat` | All Agents | Supervisor | Agent alive signal |
| `health.stall` | Supervisor | CTO, Observer | Stall detected |

### Message Schema

```json
{
  "id": "msg-uuid",
  "type": "task.completed",
  "timestamp": "2024-03-15T14:30:00Z",
  "source": "dev-technician-3",
  "data": {
    "task_id": "aegis-x7k2m",
    "result": "success",
    "artifacts": ["src/export.py", "tests/test_export.py"],
    "metrics": {
      "coverage": 87,
      "static_analysis": "pass"
    }
  }
}
```

### Stream Configuration

```yaml
# NATS JetStream configuration
streams:
  - name: AEGIS_TASKS
    subjects: ["task.>"]
    retention: limits
    max_msgs: 100000
    max_age: 720h  # 30 days

  - name: AEGIS_GATES
    subjects: ["gate.>"]
    retention: limits
    max_age: 2160h  # 90 days

  - name: AEGIS_HEALTH
    subjects: ["health.>"]
    retention: limits
    max_age: 168h  # 7 days
```

## Trigger-Based Work Distribution

Triggers are git-backed persistent work queues that connect Tasks to agents.

### Trigger Structure

```
triggers/
├── cto/                    # CTO's trigger
│   └── pending.jsonl
├── observers/
│   ├── cardiac-monitor/    # Observer per product
│   │   └── pending.jsonl
│   └── imaging-analysis/
│       └── pending.jsonl
└── technicians/
    ├── dev/                # Pool triggers
    │   └── pending.jsonl
    ├── test/
    │   └── pending.jsonl
    └── risk/
        └── pending.jsonl
```

### Trigger Processing

```
while true:
    # Atomic read from trigger
    task = trigger.dequeue()

    if task:
        # Mark as assigned
        task.state = ASSIGNED
        task.assigned_to = self.id
        task.assigned_at = now()

        # Execute
        result = execute(task)

        # Report
        if result.success:
            task.state = COMPLETED
        else:
            task.state = FAILED

        # Commit state
        trigger.commit(task)
```

## State Management

AEGIS uses event sourcing for complete audit trails.

### Event Store Schema

```sql
CREATE TABLE events (
    id TEXT PRIMARY KEY,
    aggregate_type TEXT NOT NULL,  -- 'task', 'release', 'workflow'
    aggregate_id TEXT NOT NULL,
    event_type TEXT NOT NULL,
    event_data TEXT NOT NULL,      -- JSON
    metadata TEXT,                  -- JSON
    timestamp TIMESTAMP NOT NULL,
    sequence INTEGER NOT NULL
);

CREATE INDEX idx_events_aggregate ON events(aggregate_type, aggregate_id);
CREATE INDEX idx_events_timestamp ON events(timestamp);
```

### Event Types

| Aggregate | Event Type | Description |
|-----------|------------|-------------|
| Task | TaskCreated | New task initialized |
| Task | TaskAssigned | Task assigned to agent |
| Task | TaskStarted | Execution began |
| Task | TaskCompleted | Execution successful |
| Task | TaskFailed | Execution failed |
| Task | TaskBlocked | Blocked on dependency |
| Task | TaskEscalated | Human intervention needed |
| Release | ReleaseCreated | New release initialized |
| Release | ReleaseActivated | Work started |
| Release | ReleaseCompleted | All work finished |
| Workflow | WorkflowStarted | Phase began |
| Workflow | GatePending | Gate ready for review |
| Workflow | GatePassed | Gate approved |
| Workflow | GateFailed | Gate rejected |

### State Reconstruction

Current state is reconstructed by replaying events:

```go
func (t *Task) Apply(event Event) {
    switch e := event.(type) {
    case TaskCreated:
        t.ID = e.TaskID
        t.State = PENDING
    case TaskAssigned:
        t.State = ASSIGNED
        t.AssignedTo = e.AgentID
    case TaskCompleted:
        t.State = COMPLETED
        t.CompletedAt = e.Timestamp
    // ... more cases
    }
}
```

## Agent Interaction Topology

Complete interaction diagram:

```
                                    ┌─────────────────────────────────────┐
                                    │              FACTORY                │
                                    └─────────────────┬───────────────────┘
                                                      │
                               ┌──────────────────────┼──────────────────────┐
                               │                      │                      │
                               ▼                      ▼                      ▼
                          ┌─────────┐            ┌─────────┐            ┌─────────┐
                          │   CTO   │◀──────────▶│Supervisor│◀──────────▶│Integrator│
                          └────┬────┘   health   └────┬────┘   health   └────┬────┘
                               │        checks        │        checks        │
                               │                      │                      │
              ┌────────────────┼────────────────┐     │                      │
              │                │                │     │ patrol               │ merge
              ▼                ▼                ▼     │                      │
         ┌─────────┐      ┌─────────┐      ┌─────────┐│                      │
         │Observer │      │Observer │      │Observer ││                      │
         │(Prod A) │      │(Prod B) │      │(Prod C) │◀──────────────────────┘
         └────┬────┘      └────┬────┘      └────┬────┘
              │                │                │
    ┌─────────┼─────────┐     ...              ...
    │         │         │
    ▼         ▼         ▼
┌───────┐ ┌───────┐ ┌───────┐
│ Tech  │ │ Tech  │ │ Tech  │
│ (Dev) │ │(Test) │ │(Risk) │
└───┬───┘ └───┬───┘ └───┬───┘
    │         │         │
    │    ┌────┴────┐    │
    └───▶│  Peer   │◀───┘
         │Collab.  │
         └─────────┘
```

## Failure Recovery

### Agent Crash Recovery

```
┌─────────────────────────────────────────────────────────────┐
│                    Recovery Sequence                         │
├─────────────────────────────────────────────────────────────┤
│ 1. Supervisor detects missing heartbeat                     │
│ 2. Supervisor queries event store for agent's active tasks  │
│ 3. Supervisor marks tasks as STALLED                        │
│ 4. Supervisor reassigns tasks to pool trigger               │
│ 5. New agent picks up from last committed state             │
│ 6. Work continues from checkpoint                           │
└─────────────────────────────────────────────────────────────┘
```

### Gate Timeout Recovery

```
if gate.pending_since > timeout_threshold:
    # Escalate to human
    notification.send(
        to=gate.required_approvers,
        subject="Gate approval needed",
        body=f"Gate {gate.id} has been pending for {elapsed}"
    )

    if gate.pending_since > critical_threshold:
        # Escalate further
        notification.send(
            to=project.manager,
            subject="URGENT: Gate timeout",
            body=f"Gate {gate.id} blocking release"
        )
```

## Related Documents

- [Factory](../concepts/Factory.md) - Workspace structure
- [Technicians](../concepts/Technicians.md) - Worker agents
- [Workflows](../concepts/Workflows.md) - Lifecycle phases
- [Releases](../concepts/Releases.md) - Work tracking units
- [Technical Architecture](technical-architecture.md) - System components

## References

[1] steveyegge, "gastown," GitHub repository, https://github.com/steveyegge/gastown (accessed Jan. 17, 2026).

[2] NATS, "JetStream," https://docs.nats.io/nats-concepts/jetstream (accessed Jan. 17, 2026).

[3] M. Fowler, "Event Sourcing," https://martinfowler.com/eaaDev/EventSourcing.html (accessed Jan. 17, 2026).

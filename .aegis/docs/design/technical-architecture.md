# Technical Architecture

This document provides a comprehensive technical overview of the AEGIS system architecture, including component design, technology choices, data models, and integration patterns.

## System Overview

AEGIS is a decentralized multi-agent orchestration layer for IEC 62304 compliant medical device software development.

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                              AEGIS SYSTEM                                    │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌───────────────┐    ┌───────────────┐    ┌───────────────┐              │
│  │   CLI Layer   │───▶│ Orchestration │───▶│    Agent     │              │
│  │  (Cobra/TUI)  │    │    Engine     │    │   Runtime    │              │
│  └───────────────┘    └───────────────┘    └───────────────┘              │
│         │                    │                    │                        │
│         │                    │                    │                        │
│         ▼                    ▼                    ▼                        │
│  ┌───────────────┐    ┌───────────────┐    ┌───────────────┐              │
│  │   Storage     │◀──▶│   Messaging   │◀──▶│  Compliance   │              │
│  │    Layer      │    │    Layer      │    │    Engine     │              │
│  └───────────────┘    └───────────────┘    └───────────────┘              │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

## Technology Stack

| Component | Technology | Rationale |
|-----------|------------|-----------|
| Language | **Go** | Matches Gastown architecture, excellent CLI tooling, fast compilation, single binary deployment |
| LLM Integration | **Pluggable via symlinks** | Provider-agnostic design, switched via `aegis ai link` |
| Message Bus | **NATS JetStream** | Durable messaging, exactly-once delivery, lightweight |
| Persistence | **SQLite + Git** | Local-first, auditable, crash-resilient, version controlled |
| Artifact Storage | **Git LFS / MinIO** | Versioned, immutable, scalable |
| CLI Framework | **Cobra** | Standard Go CLI, shell completions, structured commands |
| TUI | **Bubble Tea** | Rich terminal UI for guided workflows |
| IDE Extension | **VSCode Extension API** | Broad adoption, familiar developer experience |

## Core Components

### 1. CLI Layer

The CLI provides the primary user interface for AEGIS operations.

**Structure:**
```
cmd/
└── aegis/
    └── main.go              # Entry point

internal/
└── cli/
    ├── root.go              # Root command
    ├── init.go              # aegis init
    ├── project.go           # aegis project
    ├── release.go           # aegis release
    ├── task.go              # aegis task
    ├── status.go            # aegis status
    ├── approve.go           # aegis approve
    ├── report.go            # aegis report
    └── config.go            # aegis config
```

**Command Hierarchy:**
```
aegis
├── init                      # Initialize factory
├── project <add|list|show>   # Manage products
├── start <description>       # Start new work
├── plan                      # Interactive planning
├── run                       # Execute pending tasks
├── status                    # Show current state
├── release <list|show|close> # Manage releases
├── task <list|show|assign>   # Manage tasks
├── approve <task-id>         # Human approval gate
├── report <dhf|rtm|audit>    # Generate reports
├── ai <link|status>          # AI provider config
└── config                    # Configuration
```

### 2. Orchestration Engine

The orchestration engine coordinates workflow execution and agent activities.

**Structure:**
```
internal/
└── engine/
    ├── workflow.go          # Workflow execution
    ├── protocol.go          # TOML protocol parsing
    ├── gates.go             # Phase gate logic
    ├── decomposition.go     # Work decomposition
    └── scheduler.go         # Task scheduling
```

**Protocol Parser:**
```go
type Protocol struct {
    Name        string  `toml:"name"`
    Version     string  `toml:"version"`
    SafetyClass string  `toml:"safety_class"`
    Phases      []Phase `toml:"phases"`
}

type Phase struct {
    Name              string   `toml:"name"`
    RequiredArtifacts []string `toml:"required_artifacts"`
    Gate              Gate     `toml:"gate"`
    DependsOn         []string `toml:"depends_on"`
}

type Gate struct {
    Approvals     []string `toml:"approvals"`
    Coverage      int      `toml:"coverage"`
    TestCoverage  int      `toml:"test_coverage"`
    HumanRequired bool     `toml:"human_required"`
}
```

### 3. Agent Runtime

The agent runtime manages agent lifecycle and LLM interactions.

**Structure:**
```
internal/
└── agent/
    ├── base.go              # Agent interface
    ├── infrastructure/
    │   ├── cto.go
    │   ├── supervisor.go
    │   ├── observer.go
    │   └── integrator.go
    ├── phase/
    │   ├── ideation.go
    │   ├── prototype.go
    │   ├── poc.go
    │   ├── pilot.go
    │   └── product.go
    └── technicians/
        ├── architect.go
        ├── developer.go
        ├── tester.go
        ├── risk.go
        ├── regulatory.go
        ├── documentation.go
        ├── configuration.go
        └── release.go
```

**Agent Interface:**
```go
type Agent interface {
    ID() string
    Type() AgentType
    Initialize(ctx context.Context, config AgentConfig) error
    Execute(ctx context.Context, task Task) (Result, error)
    Shutdown(ctx context.Context) error
}

type AgentConfig struct {
    Definition   AgentDefinition
    Skills       []Skill
    LLMProvider  LLMProvider
    Storage      Storage
    Messaging    MessageBus
}
```

### 4. Storage Layer

The storage layer provides durable persistence for all AEGIS state.

**Structure:**
```
internal/
└── storage/
    ├── tasks.go             # Task persistence (JSONL)
    ├── releases.go          # Release tracking
    ├── artifacts.go         # Artifact storage
    ├── audit.go             # Audit trail
    ├── events.go            # Event store
    └── git.go               # Git integration
```

**SQLite Schema:**
```sql
-- Tasks table
CREATE TABLE tasks (
    id TEXT PRIMARY KEY,
    release_id TEXT NOT NULL,
    workflow_id TEXT,
    type TEXT NOT NULL,
    safety_class TEXT NOT NULL,
    phase TEXT NOT NULL,
    state TEXT DEFAULT 'PENDING',
    assigned_to TEXT,
    requirements TEXT,  -- JSON array
    risks TEXT,         -- JSON array
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);

-- Releases table
CREATE TABLE releases (
    id TEXT PRIMARY KEY,
    product_id TEXT NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    safety_class TEXT NOT NULL,
    protocol TEXT NOT NULL,
    state TEXT DEFAULT 'PLANNING',
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);

-- Workflows table
CREATE TABLE workflows (
    id TEXT PRIMARY KEY,
    release_id TEXT NOT NULL,
    phase TEXT NOT NULL,
    state TEXT DEFAULT 'PENDING',
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    gate_result TEXT,
    FOREIGN KEY (release_id) REFERENCES releases(id)
);

-- Events table (event sourcing)
CREATE TABLE events (
    id TEXT PRIMARY KEY,
    aggregate_type TEXT NOT NULL,
    aggregate_id TEXT NOT NULL,
    event_type TEXT NOT NULL,
    event_data TEXT NOT NULL,
    metadata TEXT,
    timestamp TIMESTAMP NOT NULL,
    sequence INTEGER NOT NULL
);

-- Artifacts table
CREATE TABLE artifacts (
    id TEXT PRIMARY KEY,
    task_id TEXT NOT NULL,
    type TEXT NOT NULL,
    path TEXT NOT NULL,
    hash TEXT NOT NULL,
    metadata TEXT,
    created_at TIMESTAMP,
    FOREIGN KEY (task_id) REFERENCES tasks(id)
);
```

### 5. Messaging Layer

The messaging layer handles inter-agent communication via NATS JetStream.

**Structure:**
```
internal/
└── messaging/
    ├── bus.go               # NATS integration
    ├── triggers.go          # Trigger management
    ├── events.go            # Event publishing
    └── subscriptions.go     # Event subscriptions
```

**Message Bus Interface:**
```go
type MessageBus interface {
    Publish(ctx context.Context, subject string, msg Message) error
    Subscribe(ctx context.Context, subject string, handler MessageHandler) error
    Request(ctx context.Context, subject string, msg Message, timeout time.Duration) (Message, error)
    Close() error
}

type Message struct {
    ID        string
    Type      string
    Timestamp time.Time
    Source    string
    Data      json.RawMessage
}
```

### 6. Compliance Engine

The compliance engine enforces IEC 62304 requirements and manages traceability.

**Structure:**
```
compliance/
├── iec62304.go              # IEC 62304 rules
├── iso14971.go              # ISO 14971 risk management
├── traceability.go          # RTM management
├── gates.go                 # Gate verification
└── reports.go               # DHF/RTM generation
```

**Compliance Interface:**
```go
type ComplianceEngine interface {
    ValidatePhaseTransition(ctx context.Context, workflow Workflow, targetPhase string) (bool, []Violation)
    CheckGate(ctx context.Context, gate Gate, evidence []Artifact) (GateResult, error)
    GenerateRTM(ctx context.Context, release Release) (RTM, error)
    GenerateDHF(ctx context.Context, release Release) (DHF, error)
}

type GateResult struct {
    Passed     bool
    Violations []Violation
    Approvals  []Approval
    Timestamp  time.Time
}
```

## LLM Provider Architecture

AEGIS uses a pluggable provider system for LLM integration.

**Directory Structure:**
```
ai/
├── providers/
│   ├── claude/              # Anthropic Claude
│   │   ├── client.go
│   │   ├── prompts/
│   │   └── tools/
│   ├── openai/              # OpenAI GPT-4
│   │   ├── client.go
│   │   ├── prompts/
│   │   └── tools/
│   └── local/               # Local models (Ollama)
│       ├── client.go
│       ├── prompts/
│       └── tools/
├── active/ → providers/claude/  # Symlink to selected
├── interface.go             # Common interface
└── skills/                  # Provider-agnostic skills
```

**Provider Interface:**
```go
type LLMProvider interface {
    Name() string
    Initialize(ctx context.Context, config ProviderConfig) error
    Complete(ctx context.Context, request CompletionRequest) (CompletionResponse, error)
    Chat(ctx context.Context, messages []ChatMessage, tools []Tool) (ChatResponse, error)
    Close() error
}

type ProviderConfig struct {
    BaseURL   string
    APIKey    string  // From environment, not stored
    Model     string
    Timeout   time.Duration
    MaxTokens int
}
```

**Provider Switching:**
```bash
aegis ai link claude    # Symlinks ai/active → ai/providers/claude
aegis ai link openai    # Symlinks ai/active → ai/providers/openai
aegis ai link local     # Symlinks ai/active → ai/providers/local
```

## Data Models

### Task Schema (JSONL)

```json
{
  "id": "aegis-x7k2m",
  "release_id": "REL-2024-03",
  "workflow_id": "wf-impl-01",
  "type": "implementation",
  "safety_class": "B",
  "phase": "detailed_design",
  "state": "IN_PROGRESS",
  "requirements": ["REQ-042", "REQ-043"],
  "risks": ["HAZ-007"],
  "assigned_to": "dev-technician-3",
  "created_at": "2024-03-15T10:00:00Z",
  "updated_at": "2024-03-15T14:30:00Z",
  "verification": {
    "method": "unit_test",
    "evidence": "tests/unit/test_feature.py",
    "coverage": 87
  },
  "artifacts": [
    {
      "type": "source_code",
      "path": "src/export.py",
      "hash": "sha256:abc123..."
    }
  ],
  "traceability": {
    "requirements": ["REQ-042", "REQ-043"],
    "risks": ["HAZ-007"],
    "tests": ["TEST-089", "TEST-090"]
  }
}
```

### Trigger Structure

```json
{
  "trigger_id": "trigger-dev-001",
  "agent_pool": "dev-technicians",
  "pending": [
    {
      "task_id": "aegis-x7k2m",
      "priority": 1,
      "queued_at": "2024-03-15T10:00:00Z"
    }
  ],
  "in_progress": [],
  "completed": []
}
```

### Audit Event Format

```json
{
  "id": "evt-uuid-001",
  "aggregate_type": "task",
  "aggregate_id": "aegis-x7k2m",
  "event_type": "TaskCompleted",
  "timestamp": "2024-03-15T14:30:00Z",
  "data": {
    "result": "success",
    "artifacts": ["src/export.py"],
    "metrics": {
      "coverage": 87,
      "duration_seconds": 3600
    }
  },
  "metadata": {
    "agent_id": "dev-technician-3",
    "session_id": "sess-abc123"
  }
}
```

### Traceability Link Schema

```json
{
  "link_id": "trace-001",
  "source_type": "requirement",
  "source_id": "REQ-042",
  "target_type": "implementation",
  "target_id": "src/export.py:45",
  "link_type": "implements",
  "created_at": "2024-03-15T12:00:00Z",
  "created_by": "dev-technician-3",
  "verified": true,
  "verified_by": "qa-technician-1"
}
```

## Integration Points

### VSCode Extension Protocol

```typescript
interface AegisExtensionAPI {
  // Status
  getFactoryStatus(): Promise<FactoryStatus>;
  getProductStatus(productId: string): Promise<ProductStatus>;
  getReleaseStatus(releaseId: string): Promise<ReleaseStatus>;

  // Tasks
  listTasks(filter?: TaskFilter): Promise<Task[]>;
  getTask(taskId: string): Promise<Task>;
  approveTask(taskId: string, comment?: string): Promise<void>;

  // Navigation
  openTask(taskId: string): void;
  openRelease(releaseId: string): void;
  openArtifact(artifactPath: string): void;

  // Notifications
  onTaskCompleted: Event<Task>;
  onGatePending: Event<Gate>;
  onApprovalNeeded: Event<Approval>;
}
```

### Git Integration Patterns

```go
type GitIntegration interface {
    // Repository operations
    Clone(ctx context.Context, url string, path string) error
    Checkout(ctx context.Context, ref string) error

    // State management
    CommitState(ctx context.Context, message string) error
    PushState(ctx context.Context) error
    PullState(ctx context.Context) error

    // History
    GetHistory(ctx context.Context, path string) ([]Commit, error)
    GetDiff(ctx context.Context, from, to string) (Diff, error)

    // Tags and baselines
    CreateTag(ctx context.Context, name string, message string) error
    CreateBaseline(ctx context.Context, release Release) error
}
```

### NATS Messaging Contracts

```go
// Subject patterns
const (
    SubjectTaskCreated   = "aegis.task.created"
    SubjectTaskAssigned  = "aegis.task.assigned"
    SubjectTaskCompleted = "aegis.task.completed"
    SubjectTaskFailed    = "aegis.task.failed"
    SubjectGatePending   = "aegis.gate.pending"
    SubjectGatePassed    = "aegis.gate.passed"
    SubjectGateFailed    = "aegis.gate.failed"
    SubjectHealthBeat    = "aegis.health.heartbeat"
    SubjectHealthStall   = "aegis.health.stall"
)

// Consumer groups
const (
    ConsumerCTO        = "cto-consumer"
    ConsumerSupervisor = "supervisor-consumer"
    ConsumerObserver   = "observer-consumer-%s"  // Per product
    ConsumerTechnician = "technician-consumer-%s" // Per pool
)
```

## Deployment Architecture

### Development Container

```dockerfile
# .devcontainer/Dockerfile
FROM mcr.microsoft.com/devcontainers/go:1.22

# Install NATS server
RUN curl -L https://github.com/nats-io/nats-server/releases/download/v2.10.0/nats-server-v2.10.0-linux-amd64.tar.gz | tar xz \
    && mv nats-server-*/nats-server /usr/local/bin/

# Install SQLite
RUN apt-get update && apt-get install -y sqlite3

# Install Bubble Tea dependencies
RUN go install github.com/charmbracelet/bubbletea@latest

# Install development tools
RUN go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest \
    && go install github.com/spf13/cobra-cli@latest
```

### Offline-First Operation

AEGIS operates offline-first:

```
┌─────────────────────────────────────────────────────┐
│                 Local Machine                        │
├─────────────────────────────────────────────────────┤
│  ┌─────────┐  ┌─────────┐  ┌─────────┐            │
│  │  AEGIS  │  │  SQLite │  │   Git   │            │
│  │   CLI   │──│   DB    │──│  Repo   │            │
│  └─────────┘  └─────────┘  └─────────┘            │
│       │                                            │
│       ▼                                            │
│  ┌─────────┐                                       │
│  │  NATS   │ (embedded or local)                   │
│  │ Server  │                                       │
│  └─────────┘                                       │
└─────────────────────────────────────────────────────┘
         │
         │ Optional sync
         ▼
┌─────────────────────────────────────────────────────┐
│                    Cloud                             │
├─────────────────────────────────────────────────────┤
│  ┌─────────┐  ┌─────────┐  ┌─────────┐            │
│  │  Git    │  │  Backup │  │  Team   │            │
│  │ Remote  │  │ Storage │  │  Sync   │            │
│  └─────────┘  └─────────┘  └─────────┘            │
└─────────────────────────────────────────────────────┘
```

### Multi-Product Factory Setup

```yaml
# Factory configuration for multi-product setup
factory:
  name: "Acme Medical Factory"
  products:
    - id: cardiac-monitor
      repo: ~/repos/cardiac-monitor-sw
      safety_class: B
      protocol: iec62304-class-b

    - id: imaging-analysis
      repo: ~/repos/imaging-analysis-sw
      safety_class: C
      protocol: iec62304-class-c

    - id: patient-portal
      repo: ~/repos/patient-portal
      safety_class: A
      protocol: iec62304-class-a

  shared:
    nats_url: nats://localhost:4222
    state_db: ~/aegis/state/factory.db
    artifact_store: ~/aegis/artifacts/
```

## Related Documents

- [Orchestration](Orchestration.md) - Coordination principles
- [Factory](../concepts/Factory.md) - Workspace structure
- [Implementation Roadmap](implementation-roadmap.md) - Development phases
- [Architecture Decision](architecture-decision.md) - Design rationale

## References

[1] steveyegge, "gastown," GitHub repository, https://github.com/steveyegge/gastown (accessed Jan. 17, 2026).

[2] Cobra, "Cobra - A Commander for modern Go CLI interactions," https://cobra.dev/ (accessed Jan. 17, 2026).

[3] Charm, "Bubble Tea," https://github.com/charmbracelet/bubbletea (accessed Jan. 17, 2026).

[4] NATS, "NATS - The connective technology for adaptive edge & distributed systems," https://nats.io/ (accessed Jan. 17, 2026).

[5] SQLite, "SQLite Home Page," https://www.sqlite.org/ (accessed Jan. 17, 2026).

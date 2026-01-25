# Implementation Roadmap

This document outlines the phased implementation plan for AEGIS, including detailed task breakdowns, dependencies, success criteria, and key files to create.

## Overview

AEGIS implementation follows six phases:

```
┌────────────┐   ┌────────────┐   ┌────────────┐
│  Phase 1   │──▶│  Phase 2   │──▶│  Phase 3   │
│ Foundation │   │   Agents   │   │ Compliance │
└────────────┘   └────────────┘   └────────────┘
      │                │                │
      │                │                │
      ▼                ▼                ▼
┌────────────┐   ┌────────────┐   ┌────────────┐
│  Phase 4   │◀──│  Phase 5   │◀──│  Phase 6   │
│     UX     │   │    IDE     │   │  Advanced  │
└────────────┘   └────────────┘   └────────────┘
```

## Phase 1: Foundation (Core CLI + Task Management)

**Objective:** Establish the core infrastructure for task management and CLI interaction.

### Tasks

#### 1.1 Initialize Go Project
- Set up Go module structure
- Configure linters and formatters
- Create Makefile for common operations
- Set up CI pipeline basics

**Key Files:**
```
go.mod
go.sum
Makefile
.golangci.yml
.github/workflows/ci.yml
```

#### 1.2 Implement CLI Framework
- Set up Cobra command structure
- Implement root command with global flags
- Add version and help commands
- Create command scaffolding

**Key Files:**
```
cmd/aegis/main.go
internal/cli/root.go
internal/cli/version.go
```

#### 1.3 Implement Task Storage
- Design SQLite schema for tasks
- Implement JSONL persistence layer
- Create Task CRUD operations
- Add query and filtering capabilities

**Key Files:**
```
internal/storage/tasks.go
internal/storage/schema.sql
internal/storage/migrations/
internal/models/task.go
```

#### 1.4 Create Basic Commands
- `aegis init` - Factory initialization
- `aegis project add/list/show` - Product management
- `aegis task list/show` - Task viewing
- `aegis status` - Factory status

**Key Files:**
```
internal/cli/init.go
internal/cli/project.go
internal/cli/task.go
internal/cli/status.go
```

#### 1.5 Build Trigger System
- Design trigger data structure
- Implement trigger persistence
- Create trigger polling mechanism
- Add work distribution logic

**Key Files:**
```
internal/triggers/trigger.go
internal/triggers/queue.go
internal/triggers/polling.go
```

#### 1.6 Implement Git-Backed Persistence
- Integrate with Git for state tracking
- Implement commit on state change
- Add conflict resolution
- Create baseline management

**Key Files:**
```
internal/storage/git.go
internal/storage/baseline.go
```

### Success Criteria
- [ ] CLI initializes factory structure correctly
- [ ] Tasks can be created, queried, and updated
- [ ] State persists across CLI invocations
- [ ] Git integration tracks all state changes
- [ ] Basic commands execute without error

---

## Phase 2: Agent Framework + LLM Integration

**Objective:** Build the agent runtime and integrate with LLM providers.

**Dependencies:** Phase 1 complete

### Tasks

#### 2.1 Build Base Agent Interface
- Define Agent interface
- Create AgentConfig structure
- Implement lifecycle management
- Add error handling patterns

**Key Files:**
```
internal/agent/base.go
internal/agent/config.go
internal/agent/lifecycle.go
internal/agent/errors.go
```

#### 2.2 Implement LLM Provider System
- Create provider interface
- Implement Claude provider
- Add configuration management
- Build symlink switching mechanism

**Key Files:**
```
ai/interface.go
ai/providers/claude/client.go
ai/providers/claude/prompts/
ai/config.go
internal/cli/ai.go
```

#### 2.3 Implement CTO Agent
- Design CTO agent logic
- Implement work decomposition
- Add release creation capability
- Build task distribution

**Key Files:**
```
internal/agent/infrastructure/cto.go
internal/agent/infrastructure/decomposition.go
```

#### 2.4 Create DeveloperTechnician
- Implement code generation capabilities
- Add code review integration
- Build artifact production
- Implement DoD checking

**Key Files:**
```
internal/agent/technicians/developer.go
.aegis/agents/technicians/developer-agent.md
```

#### 2.5 Create TesterTechnician
- Implement test generation
- Add test execution
- Build coverage analysis
- Create test reporting

**Key Files:**
```
internal/agent/technicians/tester.go
.aegis/agents/technicians/tester-agent.md
```

#### 2.6 Add Supervisor Daemon
- Implement health monitoring
- Add stall detection
- Build recovery triggering
- Create patrol cycle logic

**Key Files:**
```
internal/agent/infrastructure/supervisor.go
internal/daemon/supervisor.go
```

### Success Criteria
- [ ] Agents can be instantiated and configured
- [ ] LLM providers can be switched via CLI
- [ ] CTO agent decomposes work into tasks
- [ ] Technicians execute tasks and produce artifacts
- [ ] Supervisor detects and recovers stalled work

---

## Phase 3: IEC 62304 Compliance Engine

**Objective:** Implement compliance verification, traceability, and audit capabilities.

**Dependencies:** Phase 2 complete

### Tasks

#### 3.1 Implement Protocol Parser
- Design TOML schema
- Build parser implementation
- Add validation logic
- Create protocol registry

**Key Files:**
```
internal/engine/protocol.go
internal/engine/parser.go
protocols/iec62304-class-a.toml
protocols/iec62304-class-b.toml
protocols/iec62304-class-c.toml
```

#### 3.2 Build Phase Gate Verification
- Implement gate checking logic
- Add class-parameterized rigor
- Build approval workflow
- Create gate result tracking

**Key Files:**
```
internal/engine/gates.go
internal/engine/verification.go
compliance/gates.go
```

#### 3.3 Create Traceability Engine
- Design traceability schema
- Implement RTM generation
- Add bidirectional linking
- Build coverage analysis

**Key Files:**
```
compliance/traceability.go
compliance/rtm.go
internal/storage/traceability.go
```

#### 3.4 Add Safety Classification Logic
- Implement classification rules
- Add classification propagation
- Build classification change handling
- Create classification reports

**Key Files:**
```
compliance/iec62304.go
compliance/classification.go
```

#### 3.5 Implement Audit Trail
- Design event schema
- Build event store
- Implement event sourcing
- Add event querying

**Key Files:**
```
internal/storage/events.go
internal/storage/audit.go
compliance/audit.go
```

### Success Criteria
- [ ] Protocols parse correctly for all safety classes
- [ ] Phase gates block non-compliant transitions
- [ ] RTM generates with complete traceability
- [ ] Safety classification applies correct rigor
- [ ] Audit trail captures all state changes

---

## Phase 4: UX Layer

**Objective:** Build rich terminal UI for guided workflows and status display.

**Dependencies:** Phase 3 complete

### Tasks

#### 4.1 Build TUI Dashboard
- Set up Bubble Tea application
- Create main dashboard view
- Add real-time status updates
- Implement keyboard navigation

**Key Files:**
```
internal/tui/app.go
internal/tui/dashboard.go
internal/tui/views/status.go
internal/tui/styles/
```

#### 4.2 Create Interactive Planning Wizard
- Design wizard flow
- Implement safety classification selection
- Add protocol selection
- Build task preview

**Key Files:**
```
internal/tui/wizard.go
internal/tui/views/planning.go
internal/tui/views/classification.go
```

#### 4.3 Implement Guided Workflows
- Create workflow step display
- Add progress tracking
- Build gate approval interface
- Implement notification display

**Key Files:**
```
internal/tui/views/workflow.go
internal/tui/views/progress.go
internal/tui/views/approvals.go
```

#### 4.4 Add Rich Status Displays
- Implement task list view
- Add technician status view
- Build release overview
- Create artifact browser

**Key Files:**
```
internal/tui/views/tasks.go
internal/tui/views/technicians.go
internal/tui/views/releases.go
```

### Success Criteria
- [ ] Dashboard displays real-time Factory status
- [ ] Planning wizard guides through release creation
- [ ] Workflow progress is clearly visible
- [ ] Approval gates are accessible via TUI
- [ ] Status displays are responsive and informative

---

## Phase 5: IDE Integration

**Objective:** Create VSCode extension for integrated development experience.

**Dependencies:** Phase 4 complete

### Tasks

#### 5.1 Create VSCode Extension Scaffold
- Set up extension project
- Configure TypeScript build
- Add activation events
- Create package.json configuration

**Key Files:**
```
vscode-extension/package.json
vscode-extension/tsconfig.json
vscode-extension/src/extension.ts
```

#### 5.2 Implement Status Bar
- Create status bar provider
- Add current release display
- Show active phase
- Display pending approvals count

**Key Files:**
```
vscode-extension/src/statusBar.ts
vscode-extension/src/providers/statusProvider.ts
```

#### 5.3 Add Tree View
- Implement tree data provider
- Create Product → Release → Task hierarchy
- Add refresh capability
- Enable item selection

**Key Files:**
```
vscode-extension/src/treeView.ts
vscode-extension/src/providers/treeProvider.ts
```

#### 5.4 Build Command Palette Integration
- Register AEGIS commands
- Implement command handlers
- Add quick picks for selection
- Create input boxes for parameters

**Key Files:**
```
vscode-extension/src/commands/
vscode-extension/src/handlers/
```

#### 5.5 Implement Inline Traceability Annotations
- Create code lens provider
- Parse traceability comments
- Display requirement/risk links
- Enable navigation to artifacts

**Key Files:**
```
vscode-extension/src/providers/codeLensProvider.ts
vscode-extension/src/traceability/
```

### Success Criteria
- [ ] Extension activates in AEGIS workspaces
- [ ] Status bar shows current context
- [ ] Tree view displays full hierarchy
- [ ] Commands accessible via palette
- [ ] Traceability annotations are clickable

---

## Phase 6: Advanced Features

**Objective:** Add advanced capabilities for enterprise use.

**Dependencies:** Phase 5 complete

### Tasks

#### 6.1 Protocol Registry
- Design registry schema
- Implement local registry
- Add import/export capability
- Build version management

**Key Files:**
```
internal/registry/registry.go
internal/registry/local.go
internal/registry/import.go
```

#### 6.2 Cross-Product References
- Design reference schema
- Implement reference resolution
- Add dependency tracking
- Build impact analysis

**Key Files:**
```
internal/references/reference.go
internal/references/resolver.go
internal/references/impact.go
```

#### 6.3 Federation Support
- Design federation protocol
- Implement factory discovery
- Add cross-factory communication
- Build shared artifact access

**Key Files:**
```
internal/federation/protocol.go
internal/federation/discovery.go
internal/federation/sync.go
```

#### 6.4 Compliance Report Generation
- Implement DHF generator
- Create RTM exporter
- Build audit report generator
- Add export formats (PDF, DOCX)

**Key Files:**
```
compliance/reports/dhf.go
compliance/reports/rtm.go
compliance/reports/audit.go
compliance/reports/export.go
```

### Success Criteria
- [ ] Protocols can be shared via registry
- [ ] Cross-product dependencies are tracked
- [ ] Federated factories can communicate
- [ ] Compliance reports generate correctly
- [ ] Reports export to required formats

---

## Key Files to Create First

Priority order for initial implementation:

1. **`cmd/aegis/main.go`** - CLI entry point
2. **`internal/agent/base.go`** - Agent interface
3. **`internal/storage/tasks.go`** - Task persistence
4. **`internal/engine/protocol.go`** - Protocol parsing
5. **`compliance/iec62304.go`** - Compliance rules
6. **`protocols/iec62304-class-b.toml`** - Sample protocol

## Verification Plan

### Unit Testing
- Each agent has isolated unit tests
- Compliance rules have comprehensive test coverage
- Protocol parsing validates against known inputs
- Storage operations verify data integrity

### Integration Testing
- End-to-end task flow from creation to completion
- Agent communication via message bus
- Gate transitions with all safety classes
- Persistence across restart

### Compliance Testing
- IEC 62304 gate logic for each class
- Traceability completeness verification
- Audit trail integrity
- Report accuracy

### Manual Verification Checklist

1. [ ] Create sample Product with Class B classification
2. [ ] Run `aegis start "Add vital signs monitoring"`
3. [ ] Verify CTO decomposes into appropriate tasks
4. [ ] Watch Technicians execute with audit logging
5. [ ] Verify phase gates block non-compliant transitions
6. [ ] Generate RTM and DHF reports
7. [ ] Test VSCode extension integration

## Related Documents

- [Technical Architecture](technical-architecture.md) - System components
- [Orchestration](Orchestration.md) - Coordination principles
- [Architecture Decision](architecture-decision.md) - Design rationale

## References

[1] steveyegge, "gastown," GitHub repository, https://github.com/steveyegge/gastown (accessed Jan. 17, 2026).

[2] Cobra, "Cobra - A Commander for modern Go CLI interactions," https://cobra.dev/ (accessed Jan. 17, 2026).

# Architecture Diagrams

This document contains text-based architecture diagrams for AEGIS. These diagrams are designed to be rendered in markdown and can be converted to graphical formats as needed.

---

## 1. Factory → Products → Releases → Tasks Hierarchy

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                                 FACTORY                                      │
│                              (~/aegis/)                                      │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                           PRODUCT A                                  │   │
│  │                      (cardiac-monitor-sw)                            │   │
│  │                         Class B SaMD                                 │   │
│  ├─────────────────────────────────────────────────────────────────────┤   │
│  │                                                                      │   │
│  │  ┌──────────────────────────────────────────────────────────────┐   │   │
│  │  │                      RELEASE REL-2024-03                      │   │   │
│  │  │                   "Patient Data Export"                       │   │   │
│  │  ├──────────────────────────────────────────────────────────────┤   │   │
│  │  │                                                               │   │   │
│  │  │  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐          │   │   │
│  │  │  │  WORKFLOW   │  │  WORKFLOW   │  │  WORKFLOW   │          │   │   │
│  │  │  │Requirements │─▶│Architecture │─▶│Implementation│          │   │   │
│  │  │  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘          │   │   │
│  │  │         │                │                │                  │   │   │
│  │  │    ┌────┴────┐      ┌────┴────┐      ┌────┴────┐            │   │   │
│  │  │    │  TASKS  │      │  TASKS  │      │  TASKS  │            │   │   │
│  │  │    ├─────────┤      ├─────────┤      ├─────────┤            │   │   │
│  │  │    │Task 001 │      │Task 004 │      │Task 007 │            │   │   │
│  │  │    │Task 002 │      │Task 005 │      │Task 008 │            │   │   │
│  │  │    │Task 003 │      │Task 006 │      │Task 009 │            │   │   │
│  │  │    └─────────┘      └─────────┘      └─────────┘            │   │   │
│  │  │                                                               │   │   │
│  │  └──────────────────────────────────────────────────────────────┘   │   │
│  │                                                                      │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                           PRODUCT B                                  │   │
│  │                     (imaging-analysis-sw)                            │   │
│  │                         Class C SaMD                                 │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

---

## 2. Agent Topology (Infrastructure + Phase + Technicians)

```
                                    FACTORY LEVEL
    ════════════════════════════════════════════════════════════════════════
                                        │
                    ┌───────────────────┼───────────────────┐
                    │                   │                   │
                    ▼                   ▼                   ▼
              ┌───────────┐       ┌───────────┐       ┌───────────┐
              │    CTO    │◀─────▶│ SUPERVISOR│◀─────▶│INTEGRATOR │
              │  (Global  │       │  (Health  │       │  (Merge   │
              │Coordinator│       │  Monitor) │       │ Processor)│
              └─────┬─────┘       └─────┬─────┘       └─────┬─────┘
                    │                   │                   │
    ════════════════╪═══════════════════╪═══════════════════╪════════════════
                    │                   │                   │
                    │         PRODUCT LEVEL                 │
                    │                                       │
         ┌──────────┴──────────┐               ┌──────────┴──────────┐
         ▼                     ▼               ▼                     ▼
   ┌───────────┐         ┌───────────┐   ┌───────────┐         ┌───────────┐
   │ OBSERVER  │         │ OBSERVER  │   │PHASE AGENT│         │PHASE AGENT│
   │(Product A)│         │(Product B)│   │ Ideation  │         │  Product  │
   └─────┬─────┘         └─────┬─────┘   └───────────┘         └───────────┘
         │                     │
    ═════╪═════════════════════╪══════════════════════════════════════════════
         │                     │
         │         TECHNICIAN LEVEL (Ephemeral)
         │
    ┌────┴────┬────────┬────────┬────────┬────────┬────────┬────────┐
    ▼         ▼        ▼        ▼        ▼        ▼        ▼        ▼
┌───────┐┌───────┐┌───────┐┌───────┐┌───────┐┌───────┐┌───────┐┌───────┐
│Archit-││Devel- ││Tester ││ Risk  ││Regula-││ Doc   ││Config ││Release│
│  ect  ││oper   ││       ││       ││ tory  ││       ││       ││       │
└───────┘└───────┘└───────┘└───────┘└───────┘└───────┘└───────┘└───────┘
```

---

## 3. Event Flow Through NATS + Triggers

```
┌─────────────────────────────────────────────────────────────────────────────┐
│                            MESSAGE BUS (NATS JetStream)                      │
├─────────────────────────────────────────────────────────────────────────────┤
│                                                                             │
│    Streams:  AEGIS_TASKS    AEGIS_GATES    AEGIS_HEALTH                    │
│              ────────────   ────────────   ─────────────                    │
│                                                                             │
└──────────────────────────────────┬──────────────────────────────────────────┘
                                   │
        ┌──────────────────────────┼──────────────────────────┐
        │                          │                          │
        ▼                          ▼                          ▼
   ┌─────────┐                ┌─────────┐                ┌─────────┐
   │   CTO   │                │OBSERVER │                │SUPERVISOR│
   │         │                │         │                │         │
   │ publish:│                │ publish:│                │ publish:│
   │ task.*  │                │ gate.*  │                │ health.*│
   │         │                │         │                │         │
   │subscribe│                │subscribe│                │subscribe│
   │ gate.*  │                │ task.*  │                │ task.*  │
   └────┬────┘                └────┬────┘                └────┬────┘
        │                          │                          │
        │                          │                          │
        ▼                          ▼                          │
   ┌─────────────────────────────────────────────┐           │
   │                  TRIGGERS                    │           │
   │            (Git-backed Queues)               │◀──────────┘
   ├─────────────────────────────────────────────┤    recovery
   │                                             │
   │  ┌─────────┐  ┌─────────┐  ┌─────────┐    │
   │  │ Trigger │  │ Trigger │  │ Trigger │    │
   │  │  (Dev)  │  │ (Test)  │  │ (Risk)  │    │
   │  └────┬────┘  └────┬────┘  └────┬────┘    │
   │       │            │            │          │
   └───────┼────────────┼────────────┼──────────┘
           │            │            │
           ▼            ▼            ▼
      ┌─────────┐  ┌─────────┐  ┌─────────┐
      │Developer│  │ Tester  │  │  Risk   │
      │Technician│  │Technician│  │Technician│
      └─────────┘  └─────────┘  └─────────┘
```

---

## 4. Compliance Gate Decision Tree by Safety Class

```
                            ┌─────────────────┐
                            │  GATE TRIGGERED │
                            └────────┬────────┘
                                     │
                                     ▼
                            ┌─────────────────┐
                            │ Automated Checks│
                            │  - Artifacts    │
                            │  - Tests        │
                            │  - Coverage     │
                            └────────┬────────┘
                                     │
                         ┌───────────┼───────────┐
                         │           │           │
                         ▼           ▼           ▼
                    ┌─────────┐ ┌─────────┐ ┌─────────┐
                    │ CLASS A │ │ CLASS B │ │ CLASS C │
                    └────┬────┘ └────┬────┘ └────┬────┘
                         │           │           │
                         ▼           ▼           ▼
                    ┌─────────┐ ┌─────────┐ ┌─────────┐
                    │Automated│ │ Quality │ │ HUMAN   │
                    │Approval │ │ Review  │ │ SIGN-OFF│
                    └────┬────┘ └────┬────┘ │REQUIRED │
                         │           │      └────┬────┘
                         │           │           │
                         │           ▼           ▼
                         │      ┌─────────┐ ┌─────────┐
                         │      │ Quality │ │ Quality │
                         │      │ Approves│ │ Lead    │
                         │      └────┬────┘ │ Approves│
                         │           │      └────┬────┘
                         │           │           │
                         │           │           ▼
                         │           │      ┌─────────┐
                         │           │      │Regulatory│
                         │           │      │  Lead   │
                         │           │      │ Approves│
                         │           │      └────┬────┘
                         │           │           │
                         │           │           ▼
                         │           │      ┌─────────┐
                         │           │      │ Project │
                         │           │      │ Manager │
                         │           │      │ Approves│
                         │           │      └────┬────┘
                         │           │           │
                         └───────────┴───────────┘
                                     │
                                     ▼
                            ┌─────────────────┐
                            │   GATE PASSED   │
                            │ Proceed to Next │
                            │     Phase       │
                            └─────────────────┘
```

---

## 5. Data Flow: Task Creation → Agent Execution → Artifact Storage → Audit Trail

```
┌──────────────────────────────────────────────────────────────────────────────┐
│                              USER / SYSTEM                                    │
└──────────────────────────────────┬───────────────────────────────────────────┘
                                   │
                                   │ aegis start "Feature"
                                   ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                                  CTO                                          │
│                                                                              │
│  1. Analyze request                                                          │
│  2. Determine safety class                                                   │
│  3. Select protocol                                                          │
│  4. Decompose into tasks                                                     │
│                                                                              │
└──────────────────────────────────┬───────────────────────────────────────────┘
                                   │
                                   │ task.created events
                                   ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                             TASK STORAGE                                      │
│                           (SQLite + JSONL)                                    │
│                                                                              │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │ {"id":"aegis-001","type":"requirements","safety_class":"B",...}        │ │
│  │ {"id":"aegis-002","type":"architecture","safety_class":"B",...}        │ │
│  │ {"id":"aegis-003","type":"implementation","safety_class":"B",...}      │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                                                                              │
└──────────────────────────────────┬───────────────────────────────────────────┘
                                   │
                                   │ Tasks assigned to triggers
                                   ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                              TRIGGERS                                         │
│                                                                              │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐                   │
│  │ Dev Trigger  │    │ Test Trigger │    │ Doc Trigger  │                   │
│  │ [aegis-003]  │    │ [aegis-004]  │    │ [aegis-005]  │                   │
│  └──────┬───────┘    └──────┬───────┘    └──────┬───────┘                   │
│         │                   │                   │                            │
└─────────┼───────────────────┼───────────────────┼────────────────────────────┘
          │                   │                   │
          │ DOIT              │ DOIT              │ DOIT
          ▼                   ▼                   ▼
┌──────────────────┐ ┌──────────────────┐ ┌──────────────────┐
│    DEVELOPER     │ │     TESTER       │ │  DOCUMENTATION   │
│   TECHNICIAN     │ │   TECHNICIAN     │ │   TECHNICIAN     │
│                  │ │                  │ │                  │
│ - Execute task   │ │ - Execute task   │ │ - Execute task   │
│ - Generate code  │ │ - Run tests      │ │ - Update docs    │
│ - Add traces     │ │ - Report results │ │ - Update RTM     │
│                  │ │                  │ │                  │
└────────┬─────────┘ └────────┬─────────┘ └────────┬─────────┘
         │                    │                    │
         │                    │                    │
         └────────────────────┼────────────────────┘
                              │
                              │ Artifacts produced
                              ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                          ARTIFACT STORAGE                                     │
│                         (Git LFS / MinIO)                                     │
│                                                                              │
│  ┌────────────────┐  ┌────────────────┐  ┌────────────────┐                 │
│  │   src/code.py  │  │ tests/test.py  │  │   docs/RTM.md  │                 │
│  │ (sha256:abc...)│  │ (sha256:def...)│  │ (sha256:ghi...)│                 │
│  └────────────────┘  └────────────────┘  └────────────────┘                 │
│                                                                              │
└──────────────────────────────────┬───────────────────────────────────────────┘
                                   │
                                   │ All events captured
                                   ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                            AUDIT TRAIL                                        │
│                          (Event Store)                                        │
│                                                                              │
│  ┌────────────────────────────────────────────────────────────────────────┐ │
│  │ {"event":"TaskCreated","task_id":"aegis-001","timestamp":"..."}        │ │
│  │ {"event":"TaskAssigned","task_id":"aegis-001","agent":"dev-1",...}     │ │
│  │ {"event":"TaskStarted","task_id":"aegis-001","timestamp":"..."}        │ │
│  │ {"event":"ArtifactCreated","task_id":"aegis-001","path":"src/...",...} │ │
│  │ {"event":"TaskCompleted","task_id":"aegis-001","timestamp":"..."}      │ │
│  └────────────────────────────────────────────────────────────────────────┘ │
│                                                                              │
└──────────────────────────────────────────────────────────────────────────────┘
```

---

## 6. LLM Provider Switching Architecture

```
┌──────────────────────────────────────────────────────────────────────────────┐
│                             ai/ DIRECTORY                                     │
├──────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  ┌─────────────────────────────────────────────────────────────────────────┐│
│  │                         interface.go                                     ││
│  │                                                                          ││
│  │  type LLMProvider interface {                                            ││
│  │      Initialize(ctx, config) error                                       ││
│  │      Complete(ctx, request) (response, error)                            ││
│  │      Chat(ctx, messages, tools) (response, error)                        ││
│  │  }                                                                       ││
│  │                                                                          ││
│  └─────────────────────────────────────────────────────────────────────────┘│
│                                     ▲                                        │
│                                     │                                        │
│                                     │ implements                             │
│                                     │                                        │
│  ┌──────────────────────────────────┼──────────────────────────────────┐    │
│  │                                  │                                   │    │
│  │  providers/                      │                                   │    │
│  │                                  │                                   │    │
│  │  ┌─────────────┐  ┌─────────────┴┐  ┌─────────────┐                │    │
│  │  │   claude/   │  │    openai/   │  │    local/   │                │    │
│  │  │             │  │              │  │   (Ollama)  │                │    │
│  │  │ client.go   │  │  client.go   │  │  client.go  │                │    │
│  │  │ prompts/    │  │  prompts/    │  │  prompts/   │                │    │
│  │  │ tools/      │  │  tools/      │  │  tools/     │                │    │
│  │  │             │  │              │  │             │                │    │
│  │  └──────┬──────┘  └──────────────┘  └─────────────┘                │    │
│  │         │                                                           │    │
│  └─────────┼───────────────────────────────────────────────────────────┘    │
│            │                                                                 │
│            │ symlink                                                         │
│            ▼                                                                 │
│  ┌─────────────────┐                                                        │
│  │    active/      │ ─────▶ providers/claude/                               │
│  │   (symlink)     │                                                        │
│  └─────────────────┘                                                        │
│            ▲                                                                 │
│            │                                                                 │
│            │ aegis ai link <provider>                                       │
│            │                                                                 │
└────────────┼────────────────────────────────────────────────────────────────┘
             │
             │
    ┌────────┴────────┐
    │                 │
    │  AEGIS Codebase │
    │                 │
    │  import from    │
    │  "ai/active"    │
    │                 │
    └─────────────────┘
```

---

## 7. IEC 62304 Lifecycle Phase Progression

```
    ┌─────────────────────────────────────────────────────────────────────────┐
    │                     IEC 62304 SOFTWARE LIFECYCLE                         │
    └─────────────────────────────────────────────────────────────────────────┘

         5.2                5.3                5.4                5.5
    ┌───────────┐      ┌───────────┐      ┌───────────┐      ┌───────────┐
    │REQUIREMENTS│─────▶│ARCHITECTURE│─────▶│ DETAILED  │─────▶│IMPLEMENTA-│
    │  ANALYSIS │      │  DESIGN   │      │  DESIGN   │      │   TION    │
    │           │      │           │      │           │      │           │
    │ Artifacts:│      │ Artifacts:│      │ Artifacts:│      │ Artifacts:│
    │ - SRS     │      │ - SAD     │      │ - SDD     │      │ - Code    │
    │ - Hazard  │      │ - SOUP    │      │ - Unit    │      │ - Unit    │
    │   Analysis│      │   List    │      │   Specs   │      │   Tests   │
    └─────┬─────┘      └─────┬─────┘      └─────┬─────┘      └─────┬─────┘
          │                  │                  │                  │
          │ GATE             │ GATE             │ GATE             │ GATE
          │ (Class A:auto)   │ (Class B: QA)    │ (Class C: sign)  │ (coverage)
          ▼                  ▼                  ▼                  ▼
    ┌ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┐
                              GATE CHECKPOINTS
    └ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┘
          │                  │                  │                  │
          ▼                  ▼                  ▼                  ▼

         5.6                5.7                5.8
    ┌───────────┐      ┌───────────┐      ┌───────────┐
    │INTEGRATION│─────▶│  SYSTEM   │─────▶│  RELEASE  │
    │  TESTING  │      │  TESTING  │      │           │
    │           │      │           │      │           │
    │ Artifacts:│      │ Artifacts:│      │ Artifacts:│
    │ - Integ.  │      │ - System  │      │ - Package │
    │   Tests   │      │   Tests   │      │ - Notes   │
    │ - Reports │      │ - RTM     │      │ - DHF     │
    └─────┬─────┘      └─────┬─────┘      └─────┬─────┘
          │                  │                  │
          │ GATE             │ GATE             │ GATE
          │                  │ (trace complete) │ (RELEASE GATE)
          ▼                  ▼                  ▼
    ┌ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┐
                         FINAL COMPLIANCE GATES
      Class A: Automated     Class B: QA Review     Class C: Formal Sign-off
    └ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ─ ┘
                                                           │
                                                           ▼
                                                    ┌─────────────┐
                                                    │  DEPLOYED   │
                                                    │  SOFTWARE   │
                                                    └─────────────┘
                                                           │
                                                           │
                                                           ▼
                                                    ┌─────────────┐
                                                    │ POST-MARKET │
                                                    │SURVEILLANCE │
                                                    └──────┬──────┘
                                                           │
                                                           │ feedback
                                                           ▼
                                                    [Back to 5.2]
```

---

## Rendering Notes

These diagrams are designed for:
- **Markdown rendering** in GitHub, GitLab, or documentation sites
- **Terminal display** using monospace fonts
- **Conversion** to graphical formats using tools like:
  - [Mermaid](https://mermaid.js.org/) (for supported renderers)
  - [PlantUML](https://plantuml.com/)
  - [Graphviz](https://graphviz.org/)
  - [Excalidraw](https://excalidraw.com/)

For formal documentation, these ASCII diagrams can be recreated in vector graphics formats (SVG, PDF) using diagramming tools.

## Related Documents

- [Technical Architecture](.aegis/design/technical-architecture.md) - Component details
- [Orchestration](.aegis/design/Orchestration.md) - Coordination patterns
- [Workflows](.aegis/concepts/Workflows.md) - Lifecycle phases
- [Factory](.aegis/concepts/Factory.md) - Workspace structure

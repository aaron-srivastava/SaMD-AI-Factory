# Glossary

This glossary defines key terms used throughout AEGIS documentation. Terms are listed alphabetically with cross-references where applicable.

---

## A

### AEGIS
**Automated Engineering & Governance for Intelligent SaMD**. A decentralized multi-agent orchestration layer for IEC 62304 compliant medical device software development.

### Artifact
A deliverable produced during the software development lifecycle. In AEGIS, artifacts are versioned, immutable, and linked to their originating Tasks for traceability. Examples include source code, test reports, design documents, and risk analyses.

### Audit Trail
A chronological record of all actions, decisions, and state changes within the Factory. AEGIS uses event sourcing to maintain complete audit trails for regulatory compliance.

---

## B

### Bead
See [Task](#task). The underlying storage unit in the git-backed ledger system (from Gastown/beads). In AEGIS terminology, this is called a Task.

---

## C

### CAPA
**Corrective and Preventive Action**. A regulatory process for addressing quality issues. For Class C products, the post-market feedback loop integrates directly with CAPA procedures.

### Compliance Gate
A checkpoint in the Workflow that verifies required conditions are met before proceeding. Gates vary in rigor by Safety Class: Class A gates are largely automated, while Class C gates require human sign-off. See [.aegis/docs/concepts/Workflows.md](.aegis/docs/concepts/Workflows.md).

### CTO
**Chief Technology Officer** agent. The global coordinator in AEGIS that initiates Releases, distributes work across Products, and notifies users. Analogous to "Mayor" in Gastown. See [.aegis/docs/design/Orchestration.md](.aegis/docs/design/Orchestration.md).

---

## D

### DHF
**Design History File**. The collection of records describing the design history of a finished medical device. AEGIS generates DHF artifacts automatically through DocumentationTechnician agents.

### DOIT
**Distributed Orchestration of Immediate Tasks**. Core AEGIS principle: "If there is work on your Trigger, YOU MUST RUN IT." Enables autonomous agent operation with compliance gates. See [.aegis/docs/design/Orchestration.md](.aegis/docs/design/Orchestration.md).

---

## E

### Evidence
Documentation proving that a requirement has been implemented and verified. AEGIS links evidence artifacts to Tasks, requirements, and risk controls for full traceability.

---

## F

### Factory
The root workspace directory (typically `~/aegis/`) containing all AEGIS-managed Products, configuration, and shared resources. See [.aegis/docs/concepts/Factory.md](.aegis/docs/concepts/Factory.md).

### FMEA
**Failure Mode and Effects Analysis**. A systematic method for evaluating processes to identify where and how they might fail. RiskTechnician agents perform FMEA as part of hazard analysis.

---

## G

### Gate
See [Compliance Gate](#compliance-gate).

---

## H

### Helper
A maintenance agent that performs background tasks such as cleanup, indexing, or health checks. Analogous to "Dogs" in Gastown.

### Human-in-the-Loop
A workflow state requiring human intervention, typically for approvals at critical gates. Class C workflows have multiple hard gates requiring human sign-off.

---

## I

### IEC 62304
International standard for medical device software lifecycle processes. AEGIS implements IEC 62304 requirements through Protocols, Compliance Gates, and Technician agents. Safety classes A, B, and C derive from this standard.

### Integrator
An infrastructure agent that processes the merge queue, handles conflicts, and runs compliance verification before code integration. Analogous to "Refinery" in Gastown.

### ISO 14971
International standard for risk management in medical devices. RiskTechnician agents apply ISO 14971 methods for hazard analysis and risk control.

---

## J

*No entries.*

---

## K

*No entries.*

---

## L

*No entries.*

---

## M

*No entries.*

---

## N

### NATS JetStream
The message bus used by AEGIS for durable, exactly-once delivery of messages between agents. Enables event-driven coordination.

### NDI
**Nondeterministic Idempotence**. Core AEGIS principle: useful outcomes despite unreliable processes. Persistent Tasks and oversight agents guarantee eventual compliant completion. See [.aegis/docs/design/Orchestration.md](.aegis/docs/design/Orchestration.md).

---

## O

### Observer
A per-Product infrastructure agent that oversees Technicians and monitors compliance gates. Analogous to "Witness" in Gastown.

### Orchestration
The coordination of multiple agents to execute Workflows and produce compliant software. See [.aegis/docs/design/Orchestration.md](.aegis/docs/design/Orchestration.md).

---

## P

### PCCP
**Predetermined Change Control Plan**. A regulatory mechanism allowing pre-approved changes to SaMD without additional submissions. AEGIS can track PCCP-eligible changes separately.

### Phase
A stage in the IEC 62304 software development lifecycle (e.g., requirements, architecture, detailed design, implementation, verification). Phases are defined in Protocols.

### Phase Gate
See [Compliance Gate](#compliance-gate).

### Pilot Agent
A Phase Agent that manages limited deployment and clinical validation preparation. Part of the product lifecycle progression.

### PoC Agent
**Proof of Concept Agent**. A Phase Agent that handles proof of concept work, risk identification, and SOUP evaluation.

### Product
A SaMD project container (git repository) managed within an AEGIS Factory. Each Product has its own safety classification, Releases, and assigned Technicians. Analogous to "Rigs" in Gastown.

### Protocol
A TOML-defined workflow template specifying phases, required artifacts, dependencies, and compliance gates for a given safety class. Protocols encode IEC 62304 lifecycle requirements. See [.aegis/docs/concepts/Workflows.md](.aegis/docs/concepts/Workflows.md).

### Protocol Registry
A collection of shareable compliance workflow templates. Initially local-only; may support sharing across organizations in the future.

### Prototype Agent
A Phase Agent that handles rapid prototyping and architecture exploration.

---

## Q

### QMS
**Quality Management System**. The organizational framework for managing quality. AEGIS integrates with QMS processes and can generate QMS-required documentation.

---

## R

### Release
A work tracking unit that bundles related Tasks together for planning and execution. Releases progress through Workflows and must pass compliance gates before deployment. See [.aegis/docs/concepts/Releases.md](.aegis/docs/concepts/Releases.md).

### RTM
**Requirements Traceability Matrix**. A document linking requirements to design elements, implementation, tests, and risk controls. AEGIS maintains RTM data automatically through traceability annotations.

### Risk Control
A measure that reduces risk to an acceptable level. Risk controls are traced from hazard analysis through implementation and verification.

---

## S

### Safety Class
An IEC 62304 classification (A, B, or C) based on potential harm from software failure:
- **Class A**: No injury or damage possible
- **Class B**: Non-serious injury possible
- **Class C**: Death or serious injury possible

Safety class determines the rigor of documentation, verification, and approval requirements. See [.aegis/docs/drafts/safety_classification.md](.aegis/docs/drafts/safety_classification.md).

### SaMD
**Software as a Medical Device**. Software intended to be used for medical purposes without being part of a hardware medical device.

### SOUP
**Software of Unknown Provenance**. Third-party software components whose development process is not fully known. AEGIS tracks SOUP through ArchitectTechnician analysis and maintains SOUP lists as required artifacts.

### SPEC
**Standard Protocol for Executing Compliance**. Core AEGIS principle for breaking large goals into IEC 62304-compliant work units with full traceability. Every Task links to requirements, risk analysis, and verification evidence. See [.aegis/docs/design/Orchestration.md](.aegis/docs/design/Orchestration.md).

### Phase Agent
An agent responsible for managing a specific IEC 62304 phase in the product lifecycle: Ideation, Prototype, PoC, Pilot, or Product. Phase agents coordinate Technicians appropriate to their lifecycle phase.

### Supervisor
A background daemon that monitors Factory health, triggers recovery for stalled work, and runs patrol cycles. Analogous to "Deacon" in Gastown.

---

## T

### Task
The atomic work unit in AEGIS, stored in a git-backed ledger. Tasks have states (PENDING, ASSIGNED, IN_PROGRESS, REVIEW, VERIFIED, COMPLETED, BLOCKED, ESCALATED), link to requirements and risks, and produce traceable artifacts. Analogous to "Beads" in Gastown. See [.aegis/docs/concepts/work-management.md](.aegis/docs/concepts/work-management.md).

### Team Member
A persistent workspace for ongoing development work. Team Members maintain state across sessions and coordinate with Technicians. Analogous to "Crew Members" in Gastown.

### Technician
An ephemeral worker agent that executes discrete Tasks according to IEC 62304 role responsibilities. Technician types include: Architect, Developer, Tester, Risk, Regulatory, Documentation, Configuration, and Release. See [.aegis/docs/concepts/Technicians.md](.aegis/docs/concepts/Technicians.md).

### Traceability
The ability to trace artifacts, requirements, risks, and tests bidirectionally throughout the development lifecycle. AEGIS maintains traceability through annotations and the RTM.

### Trigger
A git-backed persistent work queue used to assign Tasks to agents. When work appears on a Trigger, the assigned agent must process it (DOIT principle). Analogous to "Hooks" in Gastown.

---

## U

*No entries.*

---

## V

### V&V
**Verification and Validation**. Activities confirming that software meets requirements (verification) and is fit for intended use (validation). TesterTechnician agents execute V&V activities.

---

## W

### Workflow
A durable chained sequence of Tasks implementing an IEC 62304 lifecycle phase or cross-cutting process. Workflows are instantiated from Protocols and progress through compliance gates. See [.aegis/docs/concepts/Workflows.md](.aegis/docs/concepts/Workflows.md).

---

## X–Z

*No entries.*

---

## Related Documents

- [Factory](.aegis/docs/concepts/Factory.md) - Root workspace concept
- [Technicians](.aegis/docs/concepts/Technicians.md) - Worker agent definitions
- [Workflows](.aegis/docs/concepts/Workflows.md) - Lifecycle phase execution
- [Releases](.aegis/docs/concepts/Releases.md) - Work tracking units
- [Orchestration](.aegis/docs/design/Orchestration.md) - Coordination principles
- [Technical Architecture](.aegis/docs/design/technical-architecture.md) - System components

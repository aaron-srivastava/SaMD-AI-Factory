Safety classification mostly changes the **rigor and depth** of what happens at each step in the value stream, not the high‑level flow. The map stays the same, but activities inside the boxes get lighter or heavier depending on whether you are Class A, B, or C.

Below is how each swimlane and key event changes.

***

## 1. Safety classes and baseline expectations

IEC 62304 ties process/documentation rigor directly to safety class: [1]

- **Class A**: No injury or damage possible.
  - Must document: software requirements (5.2) and software release (5.8) at minimum. [1]
- **Class B**: Non‑serious injury possible.
  - Must additionally document: software architecture (5.3) and verification activities (5.5–5.7). [1]
- **Class C**: Death or serious injury possible.
  - Must also document detailed design (5.4); testing and traceability must be very rigorous. [2]

In practice, many companies treat **B/C with high rigor**, and often apply “B‑like” discipline even to A, because mixed systems tend to be audited at the highest class in the system. [2]

***

## 2. Inputs & Feedback lane changes (A vs B vs C)

**Boxes affected:** Customer & Market Feedback → Service Desk Intake → Weekly Feedback Triage.

### Class A (lowest risk)

- Intake forms still capture basic impact and priority.
- **Safety fields can be very lightweight** (simple “patient impact: none / unknown” tick box).
- Weekly triage focuses on **business value & defects**, with **Quality pulled in only for edge cases**. [3]

### Class B

 - Intake must explicitly capture **“could this cause non‑serious injury?”** and link to risk management. [4]
- Weekly triage:
  - Formal **safety screening step** for new items.
  - Anything with possible injury routes into the risk file as a potential hazard/control.
- Quality/Reg is **regularly present** in triage, not ad‑hoc. [5]

### Class C (highest risk)

- Service Desk forms and triage **always** include:
  - Patient safety impact rating.
  - Whether the issue/feature touches **Class C functions** or critical workflows. [2]
- Weekly Feedback Triage effectively becomes part of **post‑market surveillance & CAPA**:
  - Potential serious harm → immediate Quality escalation and MDR assessment. [6]
- **No “silent” intake**: every relevant item is risk‑screened and recorded for traceability. [7]

**Net effect on the map:**
The same arrows (A → B → C → D) remain, but **triage is risk‑heavier** and **Quality’s involvement increases** as you move from A → B → C.

***

## 3. Discovery & Planning lane changes

**Boxes:** JPD Backlog → Backlog Refinement → Monthly Planning → Quarterly Design Review/QBR.

### Class A

- JPD backlog: requirements are captured, but **architecture and risk tagging may be minimal**. [1]
- Backlog refinement:
  - Focuses on clarity and implementability.
  - IEC 62304 tagging can be coarse; design input depth is limited to what is needed for A‑class compliance.
- Quarterly Design Review:
  - Can be lighter, often folded into product/technical roadmap reviews. [3]

### Class B

- JPD backlog:
  - Each item carries **safety class**, risk link, and **architecture impact tag** (because 5.3 + 5.5–5.7 apply). [3]
- Backlog refinement:
  - Explicitly prepares **design inputs** (requirements, risk context) for each Class B function.
  - **Architecture implications** are discussed and documented more systematically.
- Monthly Planning:
  - Balances **commercial priorities with risk‑derived work** (e.g., mitigations, technical controls).
- Quarterly Design Review:
  - Becomes a **formal design review** for Class B: architecture, verification strategy, and risk controls are systematically checked and minuted. [8]

### Class C

- JPD backlog:
  - Requirements must trace to **hazards and risk controls**; every safety‑related item is clearly tagged and prioritized. [7]
- Backlog refinement:
  - Produces **very explicit design inputs**, including:
    - Detailed safety requirements and constraints.
    - Links to specific risk control measures.
    - Preliminary test/verification strategy.
  - Design input quality must support **complete traceability** from risk → requirement → implementation → test. [2]
- Monthly Planning:
  - Includes **regulatory milestones** (submissions, audits) and risk‑control work as first‑class backlog items.
- Quarterly Design Review/QBR:
  - Always a **formal IEC 62304 / ISO 13485 design review**:
    - Architecture for safety functions.
    - Justification of classification.
    - Completeness of risk control implementation.
    - Readiness for regulatory scrutiny. [8]

**Net effect:**
The **same ceremonies exist**, but **detail, documentation, and Quality’s authority increase** with class. For Class C, Quarterly Design Review is effectively a **regulatory gate** on the stream.

***

## 4. Development & Verification lane changes

**Boxes:** Daily Standups → Weekly Team Sync → Dev & Code Review → Testing & V&V → Reg/Quality Reviews.

### Daily / Weekly meetings (all classes)

- Flow is identical, but **what is surfaced** changes:
  - Class A: mainly progress & blocking issues.
  - Class B/C: also **new hazards, ambiguities in safety requirements, and SOUP changes** that may affect risk. [5]

### Development & Code Review

- **Class A**:
  - Standard code review and unit tests are adequate; documentation can be relatively light, as long as requirements and releases are documented. [1]
- **Class B**:
  - Reviews check conformance to **architectural design** and **risk‑related requirements** (5.3 + 5.5–5.7 must be evidenced). [3]
  - Strong emphasis on automated unit/integration tests, but design detail we keep is mostly at component/architecture level.
- **Class C**:
  - Code review also serves as **verification of detailed design (5.4)**:
    - Logic for safety‑critical paths is fully traceable to detailed design and requirements.
    - Review explicitly checks risk controls are implemented as specified. [2]
  - DoD for Class C items typically requires:
    - Peer review by someone **trained in safety**.
    - Evidence that each identified risk control has corresponding code and tests.

### Testing & V&V

- **Class A**:
  - Verification can be relatively lean; integration/system testing is still done but documentation may be limited to test results that show requirements work. [11]
- **Class B**:
  - Must **document verification activities** and results for relevant clauses (5.5–5.7). [1]
  - Risk‑based testing: more intensive verification for higher‑risk parts, with explicit linkage to risk controls. [12]
- **Class C**:
  - **Highest rigor**:
    - Extensive unit tests, integration tests, system tests, and often additional safety‑focused tests (fault injection, boundary conditions).
    - Every risk control measure must be shown to be implemented and effective; **bi‑directional traceability** from risk → test is mandatory. [7]
    - Regression testing strategy must be clearly justified and documented.

### Reg/Quality Reviews inside the stream

- **Class A**:
  - Quality may review **process adherence** occasionally; not every change needs formal review.
- **Class B**:
  - Weekly doc sync and risk reviews **touch most safety‑related items**, validating adequacy of architecture and tests. [3]
- **Class C**:
  - Reg/Quality Reviews become **hard gates**:
    - No Class C change progresses to release without explicit Quality sign‑off.
    - Documentation (requirements, detailed design, tests, traceability) is examined before approving progression between major states (e.g., from Testing to Release Readiness). [8]

**Net effect:**
The developmental path (H → I → J → K → L) is constant, but **the amount of evidence created and reviewed increases significantly** from A → B → C.

***

## 5. Release & Post‑market lane changes

**Boxes:** Release Readiness Review → Release to Production → Post‑market Surveillance → Feedback back to triage.

### Release Readiness Review

- **Class A**:
  - Check that requirements and release documentation are updated and tests are passing. [1]
- **Class B**:
  - Confirm:
    - Architecture docs updated.
    - Verification (5.5–5.7) records complete.
    - Risk file updated for new/changed functionality. [3]
- **Class C**:
  - Structured as a **formal release/design review**:
    - DHF artifacts complete and consistent.
    - All risk controls implemented and verified.
    - Residual risks evaluated and accepted.
    - Change impact analysis done and documented.
  - Typically requires **formal signatures** from Quality and possibly management. [8]

### Post‑market Surveillance

- **Class A**:
  - Monitor basic complaints and usage metrics; feed issues back into triage. [9]
- **Class B**:
  - More formal complaint handling and trend analysis; link complaints to risk file and CAPA when patterns emerge. [6]
- **Class C**:
  - **Highly formalized**:
    - Systematic vigilance for adverse events.
    - Mandatory MDR/Vigilance reporting timelines.
    - Trends in the field can trigger design changes, re‑verification, updated risk assessment.
  - The **feedback arrow back to triage becomes a regulated CAPA loop** for safety issues. [6]

**Net effect:**
The tail of the value stream (M → N → O → back to C) is structurally the same, but with Class B/C the **release gate and post‑market loop are tightly integrated into the QMS and regulatory reporting system.**

***

## 6. How to adapt your current value stream by class

Here’s a concise way to **parameterize** your existing map by safety class:

| Area | Class A | Class B | Class C |
|------|---------|---------|---------|
| Intake & triage | Light safety tagging; Quality ad‑hoc | Systematic safety tagging; Quality in triage for safety items | All relevant items safety‑screened; Quality always in triage for critical items [1] |
| Backlog refinement | Focus on clarity; minimal risk/arch detail | Prepare inputs incl. architecture & risk links | Prepare **very detailed** safety requirements and design inputs for critical items [1] |
| Design reviews | Light, often combined with product reviews | Formal for safety‑significant releases | Formal, documented design reviews are **hard regulatory gates** [3] |
| Dev & code review | Standard SW discipline | Verify architecture & risk‑related requirements | Verify detailed design & risk controls; safety‑trained reviewers; strict DoD [1] |
| Testing & V&V | Basic evidence of correctness | Documented verification and risk‑based testing | Extensive V&V with full risk→test traceability and strong regression strategy [1] |
| Reg/Quality reviews | Periodic process checks | Frequent reviews on safety‑related work | Mandatory approvals at multiple points (pre‑dev, pre‑release) [3] |
| Release readiness | Requirements + tests updated | Add architecture, verification, risk updates | Full DHF check; residual risk evaluation; formal sign‑off [1] |
| Post‑market loop | Complaints & metrics tracked | Formal complaint trending; CAPA for patterns | Fully regulated vigilance & CAPA; events tightly coupled to risk file and roadmap [6] |

***

## 7. Practically: what you should do in your team

Given your team size and the fact you’re under IEC 62304:

1. **Treat the value stream map as fixed structure**, and for each meeting/event:
   - Add **“Class A/B/C” notes** on how deep you go (who attends, which artifacts must be updated).
2. In Jira:
   - Add fields for **Safety Class (A/B/C)** and **“Evidence level”** (basic/enhanced).
   - Use these to drive **mandatory checklist items** (e.g., Class C stories cannot move to Done without risk & test trace updates).
3. In your ceremonies:
   - Mark topics as **A/B/C** so everyone knows when the bar is higher:
     - Backlog refinement: “This epic is Class C, so we must lock down safety requirements and test strategy before dev.”
     - Release readiness: “This release touches C‑class logic; DHF and risk review must be explicit agenda items.”
4. For mixed‑class systems:
   - Architect so that **safety‑critical functions are isolated**, but assume audits will still look for **B/C‑level rigor overall** unless isolation is very well justified. [10]

## References

[1] Johner Institute, “Safety class IEC 62304,” https://blog.johner-institute.com/iec-62304-medical-software/safety-class-iec-62304/ (accessed Jan. 17, 2026).

[2] Enlil, “IEC 62304 classifications explained,” https://enlil.com/blog/iec-62304-classifications-explained/ (accessed Jan. 17, 2026).

[3] Ketryx, “A comprehensive guide to IEC 62304: navigating the standard for medical device software,” https://www.ketryx.com/blog/a-comprehensive-guide-to-iec-62304-navigating-the-standard-for-medical-device-software (accessed Jan. 17, 2026).

[4] HTD Health, “IEC 62304 and SaMD development,” https://htdhealth.com/insights/iec-62304-and-samd-development/ (accessed Jan. 17, 2026).

[5] Kusari, “Medical device software lifecycle processes (IEC 62304),” https://www.kusari.dev/learning-center/medical-device-software-lifecycle-processes-iec-62304 (accessed Jan. 17, 2026).

[6] Hardian Health, “How much documentation does my software as a medical device really need,” https://www.hardianhealth.com/insights/how-much-documentation-does-my-software-as-a-medical-device-really-need (accessed Jan. 17, 2026).

[7] Elsmar Quality Forum, “IEC 62304 risk control for SaMD (thread),” https://elsmar.com/elsmarqualityforum/threads/iec-62304-risk-control-for-samd.83168/ (accessed Jan. 17, 2026).

[8] Team-NB, “FAQ 62304 Final 130804 (PDF),” https://www.team-nb.org/wp-content/uploads/2015/05/documents2013/FAQ_62304_Final_130804.pdf (accessed Jan. 17, 2026).

[9] Greenlight Guru, “SaMD: software as a medical device,” https://www.greenlight.guru/blog/samd-software-as-a-medical-device (accessed Jan. 17, 2026).

[10] Siemens Digital Industries Software, “Safety, security and IEC 62304 compliance,” https://blogs.sw.siemens.com/embedded-software/2023/01/27/safety-security-and-iec-62304-compliance/ (accessed Jan. 17, 2026).

[11] Qualio, “IEC 62304,” https://www.qualio.com/blog/iec-62304 (accessed Jan. 17, 2026).

[12] Johner Institute, “Risk-based approach,” https://blog.johner-institute.com/quality-management-iso-13485/risk-based-approach/ (accessed Jan. 17, 2026).

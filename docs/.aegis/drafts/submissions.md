## 1. Where “submission vs no submission” hooks into your stream

FDA’s 510(k) software change guidance says a new submission is needed when a change **could significantly affect safety/effectiveness or modifies intended use**. IEC 62304 gives you the risk/process framework; FDA guidance tells you when that risk crosses a regulatory line. [1]

**Where in your value stream this decision happens:**

- **Weekly Feedback Triage + Backlog Refinement**
  - For each change (epic/feature):
    - Ask the 510(k) questions:
      - Does this change **intended use**?
      - Does it **introduce new risk** or **significantly modify existing risk**?
      - Does it **change clinical performance** or key safety controls? [2]
  - If “yes / maybe” → flag as **“Regulatory-impacting”** and pull in Regulatory/Quality for a **regulatory impact assessment.**

- **Regulatory/Quality Reviews lane**
  - Formalizes the decision:
    - **No submission**: Change is fully handled under QMS and documented per IEC 62304, stays in normal flow. [3]
    - **New submission required**: Change becomes part of a 510(k)/PMA/Dx submission project.
    - **Within an existing PCCP** (see below): Can proceed under the pre-approved plan and recorded in annual reporting.

So, you add a **decision diamond** on your value stream between “Discovery & Planning” and “Development”:

> “Does this change:
> – Alter intended use?
> – Introduce new risks or significantly modify risk?
> – Fall outside an existing PCCP?” [4]

If yes → branch to **“Regulatory Submission Path”**; if no → stay on normal dev lane, but record rationale in QMS.

***

## 2. Predetermined Change Control Plans (PCCPs) and your stream

FDA’s draft/final PCCP guidances for medical and AI/ML devices define PCCP as a **pre-approved set of future modifications, with a protocol and impact assessment**, submitted as part of your original marketing submission. [5]

A PCCP has three core parts: [6]

1. **Description of Modifications**
   - The bounded set of changes you plan to make (e.g., “update model weights within these parameters,” “add X inputs,” “tune thresholds within Y range”).
2. **Modification Protocol**
   - How you will develop, verify, validate, and implement those changes while keeping the device safe and effective (methods, acceptance criteria, monitoring). [7]
3. **Impact Assessment**
   - How you evaluate benefit/risk and show risks remain acceptable within the PCCP and QMS. [4]

**How this ties into your existing meetings/events:**

- **Quarterly Design Review / QBR**
  - PCCP becomes a **standing agenda item**:
    - Which changes in the roadmap are **inside the PCCP scope**?
    - Which are outside and may need a **new submission or PCCP update**? [8]
  - You ensure that **planned “self-service” changes (e.g., ML updates, algorithm tweaks)** follow the pre-approved **Modification Protocol** (i.e., your process description).

- **Backlog Refinement & Planning**
  - For each candidate change, tag it as:
    - **PCCP-covered modification** (within pre-approved bounds).
    - **Non-PCCP change** (standard change control; may trigger submission).
  - This mapping uses the “Description of Modifications” section of your PCCP as the rulebook. [7]

- **Development & V&V lane**
  - Your existing IEC 62304/TIR45 activities in Dev + Testing + Reg/Quality reviews **become the concrete implementation of the PCCP’s “Modification Protocol”**:
    - Specific tests and acceptance criteria you committed to in the PCCP.
    - Monitoring and rollback mechanisms, especially for ML/algorithmic changes. [9]

- **Release & Post-market lane**
  - Changes implemented under the PCCP are:
    - **Released per usual process**, but tagged as “PCCP change.”
    - Logged so they can be summarized in **annual reports** and future submissions. [4]

**Architecturally:**
Your PCCP is like a layer **on top of** your value stream:

- It **defines which kinds of backlog items are “fast lane”** (pre-approved change space).
- It **describes exactly how your lanes (meetings, V&V, monitoring) are used to keep those changes safe.**

***

## 3. Annual reportable changes and periodic reporting

For PMA devices and, increasingly, for some PCCP-covered changes, FDA expects **periodic/annual reports** describing changes since last approval, especially those implemented under a PCCP. [3]

FDA’s PCCP guidance and commentaries recommend: [7]

- Annual report includes:
  - **Section summarizing all PCCP changes implemented**:
    - What changes were made.
    - When they were deployed.
    - Validation performed and results.
    - Any related labeling or documentation updates.
  - For PMA devices, periodic reports already required (21 CFR 814.84); PCCP changes get a **dedicated section**. [4]

**Where in your stream the annual-report story is built:**

- **During Releases & Post-market:**
  - Every Release Readiness Review + Release to Production step:
    - Marks which items are **PCCP-related** vs. regular changes.
    - Ensures all DHF documentation for them is complete (requirements, design, tests, traceability). [10]
  - Post-market surveillance:
    - Provides outcome data (performance, safety metrics, complaints/adverse events) needed for the **Impact Assessment** portion of the PCCP story. [11]

- **Quarterly Design Review / QBR:**
  - Aggregate view:
    - “Since last quarter, we executed N PCCP changes and M non-PCCP changes.”
    - Review their risk/benefit and field performance.
  - This quarterly roll-up becomes the raw material for **annual reporting.**

- **Once per year (or per regulatory schedule):**
  - Quality/Regulatory runs a **“meta-process” using your stream outputs**:
    - Pull list of all releases.
    - Filter to those with PCCP-tagged items.
    - Extract:
      - Change descriptions (from backlog/releases).
      - Verification/validation evidence (from V&V).
      - Updated labeling (from documentation/release notes).
      - Observed field performance (from post-market surveillance). [7]
  - Compile an Annual Report section:
    - “Here are all changes implemented under the authorized PCCP since last report, with supporting evidence and any labeling updates.” [4]

So the stream’s **normal artifacts** (Jira, GitHub, DHF, metrics) become **input data for annual regulatory reporting**, without needing a separate dev process.

***

## 4. Submissions for non‑PCCP changes: where the stream “branches”

When a change is **outside** the PCCP or is significant per 510(k)/PMA guidance (new risk, changed intended use, major impact), you branch into a **submission project**. [1]

**Integration points:**

- **At Triage / Discovery:**
  - Tag items that look like they might require **new submission or PCCP update**.
  - Early Regulatory involvement: run the risk-based 510(k)/PMA decision algorithm. [2]

- **At Planning / Design Review:**
  - The Quarterly Design Review decides:
    - Do we:
      - Include this in a **new 510(k)/PMA**?
      - Update the **existing PCCP**?
      - Or keep it as internal, non-submission change (documented in QMS only)? [8]
  - If a submission is needed, that change is handled as a **“Regulatory Project”**:
    - Its technical work still flows through **your existing dev stream** (backlog → dev → V&V → release).
    - But the DHF, labeling, risk analysis, and verification evidence are assembled into a **submission package** instead of just release artifacts. [12]

- **At Release Readiness:**
  - For submission-triggering changes you **don’t release to field** until:
    - The submission is cleared/approved.
    - The regulatory conditions (e.g., labeling updates, risk controls) are implemented.

Think of it as **two layers of “done”** for those changes:

1. **“Technically done”** → Dev and V&V complete; DHF built.
2. **“Regulatorily done”** → Submission accepted/approved, labeling cleared; now you can release.

Your value stream handles (1); your regulatory submission process handles (2), but both reuse the same underlying evidence.

***

## 5. Practically connecting your map to PCCP / submissions / annual reports

You can keep your current value stream map and add a few **explicit overlays**:

1. **Tagging in Jira/JPD:**
   - Fields:
     - Safety class (A/B/C).
     - Regulatory impact: `None / PCCP / Requires Submission`.
     - PCCP ID or section (if applicable).
   - Use these to:
     - Route items through **extra Regulatory review**.
     - Build change lists for **submissions and annual reports.**

2. **Gate in Discovery/Planning:**
   - Add a decision step in your **Backlog Refinement or Monthly Planning**:
     - “Is this inside PCCP scope? Outside? Does it need a new submission?”
   - Document the decision and rationale (this is key for auditors). [2]

3. **Regulatory check in Release Readiness Review:**
   - Checklist items:
     - “Does this release contain any changes that:
       - Need prior FDA/other authority clearance?”
       - Were implemented under the PCCP?”
     - “If PCCP changes: Is everything prepared for **annual reporting** (change description, V&V summary, labeling)?” [8]

4. **Annual Report meta-process:**
   - Once per year:
     - Query Jira for all items tagged `PCCP` or `Regulatory impact`.
     - For each, pull from:
       - DHF (requirements, design outputs, tests, risk updates).
       - Release notes (labeling changes).
       - Post-market data (complaints, metrics).
     - Build the Annual Report section as FDA recommends: “changes implemented through the approved PCCP and summary of updated labeling”. [4]

5. **Submission project template:**
   - For changes requiring a new 510(k)/PMA:
     - Use the **same dev stream**, but add:
       - A “Regulatory Submission” epic that collects:
         - Updated PCCP (if applicable).
         - Detailed device description with all modifications since last clearance. [10]
         - Risk-based justification and testing evidence.
       - A QMS SOP that says: “Before releasing a submission-triggering change, Regulatory must sign off, and the device can only be marketed after clearance is granted.”

***

## 6. Mental model

Tie it all together with this mental model:

- **IEC 62304 + TIR45 + your value stream** = How you build **safe, well‑documented software**.
- **FDA/other submissions** = When the **type of change** crosses a regulatory threshold; you package what your stream produced into a dossier.
- **PCCP** = A contract you make with regulators that says: “These specific kinds of changes will be made using this process (your value stream) and this validation; you don’t need a new submission for each one.” [8]
- **Annual reports** = A periodic summary of “what we actually did under that PCCP (and otherwise)” derived from the same stream outputs. [13]

## References

[1] Arnold & Porter, “When is a software change really a change that requires FDA review? When to submit a 510(k) for a software change to an existing device,” https://www.agg.com/news-insights/publications/when-is-a-software-change-really-a-change-that-requires-fda-review-when-to-submit-a-510k-for-a-software-change-to-an-existing-device-08-18-2016/ (accessed Jan. 17, 2026).

[2] RegDesk, “FDA: How to tell when a software change requires a new 510(k),” https://www.regdesk.co/blog/fda-how-to-tell-when-a-software-change-requires-a-new-510k/ (accessed Jan. 17, 2026).

[3] U.S. Food and Drug Administration, “Guidance document download,” https://www.fda.gov/media/99785/download (accessed Jan. 17, 2026).

[4] Innolitics, “Draft FDA guidance: Predetermined Change Control Plans for Medical Devices,” https://innolitics.com/articles/draft-fda-guidance-predetermined-change-control-plans-for-medical-devices/ (accessed Jan. 17, 2026).

[5] U.S. Food and Drug Administration, “Marketing submission recommendations: Predetermined Change Control Plan for Artificial Intelligence,” https://www.fda.gov/regulatory-information/search-fda-guidance-documents/marketing-submission-recommendations-predetermined-change-control-plan-artificial-intelligence (accessed Jan. 17, 2026).

[6] Ketryx, “PCCP compliance,” https://www.ketryx.com/blog/pccp-compliance (accessed Jan. 17, 2026).

[7] Greenlight Guru, “Predetermined change control plan,” https://www.greenlight.guru/blog/predetermined-change-control-plan (accessed Jan. 17, 2026).

[8] U.S. Food and Drug Administration, “Predetermined Change Control Plans for Medical Devices,” https://www.fda.gov/regulatory-information/search-fda-guidance-documents/predetermined-change-control-plans-medical-devices (accessed Jan. 17, 2026).

[9] U.S. Food and Drug Administration, “Predetermined change control plans for machine learning-enabled medical devices: guiding principles,” https://www.fda.gov/medical-devices/software-medical-device-samd/predetermined-change-control-plans-machine-learning-enabled-medical-devices-guiding-principles (accessed Jan. 17, 2026).

[10] Maven Professional Services, “IEC 62304 510(k) approval,” https://mavenprofserv.com/blog/iec-62304-510k-approval/ (accessed Jan. 17, 2026).

[11] Medmarc, “FDA guidance on AI medical devices: Predetermined Change Control Plans,” https://medmarc.com/life-sciences-news-and-resources/blog/fda-guidance-on-ai-medical-devices-predetermined-change-control-plans (accessed Jan. 17, 2026).

[12] Freyr Solutions, “IEC 62304 compliance: the complete guide to medical device software development without the pitfalls,” https://www.freyrsolutions.com/blog/iec-62304-compliance-the-complete-guide-to-medical-device-software-development-without-the-pitfalls (accessed Jan. 17, 2026).

[13] National Library of Medicine, “Article PMC12577744,” https://pmc.ncbi.nlm.nih.gov/articles/PMC12577744/ (accessed Jan. 17, 2026).

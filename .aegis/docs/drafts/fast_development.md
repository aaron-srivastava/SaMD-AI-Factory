For non‑AI/ML SaMD, PCCPs are still available but the bar is higher on clarity and bounding, and feature flags can help you separate “deploy” from “release” so you stay compliant while continuously delivering.



***



## 1. PCCP guidance for non‑AI/ML SaMD



FDA now has **device‑wide PCCP guidance** that applies to *any* medical device, not just AI/ML:[1][2]



- The 2024 draft guidance **“Predetermined Change Control Plans for Medical Devices”** explicitly covers devices reviewed via **510(k), De Novo, and PMA**, not limited to AI/ML.[2][1]

- A PCCP is defined as **“the documentation describing what modifications will be made to a device and how the modifications will be assessed”**.[1][2]

- It must include three core elements, regardless of whether the device is AI/ML or traditional SaMD:[3][1]

  - **Description of Modifications** – the specific, bounded set of changes you intend to make post‑market (e.g., adding specific features, parameter ranges, performance tuning within defined bounds).

  - **Modification Protocol** – the methods, tests, and criteria you will use to develop, validate, and implement those modifications.

  - **Impact Assessment** – how you will evaluate benefit/risk and ensure changes remain within the device’s cleared intended use and risk profile.



AI/ML‑specific guidance (e.g., PCCP for MLMDs) adds details about training data and model updates, but the **general PCCP structure and expectations are the same for non‑AI SaMD**—you just focus on traditional changes (algorithms, thresholds, workflows, UI that affects clinical performance) instead of model re‑training.[4][5][6]



So for your IEC 62304‑compliant SaMD:



- You can define a PCCP that covers **foreseeable software changes** (e.g., range‑bound parameter tuning, adding specific secondary outputs, UI refinements that don’t change intended use), as long as:

  - They stay within the originally cleared **intended use/indications**.

  - You commit to a **specific dev + V&V + monitoring protocol** for those changes.[3][1]

- Those PCCP changes then follow your normal value stream, and you **don’t need a new submission for each one**, but you still document them and typically **summarize them in periodic/annual reports**.[6][7][1]



***



## 2. Feature flags: deploy continuously, release on approval



Feature flags fit very naturally into IEC 62304 + PCCP + submissions, as long as you treat **“flag ON for users” as the regulated release**, not just the code deployment.



### 2.1 Conceptual separation



- **Deploy** = push code to production environment, under a **feature flag default OFF**.

- **Release** = turn the flag ON for intended users (or subset), meaning the medical device function is now active in clinical use.



Regulators care about **when the device capability is actually available for its intended medical use**, not just when the image was deployed to a server. So you can:[8][9]



- Keep CI/CD and frequent deployments.

- Gate the **clinical activation** of a function via a feature flag that you only enable **after**:

  - Required verification/validation is complete.

  - Any necessary regulatory clearance (e.g., new 510(k) or PCCP documentation) is in hand.



### 2.2 Using flags within your value stream



Map flags to your existing lanes:



- **Development & Code Review**

  - Implement new SaMD functionality **behind a flag** (e.g., `NewRiskScoreV2`).

  - Treat the “flagged path” as normal medical device code: IEC 62304 class A/B/C classification, risk analysis, design, and tests still apply while the flag is OFF.[9][10]

  - This ensures the deployed but disabled code is traceable and verified before activation.



- **Testing & V&V**

  - You can:

    - Run **internal testing in production‑like environments with flags enabled only for test accounts/internal users.**

    - Use flags to run **side‑by‑side comparisons (shadow mode)** without exposing new outputs to clinicians/patients.

  - All V&V required by IEC 62304 and your PCCP **refers to “flag ON” behavior**, even if you haven’t turned it on for real users yet.



- **Reg/Quality Reviews & Release Readiness**

  At Release Readiness Review you now check two layers:

  1. **Code deployment**: Is it safe to deploy with flag OFF? (Usually yes, if there is no runtime impact and flag is locked down.)

  2. **Clinical activation via flag**:

     - Are all PCCP or submission conditions met?

     - Is risk analysis updated?

     - Is training/labeling updated if needed?

     - Is monitoring in place?



  Quality can sign off that:

  - “Deploy with flag OFF” is okay as part of normal maintenance.

  - “Flag ON” is only allowed **after** regulatory clearance (if required) and internal approval.



- **Post‑market Surveillance**

  - When the flag is turned ON, your monitoring plan (metrics, complaints, adverse events) must treat that as a **device configuration change**.

  - For PCCP‑covered changes, monitoring data then feeds back into your **Impact Assessment** and annual reporting.[5][4]



### 2.3 Governance you should add around flags



To make this defensible in audits:



- **Configuration management**:

  - Treat feature flag settings as **controlled configuration items** under IEC 62304 clause 8–configuration management.[9]

  - Keep:

    - Version history of flag states (when and who turned a flag on/off).

    - Mapping of **flag state ↔ device version ↔ intended user group**.

- **Access control**:

  - Only authorized roles (e.g., Product + Regulatory + Quality) can change flags for **regulated features**.

  - Implement a workflow (e.g., Jira issue → approval → change flag) rather than ad‑hoc toggling.

- **SOPs / SDP updates**:

  - In your **Software Development Plan**, explicitly state:

    - “We deploy code under feature flags and treat flag activation for safety‑related functions as the effective release of the device function.”

    - Reference how flags are controlled, logged, and tested.[9]

- **Risk management**:

  - Include in your risk file:

    - Hazards around mis‑configuration of flags (e.g., accidental activation).

    - Controls: access controls, change control, monitoring for unexpected behavior.



In short: feature flags are acceptable as long as they’re pulled into your **formal configuration and change control**, not just treated as a purely DevOps toy.



***



## 3. Combining PCCP and feature flags in practice



You can marry both concepts:



### 3.1 PCCP‑covered changes



For changes explicitly described in your **PCCP Description of Modifications**:[6][1][3]



- **Backlog**:

  - Tag the item as “PCCP” + reference which PCCP section applies.

- **Development**:

  - Implement the change behind a feature flag.

  - Follow the **Modification Protocol** from the PCCP (tests, acceptance criteria, monitoring plan).

- **Pre‑release**:

  - Complete verification and validation required by PCCP.

  - Quality/Reg reviews the evidence against PCCP commitments.

- **Deployment**:

  - Deploy code with flag OFF (safe).

- **Release (flag ON)**:

  - After internal approval (and any required documentation updates), flip the flag ON for users in scope.

  - Record this as a **PCCP‑executed change** for inclusion in periodic/annual reporting.[7][6]



### 3.2 Non‑PCCP, submission‑requiring changes



If a change is **outside PCCP** or triggers “When to submit a 510(k) for a software change” criteria:[11][12][13]



- You may still:

  - Implement and deploy behind flags.

  - Complete all V&V and DHF updates.

- But:

  - **Do not activate the flag** for clinical use until FDA (or other authority) clears/approves the submission.

  - Your flag control process must enforce this—e.g., Regulatory must sign off flag activation after clearance.



Using flags this way lets you:



- Keep your CI/CD velocity.

- Shorten “time from clearance to field availability” (because code is already deployed, just waiting on flag).

- Still maintain clear **regulatory control over when the medical function becomes live.**



***



## 4. Things to avoid / watch out for



- **Don’t hide clinically active functionality behind “test flags.”**

  Once real users can see/use it for medical decision‑making, it’s part of the regulated device, regardless of flag name.[14][8]



- **Don’t treat flags as a substitute for change control.**

  Toggling a flag that changes clinical behavior is itself a change to the device configuration and must be controlled, logged, and risk‑assessed.



- **Don’t let non‑regulated CI/CD practices leak into regulated paths.**

  E.g., “We dark‑launched this Class C function to 1% of users without going through the PCCP/submission path” is a red flag in an audit.



***



## 5. What you can do next in your process



For your specific setup:



1. **Add PCCP‑aware fields** to Jira Product Discovery / Jira:

   - `Reg Path: {None, PCCP, New Submission}`.

   - `Feature Flag Name` (for regulated features).

2. **Update your Software Development Plan**:

   - Document feature-flag governance and how it integrates with IEC 62304 configuration management and change control.[9]

   - Reference the PCCP’s Modification Protocol as being implemented via your existing Agile/TIR45 process.

3. **Define a “Flag Activation SOP”**:

   - Preconditions:

     - Verification/validation complete.

     - PCCP conditions or submission clearance satisfied (if applicable).

     - Risk and labeling updated.

   - Approvals:

     - Product + Regulatory + Quality sign‑off for safety‑related flags.

4. **Instrument logging and audit trails**:

   - Ensure you can answer in an audit: “On date X we activated flag Y for users Z; here is the evidence we had and the PCCP section or submission that covers it.”



## References

[1] U.S. Food and Drug Administration, “Predetermined Change Control Plans for Medical Devices,” https://www.fda.gov/regulatory-information/search-fda-guidance-documents/predetermined-change-control-plans-medical-devices (accessed Jan. 17, 2026).

[2] U.S. Food and Drug Administration, “Predetermined Change Control Plans for Medical Devices (PDF),” https://www.fda.gov/media/180978/download (accessed Jan. 17, 2026).

[3] Sushvin, “Understanding Predetermined Change Control Plans (PCCP) for medical devices,” https://www.sushvin.com/understanding-predetermined-change-control-plans-for-medical-devices.html (accessed Jan. 17, 2026).

[4] U.S. Food and Drug Administration, “Predetermined change control plans for machine learning-enabled medical devices: guiding principles,” https://www.fda.gov/medical-devices/software-medical-device-samd/predetermined-change-control-plans-machine-learning-enabled-medical-devices-guiding-principles (accessed Jan. 17, 2026).

[5] National Library of Medicine, “Article PMC12577744,” https://pmc.ncbi.nlm.nih.gov/articles/PMC12577744/ (accessed Jan. 17, 2026).

[6] Greenlight Guru, “Predetermined change control plan,” https://www.greenlight.guru/blog/predetermined-change-control-plan (accessed Jan. 17, 2026).

[7] Innolitics, “Draft FDA guidance: Predetermined Change Control Plans for Medical Devices,” https://innolitics.com/articles/draft-fda-guidance-predetermined-change-control-plans-for-medical-devices/ (accessed Jan. 17, 2026).

[8] U.S. Food and Drug Administration, “Device software functions including mobile medical applications,” https://www.fda.gov/medical-devices/digital-health-center-excellence/device-software-functions-including-mobile-medical-applications (accessed Jan. 17, 2026).

[9] Intuition Labs, “IEC 62304: Medical device software life cycle processes,” https://intuitionlabs.ai/articles/iec-62304-medical-device-software-life-cycle (accessed Jan. 17, 2026).

[10] Orangesoft, “What is IEC 62304 and why it matters in SaMD development,” https://orangesoft.co/blog/iec-62304-and-samd-development (accessed Jan. 17, 2026).

[11] Arnold & Porter, “When is a software change really a change that requires FDA review? When to submit a 510(k) for a software change to an existing device,” https://www.agg.com/news-insights/publications/when-is-a-software-change-really-a-change-that-requires-fda-review-when-to-submit-a-510k-for-a-software-change-to-an-existing-device-08-18-2016/ (accessed Jan. 17, 2026).

[12] U.S. Food and Drug Administration, “Guidance document download,” https://www.fda.gov/media/99785/download (accessed Jan. 17, 2026).

[13] RegDesk, “FDA: How to tell when a software change requires a new 510(k),” https://www.regdesk.co/blog/fda-how-to-tell-when-a-software-change-requires-a-new-510k/ (accessed Jan. 17, 2026).

[14] Food and Drug Law Institute, “Tech support: FDA’s evolving regulatory plan for drug- and device-enabling software,” https://www.fdli.org/2023/12/tech-support-fdas-evolving-regulatory-plan-for-drug-and-device-enabling-software/ (accessed Jan. 17, 2026).

[15] MedCrypt, “Understanding FDA’s draft guidance for Predetermined Change Control Plans (PCCPs) for medical devices,” https://www.medcrypt.com/blog/understanding-fdas-draft-guidance-for-predetermined-change-control-plans-pccps-for-medical-devices (accessed Jan. 17, 2026).

[16] Bill O’Leary, “Finding FDA authorized devices with Predetermined Change Control Plans,” https://www.boleary.com/blog/posts/202408-pccp/ (accessed Jan. 17, 2026).

[17] Gart Solutions, “Software as a Medical Device (SaMD): Key concepts and standards,” https://gartsolutions.com/software-as-a-medical-device/ (accessed Jan. 17, 2026).

[18] DZone, “Transforming continuous delivery: feature flags,” https://dzone.com/articles/transforming-continuous-delivery-with-feature-flags (accessed Jan. 17, 2026).

[19] Sidley Austin LLP, “Regulatory consideration for software hardware medical device,” https://www.sidley.com/en/insights/publications/2024/04/regulatory-consideration-for-software-hardware-medical-device (accessed Jan. 17, 2026).

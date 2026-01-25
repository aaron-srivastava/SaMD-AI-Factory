A Microsoft Agent Framework–centric “SaMD agent factory” lives in its own **process repo**, orchestrates work across multiple code repos, and includes AG‑UI, beads (tasks/memory), and MCP tools.[1][2][3][4][5][6][7]



## Top-level layout (process repo)



```text

samed-agent-factory/

  AGENTS.md

  agents/

  skills/

  workflows/

  beads/

  maf/

  ag-ui/

  mcp-servers/

  config/

  infra/

  README.md

```



- Central **process** lives here; individual code repos stay separate and keep their own AGENTS/Skills.[8][9][10][11][12]



## AGENTS and Skills (global roles, repo-agnostic)



```text

AGENTS.md

agents/

  cto.md

  architect.md

  qa.md

  devops.md

  docs.md

  clinical.md

  regulatory.md



skills/

  samd-risk/

    SKILL.md

    prompts/

    scripts/

  samd-verification/

  architecture/

  devops-pipelines/

  docs/

```



- `AGENTS.md` and `agents/*.md`: global role definitions (responsibilities, allowed skills, tools).[11][13][14]

- `skills/**`: reusable Agent Skills referenced by MAF agents and by Copilot/other coding agents.[15][16][17]



## SaMD workflows (MAF)



```text

workflows/

  SamdFeatureWorkflow.cs

  ReleaseReadinessWorkflow.cs

  IncidentInvestigationWorkflow.cs

  shared/

    SamdWorkflowMetadata.cs

    WorkflowStates.cs



config/

  repositories.yaml      # maps logical areas → Git repos

```



- Each `*Workflow.cs` is a MAF workflow encoding multi‑agent SaMD steps (risk, design, V&V, docs, regulatory).[3][6]

- `repositories.yaml` lists participating code repos and roles (used to route tasks/beads cross‑repo).[9][8]



## Beads (tasks & memory)



```text

beads/

  models/

    Bead.cs

    BeadThread.cs

  services/

    IBeadStore.cs

    BeadStoreEf.cs         # e.g., EF Core/Postgres

    BeadSearch.cs

  adapters/

    MafBeadAdapter.cs      # map workflow steps ↔ beads

  migrations/

    001_init_beads.sql

```



- **Bead** = atomic task/memory unit (e.g., specific risk analysis, V&V run).

- **BeadThread** = ordered chain of beads for a feature/release; gives longitudinal SaMD status memory.



## MAF agents, tools, and hosting



```text

maf/

  agents/

    CtoAgent.cs

    ArchitectAgent.cs

    QaAgent.cs

    DevOpsAgent.cs

    DocsAgent.cs

    ClinicalAgent.cs

    RegulatoryAgent.cs

  tools/

    SamdRiskTool.cs

    VerificationTool.cs

    TraceabilityTool.cs

    GitHubTool.cs

    JiraTool.cs

  workflows/

    SamdFeatureWorkflow.cs

    ReleaseReadinessWorkflow.cs

  hosting/

    ApiHost.cs           # ASP.NET/minimal API exposing workflows

    Program.cs

    appsettings.json

```



- Typed MAF agents implement roles and call tools + beads; workflows orchestrate them.[6][1][3]



## AG‑UI (SaMD dashboard & UX)



```text

ag-ui/

  src/

    components/

      SamdStatusDashboard.tsx

      WorkflowTimeline.tsx

      BeadBoard.tsx

      ApprovalsPanel.tsx

    pages/

      FeatureView.tsx

      ReleaseView.tsx

      IncidentView.tsx

    api/

      mafClient.ts         # talks to maf/ApiHost (and bead services)

    agui.config.ts         # AG-UI integration config

  public/

  package.json

  tsconfig.json

```



- AG‑UI renders multi‑repo SaMD status (by workflow, class, risk) and bead timelines; supports human approvals and reviews.[2][4][5][18][6]



## MCP servers (shared tools)



```text

mcp-servers/

  samd-mcp/

    mcp-server.toml

    src/

      SamdTool.cs

  github-mcp/

  jira-mcp/

  test-mcp/

  ci-mcp/

```



- MCP servers expose tools (risk catalog, traceability, GitHub/Jira/test/CI) used by MAF agents and by external agents like Copilot/Claude.[7][19][20][21][22]



## Infra (deployment)



```text

infra/

  terraform/

    main.tf

  k8s/

    maf-deployment.yaml

    ag-ui-deployment.yaml

    beads-db.yaml

```



This gives you a standalone **SaMD process spine** repo:



- Workflows as MAF code.

- Beads as the shared task/memory layer.

- AG‑UI as the main UI.

- MCP servers as tool adapters.

- Individual product repos keep their own `AGENTS.md`, skills, and Copilot agents, which the spine orchestrates across.



## References

[1] Microsoft, “agent-framework,” GitHub repository, https://github.com/microsoft/agent-framework (accessed Jan. 17, 2026).

[2] Microsoft Learn, “AG-UI integration with Agent Framework,” https://learn.microsoft.com/en-us/agent-framework/integrations/ag-ui/ (accessed Jan. 17, 2026).

[3] Microsoft Learn, “Introduction to Microsoft Agent Framework,” https://learn.microsoft.com/en-us/agent-framework/overview/agent-framework-overview (accessed Jan. 17, 2026).

[4] CopilotKit, “Build a frontend for your Microsoft Agent Framework agents with AG-UI,” https://www.copilotkit.ai/blog/build-a-frontend-for-your-microsoft-agent-framework-agents-with-ag-ui (accessed Jan. 17, 2026).

[5] DEV Community, “How Microsoft Agent Framework + AG-UI enable agentic UX (generative UI),” https://dev.to/copilotkit/how-microsoft-agent-framework-ag-ui-enable-agentic-ux-generative-ui-eci (accessed Jan. 17, 2026).

[6] Microsoft Learn, “DevUI overview,” https://learn.microsoft.com/en-us/agent-framework/user-guide/devui/ (accessed Jan. 17, 2026).

[7] Model Context Protocol, “Understanding MCP servers,” https://modelcontextprotocol.io/docs/learn/server-concepts (accessed Jan. 17, 2026).

[8] steveyegge, “beads: MULTI_REPO_AGENTS.md,” GitHub repository documentation, https://github.com/steveyegge/beads/blob/main/docs/MULTI_REPO_AGENTS.md (accessed Jan. 17, 2026).

[9] T. Soporan, “The spine pattern: Multi-repo context for AI-assisted development,” https://tsoporan.com/blog/spine-pattern-multi-repo-ai-development/ (accessed Jan. 17, 2026).

[10] agents.md, “AGENTS.md,” https://agents.md (accessed Jan. 17, 2026).

[11] GitHub, “How to write a great agents.md: Lessons from over 2,500 repositories,” https://github.blog/ai-and-ml/github-copilot/how-to-write-a-great-agents-md-lessons-from-over-2500-repositories/ (accessed Jan. 17, 2026).

[12] Builder.io, “Improve your AI code output with AGENTS.md (+ my best tips),” https://www.builder.io/blog/agents-md (accessed Jan. 17, 2026).

[13] vercel-labs, “agent-skills: AGENTS.md,” GitHub repository documentation, https://github.com/vercel-labs/agent-skills/blob/main/AGENTS.md (accessed Jan. 17, 2026).

[14] agentsmd, “AGENTS.md — a simple, open format for guiding coding agents,” https://github.com/agentsmd/agents.md (accessed Jan. 17, 2026).

[15] GitHub Docs, “About Agent Skills,” https://docs.github.com/copilot/concepts/agents/about-agent-skills (accessed Jan. 17, 2026).

[16] Visual Studio Code, “Use Agent Skills in VS Code,” https://code.visualstudio.com/docs/copilot/customization/agent-skills (accessed Jan. 17, 2026).

[17] GitHub, “GitHub Copilot now supports Agent Skills,” https://github.blog/changelog/2025-12-18-github-copilot-now-supports-agent-skills/ (accessed Jan. 17, 2026).

[18] Microsoft Learn, “Getting started with AG-UI,” https://learn.microsoft.com/en-us/agent-framework/integrations/ag-ui/getting-started (accessed Jan. 17, 2026).

[19] OpenAI, “Model context protocol (MCP),” https://openai.github.io/openai-agents-python/mcp/ (accessed Jan. 17, 2026).

[20] Strands Agents, “Model Context Protocol (MCP) tools,” https://strandsagents.com/latest/documentation/docs/user-guide/concepts/tools/mcp-tools/ (accessed Jan. 17, 2026).

[21] Google, “MCP tools (Agent Development Kit),” https://google.github.io/adk-docs/tools-custom/mcp-tools/ (accessed Jan. 17, 2026).

[22] Visual Studio Code, “Use MCP servers in VS Code,” https://code.visualstudio.com/docs/copilot/customization/mcp-servers (accessed Jan. 17, 2026).

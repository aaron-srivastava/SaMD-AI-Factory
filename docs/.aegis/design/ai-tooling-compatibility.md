# AI Tooling Compatibility (AGENTS, Skills, MCP)

This document compares how OpenCode, Codex CLI, Claude Code, and GitHub Copilot express three key “agent integration surfaces”:

- `AGENTS.md`: project instructions and role/subagent definitions
- `SKILLS.md`: sharable capabilities (“skills”) as reusable units
- `MCP.json`: MCP server declarations (tools agents can call)

The goal is twofold:

1. **Implementation guide**: help future AEGIS implementers map AEGIS concepts to each tool correctly.
2. **User guide**: help users adopt AEGIS while still using their preferred agent runtime.

## Goals

- Define tool-agnostic canonical files AEGIS can ship in a repo.
- Provide a compatibility matrix for the four runtimes.
- Describe AEGIS “adapters” that generate tool-specific config without duplicating content.
- Keep the system auditable: changes should be reviewable in git.

## Non-Goals

- Perfect feature parity between all agent runtimes.
- Replacing each tool’s native configuration model.
- Mandating one provider, model, or editor.

## Canonical AEGIS Files

### 1) `AGENTS.md` (canonical instructions + roles)

`AGENTS.md` is the most portable place to put:

- Repository overview and constraints
- How to build/test/lint
- Code conventions (formatting, naming, architecture rules)
- Review and “definition of done” expectations
- Role definitions (planner, implementer, reviewer, safety, etc.)

#### Frontmatter (AEGIS extension)

Some tools require YAML frontmatter to configure models/tools, while others treat `AGENTS.md` as plain Markdown. AEGIS therefore treats YAML frontmatter as **optional metadata**:

- If a runtime supports frontmatter, AEGIS can project it into that runtime’s agent config.
- If a runtime does not, it should ignore it (or AEGIS can export a no-frontmatter variant).

Recommended pattern:

```md
---
aegis:
  version: 1
  defaults:
    model: gpt-5
    tool_profile: standard
---

# Agent Instructions
...
```

### 2) `SKILLS.md` (capability index)

AEGIS uses `SKILLS.md` as a human-readable index of capabilities available in this workspace/repo, linking to the actual skill packages (recommended location: `.aegis/skills/<skill>/`).

Skill packages should be structured to be portable across runtimes:

```
.aegis/skills/<skill>/
  SKILL.md
  scripts/
  templates/
  references/
```

### 3) `MCP.json` (tool bus)

`MCP.json` declares MCP servers AEGIS-compatible agents may use. AEGIS treats this as the tool-agnostic “source of truth”, then exports to runtime-specific formats as needed.

Minimal example:

```json
{
  "version": 1,
  "servers": [
    {
      "name": "github",
      "command": "node",
      "args": ["path/to/server.js"],
      "env": {
        "GITHUB_TOKEN": "${env:GITHUB_TOKEN}"
      }
    }
  ]
}
```

## Compatibility Matrix

The table below is intentionally pragmatic: it highlights what AEGIS should rely on, and what should be generated per runtime.

| Feature | OpenCode | Codex CLI | Claude Code | GitHub Copilot |
| --- | --- | --- | --- | --- |
| Project-wide instructions | Tool-specific (often repo docs) [9] | Yes (`AGENTS.md` conventions) | Yes (`CLAUDE.md` conventions) | Yes (`AGENTS.md` conventions) |
| Role/subagent definitions | Tool-specific agent config [9] | Supported (tooling-dependent) | Yes (subagents) [6] | Yes (custom agents) [3] |
| YAML frontmatter for agent config | Tool-specific [9] | Tool-specific | Yes [6] | Yes [3] |
| Skill packaging | Yes (skills) [9] | Supported (tooling-dependent) | Yes (skills) [7] | Yes (agent skills) [4] |
| MCP server support | Tool-specific | Tool-specific | Yes (MCP clients supported) [2] | Yes (MCP in agent mode) [5] |
| Best AEGIS strategy | Generate wrappers from canonical content | Keep `AGENTS.md` canonical; optionally install skills | Generate `CLAUDE.md` + subagents from canonical content | Generate `.agent.md` + skills from canonical content |

## Tool-Specific Surfaces (What AEGIS Should Generate)

This section is the “reasoning guide” for implementers: keep AEGIS canonical files stable, and treat everything else as a projection layer.

### GitHub Copilot

- **Instructions**: keep canonical `AGENTS.md` and (optionally) slice role sections into thin wrappers.
- **Roles**: generate `.agent.md` role wrappers with YAML frontmatter pointing at the canonical instructions. [3]
- **Skills**: keep portable skill packages under `.aegis/skills/`, then export them into the layout expected by Copilot Agent Skills. [4]
- **MCP**: export `MCP.json` into whatever MCP config shape the runtime expects, and ensure secrets are resolved from environment variables. [5]

### Claude Code

- **Instructions**: generate/maintain a `CLAUDE.md` that summarizes canonical `AGENTS.md` expectations. [7]
- **Roles**: generate subagent definitions (YAML frontmatter + Markdown body) that reference canonical instructions. [6]
- **Skills**: keep portable skill packages under `.aegis/skills/` and install/sync into Claude’s skills mechanism. [7]
- **MCP**: treat `MCP.json` as canonical and generate runtime configuration; never commit tokens. [2]

### Codex CLI

- **Instructions**: canonical `AGENTS.md` remains the primary repo-level surface.
- **Skills**: use `.aegis/skills/` as the repo source of truth; optionally provide an install/sync command to copy skills into the local Codex skills directory.
- **MCP**: treat `MCP.json` as canonical and generate whatever local MCP client configuration the environment requires.

### OpenCode

- **Instructions / roles / skills**: treat `.opencode/` layouts as an import/export target, generated from canonical AEGIS content. [9]
- **MCP**: treat `MCP.json` as canonical and translate into runtime configuration as needed.

## AEGIS Adapter Strategy (How We Stay DRY)

AEGIS should treat canonical content as the source of truth and generate tool-specific “wrappers”:

1. **Canonical authoring**
   - Humans edit `AGENTS.md`, `SKILLS.md`, `MCP.json`, and `.aegis/skills/*`.
2. **Projection**
   - AEGIS generates per-runtime files:
     - Claude Code: `CLAUDE.md`, subagent definitions
     - Copilot: `.agent.md` role wrappers, agent-skill folders, MCP config
     - OpenCode/Codex: configuration/skill installation as supported by the environment
3. **Validation**
   - AEGIS verifies projections are up to date (diff-based) and warns on drift.

### Precedence and Safety

When combining instructions, AEGIS should apply a stable precedence order:

1. User-local settings (never committed)
2. Repo-root canonical files (`AGENTS.md`, `MCP.json`, `SKILLS.md`)
3. Scoped overrides (nested `AGENTS.md` in subfolders)
4. Generated/runtime wrappers (should be reproducible outputs)

Security requirements:

- Do not commit secrets; use environment variables or local secret stores.
- Prefer least-privilege tool profiles; only grant write tools to agents that need them.

## User Guidance (Pick Your Runtime)

- If you use **GitHub Copilot**: keep canonical `AGENTS.md` and generate `.agent.md` wrappers + agent skills from it.
- If you use **Claude Code**: keep canonical `AGENTS.md` and generate `CLAUDE.md` + subagents from it.
- If you use **Codex CLI**: use canonical `AGENTS.md` + optionally install `SKILLS.md` packages into the local Codex skills directory.
- If you use **OpenCode**: keep canonical content in the repo and generate or map into `.opencode/` style configuration where applicable.

## References

[1] agents.md, “AGENTS.md,” https://agents.md (accessed Jan. 18, 2026).

[2] Model Context Protocol, “Server concepts,” https://modelcontextprotocol.io/docs/learn/server-concepts (accessed Jan. 18, 2026).

[3] Visual Studio Code, “Custom agents,” https://code.visualstudio.com/docs/copilot/customization/custom-agents (accessed Jan. 18, 2026).

[4] GitHub Docs, “About agent skills,” https://docs.github.com/copilot/concepts/agents/about-agent-skills (accessed Jan. 18, 2026).

[5] GitHub Docs, “Enhance agent mode with MCP,” https://docs.github.com/en/copilot/tutorials/enhance-agent-mode-with-mcp (accessed Jan. 18, 2026).

[6] Anthropic, “Subagents,” https://code.claude.com/docs/en/sub-agents (accessed Jan. 18, 2026).

[7] Anthropic, “Skills,” https://code.claude.com/docs/en/skills (accessed Jan. 18, 2026).

[8] OpenAI, “Codex CLI,” https://developers.openai.com/codex/cli (accessed Jan. 18, 2026).

[9] mitkox, “ai-coding-factory,” GitHub repository, https://github.com/mitkox/ai-coding-factory (accessed Jan. 17, 2026).

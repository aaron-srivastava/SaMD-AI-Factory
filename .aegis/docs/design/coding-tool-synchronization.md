# Synchronizing Coding Tools

You can get pretty far toward “write once, run everywhere” by treating AGENTS.md as the single source of truth, then generating the platform‑specific glue for Copilot custom agents, Agent Skills, and Claude Code (CLAUDE.md, skills, subagents). The key is to separate shared *content* from *wrappers* and then standardize a few file locations and conventions. AGENTS.md was created for exactly this kind of cross‑tool reuse. [agents](https://agents.md)

## 1. Use AGENTS.md as the canonical spec

AGENTS.md is already an open, tool‑agnostic convention for “instructions for coding agents,” used by many IDE/agent ecosystems. Design it as your canonical source of: [infoq](https://www.infoq.com/news/2025/08/agents-md/)

- Project overview, build/test commands, code style, and review rules. [agents](https://agents.md)
- Per‑area or per‑service guidance via nested AGENTS.md files in subfolders (mirrors monorepo patterns). [infoq](https://www.infoq.com/news/2025/08/agents-md/)
- Any “role” guidance that will be reused across tools (planner, reviewer, security, migration, etc.).

Everything else (Copilot custom agent frontmatter, Claude subagent YAML, Skills manifests) should *read* and slice this content rather than redefining it.

## 2. Map AGENTS.md → Copilot custom agents + Skills

### Custom agents in VS Code

VS Code Copilot custom agents are `.agent.md` files with YAML frontmatter plus a body that acts as system instructions. [code.visualstudio](https://code.visualstudio.com/docs/copilot/customization/custom-agents)

Pattern:

- Put the shared instructions in AGENTS.md (or sectioned “roles” inside it).
- Create thin `.agent.md` wrappers that:
  - Reference those sections via Markdown links (so you don’t duplicate content).
  - Configure `tools`, `model`, `target`, and `handoffs` per role. [code.visualstudio](https://code.visualstudio.com/docs/copilot/customization/custom-agents)

Example `planner.agent.md` (workspace‑level):

```md
---
name: Planner
description: Generate an implementation plan for new features or refactors.
tools: ['fetch', 'githubRepo', 'search', 'usages']
model: Claude Sonnet 4
target: vscode
handoffs:
  - label: Start Implementation
    agent: implementer
    prompt: Implement the plan outlined above.
    send: false
---

# Planning instructions

> See the Planning section in [../AGENTS.md](../AGENTS.md).

Follow the project conventions described in AGENTS.md when proposing changes.
```

Here, AGENTS.md holds the real content; the agent file is just plumbing.

### Agent Skills for Copilot

Agent Skills are self‑contained folders (instructions + resources) that extend Copilot agents and work across VS Code, Copilot CLI, and the coding agent. [docs.github](https://docs.github.com/copilot/concepts/agents/about-agent-skills)

Pattern:

- Use AGENTS.md as the *source* for skill instructions.
- Each Skill folder includes:
  - A short instruction file derived from an AGENTS.md section.
  - Any scripts/resources it needs (e.g., a `run.sh` that calls tests or a linter). [code.visualstudio](https://code.visualstudio.com/docs/copilot/customization/agent-skills)
- Copilot agent mode + MCP then consume those Skills and MCP servers in a consistent way. [docs.github](https://docs.github.com/en/copilot/tutorials/enhance-agent-mode-with-mcp)

This lets you keep behavior definitions centralized while Copilot wiring stays thin.

## 3. Map AGENTS.md → Claude Code (CLAUDE.md, skills, subagents)

Claude’s customization surface is:

- `CLAUDE.md` for project‑wide behavior.
- **Skills**: rich capabilities with supporting files, loaded across Claude products. [alexop](https://alexop.dev/posts/claude-code-customization-guide-claudemd-skills-subagents/)
- **Subagents**: specialists with their own context window and tools. [code.claude](https://code.claude.com/docs/en/sub-agents)

### CLAUDE.md

Use AGENTS.md as the upstream source and generate/maintain a CLAUDE.md that summarizes the most important bits:

- High‑level project overview and constraints.
- Testing/build commands and “before you change code” steps.
- PR / review expectations. [code.claude](https://code.claude.com/docs/en/skills)

You can even use tools like `agentsmd` to auto‑generate CLAUDE.md from AGENTS.md, which people are already doing for other ecosystems. [news.ycombinator](https://news.ycombinator.com/item?id=44957443)

### Claude Agent Skills

Claude Agent Skills are an open standard that works across multiple AI agents (including GitHub Copilot) and bundle instructions plus optional scripts/resources. [code.visualstudio](https://code.visualstudio.com/docs/copilot/customization/agent-skills)

Pattern:

- Make each *capability* (e.g., “run SaMD checklist,” “security review,” “migration analysis”) a Skill folder whose instructions are cut from AGENTS.md.
- Let both Claude and Copilot discover/use these same Skills through their respective skill loaders. [code.claude](https://code.claude.com/docs/en/skills)

### Claude subagents

Claude Code subagents are YAML‑frontmatter + Markdown body, very close to `.agent.md` structurally: frontmatter sets metadata and tools, body is the system prompt. [code.claude](https://code.claude.com/docs/en/sub-agents)

Pattern:

- For every important role you model as a Copilot custom agent, define a matching Claude subagent file (e.g., `explorer.agent.md`, `reviewer.agent.md`). [alexop](https://alexop.dev/posts/claude-code-customization-guide-claudemd-skills-subagents/)
- Have the subagent body reference the same AGENTS.md sections, just like the Copilot `.agent.md`.
- Use `plan` mode or restricted tools for read‑only agents, and more permissive modes for implementers. [code.claude](https://code.claude.com/docs/en/sub-agents)

This gives you a 1‑1 mapping between “role” across VS Code Copilot and Claude Code, both driven by the same AGENTS.md content.

## 4. Use MCP + Skills as the shared integration layer

Because both Copilot agent mode and Claude support MCP and Skills, that’s your cross‑runtime substrate: [docs.github](https://docs.github.com/en/copilot/concepts/agents/coding-agent/mcp-and-coding-agent)

- Define MCP servers (GitHub, Jira, SaMD status, SBOM, etc.) once.
- Define Skills that wrap those servers or your own scripts and reference them from:
  - Copilot custom agents and Skills (`tools`, `mcp-servers` in `.agent.md`). [docs.github](https://docs.github.com/en/copilot/tutorials/enhance-agent-mode-with-mcp)
  - Claude subagents and Skills (`tools` or `skills` in the frontmatter). [reddit](https://www.reddit.com/r/ClaudeAI/comments/1obq6wq/understanding_claude_skills_vs_subagents_its_not/)

Now “what tools exist and how to use them” is shared; only the agent runtime changes.

## 5. Practical workflow to keep things DRY

Given what you’re building, a pragmatic flow looks like:

1. **Author and evolve AGENTS.md** as the canonical spec (and nested AGENTS.md for subprojects). [agents](https://agents.md)
2. **Autogenerate** or lightly maintain:
   - `CLAUDE.md` (project‑wide instructions).
   - Copilot `.agent.md` files (VS Code custom agents per role). [code.visualstudio](https://code.visualstudio.com/docs/copilot/customization/agent-skills)
   - Claude subagent files (same roles, per‑agent config). [alexop](https://alexop.dev/posts/claude-code-customization-guide-claudemd-skills-subagents/)
3. **Define Skills** (one per reusable capability) whose instructions and scripts are anchored in AGENTS.md sections; wire them into both Copilot and Claude. [github](https://github.blog/changelog/2025-12-18-github-copilot-now-supports-agent-skills/)
4. **Use MCP** as the shared tool bus across both ecosystems. [docs.github](https://docs.github.com/en/copilot/concepts/agents/coding-agent/mcp-and-coding-agent)

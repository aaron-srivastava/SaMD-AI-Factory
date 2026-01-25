# Development Environment (Dev Containers)

AEGIS standardizes the development environment using Dev Containers so contributors do not need to manually install and version-match tooling.

## Goals

- Provide a reproducible toolchain across macOS/Linux/Windows (via Docker).
- Minimize "works on my machine" drift for docs, scripts, and automation.
- Make onboarding predictable for humans and agents.
- Ensure every clone/instance of the project is exactly the same.

## Tooling Philosophy

AEGIS uses two primary interfaces:

### VS Code (Dashboard and Evidence)

VS Code is the preferred IDE for:
- **Evidence viewing**: Reviewing artifacts, test results, and compliance documentation
- **Dashboard experience**: Visualizing factory status, releases, and tasks
- **Reproducibility**: Every clone behaves identically through:
  - `.vscode/settings.json` - Workspace settings
  - `.vscode/extensions.json` - Extension recommendations
  - `.vscode/mcp.json` - MCP server configurations
  - `.devcontainer/` - Development container definitions

### tmux (CLI Interactions)

tmux is the preferred interface for:
- **AEGIS CLI interactions**: Running `aegis` commands
- **Agent monitoring**: Watching agent activity and logs
- **Multi-pane workflows**: Parallel visibility into different aspects

Recommended tmux layout:
```
┌────────────────────────┬────────────────────────┐
│   AEGIS CLI            │   Agent Logs           │
│   $ aegis status       │   $ tail -f aegis.log  │
│   $ aegis run          │                        │
│                        │                        │
├────────────────────────┼────────────────────────┤
│   Product Workspace    │   Task Output          │
│   (git, code review)   │   (test results, etc.) │
│                        │                        │
└────────────────────────┴────────────────────────┘
```

## What This Repository Will Contain

- A `.devcontainer/` folder that defines:
  - Base image (or Dockerfile)
  - Required tools (language runtimes, CLIs, linters, formatters)
  - Workspace settings and recommended extensions (editor-optional)

## How To Use

Typical workflows (tooling-dependent):

- VS Code: open the repo and “Reopen in Container”.
- Dev Containers CLI: build and start the container, then develop inside it.

## Tooling Expectations

- The devcontainer should include the repository’s “quality gate” toolchain so checks can run consistently.
- Repository scripts should assume they run inside the devcontainer unless explicitly documented otherwise.

## Non-Goals

- Replacing CI/CD. The devcontainer is for local parity and onboarding, not deployment.
- Enforcing a single editor.

## Related Documents

- [Technical Architecture](technical-architecture.md) - Development container configuration
- [Implementation Roadmap](implementation-roadmap.md) - Devcontainer setup in Phase 1
- [AEGIS Directory](aegis-directory.md) - `.aegis/` structure for agent assets
- [Factory Initialization Example](../examples/example-factory-init.md) - Environment setup

## References

[1] Development Containers, "Development Containers," https://containers.dev/ (accessed Jan. 17, 2026).

[2] Visual Studio Code, "Developing inside a Container," https://code.visualstudio.com/docs/devcontainers/containers (accessed Jan. 17, 2026).

[3] tmux, "tmux - terminal multiplexer," https://github.com/tmux/tmux (accessed Jan. 17, 2026).

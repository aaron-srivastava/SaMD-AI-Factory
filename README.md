# AEGIS <!-- omit in toc -->

**Automated Engineering & Governance for Intelligent SaMD**

This is a business-oriented multi-agent orchestration tool that works alongside existing Quality Systems and Product Development Lifecycles. It is a framework (not an opinionated implementation) that models real-world teams and enables different skills and tools to be incorporated into the development of Software as a Medical Device (SaMD).

## Key Features

- **IEC 62304 Compliance**: Workflows mapped directly to IEC 62304 lifecycle phases with compliance gates
- **TIR45 Deployment/Release Distinction**: Feature flags separate deployed code from released features
- **Skills-Based Architecture**: All external integrations (git, CI/CD, deployment, observability, QMS, etc.) are pluggable skills allocated by the CTO
- **Multi-Agent Orchestration**: Infrastructure agents (CTO, Supervisor, Observer) coordinate specialized Technician agents
- **Audit-First Design**: All decisions and artifacts are versioned in git and traceable

Repository:

- [Terms and Definitions](#terms-and-definitions)
- [Architecture](#architecture)
- [Core Concepts](#core-concepts)
- [Features](#features)
- [Installation](#installation)
- [Quick Start Guide](#quick-start-guide)
  - [Getting Started](#getting-started)
- [Common Workflows](#common-workflows)
  - [Do It Workflow](#do-it-workflow)

## Terms and Definitions

| Term | Definition |
| ---- | --------- |
| SaMD | Software as a Medical Device |

## Architecture

```mermaid
```

## Core Concepts

## Features

- **Dev Containers**: standardize the toolchain via `.devcontainer/` so contributors and agents run with consistent dependencies. See `docs/.aegis/design/development-environment.md`.
- **`.aegis/` tooling**: keep skills, agents, templates, and utilities in `.aegis/` for discoverability and reviewability. See `docs/.aegis/design/aegis-directory.md`.
- **Upstream inspirations**: adapt ideas from `mitkox/ai-coding-factory`, `steveyegge/gastown`, and `obra/superpowers`. See `docs/.aegis/design/upstream-inspirations.md`.

## Installation

## Quick Start Guide

### Getting Started

## Common Workflows

### Do It Workflow

The recommended pattern:

1. **Tell the CTO** - Describe what you want
2. **CTO analyzes** - Breaks down into tasks
3. **Release creation** - CTO creates a release with tasks
4. **Agent spawning** - CTO spawns appropriate agents
5. **Work distribution** - Tasks are assigned to agents via triggers
6. **Progress monitoring** - Track through release status
7. **Completion** - CTO summarizes results

# References

Couldn't have built this without referencing the following:

- [1] Development Containers, “Development Containers,” https://containers.dev/ (accessed Jan. 17, 2026).
- [2] mitkox, “ai-coding-factory,” GitHub repository, https://github.com/mitkox/ai-coding-factory (accessed Jan. 17, 2026).
- [3] obra, “superpowers,” GitHub repository, https://github.com/obra/superpowers (accessed Jan. 17, 2026).
- [4] steveyegge, “gastown,” GitHub repository, https://github.com/steveyegge/gastown (accessed Jan. 17, 2026).
- [5] Visual Studio Code, “Developing inside a Container,” https://code.visualstudio.com/docs/devcontainers/containers (accessed Jan. 17, 2026).

# Example: Factory Initialization

This document provides a step-by-step walkthrough of initializing an AEGIS Factory and registering products.

## Prerequisites

Before initializing a Factory, ensure:

- AEGIS CLI is installed and in PATH
- Git is installed and configured
- LLM provider credentials are available (API key in environment)

## Step 1: Create Factory Directory

```bash
# Create the factory root directory
mkdir -p ~/aegis
cd ~/aegis
```

## Step 2: Initialize Factory

```bash
# Initialize AEGIS in the current directory
aegis init

# Expected output:
# Initializing AEGIS Factory...
# Created: .aegis/
# Created: .aegis/config.yaml
# Created: .aegis/agents/
# Created: .aegis/skills/
# Created: .aegis/policies/
# Created: .aegis/protocols/
# Created: state/
# Created: logs/
#
# Factory initialized successfully!
# Next steps:
#   1. Configure AI provider: aegis ai link <provider>
#   2. Add a product: aegis project add <name> <path>
```

## Step 3: Configure AI Provider

```bash
# Link Claude as the AI provider
aegis ai link claude

# Expected output:
# Configuring AI provider: claude
# Enter API key (or set ANTHROPIC_API_KEY env var):
# [API key entered or detected from environment]
#
# Configuration saved to .aegis/config.yaml
# Secrets stored securely (not in git)
#
# AI provider configured successfully!
# Run 'aegis ai status' to verify.
```

```bash
# Verify AI configuration
aegis ai status

# Expected output:
# AI Provider Status
# ──────────────────
# Provider: claude
# Model: claude-sonnet-4-20250514
# Status: Connected
# Last check: 2024-03-15T10:00:00Z
```

## Step 4: Review Factory Structure

After initialization, the factory structure looks like:

```
~/aegis/
├── .aegis/
│   ├── config.yaml              # Factory configuration
│   ├── agents/
│   │   ├── infrastructure/
│   │   │   ├── cto-agent.md
│   │   │   ├── supervisor-agent.md
│   │   │   ├── observer-agent.md
│   │   │   └── integrator-agent.md
│   │   ├── phase/
│   │   │   ├── ideation-agent.md
│   │   │   ├── prototype-agent.md
│   │   │   ├── poc-agent.md
│   │   │   ├── pilot-agent.md
│   │   │   └── product-agent.md
│   │   └── technicians/
│   │       ├── architect-agent.md
│   │       ├── developer-agent.md
│   │       ├── tester-agent.md
│   │       ├── risk-agent.md
│   │       ├── regulatory-agent.md
│   │       ├── documentation-agent.md
│   │       ├── configuration-agent.md
│   │       └── release-agent.md
│   ├── skills/
│   │   ├── samd-architecture.md
│   │   ├── samd-risk-analysis.md
│   │   ├── samd-verification.md
│   │   ├── samd-traceability.md
│   │   ├── code-review.md
│   │   └── test-generation.md
│   ├── policies/
│   │   ├── IEC62304_COMPLIANCE.md
│   │   └── DEFINITION_OF_DONE.md
│   └── protocols/
│       ├── iec62304-class-a.toml
│       ├── iec62304-class-b.toml
│       └── iec62304-class-c.toml
├── products/                    # (empty, products added next)
├── state/
│   ├── tasks.db                 # (empty database)
│   └── releases.db              # (empty database)
└── logs/
    └── aegis.log                # (log file)
```

## Step 5: Add First Product

```bash
# Register an existing repository
aegis project add cardiac-monitor ~/repos/cardiac-monitor-sw

# Expected output:
# Adding product: cardiac-monitor
# Repository: ~/repos/cardiac-monitor-sw
#
# Analyzing repository...
# Creating product configuration...
#
# Product configuration needed:
#   Safety Class: [A/B/C]? B
#   Protocol: [iec62304-class-a/iec62304-class-b/iec62304-class-c]? iec62304-class-b
#
# Created: products/cardiac-monitor -> ~/repos/cardiac-monitor-sw (symlink)
# Created: ~/repos/cardiac-monitor-sw/.aegis/config.yaml
#
# Product 'cardiac-monitor' added successfully!
```

Alternatively, clone and register in one step:

```bash
# Clone and register a new repository
aegis project add imaging-analysis git@github.com:acme/imaging-analysis-sw.git

# Expected output:
# Adding product: imaging-analysis
# Cloning repository...
# Cloned to: ~/aegis/products/imaging-analysis
#
# Product configuration needed:
#   Safety Class: [A/B/C]? C
#   Protocol: [iec62304-class-a/iec62304-class-b/iec62304-class-c]? iec62304-class-c
#
# Created: products/imaging-analysis/.aegis/config.yaml
#
# Product 'imaging-analysis' added successfully!
```

## Step 6: Verify Products

```bash
# List registered products
aegis project list

# Expected output:
# AEGIS Products
# ──────────────────────────────────────────────────────
# NAME              CLASS   PROTOCOL              STATUS
# ──────────────────────────────────────────────────────
# cardiac-monitor   B       iec62304-class-b      active
# imaging-analysis  C       iec62304-class-c      active
# ──────────────────────────────────────────────────────
# Total: 2 products
```

```bash
# Show details for a specific product
aegis project show cardiac-monitor

# Expected output:
# Product: cardiac-monitor
# ──────────────────────────────────────────────────────
# Path:         ~/repos/cardiac-monitor-sw
# Safety Class: B
# Protocol:     iec62304-class-b
# Status:       active
#
# Releases:
#   (none)
#
# Active Technicians:
#   (none)
#
# Recent Activity:
#   2024-03-15 10:30 - Product registered
```

## Step 7: View Factory Status

```bash
# Check overall factory status
aegis status

# Expected output:
# AEGIS Factory Status
# ══════════════════════════════════════════════════════
#
# Factory: ~/aegis
# AI Provider: claude (connected)
#
# Products (2)
# ──────────────────────────────────────────────────────
# cardiac-monitor     Class B    No active releases
# imaging-analysis    Class C    No active releases
#
# Infrastructure Agents
# ──────────────────────────────────────────────────────
# CTO          idle
# Supervisor   running (last patrol: 30s ago)
#
# Recent Events
# ──────────────────────────────────────────────────────
# 10:30 - Product 'cardiac-monitor' registered
# 10:35 - Product 'imaging-analysis' registered
# 10:36 - Supervisor patrol completed
#
# Next steps:
#   - Start work: aegis start "description"
#   - Plan interactively: aegis plan
```

## Step 8: Start First Release

```bash
# Start work on a new feature
aegis start "Add patient data export feature" --product cardiac-monitor

# Expected output:
# Creating release for: cardiac-monitor
#
# Analyzing feature request...
# Determined safety class: B (inherits from product)
# Selected protocol: iec62304-class-b
#
# Decomposing work into tasks...
# Created: REL-2024-001 "Add patient data export feature"
#
# Tasks created:
#   Requirements (2 tasks)
#   - aegis-a1b2c: Define requirements
#   - aegis-d3e4f: Hazard analysis
#
#   Architecture (2 tasks)
#   - aegis-g5h6i: Design architecture
#   - aegis-j7k8l: SOUP evaluation
#
#   ... (more tasks)
#
# Release REL-2024-001 created with 15 tasks
#
# To execute: aegis run
# To view: aegis release show REL-2024-001
```

## Generated Configuration Files

### Factory Configuration

```yaml
# .aegis/config.yaml
factory:
  name: "AEGIS Factory"
  version: "1.0.0"
  created_at: "2024-03-15T10:00:00Z"

defaults:
  safety_class: "B"
  protocol: "iec62304-class-b"

ai:
  provider: "claude"
  model: "claude-sonnet-4-20250514"

storage:
  type: "sqlite+git"
  tasks_db: "./state/tasks.db"
  releases_db: "./state/releases.db"

logging:
  level: "info"
  path: "./logs/aegis.log"
```

### Product Configuration

```yaml
# products/cardiac-monitor/.aegis/config.yaml
# (or ~/repos/cardiac-monitor-sw/.aegis/config.yaml)

product:
  name: "Cardiac Monitor Software"
  id: "cardiac-monitor"
  safety_class: "B"
  protocol: "iec62304-class-b"

# Product-specific overrides
settings:
  min_test_coverage: 85  # Override factory default of 80
  require_architect_review: true
```

## Troubleshooting

### Issue: "Factory already initialized"

```bash
aegis init
# Error: Factory already initialized at ~/aegis
# Use 'aegis init --force' to reinitialize (WARNING: destructive)
```

**Solution:** Either use a different directory or use `--force` (caution: destroys existing state).

### Issue: "AI provider not configured"

```bash
aegis start "Feature"
# Error: AI provider not configured
# Run 'aegis ai link <provider>' first
```

**Solution:** Configure an AI provider before starting work.

### Issue: "Product repository not found"

```bash
aegis project add myproduct /nonexistent/path
# Error: Repository not found at /nonexistent/path
```

**Solution:** Verify the path exists and contains a git repository.

## Related Documentation

- [Factory Concept](../.aegis/docs/concepts/Factory.md) - Factory architecture
- [Quick Reference](../quick-reference.md) - CLI command cheat sheet
- [Protocol Example](example-protocol-class-b.toml) - Protocol format
- [Release Example](example-release-structure.md) - Release structure

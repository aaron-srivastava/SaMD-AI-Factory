# Skills & External Integrations

AEGIS treats external systems as **pluggable skills** rather than hardcoded dependencies. This allows teams to bring their own tools while the framework facilitates the regulated development process.

## Core Principle

> External systems (source control, CI/CD, deployment, observability, feature flags, QMS, etc.) are **skills** that can be configured per Factory. The CTO's responsibility is ensuring each Phase Agent has the skills it needs.

## Skill Categories

### Integration Skills

Connect AEGIS to external systems. Examples:

| Skill Type | Examples |
| --- | --- |
| Source Control | GitHub, GitLab, Gitea, Bitbucket |
| CI/CD | GitHub Actions, Jenkins, GitLab CI, CircleCI |
| Deployment | AWS, Kubernetes, Azure, Heroku |
| Feature Flags | PostHog, LaunchDarkly, Unleash, custom |
| Observability | Datadog, New Relic, Prometheus, custom |
| Document Storage | S3, GCS, Azure Blob, SharePoint |
| QMS | Greenlight Guru, MasterControl, custom API |
| Ticket Tracking | Jira, GitHub Issues, Linear, Azure DevOps |

Teams configure which providers they use. AEGIS doesn't dictate tooling.

### Domain Skills (Technician Templates)

Domain skills encode knowledge and methodologies for Technicians. AEGIS provides **template skills** that teams can use as-is or customize.

| Technician | Template Skills |
| --- | --- |
| ArchitectTechnician | `samd-architecture`, `samd-soup-analysis` |
| DeveloperTechnician | `samd-implementation`, `code-review` |
| TesterTechnician | `samd-verification`, `test-generation` |
| RiskTechnician | `samd-risk-analysis`, `iso14971-methods` |
| RegulatoryTechnician | `iec62304-compliance`, `regulatory-strategy` |
| DocumentationTechnician | `samd-dhf-generation`, `samd-traceability` |
| ConfigurationTechnician | `configuration-management`, `baseline-control` |
| ReleaseTechnician | `release-packaging`, `deployment-validation` |

#### Sync vs Copy Model

Teams have two options for domain skills:

**Copy Once** (`aegis skills copy`)

- Copies templates to product's `.aegis/skills/`
- Team owns and customizes freely
- No automatic updates from AEGIS

**Keep Synced** (`aegis skills sync`)

- References templates from AEGIS installation
- Automatically gets updates when AEGIS is updated
- Can override specific skills locally if needed

```bash
# Copy all domain skills to product (fork them)
aegis skills copy --all

# Copy specific skill
aegis skills copy samd-risk-analysis

# Keep skills synced from AEGIS templates
aegis skills sync --all

# Check sync status
aegis skills status

# Override a synced skill locally
aegis skills override samd-architecture
```

#### Skill Precedence

When a Technician needs a skill:

1. Product-local skill (`.aegis/skills/`) — highest priority
2. Factory-level skill (`~/aegis/.aegis/skills/`)
3. AEGIS template skill (if synced) — lowest priority

This allows teams to start with sensible defaults and customize as needed.

## CTO Responsibility

The CTO ensures Phase Agents have required skills before work begins:

1. Analyze the release request
2. Determine which skills are needed (based on Protocol and safety class)
3. Verify external systems are available
4. If unavailable → escalate to human to configure

This is **facilitation**, not prescription. The CTO doesn't dictate which tools—teams configure that in their Factory.

## Deployment vs Released (TIR45)

Feature flags enable separation of **deployed** (code in production) from **released** (users can access):

```text
DEPLOYED → Code runs, feature flag OFF → users can't access
RELEASED → Feature flag ON → users can access
```

This aligns with FDA TIR45 guidance and enables:

- Gradual rollout with monitoring
- Rapid rollback without redeployment
- Clear audit trail of when features became available

The `integration-feature-flags` skill is **optional**—teams without feature flag infrastructure can use direct release.

## Configuration

Skills are configured in `.aegis/config.yaml`:

```yaml
integrations:
  git:
    provider: github  # or gitlab, gitea, etc.
    # ... provider-specific config

  feature_flags:
    provider: posthog  # or launchdarkly, unleash, none
    # ... provider-specific config
```

## Summary

- External systems = pluggable skills
- CTO ensures agents have what they need
- Teams choose their own tools
- Feature flags optional but recommended for TIR45 compliance
- Framework facilitates, doesn't dictate

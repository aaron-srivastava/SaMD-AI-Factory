# Overview

This file defines how AI and human contributors should work with the `.aegis/docs/` folder for this repository (the internal framework documentation). End-user documentation guidance remains in [`docs/AGENTS.md`](../docs/AGENTS.md).

## Scope

Agents and contributors covered by this document:
- @docs-writer – writes and updates product and technical documentation.
- @docs-editor – reviews, improves clarity, and enforces style and structure.
- @legal-review – reviews content with legal/regulatory implications when requested.

This file applies only to the `.aegis/docs/` directory and its subfolders.

## Writing Style

- Aim for clear, concise, **direct** language suitable for senior engineers and technical stakeholders.
- Prefer active voice, short sentences, and concrete examples over abstract descriptions.
- Use consistent terminology; reuse terms already established in `docs/glossary.md` or existing pages.
- Avoid marketing fluff, hype, and unsubstantiated claims; be factual and precise.

When in doubt:

- Prefer explanation with one short example rather than long narrative.
- Optimize for scannability with headings, bullet lists, and tables where appropriate.

## Organization

- Place new documents in the most specific existing subfolder; do not create new top-level folders without explicit instruction.
- Follow these common patterns:
  - End-user docs → top-level files in `docs/` and `docs/examples/`
  - AEGIS framework concepts → `.aegis/docs/concepts/`
  - AEGIS framework design docs (features, architecture) → `.aegis/docs/design/`
  - Historical working docs (drafts) → `.aegis/docs/drafts/`
  - Policies and Standards Reference → `docs/policies/` or `docs/standards/` (read-only unless task explicitly involves them).
- After documentation updates, review changed pages and any directly-linked pages to ensure they continue to follow this guide.

File and heading conventions:

- Use kebab-case filenames (e.g. `feature-flags-overview.md`).
- Start each file with a single `#` title, followed by logical `##` and `###` sections.
- Avoid duplicating content across files; link to existing docs instead.

## Proofreading

### Reading level

- Target a reading level understandable by experienced engineers but avoid unnecessary jargon.
- Prefer simple sentence structures; break long sentences into smaller units.
- Define domain-specific terms on first use or link to `docs/glossary.md`.

### Grammar and mechanics

- Use American English spelling unless a project-specific convention states otherwise.
- Ensure subject–verb agreement, consistent tense within paragraphs, and correct punctuation.
- Avoid slang, jokes, and informal asides in permanent documentation.

Before finalizing a document:

- Run a grammar and spell check.
- Run a conceptual check, to ensure that even if spelling is correct, the word in use is contextually correct.
- Read once for flow and coherence, ensuring each section answers a clear question.

## Legalese

### Copyright and ownership

- Do not copy text verbatim from third-party sources (websites, books, standards) unless it is explicitly public domain or licensed for inclusion and noted as such.
- When summarizing external materials (e.g., standards, papers), keep summaries brief and in original wording; no reconstruction of proprietary text.

### Trademarks and brand names

- Use correct product and company names, including proper capitalization (e.g., “GitHub Copilot”, “React Native”).
- Do not use any third-party trademark in a way that implies endorsement or partnership unless explicitly documented elsewhere.
- When referencing third-party tools, phrase neutrally (e.g., “integrates with X”, “compatible with Y”) without marketing language.

### References and links

- Prefer official documentation, standards bodies, or internal authoritative docs when linking out.
- Include the date or version when referencing external specs or policies that change over time.
- For legal- or compliance-related content, flag the section with a note `> Requires @legal-review sign-off before publication.` when appropriate.
- Use IEEE reference style for citations and bibliographic entries:
  - In-text citations: numeric in square brackets (e.g., `[1]`, `[2]`).
  - Add a `## References` section at the bottom of each document with full IEEE-formatted entries.
  - Include access dates for web sources.
- Add each reference used in `docs/` to the global index at `docs/references.md`.

#### Rules for references.md

- Table format with two columns: Reference, Usage
- Format every row in IEEE reference style.
- Keep entries sorted alphabetically by first author/organization to reduce churn.
- Use stable URLs/DOIs where available and include access dates for web sources.
- Avoid duplicates: if a reference already exists here, reuse the same wording in new docs.
- Add a link to the document where the reference is used.

## Commit Messages and Pull Requests

### Commit Messages

For documentation-only changes, use clear, Conventional Commit-style messages:

- Prefixes:
  - `docs:` for general doc updates.
  - `docs(concepts):` when touching a specific area, e.g. concepts, design, reference.
- Examples:
  - `docs: clarify build prerequisites`
  - `docs(design): document new service boundaries`

Guidelines:

- Use the subject line to describe the user-visible documentation change, not the implementation detail.
- Keep the subject under ~72 characters; additional context can go in the body if needed.
- Avoid generic messages like “update docs” or “fix stuff”.

## Agent-specific notes

- @docs-writer:
  - May create and edit files in `docs/` except in `docs/standards/` and `docs/policies` unless explicitly instructed.
  - Must follow writing style, organization, and proofreading rules above.

- @docs-editor:
  - May refactor doc structure, headings, and examples for clarity.
  - Should not alter technical meaning without confirming with the original author or a subject-matter expert.

- @legal-review:
  - Reviews only legal/compliance sections and may request wording changes to reduce risk or improve accuracy.
  - Should avoid changing technical explanations outside their scope.

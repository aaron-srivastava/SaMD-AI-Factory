# Documentation Templates and Export

AEGIS will standardize documentation authoring and packaging by:

- Reusing proven documentation templates (Innolitics RDM).
- Supporting Markdown-first authoring with export to Word (`.docx`) when required.

## Template Source: Innolitics RDM

AEGIS will use the documentation templates from `innolitics/rdm` as inspiration for regulated documentation deliverables.

### How We Use It

- Treat `innolitics/rdm` as an upstream reference for what documents exist and which sections they should cover.
- Author AEGIS templates from scratch under `.aegis/templates/` (original wording, examples, and guidance).
- Keep templates reviewable and versioned alongside the repo.

### Licensing and Attribution

RDM is MIT-licensed, which is permissive but still requires preserving the copyright and permission notice in copies or substantial portions of the software. Rewording alone does not necessarily change whether something is a derivative work.

To keep compliance simple and avoid ambiguity:

- Prefer writing original templates without copying text verbatim from RDM.
- If we ever vendor/copy any template text from RDM (even partially), include the required license notice and attribution in this repository.

If we vendor/copy templates into this repository, we must:

- Preserve upstream licensing terms and attribution.
- Avoid copying content that is not clearly licensed for reuse.

## Export: Markdown → DOCX

Some submissions and internal processes require Word documents. AEGIS will support Markdown-first authoring and provide a conversion step to `.docx`.

### Skill Source: Anthropic Skills (docx)

AEGIS intends to incorporate `anthropics/skills`, specifically the `docx` skill, to help automate Markdown → Word document conversion as part of documentation workflows.

### Where This Lives

- Automation hooks (CLI subcommands, scripts) should live in `.aegis/utilities/`.
- Templates and export configs should live in `.aegis/templates/`.
- Source-of-truth documents remain Markdown under `docs/` (or in product repos); `.docx` outputs are generated artifacts.

### CLI Surface (Proposed)

- `aegis template init <template> --out <path>`
- `aegis export docx <input.md> --out <output.docx>`

## Related Documents

- [AEGIS CLI](aegis-cli.md) - CLI command design including template and export commands
- [AEGIS Directory](aegis-directory.md) - `.aegis/templates/` structure
- [Upstream Inspirations](upstream-inspirations.md) - RDM and Skills attribution
- [Examples](../examples/) - Sample templates and configurations

## References

[1] innolitics, “rdm,” GitHub repository, https://github.com/innolitics/rdm (accessed Jan. 17, 2026).

[2] Anthropic, “skills,” GitHub repository, https://github.com/anthropics/skills (accessed Jan. 17, 2026).

# Standards ingest

This folder holds source standards (PDF) plus derived Markdown and YAML.

## Layout

- `docs/standards/raw/` - source PDFs (licensed copies)
- `docs/standards/converted/` - Docling outputs (Markdown, YAML, images)
- `docs/standards/interpretations/` - internal mappings/interpretations
- `docs/standards/scripts/` - conversion script

## Convert a PDF

Recommended workflow:

1) Drop the PDF in `docs/standards/raw/`.
2) Run the converter (PowerShell, Docling):

```pwsh
pwsh docs/standards/scripts/convert_pdf.ps1 -Pdf docs/standards/raw/iec-62304.pdf
```

Outputs:

- `docs/standards/converted/iec-62304/iec-62304.md`
- `docs/standards/converted/iec-62304/iec-62304.yaml`
- `docs/standards/converted/iec-62304/` (images when `--image-export-mode referenced`)

## Dependencies

The converter requires the Docling CLI in PATH (local-only by default).

Notes:

- Scanned PDFs require OCR. Use `-UseOcr` to enable OCR when needed.
- Tables are extracted with `--table-mode accurate` by default.
- Images are exported as referenced files by default. Use `-ImageExportMode embedded` if you prefer base64 in Markdown.
- Docling runs locally unless `--enable-remote-services` is explicitly set.

### Script options

- `-OutDir` (default: `docs/standards/converted`)
- `-Slug` (defaults to the PDF filename without extension)
- `-ImageExportMode` (`placeholder`, `embedded`, `referenced`)
- `-TableMode` (`fast`, `accurate`)
- `-UseOcr` (enables OCR)

## YAML structure

Docling emits a structured YAML document model that preserves hierarchy. If we need a custom
schema for clause mapping later, we can add a Go post-processor on top of Docling's YAML output.

## Copyright and licensing

Only store standards you are licensed to keep in this repository. If you cannot
commit the PDF, store it locally and run the converter against that local copy.

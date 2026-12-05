# Report templates

Templates live here as files, not in the binary. A **brand pack** is a directory
containing three things:

```
report/brand/<pack>/
  brand.json          the pack: id, which files, optional logo
  reference.docx      Word styles, fonts, colours, headers, footers
  layout.md.tmpl      the document's structure, rendered from the report model
```

`brand.json`:

```json
{
  "id": "standard",
  "reference-doc": "reference.docx",
  "layout": "layout.md.tmpl",
  "logo": "",
  "footer": "…"
}
```

Paths resolve relative to the pack, so a pack directory is self-contained and can
be copied to start a client's.

## Adding a client

1. Copy `standard/` to `brand/<client>/`.
2. Edit `brand.json` — change `id`, add `logo` (a PNG the raster converter can
   read), adjust `footer`.
3. Open `reference.docx` in Word and set the firm's or client's styles: fonts,
   heading colours, table style, header and footer (with the logo if it belongs
   there rather than on the cover).
4. Render with that pack:

   ```bash
   oscal-cli report --ar ar.json --format docx \
     --brand report/brand/<client>/brand.json --out report.docx
   ```

No code change and no rebuild: the pack is data.

## Editing the layout

`layout.md.tmpl` is a Go text/template over the model:

| Value | Meaning |
|---|---|
| `{{.Report.Title}}` | report title |
| `{{.Report.Client}}`, `{{.Report.System}}`, `{{.Report.Marking}}` | engagement identity |
| `{{.Report.Summary.Scope}}` … | counts |
| `{{range .Report.Exceptions}}` | exceptions the assessor recorded as not satisfied |
| `{{range .Report.Appendix}}` | the whole scope |
| `{{.Report.Provenance.Generator}}`, `{{.Brand.ID}}` | provenance |
| `{{.Report.Notice}}` | the fixed disclaimer — keep it |
| `{{md .Text}}`, `{{join .Evidence}}` | table-cell safe text |

A layout may reorder, summarise or omit sections, but it may not add a claim:
the notice is the only place in the document where an opinion is expressed, and
`internal/report`'s tests forbid assertion language anywhere else.

## Rendering requirements

DOCX rendering uses **pandoc** (a runtime dependency, never vendored;
`oscal-cli report --doctor` reports whether it is present). Output is
deterministic: the renderer sets `SOURCE_DATE_EPOCH`, and a test renders twice
and compares bytes.

PDF is the next slice and will use the same pack, with an engine of its own.

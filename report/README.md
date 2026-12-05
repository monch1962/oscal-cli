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
  "logo": ""
}
```

Paths resolve relative to the pack, so a pack directory is self-contained and can
be copied to start a client's.

## Adding a client

1. Copy `standard/` to `brand/<client>/`.
2. Edit `brand.json` — change `id`, and set `logo` (a PNG path relative to the
   pack) if the cover carries one.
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
| `{{range .Report.Exceptions}}` | exceptions the assessor recorded as not satisfied, with `Severity`, `Likelihood`, `Impact`, `Owner` and `Due` when the workbook carried them |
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

## Markdown and PDF

`--format md` writes the layout itself — useful for review, for a wiki, or for
pasting into a ticket:

```bash
oscal-cli report --ar ar.json --format md --brand report/brand/<pack>/brand.json
```

`--format pdf` renders through the first engine that works:

| `--pdf-engine` | Path | Fidelity |
|---|---|---|
| `soffice` | LibreOffice converts the DOCX | exact: the branded Word document |
| `chromium` | pandoc builds HTML, the browser prints it | good; a print stylesheet, not the DOCX layout |
| `auto` | soffice if installed, else chromium | |
| `none` | refuses | |

Neither engine is deterministic on its own: the browser and LibreOffice stamp
`/CreationDate` and `/ModDate` with the clock. Those strings are fixed length, so
the renderer replaces them with a fixed date in place — no cross-reference offset
moves, and two runs of the same report are byte-identical (measured: 4 differing
bytes before, 0 after).

The HTML path applies a small print stylesheet (A4, 20 mm margins, bordered
tables with navy headers). It is deliberately plain: a PDF that must match the
branded DOCX exactly should be produced with `soffice`.

## HTML and Confluence

`--format html` writes a standalone page with an embedded stylesheet (review
copy, email attachment). `publish` sends the same body to a Confluence Cloud
space in storage format:

```bash
oscal-cli publish --ar ar.json --brand report/brand/<pack>/brand.json \
  --space SEC --base https://acme.atlassian.net
```

It reads `CONFLUENCE_TOKEN` and `--email`/`CONFLUENCE_EMAIL`, keeps a publish
record (`<ar>.confluence.json`) with the page id and content digest, and refuses
to write to a page the record does not own. Identical content is a no-op; a
change updates that page and bumps the version. `--dry-run` prints the plan
without a token or a request.

## Checking a pack

Before a pack goes near a client, check it:

```bash
oscal-cli report --check-template --brand report/brand/<pack>/brand.json
```

It fails when the layout does not parse, does not render against a sample
report, or does not render the notice; when the reference document is not a
`.docx`; when a required part is missing; or when the document references an
image by URL, which would make the client's copy fetch from the network when it
is opened. It exits non-zero on any error and prints warnings without failing.

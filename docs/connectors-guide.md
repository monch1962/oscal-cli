# The reference connector, and how to adapt it to your format

A practical guide for a security architect or developer who needs to bring a
client's legacy compliance store (spreadsheets, PDFs, Word documents,
Confluence spaces) into the OSCAL spine through the `legacy` verb. Written
around the reference connectors in
[`internal/legacyxlsx`](../internal/legacyxlsx/) (Excel) and
[`internal/legacypdf`](../internal/legacypdf/) (PDF), which exist so you have
small, working, stdlib-only implementations to copy rather than a spec to
interpret. Both are wired into the CLI as `legacy --connector xlsx|pdf`, and
sample files live in `data/work/` (`meridian-asset-register.xlsx`,
`meridian-policy-review.pdf`) so the walkthrough's extraction commands are
paste-and-run.

This document is organised with the Six Thinking Hats so the reasoning is
visible: framing, then facts, then a deep dive into the code you will touch,
then feelings, trade-offs, benefits, paths, and a closing decision framework.
Sections labelled as hat names are the method; everything else is the payload.
Falsifiable claims carry a `[verified]` tag; they are true of the code at the
commit this guide ships with, so re-check the tag if the repo has moved.

- Companion: [`legacy-extraction-schema.md`](legacy-extraction-schema.md)
  defines the `RawRow` contract the connectors emit. This guide answers the
  _how_: what the code does, and the specific seams you adapt for a new file
  format.

---

## Blue Hat (framing): what you are adapting and why

You are adapting a **connector**: a program that reads one legacy file format
and emits an array of `RawRow` objects. A connector is deliberately small and
single-purpose. It does not decide anything about compliance. It does not
touch OSCAL. It reads a file and turns each piece of evidence in it into one
plain record of the form *system X answers control ISM-YYYY with status Z,
owned by P, classified C*, along with a number that says how sure the
connector is that the record is right. That number is what lets the tool
stay honest later.

- **What a connector is:** a reader plus a mapper plus a confidence score.
- **What a connector is NOT:** a parser of OSCAL, a compliance judgement, or
  a general-purpose document converter.
- **What you own:** the reader for your client's format. The rest of the
  pipeline (`legacy`, `ssp`, `validate`) is shared and already built.
- **How to read this guide:** if you are adapting for a new format, skim the
  White Hat facts, read the deep dive closely (it walks the exact seams), and
  use the Green Hat paths as your starting checklist. The closing Blue Hat
  section gives you a ten-question decision framework to confirm you have
  covered the failure modes.

The whole point is uniformity at the boundary. Every format differs, but the
moment a connector emits `RawRow` JSON, the review gate, the confidence
split, and the `ssp` handoff behave identically regardless of source. Adding
a fifth format means writing one small connector; nothing downstream changes.

## White Hat (facts): what the implementation actually does

The reference connectors are `internal/legacyxlsx/` and
`internal/legacypdf/`, two small Go packages, each with one exported entry
point: `Extract(data []byte, source string) ([]legacy.RawRow, error)`. They
read a genuine Excel workbook or PDF and emit adapter rows. The Excel
connector is stdlib-only; the PDF connector shells out to `mutool` for the
text layer and parses it with stdlib.

- An `.xlsx` is a **ZIP archive of XML parts**, not a text file. The package
  opens it with the Go standard library `archive/zip` and `encoding/xml`, so
  it builds with no third-party dependency. `[verified]`
- The two XML parts a connector must read are `xl/sharedStrings.xml` (the
  shared string table, where text cells store values) and one worksheet under
  `xl/worksheets/`. This is the documented XLSX primitive. `[verified]`
- The package reads **the first worksheet** it finds under `xl/worksheets/`,
  and it maps the header row onto the `RawRow` schema by matching column
  headers (case-insensitively) against an alias table. `[verified]`
- Every data row is scored for **confidence** on a coarse, explained scale:
  base `0.50`, plus `0.15` for a located Control column, `0.15` for a located
  System column, `0.10` for a known status value, `0.05` each for a populated
  Owner or Classification column, capped at `0.95`. A clean export lands
  around `0.90` to `0.95` and clears the `0.80` default gate; a row whose
  control id did not pattern-match loses `0.15` and may fall into the review
  queue. `[verified]`
- **Required fields are `control_id` and `system`.** A data row missing either
  is skipped, not emitted as a low-confidence claim. `[verified]`
- Extraction is **deterministic**: the same workbook always yields the same
  rows, in worksheet order. This is what makes a migration diffable across
  runs. `[verified]`
- The connector output is a **drop-in for `legacy.Normalize`**: the package
  test wires `Extract` output straight into `legacy.Normalize` and asserts all
  rows clear the gate, proving the connector genuinely feeds the pipeline the
  walkthrough documents. `[verified]`

What the code does not do, and sourcing data:

1. It reads one worksheet only. Multi-sheet workbooks need a small loop
   change; the reference documents the pattern rather than generalising it.
2. It handles the **shared-string** (`t="s"`) and **inline-string**
   (`t="inlineStr"`) cell forms that cover common exports. It does not
   evaluate formulas; it reads the stored value.
3. Confidence is a heuristic engineered to be *explainable*, not statistically
   calibrated. You tune the constants, not a model.

## The deep dive: every seam you touch

This is the section to read closely before you change anything. It walks the
reference implementation in the order your adaptation will encounter the
code.

### 1. Open the workbook as a ZIP

`Extract` treats the input as a ZIP file and finds the XML parts. Everything
downstream is XML parsing. If your source is a different container, this is
the first seam.

### 2. Read the shared strings table

Text in `.xlsx` cells is often stored by reference: the cell holds an index
into `xl/sharedStrings.xml`, not the text itself. The package decodes that
table into a `[]string` so cells can resolve `t="s"` to their text. [verified]
If your workbook uses inline strings throughout (some exporters do), the
table may be absent, and the package falls back to reading inline cells. That
fallback is the seat of an important robustness property: it never crashes on
a workbook without the table. [verified]

### 3. Read the worksheet and build a grid

The worksheet XML nests rows inside `<sheetData>`, and rows contain `<c>`
cells. The decoder reads this structure into a `[][]string` grid where each
cell is resolved to its displayed text. Getting the nesting right is the
#1 shape bug in a hand-rolled reader: `row` sits under `sheetData`, which
sits under `worksheet`. [verified] A flat decoder that reads `row` at the top
level silently returns zero rows, which is exactly the failure the package's
tests were written to catch.

### 4. Locate the header row

The package finds the first row whose cells, after alias matching, contain a
Control **and** a System column, and treats it as the header. A workbook with
no recognizable Control column is an error, not an empty success. [verified]
If your client exports a header different from the table, you extend the
alias table rather than rewriting the search.

### 5. Map columns onto the schema

This is the seam you will edit most often. `columnAliases` maps several
spellings of a concept to one canonical key:

```go
"control": {"control", "controlid", "control id", "control_id", "ism", "iso"},
"system":  {"system", "asset", "asset name", "system name", "name"},
"status":  {"status", "state", "implemented", "implementation status"},
"owner":   {"owner", "control owner", "owner team", "responsible"},
"classify": {"classification", "class", "data classification", "level"},
```

To support a client whose column is called "Audit Point" and "Custodian",
you add those spellings here. Nothing else changes. [verified]

### 6. Score confidence

`buildRow` assembles the `RawRow` and computes confidence from the additive
scale in the White Hat facts. Two behaviors matter for your adaptation:

- a **known status** (Implemented, Partially, Planned, Not Implemented,
  Pending) is required to earn the `0.10` status credit; an unusual status
  gets no credit, so it drifts toward the review queue. [verified]
- a control id that does not match `^ism-\d+$` loses `0.15`. [verified]
  This is deliberate: the spine is ISM-anchored, so an id that cannot be an
  ISM control should not silently clear the gate.

### 7. Drop-in to legacy

The connector returns `[]legacy.RawRow`, identical to what `legacy --input`
consumes. In the walkthrough, that is the pipe `legacy --format controls |
ssp --controls -`. Your adapted connector slots in at the first position and
nothing downstream moves. [verified]

## Red Hat (feelings): the honest reaction to adapting an office format

First contact with this code tends to provoke a specific, predictable set of
reactions, and naming them saves frustration:

- **"It can't be this small."** Office formats look huge, and the instinct is
  to reach for a full OOXML library. The reference is ~220 lines because it
  only reads the parts the evidence lives in. That smallness is a feature:
  a connector that does one thing is reviewable, testable, and diffable.
- **"Blank cells and missing columns will break the map."** They do not; the
  mapper treats a missing column as empty and a row lacking Control or System
  as skip-worthy, not as an error. The one thing that errors is a workbook
  with no Control column, because that genuinely cannot be parsed into the
  schema.
- **"Confidence feels made up."** It is, in the sense that it is a heuristic.
  The point is not that the numbers are calibrated to ground truth; it is
  that the connector *signals its own doubt* and the pipeline acts on that
  signal, parking low-confidence rows for a human. An honest rough number
  beats a silent confident guess.
- **"What if the client's data is messy?"** This is the whole reason the
  review queue exists. Your connector's job is to faithfully represent what
  is there and score how sure it is, not to clean the client's data. Messy
  evidence lands in the review queue where an owner decides, exactly as the
  walkthrough shows with `[CONFLICT]`.

Name these reactions so they stop steering you; the trade-offs section below
tells you which fears are real.

## Black Hat (trade-offs): the honest costs and limits

Against the verified facts, the real limits:

1. **One worksheet, first-found.** A workbook with controls spread across
   several sheets will silently only give you the first. Adapt by looping
   over `xl/worksheets/*` and merging, or by naming the sheet you want. This
   is a real limitation, not a quirk. [verified]
2. **No formula evaluation.** If a client's file stores the status as a
   formula that derives it from other cells, the connector reads the stored
   value, not the computed result. For evidence files that are exports, this
   is usually fine; for live workbooks, it is a gap.
3. **Heuristic confidence is not a measurement.** It is tuned to be
   explainable and to route doubtful rows to a human. It is not a calibrated
   probability, and nothing in the pipeline treats it as one.
4. **The alias table is English-centric.** A client whose headers are in
   another language needs their spellings added. The mechanism is trivial;
   the catalogue of names is the cost.
5. **Rows missing Control or System are dropped, not surfaced.** That is the
   documented behaviour, and it is the right default for evidence (a claim
   without a control id is not load-bearing), but be aware the connector will
   not tell you it dropped them unless you count the returned length.

What is **not** a real cost, and should not block you:

- The reference has no third-party dependency; build is trivial. [verified]
- It is deterministic; migrations are diffable. [verified]
- The honest boundary is built in: a row saying "Implemented" is a claim from
  a cell, not proof, and the confidence score exists so that claim is never
  silently taken as an assessed fact without an owner's judgement.

## Yellow Hat (benefits): what the mechanism genuinely buys

Tied to how the work actually happens, not slogans:

- **You ship one contract, not N converters.** Because the connector emits
  `RawRow`, the review gate, the confidence split, and the `ssp` handoff are
  already built and tested. Adding a format is one small reader, not new
  pipeline work. The end-to-end test in the reference proves output feeder
  into `legacy.Normalize`.
- **Messy evidence becomes a review task, not a data-loss event.** A row that
  does not cleanly map is parked with a confidence signal, joined by the
  dedup/conflict rule, and decided by an owner. Nothing is silently merged.
- **Adaptation is a table edit, not a rewrite.** Nine times out of ten the
  change is "add two spellings to `columnAliases`." The seams are drawn so
  the common adaptation is a data change, not a logic change.
- **Fidelity is honest to the assessor.** A scaffold built from this shows
  facts the catalog provides and blanks where judgement belongs. The tool
  makes the discipline possible, it does not perform the assessment.
- **You keep the diffable spine.** Deterministic output means two revisions
  of a migrated store can be compared byte-for-byte, which is how you prove
  a re-ingest after a review decision changed nothing it should not have.

## Green Hat (paths): how to adapt this to a different format

The reference is XLSX. Here are the concrete paths for the other formats the
schema document names, and the hybrid cases.

### Path A: a different spreadsheet layout (XLSX/CSV)

The shortest path. Extend `columnAliases` with the client's header spellings,
adjust the confidence constants if their data has a different shape. CSV is
even simpler: it is a flat grid with no ZIP or shared-strings step, so you
replace the ZIP reader with a CSV reader and keep the header-mapping and
confidence layers unchanged.

### Path B: PDF (text-based)

Now shipped as the reference [`internal/legacypdf`](../internal/legacypdf/)
connector, driven by `oscal-cli legacy --connector pdf --input <file>`. Its
primitive is the schema document's: `mutool draw -F text` to pull text, then
an `ism-\d+` pattern over the flow, attributing each control id the fields
that follow it. PDF text is layout, not structure, so the confidence ceiling
is deliberately lower than the spreadsheet's (0.85 vs 0.95), and table cells
need positional heuristics to attribute a status to the right control. The
sample `data/work/meridian-policy-review.pdf` shows the exact layout the
parser expects (each row: control id, system, status, owner, blank-separated);
a PDF whose report layout differs needs the parse adjusted, exactly as the
structure caveat in the walkthrough says. The `legacy` gate and its review
queue are the safety net for the low-confidence rows low-fidelity PDFs
produce.

### Path C: Word (DOCX)

The primitive is unzip-and-read `word/document.xml`, mapping heading and
table structure onto the schema. A control id in a heading with a status
table beneath it becomes one row. The mapping is more heuristic than a
spreadsheet, so confidence should start lower and earn credits only from
clean heading-to-table structure.

### Path D: Confluence (REST or space export)

The primitive is `GET /rest/api/content` with `expand=body.storage`, or a
space export to Markdown. Flatten the page tree: a page titled for a control
with a status table in its body becomes a row. Confluence is often the
stalest source, so its rows frequently land in conflict with fresher exports,
and the existing conflict rule surfaces them rather than merging them. This
is exactly the case the `[CONFLICT]` behaviour was built for.

### Path E: build vs buy for the reader layer

For a mature estate, consider a maintained parsing library for the *reader
only*, and keep your thin mapper and confidence layer on top. The valuable,
pipeline-facing code is the header-mapping, the confidence score, and the
`RawRow` emission; those stay yours regardless of whether a library or your
own reader produces the grid. Only the first seam (open the format, get a
grid) is a candidate for a dependency.

A universal rule across paths: **make the new format emit a `[][]string`
grid** — the reference cuts its real work at that boundary, and so should
you. Reader complexity lives on one side; mapping, confidence, and `legacy`
integration live on the other and are already written.

## Blue Hat (synthesis): the decision framework

Before you sign off your adaptation, work this ten-question checklist. An
adaptation is done when every question has a verified answer.

1. Does the connector read the client's actual file, not a cleaned sample?
2. Can every required row be traced to a source? (`source` on each row,
   auditability of the migration)
3. Is a row missing `control_id` or `system` skipped, and is that visible in
   the returned length?
4. Does a workbook missing a Control column error, not return empty?
5. Is the confidence explainable to an auditor? Run one file and read the
   numbers back to yourself.
6. Are low-confidence rows routed to the review queue, not silently accepted?
7. Is extraction deterministic? Run the same file twice and diff the JSON.
8. Does the output feed `legacy.Normalize` without change? (The reference
   proves this with a test.)
9. Are the column aliases committed and reviewed, or guessed per run?
10. Does the honest boundary hold? The emitted rows describe what the source
    claims; they must never be presented as an assessment.

If you answer "no" to any of 2, 4, 6, 7, or 10, stop and fix it before it
ships. Those are the failure modes that turn a migration into a liability in
an assessment.

**What would make this conclusion wrong.** The whole approach rests on a
trust in uniform-at-the-boundary: that a single `RawRow` shape can faithfully
carry evidence from every format. That fails if a source format carries
meaning that does not survive the shape, for example a threaded audit trail
whose chain of custody cannot be expressed in one flat row, or a live
workbook whose status is a computed function of other cells. If a client's
evidence is genuinely relational or derived, the flat `RawRow` boundary is
the wrong one, and you need to solve that before a connector, not by
squeezing more heuristics into the reader.

---

*The connector makes the discipline possible; it never asserts that any of
it is true.*
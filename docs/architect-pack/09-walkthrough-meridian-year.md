# Worked walkthrough: Meridian Mutual's first OSCAL year

This chapter runs the whole toolchain cradle to grave. It follows Meridian
Mutual (the bank from `06-worked-example-meridian-mutual.md`) from its first
legacy-data pull to an IRAP scaffold and back — the assessor's filled workbook
returns as an assessment-results record — showing the real command, the real
output, and what each step means for the business.

Everything below runs offline from the fixtures committed to this repo. No
network, no ASD mirror, no `build/` cache required. Build the tool once and
paste the commands.

```bash
go build -o bin/oscal-cli ./cmd/oscal-cli
export PATH="$PWD/bin:$PATH"
```

Run the commands from the repo root. Every reference below is the real tool,
`oscal-cli`, invoked exactly as it is called.

**Boundary, kept throughout:** the tool describes and structures; it never
asserts that Meridian is compliant. The overlay map
(`data/au_mapping.rego`) is illustrative, not regulator-verified. An OSCAL
SSP records the statement Meridian makes about itself; an assessor decides
whether it is true. Every artifact below carries that limit.

---

## The shift: before OSCAL, after OSCAL

The stages below are the tool doing the work. To see why they matter, put
Meridian's position before OSCAL next to its position after. Before, the
same control facts are re-keyed into four separate registers that never talk
to each other, and each ISM release re-opens all of them:

```mermaid
flowchart TD
    subgraph SRC["Where<br/>Meridian's<br/>evidence<br/>lives today"]
        A["CISO<br/>spreadsheet"]
        B["Policy Word<br/>documents"]
        C["SIEM reports<br/>and evidence<br/>PDFs"]
        D["System owner<br/>notes<br/>in Confluence"]
    end
    subgraph REG["Four registers,<br/>hand<br/>re- keyed"]
        E["ISM register"]
        F["APRA CPS 234<br/>register"]
        G["SOCI / CIRMP<br/>register"]
        H["PSPF register"]
    end
    A --> E
    A --> F
    B --> F
    B --> H
    C --> E
    C --> G
    D --> E
    D --> G
    D --> H
    REG -. "quarterly ISM<br/>release<br/>re- opens all of<br/>them" .-> A
```

The pain is structural: the same ISM control appears in four registers, each
typed and checked by hand, each reviewed in a different monthly cycle. One
system change re-opens four reviews. Nothing is diffable, nothing is
machine-checked, and the quarterly ISM release is a manual re-read of the
whole manual.

After OSCAL, one spine replaces the four registers. The ISM catalog is the
source of truth, the AU props and Rego overlay express the other frameworks'
obligations on top of it, and every artifact Meridian produces is derived
from that single spine so they stay consistent by construction:

```mermaid
flowchart TD
    subgraph SPINE["One spine: the<br/>ISM in<br/>OSCAL"]
        C["ISM catalog<br/>(ASD- shipped)"]
        R["Resolved<br/>PROTECTED<br/>baseline"]
    end
    C --> R
    subgraph MAP["AU props +<br/>Rego overlay"]
        O["au:<br/>classification,<br/>au: essential-<br/>eight,<br/>regulator and<br/>sector<br/>props;<br/>data/ au_<br/>mapping. rego"]
    end
    R --> O
    subgraph OUT["Artifacts derived<br/>from the same<br/>spine"]
        S["SSP — the<br/>system<br/>boundary<br/>+ named<br/>components"]
        M["Cross-<br/>framework<br/>traceability<br/>matrix"]
        D["Quarterly ISM<br/>diff"]
        I["IRAP control-<br/>matrix<br/>scaffold"]
        AR["Assessment<br/>results<br/>(filled scaffold<br/>returns<br/>as data)"]
        CD["Component-<br/>register<br/>drift signal"]
    end
    O --> S
    I --> AR
    CD --> S
    O --> M
    R --> D
    R --> I
```

What becomes possible that was hard or impossible before:

- **One fact, verified once.** A control is recorded against the ISM spine
  once; `map` derives whether it satisfies CPS 234, SOCI and PSPF from the
  overlay rather than a second human transcription. Before, four registers
  silently disagreed; after, they cannot.
- **Quarterly ISM releases become a diff, not a re-read.** Before, Meridian
  re-opened every register and re-read the manual. After, `oscal-cli diff`
  names exactly which ISM controls changed and which of Meridian's
  framework obligations are affected, so a release forces a review of only
  what moved.
- **The assessment boundary is prepared, not re-keyed.** Before, the IRAP
  control-matrix scaffold was typed fresh from the manual each assessment.
  After, `matrix --irap` emits it from the resolved baseline in seconds,
  aligned to the release being assessed, with the implementation and
  evidence cells left open for the assessor.
- **Evidence can be attributed and diffed.** Because the SSP uses
  deterministic UUIDs, Meridian can checksum and version its control
  position across revisions. Before, a Word register had no checksum and no
  change history.
- **The audit loop closes: an assessment comes back as data.** The protected
  workbook Meridian hands the assessor (filled, with the statuses they chose)
  ingests back as an OSCAL assessment-results document, keyed to the same
  SSP, deterministically diffable year over year. The assessor's view is
  preserved as a first-class record, not a pile of marked-up spreadsheets.
- **The system boundary stays honest about what is actually deployed.** A
  governed component register, carried onto the SSP as named components with
  IaC provenance, is kept in step with infrastructure-as-code by a drift
  signal (stale / unmapped / changed) instead of a periodic manual re-key.
- **AI is in the boundary, not bolted on.** Meridian's AI workloads are
  components in the same spine, the ISM's AI controls (ism-2072, ism-2091)
  are in the same catalog, and agentic concepts that map to no single ISM
  control are recorded as having no anchor rather than forced onto a
  nearest guess. The quarterly diff and the assessor scaffold cover AI the
  same way they cover everything else, because the spine does not
  distinguish the model from the ledger.

The diagrams compress the walkthrough that follows: each stage below is one
of the arrows in the second diagram drawn as a real command.

---

## Stage 1 — Bring the legacy compliance store into the spine

Meridian has years of evidence locked in spreadsheets, PDFs and Confluence.
This stage is where that data enters OSCAL. The mechanism is deliberately
unified so it can be repeated for any enterprise, not just Meridian: every
legacy format is pulled through a small **connector** that emits one uniform
record shape, and a single normalization gate the rest of the pipeline shares
turns those records into the start of an OSCAL System Security Plan.

### The contract: one uniform record shape

Every format differs completely. An Excel file is cells with headers; a PDF
is text lines; a Word document is headings and tables; Confluence is a page
tree. But beneath all of it, every piece of evidence is a statement of the
same form: *system X answers ISM control Y with status Z, owned by P,
classified C.* So every connector emits that shape, called a `RawRow`:

```json
{
  "source": "excel:asset-register.xlsx",
  "system": "core-banking",
  "control_id": "ism-1405",
  "status": "Implemented",
  "owner": "app-team",
  "classification": "PROTECTED",
  "confidence": 0.95
}
```

The two required fields are `control_id` and `system`; everything else may
be sparse. The important field is `confidence`, a 0 to 1 score the connector
assigns to its own extraction: a clean column match in Excel scores high
(0.9+), a control ID recovered from a scanned PDF scores low (0.4 to 0.6).
Confidence is how the source signals how sure it is, and it is what the
normalization gate acts on.

### How each connector pulls its format

Two connectors ship in the repo as working reference implementations (XLSX
and PDF, wired into `legacy --connector`); the rest are a per-client step
because every client's file shapes differ. The repo implements and documents
the *contract* and the *gate* that every connection depends on:
the schema contract is fixed in
[`docs/legacy-extraction-schema.md`](../legacy-extraction-schema.md) (the
`RawRow` shape, the confidence split, the conflict rule, the handoff to
`ssp`), and the `legacy` verb enforces it. If you want to see a working,
copy-and-adapt example of exactly this, the reference XLSX connector and the
paths for adapting it to PDF/Word/Confluence are in
[`docs/connectors-guide.md`](../connectors-guide.md). The per-format
extractors you write make use of these proven primitives, which are stable
and reusable:

- **Excel (XLSX).** An XLSX file is a ZIP archive; a connector reads
  `xl/sharedStrings.xml` (the shared string table) and the sheet XML, maps
  column headers ("Control", "Status", "Owner") onto the schema, and emits
  one row per populated line. Clean header matches score high confidence.
  This is Meridian's asset register.
- **PDF.** A connector extracts text with `mutool draw -F text`, then finds
  control IDs with an `ism-\d+` pattern over the text flow. Because PDF
  text is layout, not structure, this is low confidence by default, and
  table cells need row-anchoring heuristics to attribute a status to the
  right control. This is where Meridian's older evidence sits.
- **Word (DOCX).** Similarly, a `.docx` is a ZIP; a connector unzips it and
  reads `word/document.xml`, mapping heading and table structure onto the
  schema. Titles carry the control; body text carries the owner and status.
- **Confluence.** A connector calls the Confluence REST API
  (`/rest/api/content`, expanding `body.storage`) or reads a space export,
  then flattens the page tree. A page titled for a control, with a status
  table in its body, becomes a row. Confluence is often the stalest source,
  so its rows frequently end up in conflict with fresher exports.

The detail that makes this scale is that **a connector never parses OSCAL
and OSCAL never parses PDFs.** The connector emits `RawRow` JSON; everything
from that point on is format-agnostic. Adding a fifth source (a GRC tool
export, a Jira issue query) means writing one small connector that emits the
same shape, and nothing downstream changes. The whole ingest path in one
diagram:

```mermaid
flowchart LR
    XLSX["Excel (XLSX)"] --> CX["connector: ZIP<br/>+<br/>sharedStrings"]
    PDF["PDF"] --> CP["connector:<br/>mutool text<br/>+ ism- id<br/>pattern"]
    DOCX["Word (DOCX)"] --> CD["connector:<br/>unzip<br/>document. xml"]
    CONF["Confluence<br/>pages"] --> CC["connector:<br/>REST / space<br/>export"]
    CX --> RAW
    CP --> RAW
    CD --> RAW
    CC --> RAW
    RAW["RawRow array<br/>(uniform shape,<br/>confidence per<br/>row)"]
    RAW --> GATE["oscal-cli legacy"]
    GATE --> ACCEPT{confidence ≥ threshold?}
    ACCEPT -- "yes" --> CTL["-- format<br/>controls"]
    ACCEPT -- "no" --> RQ["review queue<br/>(owner<br/>decides)"]
    CTL --> SSPOUT["oscal- cli ssp<br/>(Stage 2)"]
    RQ -. "reconcile, re-<br/>ingest" .-> RAW
    style RQ stroke:#c33,stroke-width:2px
```

Every format converges on the same `RawRow` shape; the gate and the `ssp`
handoff behave identically regardless of which connector produced the row.
That is the point of the uniform contract.

### Running the connectors: XLSX and PDF

Two of the connectors ship in the repo as runnable reference implementations,
and two sample files are committed under `data/work/` so you can run this
exactly as written: `meridian-asset-register.xlsx` (a workbook with a
Control / System / Status / Owner / Classification sheet) and
`meridian-policy-review.pdf` (a policy-review register whose text layer
lists the same claims). The `legacy` verb drives either connector in one
command:

```bash
oscal-cli legacy --connector xlsx --input data/work/meridian-asset-register.xlsx
```

```
accepted: 7   review queue: 0 (threshold 0.80)

accepted:
  acc  core-banking  ism-0043  Partially
  acc  core-banking  ism-1405  Implemented
  acc  core-banking  ism-1507  Implemented
  acc  core-banking  ism-1508  Implemented
  acc  meridian-core  ism-0718  Implemented
  acc  meridian-core  ism-1348  Planned
  acc  meridian-core  ism-1784  Pending
```

The XLSX connector opens the workbook as a ZIP, reads
`xl/sharedStrings.xml` and the worksheet, and maps the header row onto the
schema. Each row earns confidence from a clean column match, so all seven
land at 0.95 and clear the gate. The PDF connector takes the same path via a
different reader:

```bash
oscal-cli legacy --connector pdf --input data/work/meridian-policy-review.pdf
```

```
accepted: 8   review queue: 0 (threshold 0.80)

accepted:
  acc  core-banking  ism-0043  Partially
  acc  core-banking  ism-0141  Implemented
  acc  core-banking  ism-1405  Implemented
  acc  core-banking  ism-1507  Implemented
  acc  core-banking  ism-1508  Implemented
  acc  meridian-core  ism-1784  Pending
  acc  meridian-core  ism-1984  Planned
  acc  meridian-core  ism-2000  Implemented
```

The PDF connector extracts the text layer with `mutool draw -F text`, then
attributes each `ism-XXXX` the three fields that follow it in the text flow.
Because PDF text is layout, not structure, its confidence ceiling is lower
than the spreadsheet's, and a control ID that fails to pattern-match, or a
status value outside the recognised set, costs confidence and can push a row
into the review queue rather than past it.

**The structure caveat, stated plainly.** Both connectors are built against
the structure of the data in *these* files: the XLSX connector reads a
header row naming Control/System/Status/Owner/Classification, and the PDF
connector expects each control id followed by its system, status and owner.
If a client's workbook or PDF lays the data out differently (different
column names, a merged header cell, extra columns interleaved, a report
format instead of a table), the connector code must be adjusted to that
structure first. The connectors exist to be adapted, not to be universal
parsers. `docs/connectors-guide.md` walks exactly which seams change for
each layout.

### The normalization gate

With adapter rows in hand, `legacy` normalizes them into two lists:

```bash
oscal-cli legacy --input data/work/adapter_rows.json
```

```
accepted: 3   review queue: 1 (threshold 0.80)

accepted:
  acc  core-banking  ism-1405  Implemented
  acc  core-banking  ism-1507  Implemented
  acc  core-banking  ism-1508  Implemented

review queue (decide before any of these become load-bearing):
core-banking  ism-1405  Pending  conf=0.70 [CONFLICT]
```

Three rows are accepted because they are unambiguous and high-confidence.
One is parked, and this is the behavior worth understanding:

- **Conflicts are surfaced, never silently merged.** The same control
  (`ism-1405`) for the same system (`core-banking`) appears in two sources:
  Excel says `Implemented` at confidence 0.95, Confluence says `Pending` at
  0.70. `legacy` keeps the higher-confidence row and puts the loser in the
  review queue flagged `[CONFLICT]`, so a stale Confluence note cannot
  silently win over a fresh Excel export, and it cannot silently vanish
  either. An owner sees both and decides.
- **Sub-threshold rows go to the queue.** Anything below the default 0.80
  threshold is held for human review, not burned.
- **Deduplication is per (system, control).** The same ISM control across
  systems is fine; it is only a conflict when two sources disagree about
  the *same* system and control.
- **Output is deterministic.** Identical input yields identical JSON, so a
  migration can be diffed across runs and re-verified after an owner edits
  a review queue and re-ingests it.

This is the migration staying honest: extraction makes claims
machine-readable, and the review queue keeps a disputed claim from becoming
load-bearing. The accepted set feeds the next stage.

### Reproducing this for any Australian enterprise

To bring a different enterprise onto the spine, the recipe is fixed:

1. **Inventory the control claims** across the organization's systems by
   asking which legacy artifacts already state status against ISM controls
   (an Excel control register, a Confluence space, a Word/PDF policy pack,
   a GRC export).
2. **Write one small connector per format** using the primitives above,
   each emitting `RawRow` JSON with the same schema and an honest
   `confidence` per row. A connector that cannot map a cell or table to a
   control reliably lowers confidence rather than guessing.
3. **Run `oscal-cli legacy` on the merged rows** with a threshold you choose
   (0.80 is the default; raise it for a cautious first pass, lower it for a
   broad sweep that lands more in review).
4. **Triage the review queue.** Every conflict and every low-confidence row
   gets an owner's decision. Edits flow back in and the output is
   re-verified deterministically.
5. **Promote the accepted set** with `--format controls` and hand it to
   `ssp` (Stage 2).

The honest boundary is the same as everywhere in this pack: a row saying
`"status": "Implemented"` is a *claim* from an Excel cell, not proof. The
review gate exists precisely so a stated status never becomes an assessed
fact without an owner's judgement behind it. Extraction makes the data
machine-readable; people decide what it means.

## Stage 2 — Author the system boundary as an OSCAL SSP

With the in-scope controls identified, Meridian names the system and emits
an OSCAL System Security Plan. `ssp` produces both a human-readable summary
and a machine-readable OSCAL document.

### What the boundary means

An SSP is Meridian's answer to a specific question: *for this named system,
which ISM controls apply, and what does Meridian say about each of them?*
The verb takes three inputs that together define the boundary:

```bash
oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-core --title "Meridian Core Banking" \
  --version 1.1 --profile "#ISM_PROTECTED"
```

The `--system` value is the mandatory identity (a plan without a system is
rejected); `--profile "#ISM_PROTECTED"` records which baseline the plan
responds to; the `--controls` file supplies which controls are in scope for
that system. The boundary is not guessed: it is whatever survived Stage 1's
review gate (for the pipe) or whatever control list you pass. Every control
in that list becomes an `implemented-requirement`:

```
# System security plan: Meridian Core Banking

Version: 1.1
Import profile: #ISM_PROTECTED
System: System security plan for meridian-core.

| Control | Requirement |
|---|---|
| ism-0009 | Supplementary security controls are identified for each system |
| ism-0043 | Systems have a cyber security incident response plan |
| ism-0141 | Service providers report cyber security incidents to a designated point of contact |
| ism-0718 | The CISO regularly reports directly to the board on cyber security matters |
| ism-1405 | A centralised event logging facility is implemented |
| ism-1507 | Requests for privileged access are validated when first requested |
| ism-1508 | Privileged access is limited to only what is required for duties |
| ism-1634 | Security controls are selected and tailored for each system |
| ism-1784 | The incident response plan is exercised at least annually |
| ism-1984 | Event logs are encrypted in transit using ASD-approved cryptography |
| ism-2000 | The board seeks regular briefings on the organisation's cyber security posture |
| ism-2072 | AI models are stored in a non-executable file format that does not allow arbitrary code execution |
| ism-2091 | Resource limits are enforced for AI models |
```

Three properties of this step matter for an architect setting up a working
enterprise:

- **The control's AU props ride along.** The `--controls` rows carry their
  `au:classification`, `au:essential-eight`, regulator and sector props
  forward into each `implemented-requirement`, so the classification Meridian
  assigned in Stage 1 is not lost when the control enters the plan. The
  boundary carries its context.
- **Controls are ordered deterministically.** The plan lists controls sorted
  by ID, not by the order they arrived, so the same input always yields the
  same plan.
- **It describes; it does not assert.** Each requirement's description is the
  control's *title* (the statement Meridian makes about its boundary). An SSP
  says "this control is in scope for this system." It never says "this
  control is satisfied." Satisfaction is the assessor's finding, not the
  tool's output.

### AI in the boundary

The worked example (`06`) assumes Meridian's AI presence is substantial and
growing, and that assumption lands here: the boundary is where AI stops
being a slide and becomes part of the documented system. Three consequences
matter for the architect:

- **AI workloads are components, not footnotes.** Meridian's fraud-detection
  models, customer assistant, credit-decisioning models and internal
  copilots are each a component definition: a thing that implements
  controls, carrying model version and lineage. An agentic system spans
  model, tools, memory and orchestration, so it is a *capability* over
  several components, never one monolithic component, and a change to a
  single tool is a visible diff. The AI RMF ships in OSCAL form, so the AI
  control catalog is selected and imported, not hand-built, and framework
  updates diff the same way an ISM release does.
- **The ISM AI controls are in scope like any other.** ism-2072 (AI models
  stored in a non-executable file format) and ism-2091 (resource limits
  enforced for AI models) are ISM controls; they belong in the in-scope
  list and appear in the SSP exactly like ism-1405 or ism-1507. Meridian
  does not run a separate AI register; it runs the same register.
- **Agentic concepts with no ISM anchor are recorded, not forced.**
  Self-replication barriers, deployment-context obfuscation, in-process
  code-execution sandbox sufficiency: these map to no single ISM control.
  The honest move is `no_direct_ism_anchor: true` with an empty control
  mapping, so the absence is a named, reviewable fact rather than a
  nearest-guess link that an assessor can find and dismantle. The absence
  is defensible; the forced link is not.

The boundary therefore carries the same honesty rule for AI as for
everything else: the SSP records what Meridian says is in scope and what it
claims about each component. Whether a model's guardrails actually hold is
the assessor's finding, not the tool's output.

### Why the UUIDs are deterministic

The JSON form closes the catalog → profile → SSP spine that the compliance
story depends on:

```bash
oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-core --title "Meridian Core Banking" \
  --version 1.1 --profile "#ISM_PROTECTED" --format json
```

```json
{
  "system-security-plan": {
    "uuid": "8a8c1586-d2e7-4c67-a063-32f315002f5d",
    "metadata": { "title": "Meridian Core Banking", "last-modified": "1970-01-01T00:00:00Z", "version": "1.1", "oscal-version": "1.2.3" },
    "import-profile": { "href": "#ISM_PROTECTED" },
    "system-characteristics": {
      "system-ids": [ { "id": "meridian-core" } ],
      "system-name": "meridian-core",
      "description": "System security plan for meridian-core.",
      "system-information": { "information-types": [ { "uuid": "...", "title": "meridian-core information",
        "description": "Information processed by meridian-core; not characterised by this toolchain." } ] },
      "status": { "state": "under-development" },
      "authorization-boundary": { "description": "System boundary for meridian-core; components are listed under system-implementation." }
    },
    "system-implementation": {
      "remarks": "System security plan for meridian-core.",
      "components": [ { "uuid": "...", "type": "this-system", "title": "meridian-core",
        "description": "System security plan for meridian-core.", "status": { "state": "under-development" } } ]
    },
    "control-implementation": {
      "description": "Implemented control requirements for meridian-core.",
      "implemented-requirements": [
        { "uuid": "...", "control-id": "ism-0009", "remarks": "Supplementary security controls are identified for each system" }
      ]
    }
  }
}
```

The two UUIDs are not random. Each is derived by hashing the inputs that
identify the plan (the system, the profile, the version) with SHA-256 and
formatting the digest as a version-4, RFC 4122-conforming identifier.
Identical inputs therefore always produce identical UUIDs and identical
bytes, which is what makes the plan safe to checksum and diff across
revisions:

```mermaid
flowchart LR
    IN["system id +<br/>profile +<br/>version"] --> H["SHA-256 digest"]
    H --> B["truncate to 16<br/>bytes"]
    B --> V4["set version- 4<br/>bits + RFC<br/>4122 variant"]
    V4 --> U["stable UUID per<br/>plan"]
    U --> EFFECT["same<br/>command,<br/>same bytes"]
    EFFECT --> DIFF["diff two<br/>revisions<br/>cleanly"]
```

The practical consequence: Meridian can put a plan under version control and
diff revision A against revision B to see exactly what changed when the
baseline or the boundary moved. A random UUID would change on every run and
make every comparison noise; determinism turns the SSP into a first-class,
diffable artifact.

The plan contains Meridian's statement about its boundary; it says nothing
about the validity of Meridian's actual certificates or procedures. That is
the assessor's finding, not the tool's output.

### Named system components: the assets inside the boundary

Up to now the boundary is a control list against one system id. The SSP can
also name the assets inside that boundary, so a future finding can bind to an
individual component instead of the plan as a whole. `ssp` accepts a
comma-separated component list and carries a stable IaC reference onto each as
an OSCAL `prop` (the sanctioned extension surface for data the core model does
not formally carry):

```bash
oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-core --title "Meridian Core Banking" \
  --version 1.2 --profile "#ISM_PROTECTED" \
  --components "core-banking-app=00000000-0000-4000-8000-000000000001@terraform-address:aws:ecs:service/core-banking-app,core-banking-db=00000000-0000-4000-8000-000000000002@terraform-address:aws:rds:db/core-banking-db-v2" \
  --format json
```

The `--components` value is `name=uuid`, and an optional `@prop:value`
suffix attaches an OSCAL prop to that component. Component uuids pass through
verbatim (the tool does not mint or validate them); linking an asset to a
stable per-subject identity stays the author's job. The emitted plan's
`system-implementation` now carries:

```json
"components": [
  {
    "uuid": "…", "type": "this-system", "title": "meridian",
    "description": "System security plan for meridian.",
    "status": { "state": "under-development" }
  },
  {
    "uuid": "00000000-0000-4000-8000-000000000001",
    "type": "component", "title": "core-banking-app",
    "description": "core-banking-app",
    "status": { "state": "under-development" },
    "props": [
      { "name": "terraform-address", "value": "aws:ecs:service/core-banking-app" }
    ]
  },
  {
    "uuid": "00000000-0000-4000-8000-000000000002",
    "type": "component", "title": "core-banking-db",
    "description": "core-banking-db",
    "status": { "state": "under-development" },
    "props": [
      { "name": "terraform-address", "value": "aws:rds:db/core-banking-db-v2" }
    ]
  }
]
```

The system itself is always the first component: OSCAL requires every
implemented-requirement to name at least one `by-component`, and the toolchain
knows the control list, not which asset carries which control, so each
requirement is bound to the system rather than to a guess.

Because `props` is `omitempty`, a value with no `@` produces a component with
just `uuid`, `type`, `title` and `description` — so adding components never
breaks an already-committed SSP. The same
stable address is what `components` (below) keys on to keep the register in
step with infrastructure-as-code, and what a later fully-automated adapter can
pivot on.

## Stage 3 — Prove one control satisfies four frameworks

The point of the spine is that a single ISM control should meet obligations
under several frameworks at once. `map` renders Meridian's inventory through
the Rego overlay and shows, per control, which frameworks it satisfies:

### What the Rego overlay actually decides

The overlay is a small policy file (`data/au_mapping.rego`) that reads each
control's AU props and emits the framework tags that control satisfies. It
is not a huge mapping the tool maintains; it is a handful of rules:

- **APRA CPS 234:** a control maps to `apra-cps234` when it is tagged with
  the `apra` regulator, or carries an APRA notification obligation.
- **SOCI CIRMP:** a control maps to `soci-cirmp` when it is tagged to a
  SOCI sector (finance, energy, transport) or carries a `cirmp` applicability
  tag.
- **PSPF:** any control with an `au:classification` prop is in scope of the
  PSPF's information domains.
- **Essential Eight:** a control carrying an `au:essential-eight` maturity
  tag supports EE maturation reporting.

A prop value can be comma-joined (the ISM ships `au:regulator` as `asd,
apra`), so the policy first splits each value into a set, then matches. This
is the whole machine-readable model: the framework obligations are expressed
as short rules over the spine, not as a second full control catalogue.

```mermaid
flowchart LR
    CTRL["ISM control +<br/>AU props"] --> SPLIT["split comma-<br/>joined values"]
    SPLIT --> R1["apra regulator?<br/>-><br/>apra- cps234"]
    SPLIT --> R2["soci sector /<br/>cirmp? -><br/>soci- cirmp"]
    SPLIT --> R3["has au:<br/>classification ?<br/>-><br/>pspf"]
    SPLIT --> R4["has au:<br/>essential-<br/>eight? -><br/>essential- eight"]
    R1 --> TAGS["framework tags"]
    R2 --> TAGS
    R3 --> TAGS
    R4 --> TAGS
```

`map` compiles that policy and evaluates it once per control, returning the
sorted, deduplicated set of tags that control satisfies:

```bash
oscal-cli map --controls data/work/meridian-mutual-controls.json \
  --policy data/au_mapping.rego --format csv
```

```
id,title,classification,essential_eight,sector,regulators,mapped_frameworks
ism-0009,Supplementary security controls are identified for each system,PROTECTED,ML2,finance,apra; asd,apra-cps234; essential-eight; pspf; soci-cirmp
ism-0043,Systems have a cyber security incident response plan,PROTECTED,,finance,apra; asd,apra-cps234; pspf; soci-cirmp
ism-0141,Service providers report cyber security incidents to a designated point of contact,PROTECTED,,finance,apra,apra-cps234; pspf; soci-cirmp
... (rows 4-11 elided: ism-0718 through ism-2000 map to the same four frameworks)
ism-2072,AI models are stored in a non-executable file format that does not allow arbitrary code execution,PROTECTED,,finance,apra; asd,apra-cps234; pspf; soci-cirmp
ism-2091,Resource limits are enforced for AI models,PROTECTED,,finance,apra; asd,apra-cps234; pspf; soci-cirmp
```

Read the row for `ism-1405` (centralised event logging): the ISM requires it,
APRA CPS 234 requires security event logging for an ADI's information assets,
the Essential Eight ML2 target includes centralised logging as a detection
control, and SOCI's CIRMP and the PSPF both expect monitoring and detection
evidence. One control, four obligations, one implementation, one piece of
evidence. That is the payoff of the spine, made machine-readable.

Now read the last two rows. The AI controls map to the same frameworks but
carry no `essential_eight` tag, because they are not Essential Eight
controls: the ISM requires non-executable AI model storage (ism-2072) and
resource limits (ism-2091), APRA expects the ADI's AI assets to be covered
by its security controls, SOCI and the PSPF expect the same protective
posture. The overlay says what the props say; it does not invent an E8
maturity for a control that has none.

The mapping is illustrative, not regulator-verified. The rows are tagged by
an analyst using the AU prop namespaces; an APRA or Home Affairs
determination of "satisfaction" is a regulatory judgement, not a Rego rule.

## Stage 4 — Absorb the quarterly ISM release without re-keying

Three months pass. ASD ships a new ISM release. Meridian's compliance effort
should only need to re-review what actually changed, not re-read the whole
manual. `diff` compares two catalogues:

### How the diff decides what changed

Against the two catalogues, `diff` produces three sets by ID:

- **added:** IDs present in the new release and absent from the old;
- **removed:** IDs present in the old release and gone from the new;
- **changed:** IDs present in both, whose content differs.

The "changed" detection is the part worth understanding: it is a
whole-structure comparison of the control (title plus props), not a hand
picked field list. So if ASD rewrites a control's wording, changes an
applicability prop, or moves it between groups in a way that alters its
content, the control lands in `changed`. A semantic change to a control
Meridian relies on becomes a named item to re-review:

```mermaid
flowchart LR
    OLD["old release"] --> S1["index controls<br/>by ID"]
    NEW["new release"] --> S2["index controls<br/>by ID"]
    S1 --> A{id in new?}
    S2 --> A
    A -- "in both" --> C{content equal?}
    A -- "new only" --> ADD["added"]
    A -- "old only" --> REM["removed"]
    C -- "no" --> CHG["changed"]
    C -- "yes" --> SAME["unchanged"]
```

That is the whole mechanism: set membership for added/removed, structural
equality for changed. It is deterministic and cheap, which is exactly what
makes a quarterly release a forced review instead of a re-read.

```bash
oscal-cli diff --old testdata/ism-catalog-old.json --new testdata/ism-catalog.json
```

```
added: 0, removed: 0, changed: 1
  ~ ism-1637
```

Machine-readable form, so a cron or CI check can consume it:

```bash
oscal-cli diff --old testdata/ism-catalog-old.json --new testdata/ism-catalog.json --format json
```

```json
{
  "added": null,
  "removed": null,
  "changed": ["ism-1637"],
  "added_count": 0,
  "removed_count": 0,
  "changed_count": 1,
  "total": 1
}
```

The same answer Meridian's compliance team used to get by re-keying PDFs.

The JSON form is what makes the living quarter-to-quarter loop possible.
Because `diff --format json` emits the added/removed/changed ID lists
machine-readably, a check can take that output and cross-walk it against
which ISM controls Meridian's framework obligations reference. The result is
the question an architect actually wants answered each quarter: *which of
our controls' evidence changed?* Not "did the manual change?" but "which
of the controls we already evidence should we now re-review?" That turns the
quarterly release into a forced review round, gated in CI, instead of a
silent note in a spreadsheet. (One detail worth knowing: when the reviewed
release equals the latest, the JSON emits `null` for empty lists rather than
`[]`; a consumer must treat both as "no change," which the review check
already does.)

The AI assumption rides the same quarterly wave. ASD has been adding AI
controls to the ISM on the quarterly cadence (the early additions like
ism-2072 and ism-2091, with the set still growing), so the diff that names
a changed traditional control is the same diff that names a changed AI
control. Meridian does not maintain a separate watch on "AI changes"; the
spine diff is the watch. When a new AI control appears in `added`, the
review round decides whether it applies to the fraud models, the assistant,
or the copilots, exactly as it would for any other control, and the
`no_direct_ism_anchor` discipline keeps the agentic gaps visible in the
same review.

## Stage 5 — Keep the component register in step with infrastructure-as-code

Meridian governs a component register: the named assets that implement the
boundary, each with a stable identity and an IaC address (Stage 2 showed them
riding onto the SSP as props). That register is curated, not auto-generated;
the infrastructure layer underneath it changes constantly. `components` diffs
the governed register against an IaC state snapshot and names the drift so the
register stays honest without Meridian re-keying it:

```bash
oscal-cli components --register data/work/meridian-components.json \
  --state data/work/meridian-iac-state.json
```

```
stale: 3, unmapped: 2, changed: 0
  - core-banking-db  (address: aws:rds:db/core-banking-db)  (in register, absent from IaC)
  - fraud-models  (address: aws:sagemaker:endpoint/fraud-models)  (in register, absent from IaC)
  - retired-iam  (in register, absent from IaC)
  + core-banking-db-v2  (address: aws:rds:db/core-banking-db-v2)  (in IaC, not in register)
  + new-risk-engine  (address: aws:lambda:function/new-risk-engine)  (in IaC, not in register)
```

Read the three signals:

- **stale:** components Meridian's register claims but Terraform no longer
  deploys (`retired-iam` was decommissioned, the register still lists it).
- **unmapped:** resources IaC now provisions that the register has not
  adopted (`new-risk-engine` is brand new; nothing in the register governs it).
- **changed:** a matched name whose type drifted between register and IaC.

The address is what makes a rename legible: `core-banking-db` and
`core-banking-db-v2` are two *names* sharing one RDS address
(`aws:rds:db/core-banking-db` vs `aws:rds:db/core-banking-db-v2`) — visibly a
database recreate, not two unrelated assets. The signal keys on the governed
name; the address is a human-join diagnostic, not a match key.

Machine-readable form, so CI or a cron can gate on drift:

```bash
oscal-cli components --register data/work/meridian-components.json \
  --state data/work/meridian-iac-state.json --format json
```

```json
{
  "stale": [
    "core-banking-db",
    "fraud-models",
    "retired-iam"
  ],
  "unmapped": [
    "core-banking-db-v2",
    "new-risk-engine"
  ],
  "changed": null,
  "address_by_key": {
    "core-banking-app": "aws:ecs:service/core-banking-app",
    "core-banking-db": "aws:rds:db/core-banking-db",
    "core-banking-db-v2": "aws:rds:db/core-banking-db-v2",
    "fraud-models": "aws:sagemaker:endpoint/fraud-models",
    "new-risk-engine": "aws:lambda:function/new-risk-engine",
    "soc-siem": "siem:deployment/soc-siem"
  }
}
```

The JSON is a pure function of the two inputs, so a daily run can diff today's
signal against yesterday's and page a human only when the set actually moves.
IaC state must be refreshed (`terraform refresh`/`plan`) before you flatten it,
or the signal reflects planned-not-lived inventory.

**It is a change signal, nothing more.** `components` reads both files and
prints; it never writes to the register or the SSP, never mints a UUID, and
never claims a discovered resource satisfies a control. The governed register
stays the source of truth; the IaC snapshot is its eyes on what actually
exists. When the register is reconciled, the same stable addresses are already
in the SSP (Stage 2), so the fix is a review decision, not another re-key.

## Stage 6 — Prepare the assessor scaffold

When an IRAP assessment approaches, Meridian hands its assessor a control-matrix
scaffold. `matrix --irap` emits it from the controls in scope, with the factual
columns filled and the implementation / evidence columns left open.

### How the scaffold is built

An IRAP control-matrix scaffold is an author-facing document: the assessor
expects to see, per in-scope control, the control ID, the statement, and real
space for implementation, evidence and a finding. `matrix --irap` produces
those rows from the control data, filling the factual columns from the
catalog and leaving the judgement cells blank by design:

- **control_id:** from the control;
- **label:** from the `label` prop (only the GOV governance principles
  carry one; the numeric will often be blank);
- **statement:** the `parts.statement` prose where the catalog provides it;
- **applicability / essential_eight:** from the AU props;
- **implementation / evidence / assessor_finding:** blank by design.

Why the blank-by-design matters: the honest boundary of the entire approach
lives in this document. The scaffold lists the controls in scope and states
what ASD says about each; it never states that Meridian has implemented any
of them. The implementation, evidence and finding cells exist for the system
owner and the IRAP assessor to complete. `matrix --irap` therefore starts
with the facts and hands the judgement to people; it cannot be mistaken for
a self-assessed compliance claim.

```bash
oscal-cli matrix --irap --controls data/work/meridian-mutual-controls.json
```

```
| Control | Label | Statement | Implementation | Evidence |
|---|---|---|---|---|
| ism-0009 | — | — | _(to complete)_ | _(to complete)_ |
| ism-0043 | — | — | _(to complete)_ | _(to complete)_ |
| ism-0141 | — | — | _(to complete)_ | _(to complete)_ |
| ism-0718 | — | — | _(to complete)_ | _(to complete)_ |
| ism-1405 | — | — | _(to complete)_ | _(to complete)_ |
| ism-1507 | — | — | _(to complete)_ | _(to complete)_ |
| ism-1508 | — | — | _(to complete)_ | _(to complete)_ |
| ism-1634 | — | — | _(to complete)_ | _(to complete)_ |
| ism-1784 | — | — | _(to complete)_ | _(to complete)_ |
| ism-1984 | — | — | _(to complete)_ | _(to complete)_ |
| ism-2000 | — | — | _(to complete)_ | _(to complete)_ |
| ism-2072 | — | — | _(to complete)_ | _(to complete)_ |
| ism-2091 | — | — | _(to complete)_ | _(to complete)_ |
```

The AI rows (ism-2072, ism-2091) are in the scaffold for the same reason
they are in the SSP: they are in the boundary. Their Statement cells are
blank here because the adapted inventory does not carry the ISM's
`parts.statement` prose, exactly like the other rows; point `--catalog` at
the raw resolved baseline and the scaffold fills the real ASD statement
text for the AI controls too. The scaffold describes what is in scope; it
never asserts implementation, and the blank cells are the space where the
system owner and the assessor record what "implemented" means for model
storage and resource limits.

The boundary note applies to every row, AI included: because Meridian's
adapted inventory (`--controls`) does not carry the ISM's `parts.statement`
prose, the Statement column is blank here. When you point `--catalog` at the
raw resolved baseline, the scaffold fills the real statement text ASD
publishes (the flat inventory shape and the raw catalog shape are both
accepted; the source determines how much prose is available):

```bash
oscal-cli matrix --irap --catalog testdata/ism-catalog-irap.json
```

```
| Control | Label | Statement | Implementation | Evidence |
|---|---|---|---|---|
| ism-0009 | — | System owners, in consultation with each system's authorising officer, identify any… | _(to complete)_ | _(to complete)_ |
```

Note the `…`: the text table ellipsises the statement at a word boundary so
the row stays readable; the JSON and CSV forms carry the full prose verbatim.
The scaffold describes the controls in scope; it never asserts they are
implemented. The `_(to complete)_` cells are for Meridian's system owners and
the IRAP assessor. This is the artifact the assessor expects, produced from
the same one command on every ISM release, so the scaffold Meridian hands over
stays aligned with the baseline being assessed.

Because the AI assumption lives in the boundary (Stage 2), the AI controls
are in this scaffold by default: ism-2072 and ism-2091 appear as rows like
any other control, and the agentic concepts with no ISM anchor appear in the
accompanying boundary documentation as named gaps, not as rows with
fabricated statements. The assessor sees the same spine Meridian runs on,
AI included, with the same blank cells left for judgement.

### The assessor works in a protected workbook, and it comes back as data

The text form is for Meridian's own preparation. What Meridian actually sends
the assessor is the protected XLSX workbook, whose key cells are locked so the
essence of the assessment cannot be broken by an errant keystroke:

```bash
oscal-cli matrix --irap --controls data/work/meridian-mutual-controls.json \
  --format xlsx --out meridian-irap-scaffold.xlsx
```

The workbook locks every factual column (`control_id`, `label`, `title`,
`statement`, `applicability`, `essential_eight`); only `implementation`,
`evidence`, `assessor_finding` and `auditor_notes` are editable, and the
`assessor_finding` column carries a drop-down of the status vocabulary so the
assessor cannot record an out-of-vocabulary value. It is a binary ZIP file,
which is why `--out` is required — a workbook cannot be piped the way the text
and JSON forms can.

The assessor fills it and returns it. Meridian then brings it back into OSCAL
as an **assessment-results** document, closing the audit loop. (A filled copy
of the returned workbook is committed at
`data/work/meridian-irap-scaffold-filled.xlsx` so this step runs offline as
written; your own assessor's file goes in its place.)

```bash
oscal-cli findings --controls data/work/meridian-mutual-controls.json \
  --system core-banking --input data/work/meridian-irap-scaffold-filled.xlsx --format text
```

```
total findings: 13
assessor status counts:
  Satisfied: 1
  Partially Satisfied: 1
  Not Satisfied: 1
  Not Assessed: 10
by control:
  ism-0009: Satisfied
  ism-0043: Not Satisfied
  ism-0141: Not Assessed
  ...
```

The machine-readable form is what gets preserved long-term — a versionable,
diffable record of the assessor's findings (first three findings shown; the
remaining ten for the not-assessed controls carry just their control-id in the
same shape):

```bash
oscal-cli findings --controls data/work/meridian-mutual-controls.json \
  --system core-banking --input data/work/meridian-irap-scaffold-filled.xlsx --format json
```

```json
{
  "assessment-results": {
    "uuid": "e5829d16-8bef-46a6-aa60-4670c656e5da",
    "metadata": { "title": "Assessment results", "last-modified": "1970-01-01T00:00:00Z", "version": "1", "oscal-version": "1.2.3" },
    "import-ap": { "href": "urn:oscal-cli:assessment-instrument" },
    "results": [
      {
        "uuid": "c0d72e5d-0f7b-42b2-87fc-00f281c67b85",
        "title": "Assessment results",
        "description": "Assessment results recorded for meridian.",
        "start": "1970-01-01T00:00:00Z",
        "reviewed-controls": { "control-selections": [
          { "include-controls": [ { "control-id": "ism-0009" }, { "control-id": "ism-0043" },
                                  { "control-id": "ism-0141" } ] } ] },
        "remarks": "Records the assessor's recorded view of each control; it does not assert implementation or certification. 1 control(s) in scope carried no assessor determination and therefore no finding.",
        "findings": [
          {
            "uuid": "e5f142cd-09b1-4824-8f5c-d7a8d84a7deb",
            "title": "Finding for ism-0009",
            "description": "Board confirms supplementary controls for each system's PII interfaces.",
            "props": [
              { "name": "evidence", "value": "Board minutes 2026-Q3" },
              { "name": "assessor-status", "value": "Satisfied" }
            ],
            "target": { "type": "objective-id", "target-id": "ism-0009",
                       "status": { "state": "satisfied" } }
          },
          {
            "uuid": "87221e15-4a00-416a-b322-758f261fc911",
            "title": "Finding for ism-0043",
            "description": "Incident response plan exercised; gap on cloud provider reporting timings.",
            "props": [
              { "name": "evidence", "value": "Exercise report, plan v3" },
              { "name": "assessor-status", "value": "Not Satisfied" }
            ],
            "target": { "type": "objective-id", "target-id": "ism-0043",
                       "status": { "state": "not-satisfied" } }
          }
        ]
      }
    ]
  }
}
```

A committed, filled copy of this workbook lives at
`data/work/meridian-irap-scaffold-filled.xlsx` so the command above runs
offline as written. Three properties matter for the architect:

- **The boundary holds inside the round-trip.** The AR document records the
  assessor's *view* of each control verbatim — the implementation statements,
  the evidence, the chosen status — and carries an explicit note that it does
  not assert implementation or certification. `findings` echoes what the
  assessor recorded; it never turns a dropped-down status into a verdict.
- **Determinism makes it a diffable, long-term-evidence record.** Each finding
  uuid derives from the system + control identity, so re-ingesting an
  unchanged workbook yields identical bytes, and editing one cell changes only
  that finding. Year over year, Meridian commits the assessment results and can
  diff one assessment against the previous one line-by-line.
- **The reader fails closed.** If the workbook is not a recognised scaffold, or
  a control id is not in scope, `findings` errors rather than emitting a
  silent partial record. Columns are mapped by cell reference, so a blank cell
  cannot silently shift data onto the wrong control. (Cell protection is a
  convention Excel honours, not cryptography; the reader defensively validates
  structure regardless.)

This is where the four-model OSCAL story that chapter 3 of the training pack
tells becomes real for an Australian bank: the catalogue defines the controls,
the profile selects the baseline, the SSP is Meridian's boundary statement, and
the assessment results record what an assessor actually found.

## Stage 7 — Conformance check before anything ships

Before Meridian treats an artifact as authoritative, `validate` checks its
structure. It accepts both catalog shapes (flat `controls` and the real ISM's
nested `groups`) and exits non-zero on any problem, so it can gate CI:

```bash
oscal-cli validate --file testdata/ism-catalog.json
```

```
ok: testdata/ism-catalog.json is a conformant catalog document
```

`validate` verifies structural conformance — required elements present and
non-empty, control IDs unique. It is not the full NIST OSCAL JSON Schema, and
it says nothing about whether Meridian's controls are actually effective.
It is the lowest bar the tool enforces before any artifact is shared.

## The whole thing, piped

Because every document-taking verb accepts `-` for stdin, Meridian can close
the migration as a single pipe — legacy extraction straight into an SSP:

```bash
oscal-cli legacy --input data/work/adapter_rows.json --format controls \
  | oscal-cli ssp --controls - --system core-banking --profile "#ISM_PROTECTED" --format json
```

```json
{
  "system-security-plan": {
    "uuid": "43186bbf-5126-4e5e-808e-0b49776e2cd6",
    ...
```

That is the arc of a working year: legacy store → review queue → accepted
rows → SSP with named components → cross-framework map → quarterly diff →
component-register drift → assessor scaffold → assessment results.
AI is not a separate arc: the fraud models and the copilots entered the
spine at Stage 1 with everything else, their AI controls ride the same
quarterly diff, their addresses come from the same component register, and the
scaffold hands the assessor the same honest rows that come back as recorded
results. Each stage is individually useful; together they are a way of working
that goes from "evidence locked in spreadsheets" to "a versioned, diffable,
assessor-ready control position" — without once asserting that any of it is
true, and closing the loop when the assessor's view comes back as data.
Assessment decides that. The tool makes the discipline possible.

<!-- pack-nav -->
---
**Previous:** [← Architect session brief: OSCAL for the Australian compliance spine](08-architect-session-brief.md) · **Next:** [Where do the OSCAL files live? Choosing a git directory structure →](10-oscal-git-directory-structure.md)
<!-- /pack-nav -->

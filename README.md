# oscal-cli

A thin, demo-grade OSCAL toolchain for the **OSCAL-for-Australia** approach. It
closes the one-spine loop: ingest an ISM OSCAL catalog, apply a classification /
Essential Eight baseline, diff two ISM releases, render an author-facing
traceability matrix, evaluate a Rego cross-framework overlay, emit an OSCAL
System Security Plan, send an IRAP control-matrix scaffold to an assessor and
ingest the returned workbook as an OSCAL assessment-results document, migrate a
legacy compliance store into the spine, and signal component drift against
infrastructure-as-code.

It is intentionally **not** a GRC platform or compliance engine. It makes the
control-intake and cross-framework mapping discipline visible and versioned.

The spine, in the order a compliance year uses it:

`apply`(baseline) → `map` (cross-walk) → `ssp`(plan) → `plan` (what to assess)
→ `assess` (workbook) → `findings` (results, `--poam` for the POA&M) →
`rollup` (portfolio) → `stale` (has the baseline moved?). `diff`, `legacy`,
`components`, `component-def`, `fetch`, `validate`, `serve` and `version` sit
around that core. Each verb is small, is deterministic (same input, same
bytes), and describes or records rather than certifies.

## Start here

- [Build it](#build), then [run the chain](#the-chain-in-sixty-seconds)
- [The verbs](#verbs) — one line each, with the [long tour](docs/tour/cli.md) beside it
- Contracts: [formats, inputs and streams](#formats-inputs-and-streams), [exit codes](#exit-codes), [namespaced props](#namespaced-props)
- Working documents: [plans](#the-assessment-plan-plan), [IRAP round-trip](#irap-round-trip), [inheritance](#control-inheritance), [provenance](#what-a-document-was-computed-from), [portfolio](#portfolio-view-rollup), [staleness](#baseline-staleness)
- Other surfaces: [REST API](#rest-api-serve), [container](#run-it-in-a-container)
- Quality: [checked against the reference implementation](#checking-against-the-reference-implementation)

## The chain in sixty seconds

Seven verbs run the same story end to end — classify, plan, assess, record,
raise, watch — and every input is a local path, `-`, or an `http(s)://` URL.

```bash
# What the baseline selects, and what changed since the last release
oscal-cli apply --catalog ism.catalog.json --classification PROTECTED
oscal-cli diff  --old ism-2026.06.json --new ism.catalog.json --format json

# The system's plan, then the controls to assess and the workbook to fill
oscal-cli ssp  --controls controls.json --system meridian --profile '#ISM_PROTECTED' > meridian.ssp.json
oscal-cli plan --controls controls.json --system meridian --ssp meridian.ssp.json > meridian.assessment-plan.json
oscal-cli assess --catalog ism.catalog.json --system meridian --out meridian.irap.xlsx

# What the assessor recorded, what must be fixed, and where every system stands
oscal-cli findings --input meridian.irap.xlsx --plan meridian.assessment-plan.json > ar.json
oscal-cli findings --input meridian.irap.xlsx --plan meridian.assessment-plan.json --poam > poam.json
oscal-cli rollup --ar ar.json

# Is the plan still built for the current baseline?
oscal-cli stale --ssp meridian.ssp.json --latest v2026.12.1
```

Nothing in that sequence certifies anything: each step records what a source
said, and `stale` exits 1 rather than let a pipeline read "no version recorded"
as fresh. The long form, with every flag and a sample of each output, is
[the CLI tour](docs/tour/cli.md).

## Verbs

| Verb | What it does |
|---|---|
| `apply` | The ISM controls a classification selects, from a catalogue |
| `diff` | What changed between two catalogue releases |
| `matrix` | Traceability matrix across frameworks; `--irap` emits the assessor workbook |
| `map` | Evaluate a Rego cross-framework overlay |
| `fetch` | Download a resolved baseline from the ASD mirror, or derive the AESCSF catalogue from AEMO's workbook (`--aescsf`) |
| `ssp` | An OSCAL System Security Plan from a control inventory, with inheritance |
| `plan` | An assessment plan for the controls in scope, importing that SSP |
| `assess` | The IRAP workbook (`xlsx`) an assessor fills |
| `findings` | Assessment results from a filled workbook; `--poam` adds the POA&M |
| `rollup` | Several assessment-results documents side by side |
| `report` | The report model a branded DOCX/PDF/wiki page is rendered from |
| `stale` | Whether a baseline version still holds (exit 1 when it does not) |
| `trend` | Two snapshots compared: closed, reopened, still-open, new, dropped |
| `remediate` | A client's response merged into the POA&M, append-only |
| `overdue` | The risks past their deadline, most late first (exits 1 when any is late) |
| `components` | A component register checked against IaC state |
| `component-def` | A component definition as a catalogue or OSCAL view, per provider with `--dir` |
| `legacy` | Normalise PDF/Word/Excel/Confluence extractions into the spine |
| `validate` | Structural conformance, and an explicit note on what it skips |
| `publish` | The report as a Confluence Cloud page, updating only pages it created |
| `serve` | The same verbs over HTTP, with a token |
| `version` | Which build produced a document |
| `help` | The flag reference: one verb with `help <verb>`, or every verb |

Every verb's flags: `oscal-cli help <verb>`; `oscal-cli help` for the lot.

## Formats, inputs and streams

Every verb except `fetch` takes `--format`; an unrecognised value is a usage
error, never a silent fallback.

| Verb | Default | Also |
|---|---|---|
| `apply` `diff` `matrix` `map` `components` `legacy` `validate` `stale` `rollup` | `text` | `json`; `matrix`/`map` add `csv`; `matrix --irap` adds `xlsx` |
| `ssp` `plan` `findings` `component-def` | `json` | `text` (a human summary); `component-def --dir` adds `jsonl` |
| `assess` | `xlsx` | `text`, `json` |
| `report` | `json` | `text`; `md`, `html`, `docx`, `pdf` need `--brand` (pdf also an engine) |

Every document the tool authors carries the four metadata keys OSCAL requires —
`title`, `last-modified`, `version`, `oscal-version` — with `last-modified`
resolved in this order: `--last-modified` (RFC 3339 with a timezone), then
`SOURCE_DATE_EPOCH`, then a fixed sentinel (`1970-01-01T00:00:00Z`) that keeps
output byte-identical across runs. When the sentinel lands in a document the CLI
says so on stderr, so a placeholder is never mistaken for the date it was
written. `oscal-version` is stamped `1.2.3`, the model the fixtures and the ISM
catalogs declare.

Every input flag accepts a local path, `-` (stdin), or an `http(s)://` URL —
catalogue, controls, policy, file, old/new and input alike — so a remote
catalogue needs no download step and the verbs pipe together:

```bash
./bin/oscal-cli validate --file https://example.com/catalog.json
curl -s https://example.com/catalog.json | ./bin/oscal-cli validate --file -
```

## Exit codes

Every verb uses the same three codes, so a pipeline can branch on the result:

| Code | Meaning | Typical cause |
|---|---|---|
| 0 | the verb did what was asked | a document written, a check passed |
| 1 | the input was unusable | an invalid document, a fetch that failed, no controls in scope |
| 2 | the invocation was wrong | unknown verb, missing required flag, unknown `--format` or `--version` |

A 2 means fix the job; a 1 means look at the data.

## Namespaced props

Every prop this toolchain invents is namespaced. That is not decoration: a bare
`props[].name` is constrained by the model it sits in, and a name outside the
allowed set invalidates the whole document. Measured against OSCAL 1.2.3, the
constraints we have hit are:

| Where | Allowed bare names | Our props |
|---|---|---|
| `metadata.props` | `keywords`, `marking` | `generator`, `system-id`, `baseline-version`, `input-*` |
| finding `props` | `marking` | `implementation`, `evidence`, `assessor-status`, `assessor-finding` |
| component `props` | a fixed asset list (`inherited-uuid`, `label`, `asset-id`, …) | `capability` |
| catalog control `props` | `alt-identifier`, `label`, `marking`, `sort-id`, `status` | (none — provenance lives on the component-definition) |
| `poam-item.props` | `marking` | `control-id`, `owner`, `due`, `assessor-status`, `evidence`, `assessment-results-uuid` |
| `by-component.props` | `marking` | `inheritance` |

All of those are emitted as `{"name": "<local>", "ns": "https://github.com/monch1962/oscal-cli/ns/au"}`
and read back as `au:<local>` internally, because OSCAL prop names are tokens and
a colon is not allowed in one. Six separate defects came from getting this wrong;
treat the rule as a load-bearing invariant, not a style choice.

## The assessment plan (`plan`)

An assessment-results document has to name the plan it responds to. `plan` issues
that plan — the system security plan being assessed and the controls in scope —
before the workbook goes out:

```bash
./bin/oscal-cli plan --controls data/work/meridian-mutual-controls.json \
  --system meridian --ssp ./meridian.ssp.json > meridian.assessment-plan.json

./bin/oscal-cli findings --controls data/work/meridian-mutual-controls.json \
  --system meridian --input returned.xlsx --plan meridian.assessment-plan.json
```

`findings --plan` sets `import-ap` to the plan (a reference that resolves, not a
URN nobody serves) and refuses a workbook whose rows fall outside the plan's
scope — it fails, naming the control ids. Without `--plan` nothing changes.

The plan deliberately carries scope and nothing else: no tasks, assessment
platforms or evidence expectations, because this toolchain does not hold those
facts. Its remarks say so.

## Publishing to Confluence (`publish`)

The same report model becomes a wiki page:

```bash
./bin/oscal-cli publish --ar meridian.assessment-results.json \
  --brand report/brand/standard/brand.json \
  --space SEC --base https://acme.atlassian.net --dry-run
```

`--dry-run` says what would be sent — title, space, body size, digest, record
path — without a token or a request. A real publish takes the API token from
`CONFLUENCE_TOKEN` and the account email from `--email` or `CONFLUENCE_EMAIL`.

The safety rule is narrow on purpose: **the tool updates only pages it created.**
A record (`<ar>.confluence.json`, or `--state`) stores the space, title, page id
and content digest. On the next publish, identical content is a no-op; changed
content updates that page and bumps its version; and a page with the same title
that has no record is refused rather than overwritten, because a title collision
is how one client's findings end up in another client's wiki.

## IRAP round-trip

`matrix --irap --format xlsx` emits a **protected** workbook an IRAP assessor
can fill in without breaking the structure. The factual columns
(`control_id`, `label`, `title`, `statement`, `applicability`,
`essential_eight`) are locked; only `implementation`, `evidence`,
`assessor_finding` and `auditor_notes` are editable. The sheet blocks
insert/delete of rows, columns and sheets, `assessor_finding` carries a
drop-down of the status vocabulary (`Satisfied`, `Not Satisfied`,
`Partially Satisfied`, `Not Assessed`), and an `Instructions` sheet states the
contract. The workbook is a scaffold, never an assessment: it lists the
controls in scope and records the assessor's view, it does not assert
implementation.

```bash
./bin/oscal-cli matrix --irap --catalog testdata/ism-catalog-irap.json \
  --format xlsx --out scaffold.xlsx     # xlsx is a binary ZIP: --out is required
```

Send the workbook to the assessor. When it comes back populated, `findings`
ingests it back into an OSCAL **assessment-results** document you can commit
and preserve:

```bash
./bin/oscal-cli findings --catalog testdata/ism-catalog-irap.json \
  --system core-banking --input scaffold.xlsx --format json
# --format text prints a per-status summary
```

A row the assessor left without a determination produces no finding — OSCAL has only
`satisfied` and `not-satisfied`, and inventing either would assert something they did
not say. The control stays in `reviewed-controls`, and the result remarks record how
many were unassessed.

The AR document is deterministic (same input always produces the same bytes),
so it diffs cleanly across revisions; each finding's uuid is derived from the
system+control+component identity, so editing one cell updates only that
finding. The record carries an honesty note: it is the assessor's recorded
view of each control, not a certification.

Evidence is a label in the workbook. Point `--evidence-dir` at the artefacts and
each label becomes a machine-followable reference: the file whose name matches the
label (lower-cased, non-alphanumerics to dashes) is hashed, and the finding links
to it in `back-matter` with `sha256` and the file's date. The digest is stable
across machines; the date is the file's own modification time, so an evidence
run is reproducible in every field except `recorded-at` — which is a fact about
the file, not about the run. A label with no matching
file stays an *unverified reference* — the document says `assessor-recorded`
rather than inventing proof.

`--poam` turns the same workbook into the document the finding is only half of:
an OSCAL plan of action and milestones, one item per control the assessor did
not find satisfied, each carrying the control id, the assessor's status, their
evidence, and — when the workbook supplies them — the remediation owner and due
date (columns `owner` and `due`; both optional, and an item with neither is
still recorded rather than invented into a complete-looking plan). The findings reader fails closed
if the workbook is not a recognised scaffold, and maps columns by cell
reference so an auditor who leaves a cell blank cannot silently shift the
data.

The POA&M is a tracker, not a to-do list: each item is paired with a `risk`
carrying the model's own `status` (`open`), a `deadline` when the workbook's due
date is an ISO date — and no deadline when it is not, because "next quarter" is
a note, not an instant — and one `remediation` at `lifecycle: planned` naming the
owner. The item points at its risk with `related-risks`, which is what lets a
later response update the risk without touching the assessment it came from.

## Remediation round-trip (`remediate`)

The assessment is evidence; the POA&M is the living record. `remediate` merges
the client's response into it, and never touches the assessment:

```bash
./bin/oscal-cli remediate --poam meridian.poam.json \
  --input meridian.remediation-response.xlsx --out meridian.poam.json --by alice
```

The response sheet is a spreadsheet, because that is what clients fill in:
`control_id`, `remediation_status` (one of the model's six values), `completed_on`,
`evidence`, `note`. Every change appends a **risk-log entry** — status-change,
start, end, who logged it — so the document says what happened and when.

The rules are the feature:

- forward transitions are routine; `closed → remediating` is a reopen and needs a
  note; `closed → open` is refused (a reopened risk is being worked on);
- `closed` needs `completed_on` and `evidence`, and appends a `completed`
  remediation;
- a deviation status needs a reason, because one without is an audit finding of
  its own;
- an unknown control is an error naming it — a mismatched workbook, not a row to
  skip;
- re-running the same response changes nothing, byte for byte;
- a POA&M with no generator record is refused: merging into somebody else's plan
  is how a client's register gets rewritten.

## Reading the plan back (`overdue`)

The POA&M is the living record; `overdue` is the view that makes it a standing
agenda item:

```bash
./bin/oscal-cli overdue --poam meridian.poam.json --as-of 2026-06-30
```

It lists the risks whose deadline has passed and which are not closed, most late
first, with the owner and the rating. `--as-of` defaults to today, or to
`SOURCE_DATE_EPOCH` when that is set, so a run can be replayed.

The exit code is 1 when anything is late — that is deliberate: a CI job or a
Monday cron can fail on it, and a team that ignores a red build is a different
problem from one that has no signal.

The rating travels with the risk. The workbook's `severity`, `likelihood` and
`impact` are recorded on the assessment-results as props, and the POA&M now
carries them on the risk object, so the tracker can rank itself instead of
depending on the assessment document sitting beside it.

## Control inheritance

When `ssp --component-def` supplies a provider's definition, a control that
definition records is bound to **that component**, not to the system:

```json
"implemented-requirements": [{
  "control-id": "ism-1637",
  "by-components": [{
    "component-uuid": "<aws-kms uuid>",
    "implementation-status": { "state": "planned" },
    "props": [{ "name": "inheritance", "ns": "https://github.com/monch1962/oscal-cli/ns/au", "value": "inherited" }]
  }]
}]
```

The state stays the same non-assertive `planned` every requirement carries:
the component-definition records the control as *supported*, and this plan
records that claim without verifying it — the binding and the `inheritance`
prop carry the coverage signal, not an implementation assertion.

Everything else keeps the honest self-binding (`this-system`, `planned`) with a
description saying the plan does not characterise the implementation. Several
providers covering one control are all bound, ordered by component uuid, so the
output stays deterministic. The requirement's uuid is derived from (system,
control) and does not move when a provider is added; only the binding does.

The `inheritance` prop is namespaced because a bare prop name is constrained by
the model — the lesson that made every authored document invalid until it was
fixed.

An inherited control is the provider's to evidence, so `findings` can leave those
rows out — but only the SSP knows which they are, and the exclusion is reported
rather than silent:

```bash
./bin/oscal-cli findings --controls … --system meridian --input returned.xlsx \
  --ssp meridian.ssp.json --exclude-inherited
# note: excluded 1 inherited control(s): ism-0009
```

Without `--ssp` the flag is refused: a workbook cannot know what is inherited.

## What a document was computed from

Every `findings` run records its inputs by **digest**, not by path:

```json
"metadata": { "props": [
  { "name": "generator", "ns": "…/ns/au", "value": "oscal-cli dev" },
  { "name": "input-workbook", "ns": "…/ns/au", "value": "9f2c…" },
  { "name": "input-controls", "ns": "…/ns/au", "value": "41ab…" },
  { "name": "input-plan", "ns": "…/ns/au", "value": "7d0e…" }
] }
```

A path says where a file sat on one machine; a digest survives moving it and lets
a reader confirm they are looking at the same catalogue and workbook. Together
with `oscal-cli version` and the evidence digests, an assessment-results document
names its whole provenance chain without asserting anything about reality.

## Portfolio view (`rollup`)

One assessment-results document answers for one system. `rollup` puts several
side by side:

```bash
./bin/oscal-cli rollup --ar meridian.json --ar core-banking.json --format text

system        scope  satisfied  not-satisfied  undetermined  last-modified
core-banking  12     10         1              1             1970-01-01T00:00:00Z
meridian      13     9          2              2             1970-01-01T00:00:00Z
```

`undetermined` is scope minus the findings the assessor actually recorded, so the
column an officer reads last is the one that says how much nobody looked at. A
document with no `system-id` still appears — as `(unidentified)` — because a
portfolio that refuses to load because of one old file helps nobody; a file that
is not assessment-results is an error, named, because silently skipping it would
make the view look complete.

## Reports (`report`)

`report` builds the model a client document is rendered from: title, client,
marking, a summary (scope, satisfied, not-satisfied, undetermined), the
exceptions the assessor actually recorded, and the whole scope as an appendix.

```bash
./bin/oscal-cli report --ar meridian.assessment-results.json \
  --client "Example Client Pty Ltd" --marking PROTECTED --format json
```

Undetermined is counted, never listed as a failure: nobody said it failed. The
model carries the assessment-results' own vocabulary and a fixed notice — it
does not assert compliance, because a rendered sentence is still the tool
speaking. Every output format is a view of this model, so the summary, the
appendix and the wiki page cannot disagree.

`--format docx` renders it through a **brand pack** — three files in
[report/brand/](report/brand/README.md), not compiled into the binary:

```bash
./bin/oscal-cli report --ar meridian.assessment-results.json \
  --client "Example Client Pty Ltd" --marking PROTECTED --format docx \
  --brand report/brand/standard/brand.json --out meridian-report.docx
```

The pack's `reference.docx` supplies Word styles, fonts, colours and
header/footer; its `layout.md.tmpl` supplies structure. A client pack is a copy
of the directory with its own branding — a commit, not a build. Rendering uses
**pandoc** (a runtime dependency, never vendored); `report --doctor` says whether
the machine can render, and the output is byte-identical across runs because the
renderer sets `SOURCE_DATE_EPOCH`. A pack is checked before it is used —
`report --check-template --brand PACK` fails on a layout that does not render,
a missing notice, a reference document that is not a `.docx`, or an image the
document would fetch from the internet.

`--format md` gives that same layout as Markdown, `--format html` as a standalone
page, and `--format pdf` renders it
through whichever engine the machine has — LibreOffice converting the DOCX (best
fidelity) or a Chromium browser printing the HTML:

```bash
./bin/oscal-cli report --ar ar.json --format md \
  --brand report/brand/standard/brand.json > report.md

./bin/oscal-cli report --ar ar.json --format pdf --pdf-engine auto \
  --brand report/brand/standard/brand.json --out report.pdf
```

PDF is reproducible too, and by a measured route rather than luck: the browser
stamps `/CreationDate` and `/ModDate` with the clock, those strings are a fixed
length, so they are replaced in place — no offset moves, and two runs are
byte-identical.

## Trend (`trend`)

One document says where a system stands. Two say whether the assessment was
worth doing:

```bash
./bin/oscal-cli trend --old meridian-2025.assessment-results.json \
  --new meridian-2026.assessment-results.json
```

```text
control      was             now             change           severity  owner
ism-0043     not-satisfied   satisfied       closed           high      alice
ism-1405     not-satisfied   not-satisfied   still-open       high
ism-0009     satisfied       not-satisfied   reopened         medium    bob
```

Six transitions, because they are six different conversations: **closed**
(the fix held), **reopened** (it did not), **still-open** (nobody acted),
**still-satisfied**, **new** (scope arrived), **dropped** (scope left — which may
be good, or may be a system quietly going out of scope). `--format json` gives
the same rows for a dashboard.

## Baseline staleness

An SSP built against an ISM release keeps claiming that baseline forever. Record
the version when you build, then check it in CI:

```bash
./bin/oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian --profile '#ISM_PROTECTED' --baseline-version v2026.09.4 \
  --format json > meridian.ssp.json

./bin/oscal-cli stale --ssp meridian.ssp.json --latest v2026.12.1
# stale: built for v2026.09.4, latest is v2026.12.1   (exit 1)
```

The version is a namespaced metadata prop, so it survives any tool that round-trips
OSCAL props. `stale` exits 1 when the plan is behind **and** when the plan records
no version at all: "cannot tell" is not "fresh", and a CI gate must not read it
that way. `--format json` gives `{recorded-baseline, latest-baseline, stale}` for
a dashboard.

## System components change signal

`components` diffs a governed component register against an IaC state snapshot,
so a static register stays in step with infrastructure-as-code:

```bash
./bin/oscal-cli components --register data/work/meridian-components.json \
  --state data/work/meridian-iac-state.json
# stale: components the register claims but IaC no longer declares
# unmapped: resources IaC found that the register has not adopted
# changed: components whose type differs between register and IaC
```

Both files are plain JSON arrays of `{"name","type"}`, with an optional
`"address"` holding a stable IaC reference (a Terraform address or ARN); flatten
your tool's output to that shape first. When an address is present on either
side it is printed beside each drifted name, so a rename reads as two rows
sharing an intent instead of opaque stale+unmapped noise. `--format json` emits
`{"stale":[],"unmapped":[],"changed":[],"address_by_key":{}}` for CI. Diffing
keys on the governed name only; the address is a human-join diagnostic.

It is a change signal only: it never writes to the register or the plan, and
never claims a discovered resource satisfies a control. Component addresses can
ride onto the SSP itself with `ssp --components name=uuid@terraform-address:<addr>`,
as OSCAL props — the sanctioned extension surface — with the uuid passed through
verbatim, because linking an asset to a stable identity stays the author's job.

## Resolved-profile catalogs and flattening

The real ISM OSCAL published by ASD is deeply nested (catalog → groups → …
→ controls). `ingest` handles both shapes:

- flat `controls` arrays (the included fixtures), and
- nested `groups` (the real ISM), which it flattens into a single control list.

The mirror publishes a `-resolved-profile_catalog` per classification and per
Essential Eight level. These are *already filtered* to the baseline, so picking
the right artifact IS the selection step. No client-side re-mapping needed.

## Framework coverage

The spine is the ISM; every other Australian framework is an overlay, never a
separate control model. `data/au_mapping.rego` covers **23 overlay ids across 16
frameworks** in three classes:

- **spine-native** — a real OSCAL catalogue: ISM, Essential Eight, AESCSF.
- **overlay-mappable** — obligations mapped onto ISM controls by `props`: PSPF,
  APRA CPS 234 and CPS 230, SOCI CIRMP and SoNS, Privacy Act/APPs, the eight
  state and territory public-sector policies, Defence DSPF, the Hosting
  Certification Framework, My Health Records s75, Digital ID accreditation,
  Australian AI guidance, and TEQSA.
- **metadata-only** — Cyber Security Act 2024 reporting clocks and device
  standards, carried as props rather than invented controls.

```bash
./bin/oscal-cli map --controls testdata/controls-au-frameworks.json --policy data/au_mapping.rego
```

[`docs/frameworks.md`](docs/frameworks.md) is the authoritative table: trigger
props, custodian, version, and the frameworks deliberately not covered (TSSR's
obligations ceased; the Scams Prevention Framework codes are not final).

AESCSF is the one catalogue that is neither ASD's nor committed. AEMO publishes
it as an XLSX, so `fetch --aescsf` verifies the source digest against
`data/aescsf/source.lock`, extracts the practices, and caches the OSCAL catalogue
under `build/` — licence and drift, not convenience (see `data/aescsf/README.md`).

```bash
./bin/oscal-cli fetch --aescsf
./bin/oscal-cli matrix --irap --catalog build/aescsf/current/aescsf-v2-lite-catalog.oscal.json --format csv
```

A mapping means a control *contributes to* an obligation, never that it
*satisfies* the framework: that call belongs to the assessor and the authorising
officer.

## REST API (`serve`)

Every verb is also exposed over HTTP by `oscal-cli serve`, so a pipeline can
drive the same toolchain without a shell. It binds to `127.0.0.1:8080` by
default; binding beyond loopback **requires** `--token`, because the token is
the only access control it has. Inputs are documents, not paths: catalogs,
control arrays and policies travel as JSON in the request body (workbooks as
base64).

```bash
./bin/oscal-cli serve -addr 127.0.0.1:8080                          # loopback, no token needed
./bin/oscal-cli serve -addr 0.0.0.0:8080 --token "$SERVE_TOKEN"     # beyond loopback: token required
curl -s -H "Authorization: Bearer $SERVE_TOKEN" localhost:8080/validate -d '{"document": {...}}

# POST JSON to any endpoint; the document is the body, the format is a field.
curl -s localhost:8080/validate -d '{"document": {"catalog": {...}}}'
curl -s localhost:8080/ssp -d '{"controls": [...], "system": "core-banking", "profile": "#ISM_PROTECTED"}'
curl -s localhost:8080/plan -d '{"controls": [...], "system": "core-banking", "ssp": "meridian.ssp.oscal.json"}'
curl -s localhost:8080/rollup -d '{"ars": [{"name": "a.json", "data": {...}}]}'
curl -s localhost:8080/stale -d '{"ssp": {...}, "latest": "v2026.09.4"}'
curl -s localhost:8080/fetch?classification=PROTECTED      # GET, returns the catalog JSON
curl -s localhost:8080/version                             # GET, names the build
curl -s localhost:8080/ -o /dev/null                       # GET / lists every endpoint
```

Endpoints: `/apply` `/diff` `/matrix` `/matrix/irap` `/map` `/ssp` `/findings`
`/report` `/components` `/component-def` `/assess` `/legacy` `/validate` `/plan` `/rollup`
`/stale` `/version` `/fetch` — each mirrors the CLI verb of the same name, with
a `format` field selecting `text|csv|jsonl|xlsx` (default `json`). A request
body is capped at 64 MB and an unrecognised `format` is a 400, never a silent
fallback.

When `--token` is set, every request needs `Authorization: Bearer <token>`
(compared in constant time); a missing or wrong token is a 401 with
`WWW-Authenticate`. A 4xx body quotes your own error so you can fix the request;
a 5xx body is a stable message (`upstream fetch failed`, `internal error`) and the
detail goes to the server's stderr, so internal paths never reach a client.
Browser-initiated requests (any `Origin` header) are refused, and while bound to
loopback a non-loopback `Host` is refused too.

The API and the CLI share one findings pipeline, so the API enforces the same
plan-scope and inheritance rules — a document is not more trustworthy for having
arrived over HTTP. `POST /report` returns the report model; there is no
`/publish` endpoint on purpose, because publishing writes to a system the firm
does not own, with a credential, and that stays an act at a laptop.


## Run it in a container

The image is a scratch build with the binary and CA certificates, no shell; the
Dockerfile is engine-agnostic. [Build and use it](docs/tour/container.md) —
including what the image deliberately does not carry.

## Checking against the reference implementation

`validate` here is structural: it does not run the Metaschema constraint tier, and
that tier is where real defects have hidden (an implemented-requirement with no
`by-component`, a prop name carrying a colon, a control with no `statement`). A
weekly workflow runs the committed documents through the reference
implementation instead:

```bash
demo/scripts/reference-validate.sh /path/to/reference/bin/oscal-cli
```

It pins the reference build by version *and* digest and validates every
committed document **with constraints on**. The SSP, the assessment plan and the
assessment results form a chain of relative imports (catalogue ← SSP ← plan ←
results) that resolve from where they are committed, so the weekly job checks
the chain end to end rather than one file at a time.

## Design

Target: one OSCAL catalog (the ISM) + overlays, `props`-tagged in namespaces this
toolchain owns. OSCAL restricts a prop name to a token, so the namespace lives in
the prop's `ns` field and the name is only the local part — an emitted prop reads:

```json
{ "name": "classification", "ns": "https://github.com/monch1962/oscal-cli/ns/au", "value": "PROTECTED" }
```

The `prefix:name` shorthand below (and in the code) is a label, not the wire
name; the tool still accepts the old prefixed form on input, so existing
catalogues keep loading.

- `au:classification`: NC / OFFICIAL:Sensitive / PROTECTED / SECRET / TOP_SECRET
- `au:essential-eight`: ML1 | ML2 | ML3
- `au:sector`: energy | health | transport | finance | government | …
- `au:regulator`: asd | apra | home-affairs (PSPF) | cisc (SOCI)
- `apra:notification-hours`: 24 / 72 / 480 / 20-business-days (on assessment results)
- `cirmp:applicable`: baseline | enhanced

The cross-framework traceability matrix is generated by grouping controls by
their regulator/sector props: the same ISM control can satisfy ISM + PSPF +
CPS 234 + SOCI together, without duplication.

## Layout

The tree, and what each package owns, is in
[CONTRIBUTING.md](CONTRIBUTING.md#layout).

## License

[MIT](LICENSE). The software (Go toolchain, renderers, CLI) is MIT-licensed. The
overlay map (`data/au_mapping.rego`) and any ISM↔PSPF↔APRA↔SOCI cross-walk are
illustrative of the approach and are not regulator-verified; they are excluded
from the software licence (see LICENSE and CONTRIBUTING.md for the boundary).

See [docs/](docs/README.md) for the full documentation index — the five
persona packs, the client-ready migration plan, the connectors guide, and the
implementation plans. Also see
[CONTRIBUTING.md](CONTRIBUTING.md) for working conventions,
[SECURITY.md](SECURITY.md) for the supported threat model,
[docs/legacy-extraction-schema.md](docs/legacy-extraction-schema.md) for the
intermediate schema the `legacy` verb consumes, and
[docs/implementation-plan.md](docs/implementation-plan.md) for the client-ready
migration plan, and
[docs/oscal-training-pack/](docs/oscal-training-pack/README.md) for a
six-hats-structured OSCAL training pack for experienced security architects
(the OSCAL models, the AI RMF in OSCAL, adoption paths, and an honest
comparison against the alternatives), and
[docs/assessor-pack/](docs/assessor-pack/README.md) for the assessor's side of
the spine — the OSCAL models, who produces each JSON, the Excel feedback loop
that turns findings into an assessment-results document, and how the same JSON
drives stakeholder artefacts, and
[docs/devops-pack/](docs/devops-pack/README.md) for the
platform/DevOps engineer's side — how `legacy`, `ssp`, and `components`
operate the toolchain day to day, the migration path with its review queue,
and the drift signal against IaC, and
[docs/baseline-pack/](docs/baseline-pack/README.md) for the baseline and
cross-walk owner's side — owning the ISM baseline and the ISM-to-framework
cross-walk, absorbing the quarterly ISM diff, and the named-owner review
cadence that keeps the map honest, and
[docs/authorising-officer-pack/](docs/authorising-officer-pack/README.md) for
the authorising officer's side — reading the SSP, the assessment results, and
the cross-walk to make the approval call.

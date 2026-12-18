# oscal-cli

**What is this?** OSCAL is a NIST data format for exchanging compliance
documents. This toolchain reads, writes and validates those documents for you —
you do not need to know the format to read the outputs (every verb prints plain
text by default). The pieces in plain English: **catalog** = your control
library, **profile** = your chosen baseline, **SSP** = your security story,
**assessment-results** = your audit trail, **POA&M** = your remediation list.
Prefer a guided walkthrough? Run `bash demo/scripts/run-demo.sh` (build first:
`go build ./cmd/oscal-cli`) or open the wizard in a browser with
`oscal-cli serve`.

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
`self-assess` (score your own controls against an AESCSF Security Profile) →
`rollup` (portfolio) → `stale` (has the baseline moved?). `pack` (a
reviewer-editable evidence-pack scaffold from a resolved composite catalog),
`summarise` (the whole catalogue read as pillars, not a spreadsheet), `diff`,
`legacy`, `components`, `component-def`, `fetch`, `validate`, `serve` and
`version` sit around that core. Each verb is small, is deterministic (same
input, same bytes), and describes or records rather than certifies.

## Start here

- [Build it](#build), then [run the chain](#the-chain-in-sixty-seconds)
- [The verbs](#verbs) — one line each, with the [long tour](docs/tour/cli.md) beside it
- Using it: [formats, inputs and streams](docs/guide/01-using-it.md#formats-inputs-and-streams),
  [exit codes](docs/guide/01-using-it.md#exit-codes),
  [namespaced props](docs/guide/01-using-it.md#namespaced-props),
  [REST API](docs/guide/01-using-it.md#rest-api-serve),
  [container](docs/guide/01-using-it.md#run-it-in-a-container)
- Working documents: [plans](docs/guide/02-assessment.md#the-assessment-plan-plan),
  [IRAP round-trip](docs/guide/02-assessment.md#irap-round-trip),
  [inheritance](docs/guide/02-assessment.md#control-inheritance),
  [provenance](docs/guide/02-assessment.md#what-a-document-was-computed-from)
- The living record: [remediation](docs/guide/03-remediation.md#remediation-round-trip-remediate),
  [what is overdue](docs/guide/03-remediation.md#reading-the-plan-back-overdue)
- Reporting: [reports](docs/guide/04-reporting.md#reports-report),
  [Confluence](docs/guide/04-reporting.md#publishing-to-confluence-publish),
  [portfolio](docs/guide/04-reporting.md#portfolio-view-rollup),
  [trend](docs/guide/04-reporting.md#trend-trend)
- Catalogues: [frameworks](docs/guide/05-catalogues.md#framework-coverage),
  [staleness](docs/guide/05-catalogues.md#baseline-staleness)
- Quality: [checked against the reference implementation](docs/guide/06-verification.md#checking-against-the-reference-implementation)
- Web UI: [the wizard-driven interface spec](docs/webui/SPEC.md) (personas, wizard flows, backend mapping); `serve` serves it at `GET /` — see [REST API](docs/guide/01-using-it.md#rest-api-serve)

## Build

Go 1.27 or newer. Nothing else is needed for the core:

```bash
go build -o bin/oscal-cli ./cmd/oscal-cli
go test ./...
./bin/oscal-cli version
```

Reports need an optional engine, detected at runtime: `pandoc` for DOCX, and a
Chromium browser or LibreOffice for PDF. `oscal-cli report --doctor` says what
this machine can do, and never guesses. To run it without installing anything,
see [the container](docs/guide/01-using-it.md#run-it-in-a-container).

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
| `pack` | A reviewer-editable evidence-pack scaffold from a resolved composite catalog (e.g. CIRMP+AESCSF+SOCI): factual cells locked, assessor columns blank; `xlsx` needs `--out` |
| `summarise` | A framework catalogue (e.g. SHIELD-AI) as a human-readable summary: controls grouped by pillar, with statements, objectives, maturity rubrics and ISM anchors |
| `map` | Evaluate a Rego cross-framework overlay; `--format oscal` emits it as a native OSCAL Mapping document |
| `fetch` | Download a resolved baseline from the ASD mirror, or derive the AESCSF catalogue from AEMO's workbook (`--aescsf` Lite, `--aescsf-core` full V2 Framework Core) |
| `ssp` | An OSCAL System Security Plan from a control inventory, with inheritance |
| `plan` | An assessment plan for the controls in scope, importing that SSP |
| `assess` | The IRAP workbook (`xlsx`) an assessor fills |
| `self-assess` | Score your own controls against an AESCSF Security Profile (sp-1/2/3): assessment-results or assessment-plan, plus the weak-link MIL rollup |
| `findings` | Assessment results from a filled workbook; `--poam` adds the POA&M |
| `rollup` | Several assessment-results documents side by side |
| `resolve` | The NIST profile-resolution engine: import several catalogues (or nested profiles), select by id/glob, and apply merge + alter + set-parameter directives into one deterministic assessed control list |
| `profile` | Author an OSCAL profile from a catalogue + a control pick list (the author half of the author/resolve symmetry); fails if a picked control is not in the catalogue |
| `report` | The report model a branded DOCX/PDF/wiki page is rendered from |
| `stale` | Whether a baseline version still holds (exit 1 when it does not) |
| `trend` | Two snapshots compared: closed, reopened, still-open, new, dropped |
| `remediate` | A client's response merged into the POA&M, append-only |
| `overdue` | The risks past their deadline, most late first (exits 1 when any is late) |
| `components` | A component register checked against IaC state |
| `component-def` | A component definition as a catalogue or OSCAL view, per provider with `--dir` |
| `legacy` | Normalise PDF/Word/Excel/Confluence extractions into the spine |
| `validate` | Structural conformance; `--full` also checks the document against the pinned NIST OSCAL JSON Schema for its model (strict, reference-schema verdict) |
| `publish` | The report as a Confluence Cloud page, updating only pages it created |
| `serve` | The same verbs over HTTP, with a token |
| `version` | Which build produced a document |
| `help` | The flag reference: one verb with `help <verb>`, or every verb |

Every verb's flags: `oscal-cli help <verb>`; `oscal-cli help` for the lot.

## Where the detail lives

The chains, the verbs and the contracts stay here. Everything longer lives in `docs/guide/`, one file per job, so this page stays a map rather than a manual.

| Guide | What it covers |
|---|---|
| [Using it: formats, streams and surfaces](docs/guide/01-using-it.md) | Every input and output, the exit codes a pipeline can branch on, the prop namespace, and the two ways to run the tool other than the CLI. |
| [The assessment: plan, results and inheritance](docs/guide/02-assessment.md) | The documents an assessment produces and what each one is allowed to claim. |
| [Remediation: the living record](docs/guide/03-remediation.md) | The POA&M as a tracker rather than a to-do list, and reading it back as a standing agenda item. |
| [Reporting and portfolios](docs/guide/04-reporting.md) | One model, several views: Word, PDF, HTML, Markdown, Confluence — plus the portfolio and trend views across assessments. |
| [Catalogues, frameworks and drift](docs/guide/05-catalogues.md) | What the tool knows about the ISM and the frameworks around it, how resolved profiles are flattened, and the two signals for change. |
| [Checking the output](docs/guide/06-verification.md) | How the emitted documents are held to the reference implementation and to the published schema. |

The persona packs in [`docs/`](docs/) are written as reading orders: every document ends with links to the one before and after it, checked by a test, so a pack can be read from the top without a contents page in hand. Design notes for decisions not yet shipped are in [`docs/plans/`](docs/plans/).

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

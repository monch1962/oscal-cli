# Documentation index

Everything under `docs/` explains one tool (the `oscal-cli` spine) to a
specific audience, or records a specific decision about how it is built. This
file is the map: which document is for whom, what it assumes, and how it links
to the rest.

The tool itself is described at the [repository root](../README.md); that
README documents the verbs, the layout, and the container image. What follows
is the deeper material.

There is one idea underneath all of it. One ISM control can satisfy several
framework obligations at once (PSPF, APRA CPS 234, SOCI CIRMP, Essential
Eight — and the 2026 expansion: Privacy Act/APPs, CPS 230, the state and
territory policies, DSPF, HCF, Digital ID and more), so the catalogue is the
spine and every other framework is an overlay expressed as rules over that same
catalogue. The documentation keeps returning to that idea from different
audiences. [`frameworks.md`](frameworks.md) is the precise list.

## Quick orientation

| Path | What it is | Written for |
|---|---|---|
| [`architect-pack/`](architect-pack/README.md) | The decision pack | Security architects in a review |
| [`oscal-training-pack/`](oscal-training-pack/README.md) | A six-hats course on the models | Security architects learning OSCAL |
| [`assessor-pack/`](assessor-pack/README.md) | The assessor walkthrough | Independent security assessors |
| [`devops-pack/`](devops-pack/README.md) | The operator walkthrough | Platform / DevOps engineers |
| [`baseline-pack/`](baseline-pack/README.md) | The owner walkthrough | GRC analysts, baseline owners |
| [`authorising-officer-pack/`](authorising-officer-pack/README.md) | The decision-maker walkthrough | Authorising officers |
| [`instance-assessment-pack/`](instance-assessment-pack/README.md) | The cloud/Kubernetes instance assessment | Assessors & engineers assessing a real deployment |
| [`tour/`](tour/cli.md) | The long-form CLI tour (every verb) and container tour | Anyone who wants a runnable example per verb |
| [`demo/`](../demo/README.md) | The end-to-end offline walkthrough | All seven personas, one system (Meridian Mutual) |
| `implementation-plan.md` | The client-ready migration plan | The working team and its project owner |
| `connectors-guide.md` | The reference connector + adaptation | Developers building per-format adapters |
| `legacy-extraction-schema.md` | The intermediate schema contract | Adapter builders and reviewers |
| `plans/` | Implementation decision records + plans | The team maintaining the tool |

## The persona packs

Seven packs walk the same spine from seven different doors. Each is written
with Edward de Bono's six thinking hats as the learning arc (facts first, then
the honest limits, then the benefits tied to mechanisms, then paste-and-run
commands), and each treats the diagrams as load-bearing and its commands as
runnable offline against committed fixtures.

| Pack | The reader | The part they own |
|---|---|---|
| [`oscal-training-pack/`](oscal-training-pack/README.md) | An experienced security architect who does not yet know OSCAL | The models, format, adoption, decision |
| [`architect-pack/`](architect-pack/README.md) | Security architects giving feedback in a structured session | Deciding whether / how to adopt the spine |
| [`assessor-pack/`](assessor-pack/README.md) | A security assessor who knows the job but not the JSON | Reading and recording against the spine |
| [`devops-pack/`](devops-pack/README.md) | A platform / SRE / DevOps engineer | Operating the toolchain day to day |
| [`baseline-pack/`](baseline-pack/README.md) | A GRC analyst / compliance owner | Owning the ISM baseline and the cross-walk |
| [`instance-assessment-pack/`](instance-assessment-pack/README.md) | A security assessor or engineer assessing a specific cloud/Kubernetes deployment | Turning the cloud-service / Kubernetes catalogues into a defensible instance-level assessment |
| [`authorising-officer-pack/`](authorising-officer-pack/README.md) | An authorising officer | Reading the artefacts and making the approval call |

The architect pack is the oldest and the widest; the assessor, devops, baseline,
instance-assessment, and authorising-officer packs are its side-of-the-spine
readers, and each cross-references the architect material it assumes. The
instance-assessment pack is the most recently added: it glues the
cloud-service and Kubernetes catalogues (cloud-services-OSCAL) onto the
assessor's IRAP / ISM round-trip and the devops operator's drift signal, for
anyone assessing a real deployment. The training pack is the
model-by-model foundation that the other packs point to for depth
(`03-data-formats.md`). The authorising-officer pack is the one place the
"describes, never certifies" boundary matters most, because it serves the person
who actually decides.

## The loose documents

Four standalone documents sit at the top level of `docs/`:

- [`frameworks.md`](frameworks.md): the authoritative coverage table — all 23
  overlay ids across 16 Australian frameworks, their trigger props, support
  class (spine-native / overlay-mappable / metadata-only), version, and the
  frameworks deliberately not covered with the reason. Read this before claiming
  the tool "supports" a framework.
- [`implementation-plan.md`](implementation-plan.md): a client-ready, phased
  plan to move a mid/large Australian enterprise from PDFs, Word, Excel and
  Confluence onto the OSCAL spine, with a named cross-walk owner and a cadence
  for the quarterly ISM release. Followed by a working team, signed off by a
  project owner.
- [`connectors-guide.md`](connectors-guide.md): a six-hats guide to the
  `legacy` verb's reference connectors (`internal/legacyxlsx` and
  `internal/legacypdf`) and how to adapt them to a client's file shape.
  Connectors exist to be adapted, not to parse every format universally.
- [`legacy-extraction-schema.md`](legacy-extraction-schema.md): the contract
  every adapter must emit — the uniform `RawRow` shape (`system`,
  `control_id`, `status`, `owner`, `classification`, `confidence`), how
  `oscal-cli legacy` normalizes it into accepted rows and a review queue, and
  how accepted rows hand to `ssp`. The companion to `connectors-guide.md`.

## Implementation plans and decision records

`plans/` holds one decision record and four implementation plans, dated. These
are the honest history of how the tool grew, and the record of what was decided
versus what is still planned. Where a plan describes a verb that does not exist
yet, the README and the CLI help have not caught up with it by accident — it is
simply not built.

| Plan | Covers |
|---|---|
| `2026-12-01-cloud-service-controls-as-components.md` | Decision: per-service security controls are OSCAL **component definitions**, not separate catalogs. Decided; built as `component-def` authoring + `ssp --component-def` ingest + the `assess` workbook |
| `2026-12-01-component-definition-authoring-and-ingest.md` | The Path A tooling: a `component-def --dir` authoring verb, an `ssp --component-def` ingest, and the `assess` verb that renders a component-definition's hardening controls as an assessor workbook. Implemented |
| `2026-12-01-iac-components-change-signal.md` | The `components` verb: diff a governed register against an IaC snapshot, and the `@terraform-address:` provenance prop. Implemented |
| `2026-12-01-iac-components-adapter-and-fold.md` | Option A: turn raw IaC resources into one governed component, pivoting on the stable addresses the change-signal carries. Planned |
| `2026-12-01-xlsx-findings-round-trip.md` | The protected-XLSX IRAP scaffold → `findings` → assessment-results round trip. Implemented |

## Where the audit and verification live

The tool's honesty contract shows up in the docs in three repeated forms:

- **The boundary.** Nothing in the tool — or in any document here — assesses a
  control or certifies compliance. The tool *describes* (emits an SSP that
  states the boundary) and *records* (ingests what an assessor recorded). The
  deciding is a human, authorising-officer act. Each pack states this once up
  front and again where a command could be misread.
- **Grounding.** Every documented command in the walkthrough packs runs offline
  against fixtures committed to the repo; command output is captured from the
  real binary, never hand-composed, and re-verified when a fixture changes.
- **No fabricated links.** The cross-walk maps a control to a framework only on
  a reviewed basis; a control with no honest ISM anchor is recorded as such,
  never linked to a nearest-guess control.

## Building the tool for any of the walkthroughs

Every walkthrough pack builds the tool once and runs the commands from the repo
root, using committed fixtures only (no network):

```bash
export PATH=/usr/local/go/bin:$PATH
cd ~/Projects/oscal-cli
go build -o bin/oscal-cli ./cmd/oscal-cli
export PATH="$PWD/bin:$PATH"        # so the docs' `oscal-cli` commands resolve
```

`build/` is a gitignored fetch cache, so live `fetch` / `apply --mirror`
commands work only after a network fetch; the offline walkthroughs never depend
on it.
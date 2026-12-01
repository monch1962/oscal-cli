# OSCAL implementation plan for a typical Australian enterprise

A client-ready, phased plan to move a mid/large Australian enterprise with a
blend of cloud and on-premise onto OSCAL for compliance and reporting. It
assumes the enterprise's compliance data currently sits in a mix of PDFs,
Word, Excel, and Confluence, and that the OSCAL adoption decision has already
been made. It is written to be followed by a working team and signed off by a
project owner.

## The plan at a glance

```mermaid
flowchart LR
    P0["Phase 0 ·<br/>Decide & scope"] --> P1["Phase 1 ·<br/>Reconstruct the<br/>spine"]
    P1 --> P2["Phase 2 · Auto-<br/>extract<br/>with a review<br/>gate"]
    P2 --> P3["Phase 3 ·<br/>Baseline, first<br/>diff, first report"]
    P3 --> P4["Phase 4 ·<br/>Operate the<br/>cadence"]
    P4 -.->|quarterly| P1
    style P2 stroke:#c33,stroke-width:2px
```

The critical phase is **2 — auto-extract with a review gate**: everything before it
frames the target, everything after assumes the extraction was gated. That is
the phase that turns a messy PDF/Word/Excel/Confluence store into load-bearing
SSP rows without letting extraction garbage become an assessed fact.

## What this plan achieves

At the end, the enterprise has one machine-readable ISM spine, an extracted
and review-gated transition of its legacy data into System Security Plans, a
living quarterly review cadence against the regulator's releases, and a set of
beyond-compliance uses (posture dashboards, vendor reciprocity, incident-as-
query) it did not have from the spreadsheet world.

## Assumptions and scope

- ISM + Essential Eight are the spine; PSPF / APRA CPS 234 / SOCI CIRMP are
  overlays on it (see `docs/architect-pack/01-reference-architecture.md`).
- The tooling is `oscal-cli`; adapters for each legacy format are a per-client
  step and are built in Phase 2.
- A named cross-walk owner and a deputy are assigned before Phase 4 begins
  (see `docs/architect-pack/07-crosswalk-ownership.md`).
- Out of scope: choosing a GRC vendor product, and the regulator policy content
  itself. The plan changes nothing about who decides compliance; it changes how
  the evidence is carried.

## Phase 0 — Decide and scope

**Objective:** agree the target before any extraction starts.

- Confirm the ISM + Essential Eight spine and pick the resolved profiles:
  the data-classification distribution (e.g. mostly PROTECTED) and the
  Essential Eight maturity target.
- Name the cross-walk owner and deputy. Record both in the cross-walk meta.
- Confirm the network and clearance environment the extraction runs in. The
  source material (posture PDFs, Confluence) is classified; the harvester runs
  under the same rules as the source of truth, not on a personal device.

**Output:** a scoping note naming the baseline, the in-scope systems, and the
owner. **Exit:** the owner signs it; nothing downstream is load-bearing yet.

## Phase 1 — Reconstruct the spine from the aggregate

**Objective:** build the asset-to-control tree from the source that already
aggregates it, before extracting the rest.

**1a. Confluence-first skeleton.** Export the tagged Confluence spaces to
Markdown via the REST API (`/rest/api/content`, `?expand=body.storage`, or a
space export). The page hierarchy is the implied asset tree. Treat the pages as
a skeleton, not as truth: on any conflict, the asset register and the control
status sheets override the page.

**1b. Asset-register join keys.** Pull the asset register / CMDB export and
treat it as the canonical asset list. Every extracted row must reference an
asset by the register's unique ID, never by a fuzzy name. This removes the
worst extraction problem (asset disambiguation) before it starts.

**1c. Control-status sheets as the highest-fidelity content.** Extract the
"control / status / owner / evidence link" spreadsheets first; they map almost
directly to the SSP's `implemented-requirements`. A status here is a claim to
be carried, backed by the evidence link, never an assertion of fact.

**Output:** a skeleton asset-to-control tree and a list of the legacy artifacts
that remain to be harvested. **Exit:** the tree maps to real asset-IDs for at
least the in-scope systems.

## Phase 2 — Auto-extract with a review gate

**Objective:** convert the legacy store into the uniform intermediate schema and
gate it by a human review before anything becomes load-bearing.

**2a. Adapt, don't hand-copy.** For each remaining format, write a small
adapter that emits the intermediate `RawRow` array:

- PDFs: `mutool draw -F text`, control IDs via `ISM-\d+`; low default
  confidence (0.4 to 0.6) because layout is unreliable.
- XLSX: treat as a ZIP, read `xl/sharedStrings.xml` and the sheet XML; map the
  "Control / Status / Owner" headers to the schema. Clean column matches score
  high.
- DOCX: unzip and read `word/document.xml`; map heading/table structure.
- Confluence: the Phase 1 export; tables map onto the schema directly.

The schema is documented in `docs/legacy-extraction-schema.md`.

**2b. Normalize and gate.** Run `oscal-cli legacy --input adapter_rows.json
--threshold 0.8`. It produces two lists:

- accepted — rows at or above the threshold.
- review_queue — rows below the threshold, plus any row that lost a conflict
  for the same (system, control) to a higher-confidence source. These are
  flagged `conflict: true` and are never silently dropped.

An owner works the review queue until it is empty. Nothing in it becomes a
fact until a person has decided.

**2c. Emit the first SSPs.** For each in-scope system, feed the accepted rows
to the spine:

```bash
oscal-cli legacy --input adapter_rows.json --format controls \
  | oscal-cli ssp --controls - --system core-banking --profile "#ISM_PROTECTED" --format json
oscal-cli validate --file core-banking.ssp.json
```

**Output:** a `legacy -> legacy -> ssp -> validate` pipeline that runs the same
way for every format, and the first validated System Security Plans.
**Exit:** the review queues are empty for the in-scope systems and every
emitted SSP passes `validate`.

## Phase 3 — Baseline, first diff, first report

**Objective:** stand up the live posture and the quarterly tracking in one run.

- Fetch the resolved baseline: `oscal-cli fetch --classification PROTECTED`
  (or the chosen profile / Essential Eight level).
- Diff against the reviewed-release marker (the current ISM release) to confirm
  the baseline is clean: `oscal-cli diff --old <marker> --new <latest>`.
- Produce the first traceability matrix (`oscal-cli map`) and the first
  cross-framework view for the executive audience.
- Present the live posture dashboard: which controls are in scope, which are
  evidenced, which changed since the last reviewed release.

**Output:** the first machine-readable posture and evidence set, plus an
executive-visible dashboard. **Exit:** the owner and the executive have both
seen the posture and agree it reflects reality (or corrections are scheduled).

## Phase 4 — Operate the cadence

**Objective:** keep the posture current, which the tool enables but only a
person sustains.

**Quarterly (mechanised).** When ASD ships a new ISM release, `oscal-cli diff`
the latest against the marker, then review the affected mapped controls. The
gate fails the build until an owner has looked at the affected rows. Only then
move the marker.

**Annual or on framework change (judgement).** A new PSPF, a revised CPS 234,
or a CIRMP amendment is not caught by the ISM diff (the ISM did not change).
Schedule one judgement pass a year, or on the announcement of a framework
change, to re-read the overlays. This pass nothing automates; it needs a
calendar entry.

**Register feedback.** ASD runs a feedback process on the ISM. When a control
owner disagrees with a mapping or an ASD clarification changes how a control is
read, feed that into the cross-walk notes and the next review round, with a
traceable line from the mapping row to the exchange.

**Output:** a cadence where quarterly churn is handled in days, and the posture
does not silently rot. **Exit:** the cadence has run at least one full quarter
and the marker moved only after a genuine review.

## Role and deliverable summary

| Role | Responsibility | Phase |
|---|---|---|
| Project owner | Signs the scope note; arbitrates conflicts | 0, all |
| Cross-walk owner + deputy | Own the mapping; move the marker only after review | 1, 4 |
| Adapter builder | Small per-format script; emits RawRow arrays | 2 |
| Review-gate owner | Works the review queue until empty | 2 |
| Control owners | Confirm their rows reflect reality | 2, 3 |

## Milestones

1. Scoping note signed (Phase 0).
2. Skeleton asset-to-control tree live (Phase 1).
3. Review queues empty; first SSPs validated (Phase 2).
4. First posture dashboard presented (Phase 3).
5. One full quarter of cadence; marker moved only on review (Phase 4).

## The boundary, kept

This plan makes compliance data machine-readable and cheap to keep current. It
does not decide compliance. An assessor, an IRAP process, or an authorising
officer still makes that judgement; OSCAL now means the evidence they weigh is
current, traceable, and not re-keyed by hand. The value of the plan rests on
the review gate and the owner cadence holding, not on the tooling.
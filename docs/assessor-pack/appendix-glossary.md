# Appendix — Glossary for the assessor

Short definitions of every term this pack uses, in the order you are likely to
meet them. The model-by-model detail is in the training pack's chapter on data
formats; this is the one-liner reference to keep open while you read.

| Term | In one line |
|---|---|
| **OSCAL** | The Open Security Controls Assessment Language — NIST's JSON/XML schemas for representing the documents of a security assessment as structured data. |
| **catalog** | The controls themselves ("what the rules are"). The ISM is published as one. |
| **profile** | A selected, baseline slice of a catalog. A *resolved profile* is already filtered (per classification / Essential Eight level). |
| **system-security-plan (SSP)** | A system describing itself: the boundary, which controls apply, and the named components in it. |
| **assessment-results (AR)** | What an assessment found — the model that holds your findings. |
| **assessment-plan** | What activities were planned for the assessment. |
| **plan-of-action-and-milestones (POA&M)** | What will be remediated, derived from findings. |
| **component-definition** | What a product or asset supports (control-support declarations). |
| **control-mapping** | How frameworks' controls relate to each other (set-theoretic relationships). |
| **resolved profile** | A profile whose selection has already been applied — picking the artifact IS picking the baseline. |
| **au: prop** | An Australian-namespace prop (`au:classification`, `au:essential-eight`, `au:regulator`) carrying ISM metadata on a control. |
| **implemented-requirement** | One control in an SSP's `control-implementation`: the control-id and the system's description. A statement, never proof. |
| **system-component** | A named asset inside the SSP's boundary, with a stable uuid and (optionally) IaC provenance as `props`. |
| **props** | Name/value annotations on an OSCAL element — the sanctioned extension surface (e.g. a `terraform-address`). |
| **RawRow** | The uniform shape a legacy connector emits (`{system, control_id, status, owner, confidence}`) for ingestion. |
| **confidence** | A 0–1 score a connector assigns to its own extraction; feeds the review gate. |
| **scaffold** | The protected Excel control-matrix workbook you fill; factual cells locked, judgement cells editable. |
| **assessor_finding** | Your chosen status per control, from the drop-down vocabulary: `Satisfied`, `Not Satisfied`, `Partially Satisfied`, `Not Assessed`. |
| **protected workbook** | The workbook locks factual cells and blocks structural edits so the ingester's column mapping cannot break. |
| **deterministic uuid** | A uuid derived by hashing the identity (system + control + component), so unchanged input gives unchanged output — what makes documents diffable. |
| **diff** | Comparing two OSCAL documents (or two results) to find exactly what changed. |
| **fail closed** | The ingester errors rather than emitting a partial/silent result on an unrecognised structure. |
| **change signal / drift** | The `components` verb's stale / unmapped / changed report between a governed register and IaC state. |
| **artefact generation** | Rendering the same OSCAL JSON through templates into different stakeholder documents (matrix, CSV, workbook, summary). |

## The two terms people most often misremember

- **"Protected workbook"** is about *structure*, not secrecy. The Excel cells
  are locked so the ingestion's column mapping cannot be broken; it is a shape
  guard, not a tamper seal.
- **"Assessment results"** is what the assessment *found*. It is not the
  certification and it is not the plan to fix — those are the authorising
  officer's decision and the POA&M, respectively. Your AR feeds both; it is
  neither.

<!-- pack-nav -->
---
**Previous:** [← Ch. 8 — Working it: how to actually run an OSCAL-driven assessment](08-working-the-assessment.md)
<!-- /pack-nav -->

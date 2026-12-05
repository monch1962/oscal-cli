# Glossary

One page of the terms used throughout this pack, written the way someone
running an instance assessment would say them.

| Term | Meaning |
|---|---|
| **OSCAL** | Open Security Controls Assessment Language. A set of JSON/XML schemas by NIST for representing a security programme's documents as structured data. |
| **catalog** | The controls themselves, as a file ("what the rules are"). The ISM is a catalog. |
| **profile** | A selected, tailored slice of a catalog ("which rules this system is assessed against"). Also called a baseline. |
| **component-definition** | An OSCAL document listing named components and, for each, the controls it *supports*. The unit `cloud-services-OSCAL` ships and `oscal-cli assess` reads. |
| **component** | A named item in a component-definition (a security domain like "Secrets", or a service like `aws-kms`) that states which controls it can support. |
| **implemented-requirement** | One entry in a component's `control-implementations` — the control-id, its description, and its provenance props (`source`, `source-id`). The unit `assess` harvests. |
| **baseline** | The in-scope controls of an assessment, rendered from the catalogue. |
| **scaffold** | The locked workbook `assess` emits: factual cells fixed, judgement cells blank. |
| **judgement columns** | `implementation`, `evidence`, `assessor_finding`, `auditor_notes` — what you, the assessor, fill after testing the live system. |
| **assessor_finding** | The recorded status of a control: Satisfied / Not Satisfied / Partially Satisfied / Not Assessed (a closed, drop-down-enforced vocabulary). |
| **system-security-plan (SSP)** | A system's description of its boundary and what it does about controls. |
| **assessment-results (AR)** | What an assessment found, as data (findings bound to controls/components). |
| **component register** | The governed list of components a finding may bind to. |
| **IaC snapshot** | The `{name, address}` view of what infrastructure-as-code declares, flattened by you. |
| **drift signal** | `components` output: `stale` / `unmapped` / `changed`. |
| **provenance** | The `source` / `source-id` props on each implemented-requirement naming where the control came from (CIS, kubernetes.io, NSA/CISA, OWASP). |
| **prop** | An OSCAL name/value on a control or component; the sanctioned extension surface for extra data. |
| **deterministic / byte-identical** | Identical input gives identical bytes, so output can be diffed with `cmp` and trusted across quarters. |
| **supports vs satisfies** | A component *supports* a control (catalogue fact); only a person testing a live system can say a control is *satisfied*. The whole boundary of this pack. |
| **hat** | One mode of Edward De Bono's Six Thinking Hats; the learning arc each pack chapter wears. |

The deeper model-by-model explanation lives in the training pack's
[`docs/oscal-training-pack/03-data-formats.md`](../oscal-training-pack/03-data-formats.md).

<!-- pack-nav -->
---
**Previous:** [← Ch. 8 — Working the whole instance assessment offline](08-working-the-flow.md)
<!-- /pack-nav -->

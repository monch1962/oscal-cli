# Glossary

One page of the terms used throughout this pack, written the way an implementer
would say them.

| Term | Meaning |
|---|---|
| **OSCAL** | Open Security Controls Assessment Language. A set of JSON/XML schemas by NIST for representing a security programme's documents as structured data. |
| **catalog** | The controls themselves, as a file ("what the rules are"). The ISM is a catalog. |
| **profile** | A selected, tailored slice of a catalog ("which rules this system is assessed against"). Also called a baseline. |
| **system-security-plan (SSP)** | A system's description of its boundary and what it does about controls. The document `oscal-cli ssp` emits. |
| **assessment-results (AR)** | What an assessment found, as data (findings bound to controls/components). |
| **component** | A named asset a finding can bind to, with a stable uuid and optional `props` (e.g. a Terraform address). |
| **component register** | The governed list of components a finding may bind to. |
| **IaC snapshot** | The `{name, type}` view of what infrastructure-as-code declares, flattened by you. |
| **RawRow** | The uniform row shape a connector produces (source, system, control, status, owner, class, confidence). |
| **review queue** | Rows `legacy` did not accept — low confidence or conflicting — for a human to decide. |
| **drift signal** | `components` output: `stale` / `unmapped` / `changed`. |
| **prop** | An OSCAL name/value on a control or component; the sanctioned extension surface for extra data. |
| **resolved profile** | A profile the ASD ships already filtered to a classification / Essential Eight level. |
| **Rego** | The policy language OPA evaluates; the overlay maps ISM controls onto frameworks. |
| **overlay** | Rules over the one spine expressing how another framework maps onto ISM controls. |
| **deterministic / byte-identical** | Identical input gives identical bytes, so output can be diffed with `cmp` and trusted across quarters. |
| **hat** | One mode of Edward De Bono's Six Thinking Hats; the learning arc each pack chapter wears. |

The deeper model-by-model explanation lives in the training pack's
[`docs/oscal-training-pack/03-data-formats.md`](../oscal-training-pack/03-data-formats.md).

<!-- pack-nav -->
---
**Previous:** [← Ch. 8 — Working it: the whole flow offline](08-working-the-flow.md)
<!-- /pack-nav -->

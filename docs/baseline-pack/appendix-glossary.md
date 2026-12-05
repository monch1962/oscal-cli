# Appendix: glossary

The terms used throughout this pack, in plain language. Ordered roughly from the
most specific to the most general.

| Term | Meaning |
|---|---|
| **Anchor** | The ISM release the baseline / cross-walk was last validated against. It only moves on a real review, never as a side effect of running a report. |
| **Assessment results** | The OSCAL document that records what an assessor found. Records the assessor's view; it does not certify. |
| **Baseline** | The set of ISM controls an organisation chooses to build to (a "profile" in OSCAL terms). You own it. |
| **Catalog** | The full set of controls in a framework, as an OSCAL document (the ISM, for example). You own the org's copy. |
| **Control** | A single requirement, identified like `ism-1637`. Has a statement (what is required) and props (attribute/value pairs). |
| **Cross-walk** | The mapping record: which ISM controls *contribute to* or *overlap with* each PSPF / APRA / SOCI obligation. Your judgement, versioned. |
| **Diff** | The command / operation that lists controls added, removed, or changed between two ISM releases. |
| **`map`** | The verb that evaluates the cross-walk rules over a control's props and reports which frameworks each control maps to. |
| **OSCAL** | Open Security Controls Assessment Language: four machine-readable document types for security-controls data. |
| **Overlay** | A set of rules over the ISM that expresses another framework's obligations (the cross-walk, expressed as Rego). |
| **Profile** | OSCAL's name for a baseline — a selection of catalog controls. |
| **Prop** | An attribute/value pair on a control, e.g. `au:regulator: "asd, apra"`. The cross-walk reads these. |
| **Rego** | The policy language the cross-walk rules are written in. |
| **Resolved profile** | A baseline catalog that is already filtered to one classification / Essential Eight level. Uses `applicability` props. |
| **Spine** | The single ISM catalog that every other framework maps onto. |
| **SSP** | System Security Plan: an OSCAL document describing a system and its controls. Built against a profile. |
| **`validate`** | The verb that checks a document is structurally a conformant OSCAL catalog or system-security-plan. |

## The two rules that keep a cross-walk honest

1. A mapping says *contributes-to* or *overlaps*, never *satisfies*.
2. A control with no honest ISM anchor is recorded `no_direct_ism_anchor: true`
   with empty `ism_ids` — never linked to a nearest-guess control.

<!-- pack-nav -->
---
**Previous:** [← 8. Working it: the whole review flow offline](08-working-the-flow.md)
<!-- /pack-nav -->

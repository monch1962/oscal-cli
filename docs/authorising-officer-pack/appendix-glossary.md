# Appendix — Glossary

The terms used throughout this pack, in plain language, roughly from the most
specific to the most general.

| Term | Meaning |
|---|---|
| **Authorising officer (AO)** | The person who decides whether a system's controls and evidence warrant approval to operate. You. |
| **Baseline** | The set of ISM controls an organisation chooses to build to (a "profile" in OSCAL terms). Owned by the baseline owner. |
| **Assessment results (AR)** | The OSCAL document that records what an assessor found. Records the assessor's view; it does not certify. |
| **Assessor-status** | A finding's value from a controlled vocabulary (Satisfied / Not Satisfied / Partially Satisfied / Not Assessed). |
| **Boundary** | What the system's plan describes as in scope — its systems, components, and protections. |
| **Catalog** | The full set of controls in a framework, as an OSCAL document (the ISM, for example). |
| **Component** | A named asset inside the system boundary (e.g. a database), with a stable identifier. |
| **Cross-walk** | The analyst judgement mapping which framework obligations each ISM control serves. Links and records; never certifies. |
| **Essential Eight** | ASD's set of eight mitigation strategies, addressed alongside the ISM. |
| **Finding** | The AR's unit of assessment: one control + the assessor's implementation note, evidence, and status. |
| **IRAP** | Information Security Registered Assessors Program — Australia's program that accredits assessors against the ISM. |
| **ISM** | Information Security Manual — the Australian Cyber Security Centre's security-control framework, published as an OSCAL catalog. |
| **Overlay** | A set of rules over the ISM that expresses another framework's obligations (the cross-walk, expressed as Rego). |
| **OSCAL** | Open Security Controls Assessment Language — NIST's JSON/XML schemas for security-controls documents. |
| **Profile** | OSCAL's name for a baseline — a selection of catalog controls. |
| **Prop** | An attribute/value pair on a control (e.g. `au:classification: PROTECTED`). |
| **Resolved profile** | A baseline catalog already filtered to one classification / Essential Eight level. |
| **Spine** | The single ISM catalog that every other framework maps onto. |
| **System security plan (SSP)** | The OSCAL document describing a system's boundary and what it claims to do — the "boundary, described." |
| **Traceability matrix** | The rendered view of which controls satisfy which obligations across a system's inventory. |

## The two rules that keep the record honest

1. A "Satisfied" value in a record is the assessor's *recorded view*. It has not
   been independently re-tested and it does not decide anything — you do.
2. The cross-walk *links* a control to a framework; it never certifies that the
   control *satisfies* the framework.

<!-- pack-nav -->
---
**Previous:** [← Ch. 8 — Working it: from artefacts to a decision](08-working-the-decision.md)
<!-- /pack-nav -->

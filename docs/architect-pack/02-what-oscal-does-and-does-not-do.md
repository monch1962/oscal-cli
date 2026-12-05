# What OSCAL does — and does not do

The one-pager that pre-empts the most common pushback ("OSCAL won't automate the
assessment decision"). Short version: OSCAL is the **input backbone**, not the
decision.

## What OSCAL does

- **Carries the control catalogue.** ASD ships the entire ISM as an OSCAL
  catalogue, with resolved profiles per classification and Essential Eight level.
- **Makes baseline selection a data operation.** Pick the right resolved profile,
  and you have the exact control set for a PROTECTED workload — no PDF re-keying,
  no manual filtering.
- **Tracks the quarterly ISM automatable.** Two releases can be diffed control-by-
  control (`oscal-cli diff`), so "what changed in the ISM since my last audit" is a
  computed answer, not a read-pages exercise.
- **Ties one control to several frameworks.** With an overlay map (APRA / SOCI /
  PSPF), a single ISM control can be tagged as satisfying obligations under
  multiple frameworks at once (the traceability matrix).
- **Feeds the assessment and report.** OSCAL-backed data makes the ISM inputs to an
  IRAP assessment and the Cloud Security Report cheap and current.

## What OSCAL does not do

- **Does not run the control.** A valid OSCAL SSP is a description, not evidence
  that the control works. "Can it emit OSCAL?" is the wrong test; "where does the
  data come from, and is it current?" is the right one.
- **Does not prove effectiveness.** Formatting guarantees machine-readability and
  structural consistency, not accuracy. A well-formed OSCAL package can describe a
  system inaccurately if the data feeding it is wrong.
- **Does not decide.** IRAP is an assessment, not a certification. The report still
  goes to the authorising officer as DOCX/XLSX, and a person decides on the basis of
  it. OSCAL makes the inputs reliable; it does not replace the judgement.
- **Is not a GRC platform.** It standardises the interchange; tooling (LZA/CATS,
  Wiz, ServiceNow, RegScale-class products) is still needed to collect, validate
  and interpret.
- **Does not eliminate mapping work.** Deciding which ISM control satisfies an APRA
  CPG or SOCI CIRMP obligation is genuine, on-going judgement. OSCAL makes that
  mapping visible and versioned; it does not write it.

## The rule of thumb

Ask of any vendor claim: *can it emit OSCAL?* then immediately *where does the
evidence come from, and is it current?* The first question is necessary; the second
is the one that determines whether you can trust the answer.

<!-- pack-nav -->
---
**Previous:** [← Reference architecture: one OSCAL spine, N Australian overlays](01-reference-architecture.md) · **Next:** [ADR: OSCAL as the Australian compliance backbone →](03-architecture-decision-record.md)
<!-- /pack-nav -->

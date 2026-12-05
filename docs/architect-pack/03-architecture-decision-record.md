# ADR: OSCAL as the Australian compliance backbone

**Status:** Proposed (seek architect feedback in a structured review).
**Date:** 28 Nov 2026.

## Context

Australian organisations, including Commonwealth entities, must track the ISM
(the Information Security Manual, ~1,081 controls), the Essential Eight, and,
depending on sector and government work, the PSPF, APRA CPS 234/230, and the
SOCI Act's CIRMP. Today this is done in separate tools, with the same control
re-keyed into each, and the quarterly ISM re-read from PDFs. The question: how do
we make the control baseline machine-readable and keep every Australian framework
traceable to it, without building a GRC platform?

## Decision

Adopt **OSCAL as the control backbone**, with ASD's ISM OSCAL catalogue and its
resolved profiles (per classification and Essential Eight level) as the single
source of truth for what a workload must implement. Encode each additional
framework (PSPF, APRA CPS 234/230, SOCI CIRMP) as an **overlay**. The overlay is
Rego rules that map controls onto that framework's obligations using AU `props`. Keep the evidence
layer on vendor-native automation that exports OSCAL. Keep the assessment/report
loop human (IRAP → authorising officer).

## Why

- **The regulator ships it.** ASD already publishes the ISM as OSCAL with resolved
  profiles. Choosing OSCAL is zero-conversion-cost, no-licence, no-risk; it stacks
  with the regulator's intent (programmatic intake into GRC tooling).
- **Baseline selection is a data operation.** The PROTECTED resolved profile is the
  exact control set; no re-filtering, no re-keying.
- **No alias / single point of truth.** One catalogue; every framework is a
  reference to it, so a control is implemented once and evidenced for several
  frameworks.
- **Cross-regime alignment.** A shared machine-readable basis supports the
  FedRAMP/GovRAMP/IRAP "consistent global standard" pattern many suppliers already
  run.
- **Australia's situation differs from the US.** FedRAMP 20x built its own JSON and
  is retiring Rev5, demoting OSCAL to a reciprocity layer. In Australia there is no
  competing interchange on the assessment path, so OSCAL is clearly way forward at
  the baseline layer.

## Consequences

- **Good:** ISM quarterly tracking becomes a diff; gap analysis uses the resolved
  profiles; cross-framework traceability is computed, not authored twice.
- **Good:** the architecture is regulator-aligned and cheap to start.
- the ISM <-> PSPF/APRA/SOCI cross-walk is real on-going
  judgement. It needs an owner, a versioned review cadence, and a place for
  regulator feedback (ASD runs an ISM feedback form; use it). See
  `07-crosswalk-ownership.md` for the proposed owner/cadence/feedback process.
- **Bad / needs managing:** OSCAL does not automate the authorising-officer
  decision. We must not present it as doing so.
- **Risks to revisit:** if ASD ever stopped shipping the ISM first-class in OSCAL
  (no current signal), or if the authorisation loop never accepts machine-consumable
  evidence, the spine loses its end-to-end value. Decide in that event whether to
  revert to the vendor-native interchange.

## See also

- `01-reference-architecture.md`: the layered model this ADR commits to.
- `02-what-oscal-does-and-does-not-do.md`: the boundary this ADR respects.
- `oscal-cli`: the running seed that implements the intake + overlay + diff.
- `~/Projects/six-thinking-hats/oscal-australia-2026/analysis.md`: the decision this implements.

<!-- pack-nav -->
---
**Previous:** [← What OSCAL does — and does not do](02-what-oscal-does-and-does-not-do.md) · **Next:** [The Australian compliance spine →](04-narrative-australian-compliance-spine.md)
<!-- /pack-nav -->

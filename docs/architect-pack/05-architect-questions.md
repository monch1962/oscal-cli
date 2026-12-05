# Questions for the architect review

We want challenge on these, not agreement. Run the demo first (`README.md`), then
push on the points below. Most are asked as pairs because the honest answer is
usually not one or the other, but which one first.

## 1. Is one spine, N overlays sound for Australia?

The model is a single ISM catalogue, and every framework (APRA, SOCI, PSPF,
Essential Eight) is rules over it. Banks, energy and health run different
obligations. Are those better served by one shared spine, or do at least some
need their own control worlds? Where would the one-spine model actually break?

## 2. Who owns the ISM <-> PSPF <-> APRA <-> SOCI cross-walk?

The tool makes the mapping visible and versioned. The judgement that "ISM
control X satisfies CPS 234 area 5" is real, on-going work. Who owns that? What
cadence should track the quarterly ISM changes, and where does regulator feedback
from ASD's ISM feedback form feed back into the map? A proposed answer is in
`07-crosswalk-ownership.md`, challenge it.

## 3. Is OSCAL JSON the right interchange, or do the vendor formats come first?

We defaulted to OSCAL JSON because ASD ships it and the resolved profiles are the
baseline. The evidence layer is vendor-native (LZA/CATS, Wiz). Should the first
integration target be the vendor evidence exports, with OSCAL a later
interchange? Or does that invert the order that makes sense?

## 4. How much of OSCAL 2.0 should we design for now?

OSCAL 2.0's control-mapping and reciprocity model is on the roadmap, not shipped.
Our overlay is interim Rego maps, on the hope they can later be republished as
native OSCAL 2.0 mappings. Is that the right hedge? Or are we coupling to a
standard that may change the mapping model anyway?

## 5. Classification handling: are the `props` the right carry?

We carry data classification, Essential Eight level, sector, regulator, APRA
notification clocks and CIRMP applicability as OSCAL `props`. That is a lot of
semantics in name/value pairs. Is it the right place for them? Or should
classification be a first-class field on controls and assessment results, the
way an ISM control's `applicability` already is, rather than something we tag
ourselves?

## 6. The decision loop stays human. Does that undermine the value?

We deliberately keep the IRAP report to the authorising officer as human
documents (DOCX/XLSX), because that is where the accountability sits and we do
not think a machine decision is defensible there yet. So the real question is
how far the automation should go before it stops: does a machine-readable
backbone still earn its keep when the acceptance criterion is a prose report
signed by a person, and at what point does taking the whole loop from evidence
to report automated become worth pursuing rather than a novelty that makes the
architects uncomfortable?

## 7. Scope: what is the smallest useful first deliverable?

The seed does intake, overlay and diff. What is the smallest slice worth shipping
for a real engagement? A working prototype for one classified workload. A Proof
Of Concept for a specific client with a specific sector overlay. Something else.

<!-- pack-nav -->
---
**Previous:** [← The Australian compliance spine](04-narrative-australian-compliance-spine.md) · **Next:** [Worked example: Meridian Mutual Bank →](06-worked-example-meridian-mutual.md)
<!-- /pack-nav -->

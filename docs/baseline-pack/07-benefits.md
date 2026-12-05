# 7. What this buys you

**Hat:** Yellow (the concrete, mechanism-backed gains).

The limits in the last chapter are real, so here are the gains that are equally
real and traceable to how the tool actually works. Each one is tied to a
mechanism you saw in chapters 2-5, not to a slogan.

## 1. One ISM control, several frameworks — without duplicating your analysis

The traceability matrix is **computed from props, not re-authored per
framework**. Watch what `map` does with a single control that carries APRA,
SOCI, EE and classification props:

```text
$ oscal-cli map --controls testdata/controls-protected.json --policy data/au_mapping.rego
| ism-1570 | Outsourced cloud service providers undergo an IRAP assessment... | apra-cps234, essential-eight, pspf, soci-cirmp |
```

The one control satisfies four obligations in one row, and the rule that
produced that row lives in one Rego file. You maintain the *spine* and the
*overlay rules*, never four parallel matrices. That is the single biggest
saving.

## 2. The quarterly ISM review is a bounded list, not a whole release

`diff` reduces a new release to **added / removed / changed controls**. Your
review is "here are the 12 that moved," not "re-read the ISM." Better: an empty
diff (`added: 0, removed: 0, changed: 0`) tells you the baseline is current with
one command — you are not left wondering whether you missed a release.

## 3. A gate fails the build until you have reviewed

The diff-impact gate stops the process silently going stale. Instead of hoping
someone noticed a mapped control changed, the check fails loudly until an owner
has handled the affected rows. The mechanism hands you a *bounded set to read*,
and blocks the pipeline until it is read. This is the difference between a
review cadence that happens and one that is trusted to happen.

## 4. A state you can point an auditor at

Because the cross-walk is anchored to a specific release and the marker only
moves on a real review, you can answer "was the map current when the system was
assessed?" with a concrete, versioned state — "here is the release it was
validated against, here is what changed since, here is the review that disposed
of it." That is attestable, and it is far stronger than "we keep our mappings
current."

## 5. The honesty boundary is structural, not aspirational

Every artefact in this chain carries the same limit: it *describes* or
*records*, it never *certifies*. When a control carries `no_direct_ism_anchor:`
`true`, the absence is visible and defensible — an auditor is far more
impressed by an honest "no direct ISM anchor" row than by a forced guess that
collapses under a challenge.

## 6. The record is diffable, so every change is reviewable

Because the baseline, the cross-walk, and the SSP are deterministic JSON, any
edit shows up as a clean diff. A year of "we updated the map" becomes a change
log. That is the property that makes the ongoing work *auditable* rather than
*trusted* — which is exactly what the owner's job is owed.

## 7. Your judgement is versioned, so it compounds

Each review round improves the map, and the change log keeps the reasoning
attached to it. A control owner disputes "does ism-1570 map to CPS 234?" — you
have the rule, the basis note, and the release it was validated against. The
judgement becomes an asset with history, not a recollection.

## The one sentence to hold onto

The tooling gives you a **bounded, diffable, gated, attestable record of the
one-spine-many-overlays model** — computed from props, never re-authored — and
the honest boundary is structural. What it does not give you is the judgement
itself: that stays yours, and now it has a version history safe from silent
decay.

<!-- pack-nav -->
---
**Previous:** [← 6. What feels wrong, and the honest limits](06-honest-limits.md) · **Next:** [8. Working it: the whole review flow offline →](08-working-the-flow.md)
<!-- /pack-nav -->

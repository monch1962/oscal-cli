# 6. What feels wrong, and the honest limits

**Hats:** Red (the gut reaction) then Black (the genuine risks).

Let me name what feels wrong the moment a compliance analyst is handed these
JSON files and told "this is now your record." Distinguishing the real limits
from the new-technology discomfort is the whole job of this chapter.

## 🟥 Red: the gut reaction

What you actually feel looks like this:

- "Somebody has turned my compliance artefacts into a pile of JSON and trusts it
  because it is versioned. That does not make it true."
- "Who is deciding whether ism-1570 satisfies CPS 234? I am, apparently — and I
  have to defend that."
- "This may look objective because it is in a Rego policy, but it is my
  judgement wrapped in machinery."
- "The quarterly gate failing until I review is good, but it will nag me, and
  someone at some point will 'automate' the review and that is when we break."

That discomfort is correct. It is the right instinct, and the honest version of
this pack is that these feelings point at the real boundary, not at a bug.

## ⚫ Black: the genuine limits

### 1. The map is a judgement, and OSCAL does not verify it

The cross-walk is analyst judgement about whether a control contributes to a
framework obligation. OSCAL and this toolchain make it visible and versioned;
they do not test whether the judgement is sound. A mapping that is wrong because
a person wrote it wrong is as confidently rendered as one that is right. The
tool can check that every `ism-XXXX` id exists in the real catalogue and that
the props are well-formed; it cannot check that your *interpretation* of "does
this satisfy the obligation" is the one a regulator would accept.

### 2. The honesty vocabulary is enforced by discipline, not by the format

The cross-walk is supposed to say *contributes-to* or *overlaps*, never
*satisfies*. But nothing in JSON stops a future editor from writing a mapping
that claims satisfaction. The boundary survives because the owner keeps saying
it — it is a governance habit, not a schema. If the discipline slips, the
cross-walk silently becomes a certification, which it must never be.

### 3. The "no direct anchor" row is a grace, and a temptation

Some controls legitimately map to no ISM control. Recording
`no_direct_ism_anchor: true` with an empty `ism_ids` is the honest move. But it
is tempting to over-use it — to park a control there because finding the real
link is hard. Over-use makes the map useless; the row exists for genuine gaps,
not for laziness. A forced near-guess link is worse than an honest absence.

### 4. The quarterly gate can drift into theatre

The gate failing until you review is a feature, until someone decides to "fix"
it by making the check pass without a real review — moving the marker as a side
effect of running the report. That is precisely the failure the versioning rule
exists to stop. If the marker advances without a person having read the map,
the entire attestation ("here is the release the map was validated against") is
a lie.

### 5. Two stakeholders want different things from you

The architect wants the cross-walk to prove the one-spine model; the assessor
wants it to prove evidence maps to controls. Those pull the same record in two
directions, and a single file serving both can end up doing neither well. That
tension is real and should be named in the review, not smoothed over.

### 6. Nothing here fixes the "who owns what" question by itself

The tool makes the cross-walk diffable, but if there is no single accountable
owner, a versioned file just makes the absence of ownership more obvious. The
tooling does not create the owner; it hands the existing (often missing)
responsibility a filing cabinet.

## What the Red and the Black together say

The honest summary: **the tooling lowers the cost of keeping the map honest,
but it does not create the honesty.** Everything that made the previous way of
working fragile — the judgement, the vocabulary, the person accountable — is
still yours. What is new is that the judgement is versioned, diffable, and
gated, so it cannot silently rot. That is a real gain, and it is the exact limit
to hold on to: **the record can be kept honest; it cannot be made true.**

If anyone tells you "the cross-walk now certifies our compliance," they have
misunderstood the tool and the record. Point them at this chapter.

<!-- pack-nav -->
---
**Previous:** [← 5. Ownership and cadence: the review loop](05-ownership-and-cadence.md) · **Next:** [7. What this buys you →](07-benefits.md)
<!-- /pack-nav -->

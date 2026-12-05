# Ch. 6 — What feels wrong, and the honest limits

**Hats: Red (the gut reaction) then Black (the genuine risks).**

This chapter does for you what the honest-limits chapter does for the assessor:
name what feels wrong on first contact, then separate the genuine limits from
mere discomfort with a new medium — because you, more than any other reader, are
the one who must not mistake a well-formed record for a well-founded decision.

## 🟥 Red: the gut reaction

What you actually feel when handed JSON instead of a crisp accreditation pack
looks like this:

- "They have turned my decision-support material into a pile of files and told
  me it is rigorous because it is structured. That does not make it true."
- "Who decided that ism-0009 maps to PSPF? I have to defend that now."
- "A status that says Satisfied came from a person I may never have met. I am
  supposed to rest an accreditation on a checkbox I did not watch get ticked."
- "This all looks machine-generated, and that is exactly what scares me — it
  could be confidently wrong."

That discomfort is correct. It is the right instinct, and the honest version of
this pack is that these feelings point at the real boundary — not at a bug you
should trust away. The JSON is not more trustworthy because it is JSON. It is
more *auditable* because it is JSON. Distinguishing those two is your whole
discipline.

## ⚫ Black: the genuine limits

### 1. The records are only as good as the people who made them

The AR records what an assessor chose to record. The SSP records what the system
owner claims. The cross-walk records an analyst's judgement. If any of those
people made a bad call, the JSON renders it as confidently as it renders a good
one. The format catches inconsistency and drift; it does not catch a wrong
judgement. You can audit that the record is well-formed, deterministic, and
current — you cannot audit the assessor's eyes.

### 2. "Satisfied" is a recorded value, not a verified fact

A finding that says Satisfied means someone recorded that value in a workbook.
Nothing in the chain has re-tested the control. The honesty boundary is
enforced by the agent's discipline — the artefact's own note says it "does not
assert implementation or certification" — but nothing *enforces* that note
being read. If you skim past it, a checklist of Satisfied entries reads like a
clean bill of health. It is not.

### 3. The cross-walk is analyst judgement, and it can be wrong

The mapping rules are written by a person and reviewed on a cadence. A control
genuinely may serve a financial regulator; the rule may say so. But the mapping
is a *hypothesis about intent* — "a control an APRA-regulated entity must
evidence maps to CPS 234" — and a rule can over- or under-claim. When a matrix
row shows a control serving four frameworks, you are reading the analyst's
judgement, not a regulator's confirmation.

### 4. The quarterly gate can drift into theatre

The baseline and cross-walk are gated so a changed ISM release forces a review.
That is a feature — until the marker that says "this was reviewed" moves without
a real review. If that ever happens, the entire attestation ("here is the
release the map was validated against") becomes a procedural fiction. You cannot
see this from the records; you can only rely on the process that maintains them.

### 5. You are the only node that carries the residual risk

The whole chain — SSP, AR, matrix, cross-walk — stops at your desk. The
decision to approve, approve with conditions, or refuse is not in any JSON. That
is the point, but it is also the risk: every artefact reduces the cost of your
review but none of them reduces the consequence of getting it wrong. The tooling
can weigh evidence for you; it cannot share the weight of the decision.

### 6. New medium, old gaps

Nothing here fixes the gaps you already knew about. An assessor who rubber-stamps
is not made reliable by a schema. A system owner who overstates is not made
honest by a deterministic file. A boundary that does not match reality is not
corrected by being beautifully described. The records improve *traceability*;
they do not improve *truthfulness*.

## What the Red and Black together say

The honest summary: **the tooling lowers the cost of keeping the record honest,
but it does not create the honesty.** What is new is that the record is
deterministic, versioned, diffable, and gated, so it cannot silently rot the way
a prose report can. What is unchanged is that people produced it, and people's
judgements — yours most of all — are what give it meaning.

Hold onto this exact limit: **a well-formed record proves the evidence was
carried carefully; it does not prove the evidence was right.** If anyone tells
you "the records say we are compliant, so we are," they have misunderstood both
the tool and the record. That sentence is the one this chapter exists to make
you say differently.

<!-- pack-nav -->
---
**Previous:** [← Ch. 5 — The cross-walk and the traceability matrix](05-the-cross-walk-and-matrix.md) · **Next:** [Ch. 7 — What this buys you →](07-benefits.md)
<!-- /pack-nav -->

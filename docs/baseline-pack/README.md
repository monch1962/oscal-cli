# OSCAL for Baseline and Cross-walk Owners

A walkthrough pack for the person who keeps the compliance spine honest: you
own the ISM baseline (the catalog and the resolved profiles the organisation
selects against) and you own the cross-walk that links every other framework
back to it. It is written for a GRC analyst or compliance owner who knows what
the ISM, Essential Eight, PSPF, APRA CPS 234 and SOCI ask for — and who assumes
next to nothing about the *machine-readable* way these obligations are now
represented.

Your job is the quiet one that the whole model leans on. The architects decided
what the spine is (`docs/architect-pack/`), the implementers build against it
(`docs/implementation-pack/`), the assessors record against it
(`docs/assessor-pack/`). Your job is the record that makes all three agree: the
**baseline** a system is built to, and the **cross-walk** that says which
framework obligations each ISM control satisfies. When the ISM ships a new
release, you are the one who absorbs the delta before anyone else builds or
assesses against it.

Like the assessor and implementation packs, this one uses Edward De Bono's Six
Thinking Hats as its learning arc and treats the diagrams as load-bearing. Each
chapter wears one hat: the facts first, then the honest limits, then the
benefits tied to mechanisms, then a paste-and-run walkthrough of the whole
flow.

## How to use this pack

- **First pass:** read the chapters in order on a single sitting, roughly an
  hour. The hat arc takes you from framing to the working review loop.
- **The day the ISM releases:** keep chapter 4 (the quarterly diff) and chapter
  8 (working it) beside you as your run sheet.
- **When someone asks "is this control really mandated for us?":** chapter 3
  (the cross-walk) is your answer.
- **When a framework controller asks who owns the map:** chapter 5
  (ownership and cadence) is the reply.

Everything below runs **offline, against fixtures committed to this repo** —
same rule as the other packs. Build the tool once and paste the commands.

```bash
export PATH=/usr/local/go/bin:$PATH
cd ~/Projects/oscal-cli
go build -o bin/oscal-cli ./cmd/oscal-cli
export PATH="$PWD/bin:$PATH"        # so the docs' `oscal-cli` commands resolve
```

## The chapters

| # | Hat | Chapter | You will be able to |
|---|---|---|---|
| 0 | Blue | [What OSCAL is for a baseline owner](00-framing.md) | Place your work in the machine-readable record without re-learning the job |
| 1 | White | [The OSCAL documents you own](01-oscal-documents.md) | Name the catalog, the profiles, and the cross-walk you are accountable for |
| 2 | White | [The JSON you own](02-the-json-you-own.md) | Read the resolved-profile catalog the organisation builds to |
| 3 | White | [The cross-walk: one spine, many frameworks](03-the-cross-walk.md) | Explain how one ISM control satisfies PSPF, APRA and SOCI at once |
| 4 | White | [The quarterly diff: when ISM changes](04-the-quarterly-diff.md) | Absorb a new ISM release and see which of your controls changed |
| 5 | White | [Ownership and cadence: the review loop](05-ownership-and-cadence.md) | Run the named-owner review that keeps the map honest |
| 6 | Red + Black | [What feels wrong, and the honest limits](06-honest-limits.md) | Separate real limits from new-technology discomfort |
| 7 | Yellow | [What this buys you](07-benefits.md) | Name the concrete, mechanism-backed gains for your org |
| 8 | Green | [Working it: the whole review flow offline](08-working-the-flow.md) | Run the baseline, cross-walk, and release review end to end |

A one-page glossary of the terms used throughout sits at
[`appendix-glossary.md`](appendix-glossary.md). The governance draft for the
cross-walk owner role lives in the architect pack's
[`docs/architect-pack/07-crosswalk-ownership.md`](../architect-pack/07-crosswalk-ownership.md),
and the model-by-model explanation in the training pack's
[`docs/oscal-training-pack/03-data-formats.md`](../oscal-training-pack/03-data-formats.md).

## The boundary, stated once up front

Nothing in this pack — or in OSCAL, or in the tooling in this repo — decides
that a control *is* satisfied, and nothing in it certifies. The **baseline** is
the set of ISM controls an organisation chooses to build to; the **cross-walk**
is the analyst judgement that says a given ISM control *contributes to* or
*overlaps with* a PSPF/APRA/SOCI obligation. Both are records of a decision a
person made, versioned so they can be reviewed. When a tool reports that a
control "maps to" a framework, it is reading a mapping a person wrote and
committed — it did not invent the link, and it does not verify the control is
met. Your job is to keep the mapping honest: reviewed at the right cadence,
anchored to the release it was validated against, and never silently blended
into the architecture.
# Architect session brief: OSCAL for the Australian compliance spine

This is the facilitator's run-book for the architect feedback session. It turns
the pack into one structured 90 minutes: a live demo, a worked example to reason
over, and the six questions we actually want challenged. Its goal is specific,
useful critique of the architecture, not a demo bravo and certainly not
agreement for its own sake.

## Who is in the room

- **Security architects**: the primary audience; their challenge is the point.
- **A CISO or senior security leader**: present for the decision-loop question
  and to filter the leave-behind through the realistic adoption lens.
- **The facilitator** (you): holds the clock and the questions; does not
  answer for the room.
- **Optional: a control owner or two**: grounds the cross-walk question in how
  the mapping work actually feels.

## Session shape

```mermaid
flowchart LR
    A["0 · Framing<br>(5 min)"] --> B["1 · Live demo<br>(15 min)"]
    B --> C["2 · Worked<br/>example<br/>(15 min)"]
    C --> D["3 · Six<br/>questions<br/>(40 min)"]
    D --> E["4 · Decision<br/>capture<br/>(10 min)"]
    E --> F["5 · Leave-<br/>behind<br/>(5 min)"]
```

## The room's time budget

| # | Segment | Minutes | Action |
|---|---|---|---|
| 0 | Framing | 5 | State the boundary in one line; set the challenge tone |
| 1 | Live demo | 15 | Run the five-command demo; no talking over the tool |
| 2 | Worked example | 15 | Put Meridian Mutual in front of them; read the `ism-1405` row |
| 3 | Six questions | 40 | Push 1 on 6 from `05-architect-questions.md`; capture on the worksheet |
| 4 | Decision capture | 10 | Read back the room's decisions against the visible rubric |
| 5 | Leave-behind | 5 | Hand over the one-pager; state the follow-up date |

## Demo reliability (rehearse this before the real session)

The four-command demo pulls the live ISM from ASD's GitHub mirror in step 1.
Rehearse it once in the venue or offline before the session; if the venue has no
network or the mirror is slow, fall back to a cached run from `build/` and
`testdata/` so the room never watches a fetch hang:

```bash
# Offline fallback: baseline + matrix without a live fetch
./bin/oscal-cli apply  --catalog testdata/ism-catalog.json --classification PROTECTED
./bin/oscal-cli map     --controls testdata/controls-protected.json --policy data/au_mapping.rego
```

If you have not rehearsed the exact commands in the venue, do steps 1 and 3
from the cached `build/` output instead of a live fetch. A demo that dies on
network is the fastest way to lose the room's confidence in the relevance of
everything that follows.

## The framing (open with this, 5 minutes)

State the boundary before any enthusiasm forms:

> OSCAL makes the control baseline machine-readable and keeps every Australian
> framework traceable to it. It does not decide compliance, run control tests, or
> replace the authorising officer. The mapping from ISM controls to PSPF, APRA
> CPS 234 and SOCI CIRMP is real on-going judgement, and it is the thing most
> worth challenging today.

Then set the tone: *the answered questions are boring; the open ones are the
meeting.*

## The live demo (15 minutes)

Run this verbatim, reading the numbers out loud. Do not narrate opinions; let
the tool speak.

```bash
go build -o bin/oscal-cli ./cmd/oscal-cli

# 1. Baseline selection is a data operation, not a review
./bin/oscal-cli fetch --classification PROTECTED
./bin/oscal-cli apply --mirror --classification PROTECTED

# 2. One ISM control satisfies several Australian frameworks at once
./bin/oscal-cli map --controls testdata/controls-protected.json --policy data/au_mapping.rego

# 3. The quarterly ISM change is a diff, not a re-read from PDFs
./bin/oscal-cli fetch --classification PROTECTED --version v2026.06.18
./bin/oscal-cli diff --old build/ism/v2026.06.18/*.json --new build/ism/ISM_PROTECTED*.json

# 4. A legacy PDF/Excel/Confluence store migrates only under a review gate
./bin/oscal-cli legacy --input data/work/adapter_rows.json

# 5. The accepted rows close a real System Security Plan, validated
./bin/oscal-cli legacy --input data/work/adapter_rows.json --format controls \
  | ./bin/oscal-cli ssp --controls - --system core-banking --profile "#ISM_PROTECTED" --format json \
  | ./bin/oscal-cli validate --file -
```

Step 4 is where the honesty lives: the row from Confluence that contradicts the
Excel export is surfaced in the review queue as `[CONFLICT]`, not silently
merged. Step 5 is where the migration path closes: accepted rows flow through
`ssp` into a validated plan without re-keying.

Pause at step 3 and say the payoff line: *"when the ISM ships a new release,
which of our controls' evidence changed is a join, answered in seconds, not a
week of re-reading PDFs."*

If the room has no network or the fetch is slow, run the offline fallback from
the Demo reliability section instead. That still shows the baseline and the
matrix without the live fetch. The point is the architecture, not the
bandwidth.

## The worked example (15 minutes)

Hand the room `06-worked-example-meridian-mutual.md` and walk the `ism-1405`
row: one centralised event logging control, four obligations (ISM, APRA CPS
234, Essential Eight ML2, SOCI CIRMP) from one implementation. Then ask the
load-bearing question the example exists to surface:

> If Meridian is a real bank under real obligations, does a single ISM spine
> with every framework as rules over it hold up, or does something structural
> break? Point at the row where it breaks.

This is the moment the session either validates the model or finds the flaw.
Let it run; do not rescue it.

## The six questions (40 minutes)

**Put the rubric up before question 1 and leave it up for the whole segment:**

> For each question the room lands on one of three verdicts: **sustain**
> (the architecture holds), **change** (point at what changes), or **kill**
> (the model breaks here). No "it depends" without a lead leaning one way.

From `05-architect-questions.md`. Run **all six**, but budget by weight and by
who is in the room:

- Questions **1, 2 and 5** are the architecture's spine; 10 minutes each when
  the right people are present.
- **Q2 is a decision, not a discussion.** Only run it as a full question if a
  person with the authority to own the cross-walk is in the room. If none is,
  state that this room cannot answer it, record it as an open ownership
  question with a named follow-up, and give its 10 minutes to Q6.
- **Q6** deserves 6 to 8 minutes whenever a CISO/leader is present: it is the
  question they actually stay for.
- **Q4** (OSCAL 2.0) is a position-capture, not an open debate: give it 3 to 4
  minutes to state a position. It is speculative on a standard that may change
  the mapping model anyway; do not let it burn the room.

1. Is one spine, N overlays sound for Australia, or do some sectors need their
   own control world?
2. Who owns the ISM <-> PSPF <-> APRA <-> SOCI cross-walk, and what cadence
   tracks the quarterly ISM + regulator feedback? (Proposal: `07`.
   Challenge it. *Only full-weight if a decision-maker is present.*)
3. Is OSCAL JSON the right interchange, or do the vendor evidence exports come
   first?
4. How much of OSCAL 2.0 should we design for now, given the mapping model may
   change anyway? (*Position-capture, not open debate.*)
5. Classification handling: are AU `props` the right carry, or should
   classification be first-class? (This is where the ISM's own `applicability`
   precedent bites.)
6. The decision loop stays human. Does that undermine the value, and where does
   automating more stop being worthwhile? (*Full weight when a CISO/leader is
   present.*)

## Decision capture (10 minutes)

Before anyone leaves, read back against the flipchart rubric what the room
landed on per question, using their words. The three things to extract:

- **Sustain / change / kill**: verdict on the one-spine-N-overlays model.
- **Cross-walk ownership**: did they accept the named owner + cadence, or
  redirect it?
- **First deliverable**: the smallest slice worth shipping for a real
  engagement (question 7 lands here if it was not asked as a full question).

**Use the capture worksheet.** One sheet, the six questions with blank answer
rows and a sustain/change/kill column plus an Owner column, printed in advance.
It is what makes question-by-question capture a deliverable rather than a
memory. Write the outcomes into the pack's decision log (see Follow-up).

## The leave-behind (5 minutes)

Hand over `02-what-oscal-does-and-does-not-do.md` and this line of contact.
State a concrete follow-up date and owner.

## Follow-up

Fold the room's answers back into the pack:

- Append a dated **decision log** section to `03-architecture-decision-record.md`
  with the three captures (sustain/change/kill, cross-walk ownership,
  first deliverable) and which question each came from.
- If the room redirected cross-walk ownership, update `07` to reflect who the
  architects actually assigned.
- If a question produced a structural objection, open a Git issue on `oscal-cli`
  so the objection is tracked, not lost.

## What a good session looks like

The room leaves with the architecture tested against a concrete school, the
decision loop challenged, and the ownership question answered, and with the
facilitator holding three recorded decisions rather than a room full of polite
agreement. The pack is cheap to destroy early; that is the point.

<!-- pack-nav -->
---
**Previous:** [← Who owns the ISM to PSPF/APRA/SOCI cross-walk](07-crosswalk-ownership.md) · **Next:** [Worked walkthrough: Meridian Mutual's first OSCAL year →](09-walkthrough-meridian-year.md)
<!-- /pack-nav -->

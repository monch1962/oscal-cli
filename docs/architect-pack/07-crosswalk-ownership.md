# Who owns the ISM to PSPF/APRA/SOCI cross-walk

The idea behind the spine is that one ISM control satisfies obligations under
several frameworks at once. The Rego overlay makes that visible and versioned.
But the judgement itself, the answer to "does ISM control X satisfy CPS 234
area 5", is real, on-going work. It needs a named owner, a versioned review
cadence, and a route for regulator feedback. This page proposes how that runs.
It is a governance draft for the architect review, not a finished policy.

## The problem in one sentence

The mapping is the thing that survives or dies on first contact, so it needs an
owner and a process before it needs any more tooling.

## Who owns it

Give the cross-walk a single accountable owner, not a committee. In a real
organisation that is the security architect or the assessment lead who already
owns the ISM baseline. One person. A named deputy with access covers holidays
and departure.

The owner has three jobs:

- Read the map before each ISM release lands, and after it lands.
- Decide, with the control owner, whether a changed ISM control still maps to
  the same framework obligations.
- Record the decision and move the release marker, so the next diff knows
  where the process stopped.

No one else edits the cross-walk. The owner and the deputy are the two people
who can. That keeps the file a single source of truth instead of a shared
spreadsheet.

## The review cadence

Two cadences, and they are different.

**Quarterly, tied to the ISM release.** The ISM ships several times a year and
the diff-impact gate already forces a review round when a mapped control
changes. This cadence is mechanical. The gate runs for you, and it fails the
build until an owner has looked at the affected rows.

**Annually, or on framework change, a judgement pass.** Every framework review
round (a new PSPF, a revised CPS 234, a CIRMP amendment) is not caught by the
ISM diff, because the ISM did not change. The owner schedules one pass a year,
or on the announcement of a framework change, to re-read the overlay rules and
re-check the mappings still matched to that framework's current obligations.
This is the pass that nothing automates, so it needs a calendar entry, not a
hope.

## The versioning rule

The tracking head in the cross-walk points at the ISM release it was last read
against, and the diff runs from that head. Two rules keep it honest:

- A mapping is only "reviewed" after an owner has looked at it. A release the
  diff produced but no one has read does not move the marker.
- The reviewed marker moves only in a defined event, the release review, never
  as a side effect of running a report.

This gives you a state you can point an auditor at: here is the release the map
was validated against, here is what changed since, here is the review that
disposed of it.

## Where regulator feedback goes

ASD runs a feedback process on the ISM. When a control owner disagrees with a
mapper, or an ASD clarification changes how a control should be read, that
goes back into the ISM feedback form and onto the next review round. The owner
keeps a line in the cross-walk notes saying which comment fed which row. It
does not need to be elaborate, but the trail should be traceable from a mapping
row to the regulator exchange that informed it.

## What the gate does and does not do

The diff-impact gate is the mechanism that forces the cadence: it compares the
latest release to the last read one, and if any mapped ISM control changed it
fails until an owner reviews the affected SHIELD-AI controls or rows. It does
not make the judgement. It only stops the process from silently going stale.
The gate exists to hand you a bounded set of changes to read, not to decide
what they mean.

That distinction is the whole point. The automation catches the change and
blocks; a person decides what it means. If you hear "the gate did it", the
process has drifted.

## Adoption sequence

1. Name the owner and deputy. Record the names in the cross-walk meta.
2. Set the tracking head to the current ISM release.
3. Run the live diff once to confirm the gate passes at the current baseline.
4. Put the annual framework pass on the calendar.
5. Add the ASD feedback-form contact to the owner's process notes.

This gets the governance almost free, because the tooling already exists. What
has been missing is the named owner and the calendar, not the software.

## What the architect review should challenge

- Is one owner enough, or should sector overlays (banking vs energy) have
  their own owners, since the firms below them differ?
- Is the reviewed-release marker the right state to attest, or does an auditor
  need a full change log of every mapping edit, not just the last review?
- Should the annual judgement pass also cover the AU `props` themselves, or is
  that out of scope for the cross-walk owner?
- Where does the boundary sit between the cross-walk owner and whatever GRC
  tool eventually consumes the output?

These are the questions to answer before the cross-walk is load-bearing in a
client engagement, because once it is in an assessment, the weakest link is
not the tool, it is the map no one takes responsibility for.

<!-- pack-nav -->
---
**Previous:** [← Worked example: Meridian Mutual Bank](06-worked-example-meridian-mutual.md) · **Next:** [Architect session brief: OSCAL for the Australian compliance spine →](08-architect-session-brief.md)
<!-- /pack-nav -->

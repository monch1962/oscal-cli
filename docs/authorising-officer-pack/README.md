# OSCAL for Authorising Officers

A walkthrough pack for the person who makes the final call: the **authorising
officer** who decides whether a system's controls and evidence warrant
approval to operate. It is written for someone who knows what accreditation
means, who has read SSPs and assessment reports before, and who assumes little
to nothing about the *machine-readable* way these artefacts are now produced
and stored.

Your job is the decision everything else feeds. The architects decided what
the spine is (`docs/architect-pack/`), the platform engineers build against it
(`docs/devops-pack/`), the assessors record against it
(`docs/assessor-pack/`), and the baseline owner keeps the cross-walk honest
(`docs/baseline-pack/`). Your job is to sit with the artefacts they produced
and answer: **does this system get approval, with what conditions?**

Like the assessor pack, this one uses Edward De Bono's Six Thinking Hats as
its learning arc and treats the diagrams as the load-bearing explanation. It
assumes you have not seen an OSCAL document before. The facts come first, then
the honest limits, then the benefits tied to mechanisms, then a
paste-and-run walkthrough that lets you read a real SSP and a real
assessment-results document offline.

## How to use this pack

- **Before your next accreditation or approval:** read the chapters in order,
  roughly ninety minutes including the diagrams.
- **When a report lands on your desk:** keep chapter 8 (working it) beside you
  as a run sheet — it walks you through reading the actual artefacts.
- **When someone tells you "the tool says it's compliant":** chapter 6 (the
  honest limits) is the reply. Nothing in this pack — or in OSCAL, or in the
  tooling this repo ships — ever decides that a control is satisfied. It
  *describes* and *records*; you decide.

Everything you are shown below runs **offline, against fixtures committed to
this repo** — the same rule as every other pack. You do not need to run the
commands to make a decision; they are there so you can see the real artefacts,
and re-run them if you want proof the outputs are genuine, not hand-composed.

## The chapters

| # | Hat | Chapter | You will be able to |
|---|---|---|---|
| 0 | Blue | [What OSCAL is for an authorising officer](00-framing.md) | See your decision in the machine-readable record without re-learning the job |
| 1 | White | [The documents you are handed](01-the-documents-you-receive.md) | Name the four artefacts and what each one tells you |
| 2 | White | [Who produced what](02-who-produced-what.md) | Trace every artefact to the team and the honesty that went into it |
| 3 | White | [The boundary, described](03-the-boundary-described.md) | Read the system security plan and see what the system claims |
| 4 | White | [What the assessor recorded](04-what-the-assessor-recorded.md) | Read the assessment results and weigh the findings |
| 5 | White | [The cross-walk and the matrix](05-the-cross-walk-and-matrix.md) | See which frameworks one control satisfies at once |
| 6 | Red + Black | [What feels wrong, and the honest limits](06-honest-limits.md) | Separate real limits from discomfort with the new medium |
| 7 | Yellow | [What this buys you](07-benefits.md) | Name the concrete, mechanism-backed gains |
| 8 | Green | [Working it: from artefacts to a decision](08-working-the-decision.md) | Read a real SSP and findings set offline, end to end |

A one-page glossary of the terms used throughout sits at
[`appendix-glossary.md`](appendix-glossary.md). The model-by-model explanation
lives in the training pack's
[`docs/oscal-training-pack/03-data-formats.md`](../oscal-training-pack/03-data-formats.md),
and the full Meridian worked year in
[`docs/architect-pack/09-walkthrough-meridian-year.md`](../architect-pack/09-walkthrough-meridian-year.md).

## The boundary, stated once up front

Nothing in this pack — or in OSCAL, or in the tooling in this repo — performs
an assessment or makes a certification decision. It produces a system security
plan that *describes* the boundary and what the system claims, and it *records*
what an assessor recorded into assessment-results. The deciding is a human act,
and in the Australian model that human is you, the authorising officer. When a
report "says" a control is Satisfied, what it actually did was record a value a
person chose — the assessor — as their recorded view. Nothing has verified it,
and nothing except the accreditation decision you make can give it force.
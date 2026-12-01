# OSCAL for Security Assessors

A walkthrough pack for independent security assessors who are new to the Open
Security Controls Assessment Language (OSCAL). It assumes you know how to run
an assessment — how to test a control, weigh evidence, and write a finding —
and it assumes next to nothing about the *machine-readable* way the artefacts
you work with are produced and stored. The two chapters the other packs in
this repo assume (architecture and a worked Meridian year) exist already as
`docs/architect-pack/` and `docs/oscal-training-pack/`; this pack is the
assessor's side of the same spine.

Your job is happily closer to unchanged than the tooling around you suggests.
OSCAL does not change *what* an assessment is. It changes *how the evidence
and findings travel*: instead of emails with .docx attachments and tables that
re-key the same facts four times, the material is JSON files produced once and
rendered many ways. Somebody still has to look at the reality behind the
controls and say what they found. That somebody is you.

The pack is written with Edward De Bono's Six Thinking Hats as the learning
arc, the same device used for the architect pack. Each chapter wears one hat:
the facts first, then the emotional reaction an assessor actually feels on
first contact, then the honest limits, then the benefits tied to mechanisms,
then how to work it for real with paste-and-run commands, and a synthesis that
answers "so what do I actually do Monday?"

## How to use this pack

- **Before your first OSCAL-driven assessment:** read the chapters in order.
  Budget roughly ninety minutes; the diagrams are the load-bearing part.
- **The day of the assessment:** keep chapters 3 (the feedback loop) and 7
  (working it) beside you as a run sheet.
- **When a colleague asks "who made this JSON and do I trust it?":** chapter 2
  (ownership) is the answer.

Everything you are shown below runs **offline, against fixtures committed to
this repo** — same rule as the architect walkthrough. Build the tool once and
paste the commands.

```bash
export PATH=/usr/local/go/bin:$PATH
cd ~/Projects/oscal-cli
go build -o bin/oscal-cli ./cmd/oscal-cli
export PATH="$PWD/bin:$PATH"        # so the docs' `oscal-cli` commands resolve
```

## The chapters

| # | Hat | Chapter | You will be able to |
|---|---|---|---|
| 0 | Blue | [What OSCAL is for an assessor](00-framing.md) | Place OSCAL in your existing workflow without re-learning the job |
| 1 | White | [The OSCAL models you will meet](01-oscal-models.md) | Read any of the four JSON payload types |
| 2 | White | [Who produces each JSON](02-ownership.md) | Trace every artefact to the team that owns it |
| 3 | White | [The JSON you are given](03-the-json-you-receive.md) | Read the payloads a client hands you |
| 4 | White | [The feedback loop: your findings become JSON](04-the-feedback-loop.md) | Fill the Excel template and see it become new JSON |
| 5 | White | [Artefact generation: one set of JSONs, many tellings](05-artefact-generation.md) | Explain how the many stakeholder documents are produced |
| 6 | Red + Black | [What feels wrong, and the honest limits](06-honest-limits.md) | Separate real limits from new-technology discomfort |
| 7 | Yellow | [What this buys you](07-benefits.md) | Name the concrete, mechanism-backed gains |
| 8 | Green | [Working it: how to actually assess](08-working-the-assessment.md) | Run the whole flow offline, paste-and-run |

A one-page glossary of the terms used throughout sits at
[`appendix-glossary.md`](appendix-glossary.md); the deeper model-by-model
explanation lives in the training pack's
[`docs/oscal-training-pack/03-data-formats.md`](../oscal-training-pack/03-data-formats.md),
and the full Meridian worked year (what the organisation did to produce the
JSON you assess) in [`docs/architect-pack/09-walkthrough-meridian-year.md`](../architect-pack/09-walkthrough-meridian-year.md).

## The boundary, stated once up front

Nothing in this pack — or in OSCAL, or in the tooling in this repo — performs
an assessment or makes a certification decision. The JSON records what was
asserted and what was found; the *deciding* is a human act by an authorising
officer, informed by your findings. Every artefact you see below carries that
limit. If a command "says" a control is satisfied, what it actually did was
record that the assessor chose that value — it did not verify it.
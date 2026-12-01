# OSCAL for Platform and DevOps Engineers

A walkthrough pack for the engineers who operate the toolchain this repo ships.
It is written for a platform, SRE, or DevOps engineer who knows how to run
infrastructure-as-code, marshal data in JSON, and wire a pipeline — and who
assumes next to nothing about OSCAL itself. Your job is the one that makes the
machine-readable security record *real*: you migrate the messy legacy store
into the spine, you generate the system plan, and you keep the governed
component register honest against what infrastructure actually declares.

The other packs in this repo cover the bookends: the architects decided what
the spine is (`docs/architect-pack/`), the assessors read and record against it
(`docs/assessor-pack/`). This pack is the middle — the part that turns
decisions and JSON into things that build, deploy, and stay in step.

Like the assessor pack, this one uses Edward De Bono's Six Thinking Hats as its
learning arc. Each chapter wears one hat: the facts first, then the honest
limits, then the benefits tied to mechanisms, then a paste-and-run walkthrough
of the whole flow. The diagrams are the load-bearing part — read them even
when the prose is familiar.

## How to use this pack

- **First pass:** read the chapters in order on a single sitting, roughly an
  hour. The hat arc takes you from framing to the full working loop.
- **Building the tool and running offline:** everything below runs against
  fixtures committed to this repo, no network needed. Build once, then run the
  commands from the repo root:

```bash
export PATH=/usr/local/go/bin:$PATH
cd ~/Projects/oscal-cli
go build -o bin/oscal-cli ./cmd/oscal-cli
export PATH="$PWD/bin:$PATH"        # so the docs' `oscal-cli` commands resolve
```

- **Day to day:** keep chapter 5 (the migration path) beside you when you
  ingest a legacy store, and chapter 3 (the JSON you generate) open when you
  wire a new verb into CI.

## The chapters

| # | Hat | Chapter | You will be able to |
|---|---|---|---|
| 0 | Blue | [What OSCAL is for an implementer](00-framing.md) | See your job in the machine-readable record without re-learning it |
| 1 | White | [The OSCAL documents you will meet](01-oscal-documents.md) | Name the four document types and which ones your toolchain touches |
| 2 | White | [The toolchain map: verbs to jobs](02-toolchain-map.md) | Pick the right verb for each job in the pipeline |
| 3 | White | [The JSON you generate](03-json-you-generate.md) | Read the plan and the controls you emit |
| 4 | White | [The component register and your infrastructure](04-components-and-iac.md) | Diff the governed register against IaC and read the drift signal |
| 5 | White | [The migration path](05-migration-path.md) | Turn a messy legacy store into accepted rows, then into a plan |
| 6 | Red + Black | [What feels wrong, and the honest limits](06-honest-limits.md) | Separate real limits from new-tool discomfort |
| 7 | Yellow | [What this buys you](07-benefits.md) | Name the concrete, mechanism-backed gains for your team |
| 8 | Green | [Working it: the whole flow offline](08-working-the-flow.md) | Run migration, planning, and drift detection end to end |

A one-page glossary of the terms used throughout sits at
[`appendix-glossary.md`](appendix-glossary.md). The deeper model-by-model
explanation lives in the training pack's
[`docs/oscal-training-pack/03-data-formats.md`](../oscal-training-pack/03-data-formats.md),
and the full Meridian worked year in
[`docs/architect-pack/09-walkthrough-meridian-year.md`](../architect-pack/09-walkthrough-meridian-year.md).

## The boundary, stated once up front

Nothing in this pack — or in OSCAL, or in the tooling in this repo — performs
an assessment or makes a certification decision. Your toolchain *describes* (it
produces a system plan that states what the boundary and components are) and it
*records* (it ingests what an assessor recorded into assessment-results). It
never asserts that a control is implemented, and it never decides whether the
system is compliant. If a command "says" a control is Satisfied, what it
actually did was record a value a person chose — it did not verify it.

There is a second, implementer-specific boundary: **a discovered resource is
never automatically adopted.** When IaC reports an asset your register has not
taken on, the tool flags it for a human to decide. Adoption stays a governance
act; the tool only raises the flag.
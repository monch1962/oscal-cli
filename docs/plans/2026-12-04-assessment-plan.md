# Authoring the assessment plan, so `import-ap` stops pointing at nothing

**Status: SPEC — not implemented. Held for review.**
**Date:** 2026-12-04
**Decision owner:** the repo maintainer.

## The gap

An `assessment-results` document must name the assessment plan it responds to.
This toolchain puts a stable URN there (`urn:oscal-cli:assessment-instrument`)
and says in a remark that it does not author plans. The reference validator
tries to *resolve* that URI and fails, which is why the committed AR is validated
at schema level only.

Meanwhile the assessor's scope lives in three places that never meet: the
workbook's rows, the catalogue's control list, and the profile the SSP imports.
Nothing records, before the workbook goes out, which controls were in scope —
so nothing can tell an assessor their returned workbook covers something else.

The SSP is the one document in this chain that does exist and is authored here.
An assessment plan pointing at it closes the loop:

```
ssp ──import-profile──▶ profile/baseline
 │
 ├──import-ssp────────┐
 ▼                    │
assessment-plan ──────┘
 │
 └──import-ap─────────▶ assessment-results
```

## What the model requires — measured against OSCAL 1.2.3

- `oscal-ap:assessment-plan` requires `uuid`, `metadata`, **`import-ssp`**,
  `reviewed-controls`; allows `local-definitions`, `terms-and-conditions`,
  `assessment-subjects`, `assessment-assets`, `tasks`, `back-matter`.
- `reviewed-controls` requires `control-selections` (each with
  `include-controls`).
- `import-ssp` takes an `href`, and the constraint tier resolves it — so a URN
  that nobody serves fails validation exactly as the current AR's `import-ap`
  does.

**Probed, not assumed.** A minimal plan with `import-ssp.href =
"./meridian.ssp.json"` and the committed SSP beside it got past the import and
then failed deeper: the SSP's own `import-profile` is
`./demo/docs/ism.catalog.oscal.json`, which was not present at that relative
path. Copying the catalogue to that path made the whole chain validate:

```
$ oscal-cli validate plan.json
The file '…/plan.json' is valid.        (exit 0)
```

Two consequences for the design: a relative path really does resolve (so `D2`
below is settled by measurement), and a plan validates fully only when the
artefacts it imports are shipped *together, at the paths it names* — which is a
packaging rule, not a code one.

## Proposed behaviour

### 1. A `plan` verb

```bash
oscal-cli plan --controls data/work/meridian-mutual-controls.json \
  --system meridian --ssp meridian.ssp.json [--title T] [--version V] [--format text|json]
```

Emits an assessment-plan with:

- `uuid` derived from (system, scope), so the same scope is the same plan;
- `metadata` from the shared builder (title, version, `oscal-version`,
  `last-modified`, the `generator` prop);
- `import-ssp.href` = the `--ssp` value verbatim (a relative path by default);
- `reviewed-controls.control-selections[0].include-controls` = the in-scope
  control ids, sorted;
- a `remarks` sentence stating what the plan does **not** contain: no tasks, no
  assessment platforms, no evidence expectations — the toolchain has none of
  those facts and will not invent them.

### 2. `findings --plan FILE`

- `import-ap.href` becomes the plan's path, so the reference resolves when both
  files sit together (which is how the demo and the packs already arrange them).
- The workbook is checked against the plan's `reviewed-controls`: a row for a
  control outside the plan's scope is an error naming the control ids, not a
  silent inclusion. That is the same contract as `--format`: a value outside the
  allowed set fails loudly.
- Absent `--plan`, behaviour is unchanged (the URN), so existing pipelines and
  the committed sample keep working.

### 3. `validate` learns one more kind

`assessment-plan` joins catalog, SSP, component-definition and
assessment-results: required elements present, control ids unique, full metadata
(it is an authored type, so the strict rule applies).

## Rejected alternatives

- **Point `import-ap` at the workbook.** It would resolve, but a workbook is not
  an OSCAL document; the reference is then wrong in a way that validates.
- **Put the plan inline in the AR's back-matter.** Legal, but it makes the plan a
  property of the results rather than of the assessment, so it cannot be issued
  *before* the workbook — which is the entire point.
- **Author tasks and assessment platforms now.** They need facts (who runs what,
  on which platform, on which dates) that nothing in this toolchain holds.

## TDD plan — failing tests first, in this order

1. `plan.Build` emits `assessment-plan` with uuid, metadata, import-ssp and
   reviewed-controls; two builds of the same scope are byte-identical.
2. The include-controls set is the sorted scope, and a row outside it is not
   silently dropped (scope comes from `--controls`, so this is about ordering
   and completeness).
3. Harness: `plan --ssp ssp.json` writes a document that the reference
   implementation validates **fully** when the SSP and the catalogue the SSP
   imports both sit at the paths they name — the first document in this repo
   whose `import-*` reference actually resolves. A test must also pin the
   failure mode: the same plan with the catalogue absent fails, so a future move
   of the fixtures is caught rather than silently degrading to a URN.
4. Harness: `findings --plan plan.json` sets `import-ap.href` to the plan path.
5. Harness: a workbook row outside the plan's reviewed-controls fails, naming
   the ids; the same input without `--plan` still succeeds.

## Open decisions

- **D1 — verb name.** `plan` (short, but collides in conversation with the plan
  of action) or `assessment-plan` (unambiguous, long). Recommended: `plan`, with
  the help text saying "assessment plan".
- **D2 — `import-ssp` href form.** ~~Relative path or URN?~~ **Settled by the
  probe above:** a relative path resolves and validates fully; a URN does not.
  The only remaining question is whether the packs commit the SSP and catalogue
  at the paths the plan names, which is a packaging decision.
- **D3 — out-of-scope rows.** Hard error, or a warning with the rows included?
  Recommended: hard error, consistent with the strict `--format`/`--version`
  contract and because an out-of-scope finding in an AR is a scope breach, not a
  style question.
- **D4 — evidence expectations.** Author them in the plan (per-control "evidence
  required") or leave out? Recommended: leave out of v1. Nothing in the
  toolchain knows what evidence a control needs; the assessor's own evidence
  strings (now back-matter references, see the evidence work) are the honest
  record of what was actually produced.

## Non-goals

- No tasks, assessment platforms, assessment subjects, terms and conditions,
  observations or `local-definitions`.
- No multi-assessor identity or signatures.
- No change to the POA&M or the workbook template.

## Reopen conditions

- Provider inheritance (the G2 design note) lands: the plan then has to say which
  controls are inherited rather than assessed, and `reviewed-controls` is where
  that distinction would have to live.
- An assessment-platform or scheduling feature appears: tasks become meaningful
  and the "no tasks" remark would be wrong.

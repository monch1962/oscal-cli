# 8. Working it: the whole review flow offline

**Hat:** Green (the paste-and-run run sheet that ties chapters 2-5 into one loop).

Everything here runs **offline, against fixtures committed to this repo** — the
same rule as every other pack. Build the tool once, then run the commands from
the repo root.

```bash
export PATH=/usr/local/go/bin:$PATH
cd ~/Projects/oscal-cli
go build -o bin/oscal-cli ./cmd/oscal-cli
export PATH="$PWD/bin:$PATH"
```

This is the flow you run on the day an ISM release lands, and the same commands
serve you week to week. Four stages, in the order you actually work them.

## Stage 1 — Read your baseline

List the controls at the baseline you own. The two fixture catalogs
(`testdata/ism-catalog.json` and `...-old.json`) stand in for two ISM releases,
so the whole flow works with no network.

```text
$ oscal-cli apply --catalog testdata/ism-catalog.json --classification PROTECTED
ism-1637	An outsourced cloud service register is developed, implemented and maintained
ism-1570	Outsourced cloud service providers undergo an IRAP assessment at least every 24 months
ism-2112	Disable direct external data access for AI applications handling classified data
```

That is the set of controls in scope at PROTECTED. `--essential-eight ML2` adds
the E8 filter; the tab-separated output pastes straight into a comparison sheet.

## Stage 2 — Read the cross-walk

Run your mapping policy over the controls and see which frameworks each one
contributes to:

```text
$ oscal-cli map --controls testdata/controls-protected.json --policy data/au_mapping.rego
| Control | Title | Classification | Regulators | Mapped frameworks |
|---|---|---|---|---|
| ism-1570 | Outsourced cloud service providers undergo an IRAP assessment at least every 24 months | PROTECTED | asd, apra | apra-cps234, essential-eight, pspf, soci-cirmp |
| ism-1637 | An outsourced cloud service register is developed, implemented and maintained | PROTECTED | asd, apra | apra-cps234, pspf |
| ism-2112 | Disable direct external data access for AI applications handling classified data | PROTECTED | asd | pspf, soci-cirmp |
```

One control, several frameworks — the one-spine model rendered. This is the
table you would show a framework controller who asks "is this actually mapped?"

Want the machine-readable form for a report? `--format json` adds a
`mapped_frameworks` array per control:

```text
$ oscal-cli map --controls testdata/controls-protected.json --policy data/au_mapping.rego --format json
[
  {
    "id": "ism-1570",
    "title": "Outsourced cloud service providers undergo an IRAP assessment at least every 24 months",
    "classification": "PROTECTED",
    "essential_eight": "ML2",
    "sector": "finance",
    "regulators": ["apra", "asd"],
    "mapped_frameworks": ["apra-cps234", "essential-eight", "pspf", "soci-cirmp"]
  }
  ...
]
```

## Stage 3 — Absorb the quarterly diff

Now the release moved. Diff the old release against the new one:

```text
$ oscal-cli diff --old testdata/ism-catalog-old.json --new testdata/ism-catalog.json
added: 0, removed: 0, changed: 1
  ~ ism-1637
```

One control changed. The text tells you the summary; the `~ ism-1637` line is
your queue. In the poured-over flow you now open ism-1637 in the new release,
read its statement, and decide for each framework it maps to whether the link
still holds. (When a release is identical, the diff reads
`added: 0, removed: 0, changed: 0` — your baseline is current.)

```text
$ oscal-cli diff --old testdata/ism-catalog.json --new testdata/ism-catalog.json
added: 0, removed: 0, changed: 0
```

For a report or a monitoring check, `--format json` gives the change set —
remember the lists come back as `null` when empty, so treat empty as empty when
you script against it (see chapter 4).

## Stage 4 — Check your documents are well-formed

Before you publish a baseline or hand one to the assessors, run it through the
structural conformance check:

```text
$ oscal-cli validate --file testdata/ism-catalog.json
ok: testdata/ism-catalog.json is a conformant catalog document
```

`validate` recognises catalog, system-security-plan, component-definition and assessment-results documents. Note what it
does *not* do: it confirms the document is structurally a conformant OSCAL
catalog — it does not assess your controls, and it is not a certification.

## The whole loop, and where each stage fits

```mermaid
flowchart LR
    A[apply<br/>read baseline] --> X[map<br/>read cross-walk]
    X --> D[diff<br/>absorb release]
    D --> V[validate<br/>check<br/>documents]
    V --> A
```

That is the cadence. Week to week you read the baseline and the map; when the
ISM ships, the diff hands you a bounded change list; before anything is consumed,
validate. Nothing here decides a control is met — the cross-walk records that
you have *linked* it, and validate records that the file is well-formed.

## What to do Monday

1. **This week:** build, then run stages 1 and 2 — know your baseline and your
   map.
2. **When the ISM releases:** run stage 3; open each `~` changed control; decide
   the mapping; move the release marker in a real review, never as a report
   side effect.
3. **Before anything goes to an assessor:** run stage 4 on the shipped document.
4. **Once a year, or on a framework change:** re-read the cross-walk rules
   against the framework's current obligations — the pass nothing automates, so
   put it on the calendar.

The flow is deliberately short because the judgement is the long part. The tools
keep the record current and honest; you keep the map right. Both are halves of
the same job.

<!-- pack-nav -->
---
**Previous:** [← 7. What this buys you](07-benefits.md) · **Next:** [Appendix: glossary →](appendix-glossary.md)
<!-- /pack-nav -->

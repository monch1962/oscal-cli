# Ch. 8 — Working it: from artefacts to a decision

**Hat: Green (the paste-and-run run sheet).**

This is the chapter to keep open while you review. It walks you through reading
a real System Security Plan and a real Assessment Results document against
committed fixtures — offline, paste and run — so you can see the exact shapes
chapters 3-5 described, and verify the properties they claimed (determinism
especially). You do not need to run these commands to make a decision; they are
here so the artefacts you are reading are real, not hand-composed.

Everything runs from the repo root, building the tool once:

```bash
export PATH=/usr/local/go/bin:$PATH
cd ~/Projects/oscal-cli
go build -o bin/oscal-cli ./cmd/oscal-cli
export PATH="$PWD/bin:$PATH"        # so the docs' `oscal-cli` commands resolve
```

## Stage 1 — Read the system's claim (the SSP)

Generate the System Security Plan for the Meridian fixture:

```text
$ oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
    --system meridian-prod --title "Meridian Core Banking" \
    --version 1.1 --profile "#ISM_PROTECTED"
# System security plan: Meridian Core Banking

Version: 1.1
Import profile: #ISM_PROTECTED
System: System security plan for meridian-prod.

| Control | Requirement |
|---|---|
| ism-0009 | Supplementary security controls are identified for each system |
| ism-0043 | Systems have a cyber security incident response plan |
| ...
```

That text view is the boundary described: the baseline (`#ISM_PROTECTED`), the
system, and the in-scope controls. The machine view (`--format json`) is the
same record with the full `props` per control — the AU context you saw in
chapter 3.

**The first check:** the `Import profile` line. If it is not the baseline you
expected, stop — nothing downstream is reliable.

## Stage 2 — Verify determinism (the property that makes diffing honest)

The SSP is deterministic: the same inputs always give the same bytes. See it
yourself:

```bash
oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-prod --title "Meridian Core Banking" \
  --version 1.1 --profile "#ISM_PROTECTED" --format json > /tmp/ao-a.json
oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-prod --title "Meridian Core Banking" \
  --version 1.1 --profile "#ISM_PROTECTED" --format json > /tmp/ao-b.json
cmp /tmp/ao-a.json /tmp/ao-b.json && echo "byte-identical: the SSP is deterministic"
```

`cmp` reports nothing (success) — the two runs are byte-identical, same UUID, no
timestamps or random values. That is what makes "what changed since last
round" a computable diff rather than a re-read. (**The `--format json` keys are
sorted, so `cmp` passes cleanly; the current sorted-JSON emission is expected**,
not a bug.)

## Stage 3 — Read what the assessor recorded (the AR)

The committed fixture `data/work/meridian-irap-scaffold-filled.xlsx` is the
returned IRAP scaffold — the workbook an assessor filled in against the Meridian
controls. Ingest it with the `findings` verb:

```text
$ oscal-cli findings --controls data/work/meridian-mutual-controls.json \
    --system meridian-prod --input data/work/meridian-irap-scaffold-filled.xlsx \
    --format json
{
  "assessment-results": {
    "uuid": "...",
    "metadata": { "title": "Assessment results", "last-modified": "1970-01-01T00:00:00Z", "version": "1", "oscal-version": "1.2.3" },
    "import-ap": { "href": "urn:oscal-cli:assessment-instrument" },
    "results": [
      {
        "title": "Assessment results",
        "description": "Assessment results recorded for meridian-prod.",
        "start": "1970-01-01T00:00:00Z",
        "reviewed-controls": { "control-selections": [ { "include-controls": [ "..." ] } ] },
        "remarks": "Records the assessor's recorded view of each control; it does not assert implementation or certification.",
        "findings": [
          { "uuid": "...", "title": "Finding for ism-0009", "description": "...",
            "props": [ { "name": "implementation", "value": "..." },
                       { "name": "assessor-status", "value": "Satisfied" } ],
            "target": { "type": "objective-id", "target-id": "ism-0009",
                        "status": { "state": "satisfied" } } },
          ...
        ]
      }
    ]
  }
}
```

13 findings, one per in-scope control, each carrying the assessor's recorded
implementation, evidence, and status. The `note` at the top is the boundary
traveling with the record.

## Stage 4 — See the reach of a finding (the matrix / cross-walk)

When a finding is Not Satisfied, this is where you find out which obligations it
touches:

```text
$ oscal-cli map --controls data/work/meridian-mutual-controls.json --policy data/au_mapping.rego
| Control | Title | Classification | Regulators | Mapped frameworks |
|---|---|---|---|---|
| ism-0009 | Supplementary security controls are identified for each system | PROTECTED | asd, apra | apra-cps234, essential-eight, pspf, soci-cirmp |
| ism-0043 | Systems have a cyber security incident response plan | PROTECTED | asd, apra | apra-cps234, pspf, soci-cirmp |
| ism-0141 | Service providers report cyber security incidents to a designated point of contact | PROTECTED | apra | apra-cps234, pspf, soci-cirmp |
| ... (rows 4-13 elided — see chapter 5 for the full list) |
```

**The loaded example:** the fixture records `ism-0043` as **Not Satisfied**
("Incident response plan exercised; gap on cloud provider reporting timings").
The cross-walk shows ism-0043 maps to **APRA CPS 234, PSPF, and SOCI CIRMP** —
so that one finding carries residual risk across three regulators at once. That
is the exact chain chapters 4 and 5 described, now visible in real data.

## Stage 5 — Verify the AR is deterministic too

The AR has the same property — ingest the same workbook twice, get the same
bytes:

```bash
for i in 1 2; do
  oscal-cli findings --controls data/work/meridian-mutual-controls.json \
    --system meridian-prod --input data/work/meridian-irap-scaffold-filled.xlsx \
    --format json > /tmp/ar-$i.json
done
cmp /tmp/ar-1.json /tmp/ar-2.json && echo "byte-identical: the AR is deterministic"
```

Because this holds, "what the assessor changed between rounds" is a clean diff —
and editing one cell in the workbook changes only that control's finding.

## From run sheet to decision

The commands above turn a submission into three things you can hold in your
head at once:

1. **The claim** — the SSP's in-scope controls and baseline (Stage 1).
2. **The finding** — what the assessor recorded for each control (Stage 3).
3. **The reach** — which frameworks a Not Satisfied finding touches (Stage 4).

Your decision is the step the tooling cannot take. With the records in front of
you, the review is: **is every in-scope control covered by a finding (no
gap), does the evidence support the statuses, and is the residual risk across
the mapped frameworks acceptable — with what conditions?** That is the same
judgement you have always made; the difference is that the material you weigh it
against is deterministic, paired, and traceable to the baseline and the
regulator obligations it serves.

## The portfolio view

One assessment-results document answers for one system. When you are deciding
across several, `rollup` puts them side by side:

```bash
oscal-cli rollup --ar meridian.assessment-results.json \
  --ar core-banking.assessment-results.json --format text
```

```text
system        scope  satisfied  not-satisfied  undetermined  last-modified
core-banking  12     10         1              1             1970-01-01T00:00:00Z
meridian      13     9          2              2             1970-01-01T00:00:00Z
```

Read the last two columns together. `undetermined` is scope minus the findings
the assessor actually recorded, so it is the one that says how much nobody
looked at — and an assessment with a clean `not-satisfied` count but a large
`undetermined` count is not a clean assessment. A document with no `system-id`
appears as `(unidentified)` rather than disappearing: a portfolio that quietly
drops a system is worse than one that shows a gap.

<!-- pack-nav -->
---
**Previous:** [← Ch. 7 — What this buys you](07-benefits.md) · **Next:** [Appendix — Glossary →](appendix-glossary.md)
<!-- /pack-nav -->

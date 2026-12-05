# The remediation round-trip

Status: **slices A and B done**. Date: 2026-12-05.

## The question, and the answer

Does a remediation round-trip — a client updating findings as fixes land — fit
within OSCAL's intent?

**Yes, as a POA&M workflow. No, as an assessment-results edit.** The standard has
the entire vocabulary for tracking remediation, and deliberately has none for
revising what an assessor recorded. That distinction decides the design.

Measured against `oscal_poam_schema.json` from the v1.2.3 release (148,253 bytes),
not from memory:

| Construct | Members / values |
|---|---|
| `plan-of-action-and-milestones` | `uuid, metadata, import-ssp, system-id, local-definitions, observations, risks, findings, poam-items, back-matter` — it carries its own copies of findings and risks |
| `risk` | `uuid, title, description, statement, props, links, status, origins, threat-ids, characterizations, mitigating-factors, deadline, remediations, risk-log` |
| `risk.status` | `open · investigating · remediating · deviation-requested · deviation-approved · closed` |
| `risk.deadline` | date-time with timezone |
| `risk.remediations[]` (`response`) | `uuid, lifecycle, title, description, props, links, origins, required-assets, tasks, remarks`; `lifecycle` is `recommendation · planned · completed` |
| `risk.risk-log` | `entries[]` of `{uuid, title, description, start, end, props, links, logged-by, status-change, related-responses, remarks}` |
| `poam-item` | `uuid, title, description, props, links, origins, related-findings, related-observations, related-risks, remarks` — **no status, no dates**, so those ride in props |

The assessment-results model has no counterpart: a finding has `target.status`
(`satisfied | not-satisfied`), props and remarks. There is no lifecycle member,
no remediation record, no log. That is not an omission; an AR is a record of an
observation at a point in time, and "now it is fixed" is a different claim, made
by a different document.

## What the tool emits today, and the gap

`findings --poam` emits `poam-items` carrying `au:owner`, `au:due` and
`au:severity` props. It emits **no `risk` objects**, no `risk-log`, no status
transitions. So the tool is using props where the model has members — the exact
habit that `risk.status` and `response.lifecycle` exist to replace.

## Slice A — a POA&M that is already a tracker

One `risk` per finding the assessor recorded as not-satisfied:

| Risk member | Source |
|---|---|
| `uuid` | derived: `DeriveUUID("risk", system, control-id)` — stable across regenerations |
| `title` | `Risk: <control-id>` |
| `description` | the assessor's note (the same text the finding carries) |
| `status` | `open` |
| `deadline` | the workbook's `due`, normalised to `<date>T00:00:00Z`; **omitted when the workbook has none** — no invented dates |
| `remediations[0]` | `lifecycle: planned`, title `Remediate <control-id>`, description from the finding, `props` carrying `au:owner` |
| `risk-log` | omitted until something happens; the first entry is written by a merge, not by generation |

`poam-item` gains `related-risks: [risk-uuid]`. The existing `au:owner`/`au:due`
props stay, because the item is where a reader looks for who and when, and
removing them would break every consumer of the current output.

Determinism is unaffected: derived uuids, and the deadline is a fact from the
workbook rather than a clock reading.

Slice A is implemented: `findings --poam` emits one `risk` per item, with
`status: open`, a `deadline` only when the due is an ISO date, one `response` at
`lifecycle: planned`, and `related-risks` from the item.

Measured while implementing: the reference validator cannot check this document
type at all — it reads a POA&M as an assessment plan and rejects it. That gap is
recorded in the devops pack's honest-limits chapter, because it means the POA&M
is the one emitted document without a conformance check.

## Slice B — `remediate`, the merge

```bash
oscal-cli remediate --poam meridian.poam.json \
  --input meridian.remediation-response.xlsx --out meridian.poam.json
```

The response workbook is the client-facing form, deliberately a spreadsheet
because that is what clients fill in:

| Column (aliases) | Meaning |
|---|---|
| `control_id` (`control`, `control id`) | which risk to update |
| `remediation_status` (`status`) | one of the six `risk.status` values |
| `completed_on` (`completed`, `done on`) | date, required when the status is `closed` |
| `evidence` (`evidence reference`) | required when `closed`; recorded as a prop on the log entry |
| `note` (`comment`, `remarks`) | what was done; carried into the log entry's description |

Merge rules, each of which is a test:

1. **Append, never rewrite.** Every row that changes anything appends a
   `risk-log` entry: `status-change` = the new status, `start` = the merge stamp,
   `end` = the merge stamp when the new status is `closed`, description from the
   note, `logged-by` from `--by` (or omitted).
2. **Forward by default, backward only on purpose.** `open → investigating →
   remediating → closed` is routine; `closed → remediating` is a reopen and
   requires a note; `closed → open` is refused (a reopened risk is `remediating`,
   because somebody is working on it).
3. **Deviation needs a reason.** `deviation-requested` and `deviation-approved`
   require a note; a deviation without a reason is an audit finding of its own.
4. **Closed needs evidence and a date.** No row closes a risk without
   `completed_on` and `evidence`; when `lifecycle` becomes `completed`, a
   `response` is appended with that date.
5. **Unknown control is an error naming it** — a response about a control the
   POA&M does not carry is a mismatched workbook, not a row to skip.
6. **Idempotent.** Re-running the same workbook changes nothing: a row whose
   status, date and note match the latest log entry is `unchanged`.
7. **Refuse a document this tool did not produce** (no `au:generator` on
   metadata): merging into somebody else's POA&M is how a client's register gets
   silently rewritten.

Output is the updated POA&M plus a summary — advanced, closed, reopened,
unchanged, skipped — the same shape of summary `trend` gives.

## Determinism

The merge stamp resolves the same way as every other document stamp: explicit
flag, then `SOURCE_DATE_EPOCH`, then the fixed sentinel announced on stderr. Log
entry uuids derive from `(risk uuid, status, date, note)` so a re-run with the
same workbook and stamp is byte-identical; a re-run at a different stamp appends
nothing, because rule 6 compares content, not time.

## Non-goals

- **Editing the AR.** The assessment record is evidence; the remediation record
  is management. They are different documents by design, and the tool will not
  offer the shortcut.
- **Closing a risk automatically** because a later assessment found the control
  satisfied. That is a merge from `trend`, if it is ever wanted, and it needs the
  same log entry — not a silent status flip.
- **Client-supplied severity** overwriting the assessor's rating.

## Open questions

- Whether a reviewer expects `milestones` (the FedRAMP-style construct does not
  exist in the 1.2.3 POA&M schema — the members above are all there is; the tasks
  live inside `response.tasks`). Confirm before promising milestone dates.
- Where the response workbook template lives: `templates/` beside the report
  brand packs, generated by a `remediate --template` mode rather than a committed
  binary.
- Whether `remediate` should also regenerate the report. It should not: the
  report is a view of the AR, and remediation is not an assessment.

## What implementation changed in the design

- `logged-by` is an array of party uuids in the model, and this toolchain has no
  parties. Rather than point at a uuid that does not exist, the person who
  recorded a response is a prop (`au:recorded-by`) and `logged-by` is omitted.
- The merge is a typed round trip of the members the tool emits, not a general
  OSCAL editor; that is why it refuses a POA&M with no generator record.
- Closing appends a `response` at `lifecycle: completed` and sets the entry's
  `end` to the completion date; the merge timestamp is the entry's `start`, so
  the log distinguishes when it was done from when it was recorded.
- CI now validates a **merged** POA&M against the schema as well as the
  generated one, using `demo/scripts/mkresponse` to build the response sheet from
  code rather than committing a binary fixture.

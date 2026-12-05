# Remediation: the living record

The POA&M as a tracker rather than a to-do list, and reading it back as a standing agenda item.

## Remediation round-trip (`remediate`)

The assessment is evidence; the POA&M is the living record. `remediate` merges
the client's response into it, and never touches the assessment:

```bash
./bin/oscal-cli remediate --poam meridian.poam.json \
  --input meridian.remediation-response.xlsx --out meridian.poam.json --by alice
```

The response sheet is a spreadsheet, because that is what clients fill in:
`control_id`, `remediation_status` (one of the model's six values), `completed_on`,
`evidence`, `note`. Every change appends a **risk-log entry** — status-change,
start, end, who logged it — so the document says what happened and when.

The rules are the feature:

- forward transitions are routine; `closed → remediating` is a reopen and needs a
  note; `closed → open` is refused (a reopened risk is being worked on);
- `closed` needs `completed_on` and `evidence`, and appends a `completed`
  remediation;
- a deviation status needs a reason, because one without is an audit finding of
  its own;
- an unknown control is an error naming it — a mismatched workbook, not a row to
  skip;
- re-running the same response changes nothing, byte for byte;
- a POA&M with no generator record is refused: merging into somebody else's plan
  is how a client's register gets rewritten.

## Reading the plan back (`overdue`)

The POA&M is the living record; `overdue` is the view that makes it a standing
agenda item:

```bash
./bin/oscal-cli overdue --poam meridian.poam.json --as-of 2026-06-30
```

It lists the risks whose deadline has passed and which are not closed, most late
first, with the owner and the rating. `--as-of` defaults to today, or to
`SOURCE_DATE_EPOCH` when that is set, so a run can be replayed.

The exit code is 1 when anything is late — that is deliberate: a CI job or a
Monday cron can fail on it, and a team that ignores a red build is a different
problem from one that has no signal.

The rating travels with the risk. The workbook's `severity`, `likelihood` and
`impact` are recorded on the assessment-results as props, and the POA&M now
carries them on the risk object, so the tracker can rank itself instead of
depending on the assessment document sitting beside it.

Back to the [README](../../README.md).

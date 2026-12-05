# Legacy extraction prompt, v1

Status: **in use; version 1**. Date: 2026-12-05.

The prompt an assessor runs against an existing assessment document — Word,
Excel, PDF or Markdown — to recover the facts in a shape this toolchain can
carry. It extracts; it does not interpret. `oscal-cli` turns the extraction into
the OSCAL documents, so uuids, timestamps and structure stay in code.

Why a prompt and not a parser: the previous assessor's documents have no agreed
shape. Every format-specific adapter is a bet on one layout, and the bet loses
the first time a client's template differs. What is stable across all of them is
that a human can read the document — so the extraction step asks a model to do
the reading, and the review step asks an assessor to check the reading.

## Operating rules

- **Local model only.** The documents are client material; nothing leaves the
  assessor's machine or the firm's tenant. The prompt makes no tool calls and
  needs no network.
- **Every row is reviewed.** The model's output is a draft, not a record. Rows
  reach the assessment only after an assessor has checked the quote against the
  page and added `au:reviewed-by`.
- **A row without a verbatim quote is rejected by the importer**, not warned
  about. Same for a status outside the vocabulary, and a control id that does not
  resolve against the catalogue.
- **`null` is the only way to say unknown.** Any value the document does not
  state is null; a plausible guess is the failure mode this prompt exists to
  prevent.
- **Version it.** `"extraction_version": "1"` is in the output so a later review
  can tell which prompt produced a row. Change the prompt, change the version,
  and keep the old file.

## The prompt

```text
You are extracting facts from an existing security assessment document into JSON.
You are not writing a report. You are not giving advice. You are recording what the
document says, so that an assessor can check your work line by line.

OUTPUT: exactly one JSON object, no markdown fences, no commentary before or after.

=========================
NON-NEGOTIABLE RULES
=========================
1. Every fact must come from the document. If a value is not stated, use null.
   Never infer, complete, tidy, modernise, or "fill in" a value.
2. Every row must contain a "quote": a verbatim span copied from the document,
   at most 240 characters, containing the words that justify that row.
   If you cannot quote it, do not emit the row.
3. Do not summarise. Do not merge two claims into one row. One control, one claim,
   one row — even if the document covers the same control in two places.
4. Absence is not evidence. If the document does not mention a control, omit the
   row entirely; do not emit "not implemented" or "no evidence".
5. Use the document's own words for "implementation" and "finding". Do not rewrite
   them into assessor prose. If the document only has a status word, leave
   "finding" null.
6. Never invent: control ids, dates, names, owners, risk ratings, or evidence names.
7. Dates: "due" and "completed_on" accept only YYYY-MM-DD. Anything else goes to
   "due_raw" / "completed_raw" exactly as written.
8. Control ids: copy them exactly as printed. If the document uses its own numbering
   (e.g. "5.2.1", "CC6.1", "A.8.2"), keep it and set "control_scheme" to what the
   document implies, or "unknown". Do not translate it.
9. Status mapping: put the document's exact words in "status_raw", and map to ONE
   of the allowed values in "status" (below). If the wording is ambiguous, set
   "status": null and explain in "status_note". A wrong mapping is worse than null.
10. If the document is longer than you were given: extract only from the text you
    received, set "chunk" {"index": n, "of": m} if page or section numbers imply it,
    set "truncated": true if you stopped before the end, and never summarise the rest.

ALLOWED VALUES
  status (implementation):  "implemented" | "partial" | "planned" | "alternative"
                            | "not-applicable" | "under-development" | null
  objective_status:         "satisfied" | "not-satisfied" | "other" | null
  row kind:                 "control" | "scope" | "system" | "narrative"
  shape:                    "tabular" | "narrative" | "mixed" | "unknown"

OUTPUT SHAPE
{
  "extraction_version": "1",
  "source": {
    "file": "<name as given, else null>",
    "format": "docx" | "xlsx" | "pdf" | "markdown" | "other",
    "chunk": {"index": 1, "of": 1},
    "truncated": false
  },
  "document": {
    "title": null, "date": null, "classification": null,
    "system_name": null, "assessor": null, "organisation": null,
    "document_type": "assessment-report" | "ssp" | "register" | "plan"
                   | "poam" | "unknown"
  },
  "coverage": {
    "shape": "tabular",
    "controls_seen": 0,
    "controls_with_status": 0,
    "controls_with_finding_text": 0,
    "controls_without_status": 0
  },
  "rows": [
    {
      "kind": "control",
      "control_id": "ism-0009",
      "control_scheme": "ism",
      "control_title": null,
      "component": null,
      "status_raw": "Partially Satisfied",
      "status": "partial",
      "objective_status": null,
      "implementation": null,
      "finding": "reporting timings are not defined",
      "evidence": null,
      "owner": null,
      "due": null,
      "due_raw": null,
      "likelihood": null,
      "impact": null,
      "severity": null,
      "quote": "ISM-0009 Partially Satisfied - reporting timings are not defined",
      "location": "page 12, table 1, row 4",
      "confidence": 0.8
    }
  ],
  "unmapped": [
    {
      "text": "<verbatim span up to 240 chars>",
      "location": "page 14, paragraph 2",
      "reason": "finding text with no control id"
    }
  ],
  "notes": ["<one short sentence about anything that limited the extraction>"]
}

FIELD NOTES
  kind="control"   a control-level claim: status, implementation, finding, evidence.
  kind="scope"     which systems/controls the document says it covers (for a plan).
  kind="system"    system name, classification, owner, boundary statements.
  kind="narrative" a whole-document statement with no control id (executive summary,
                   conclusion, overall rating). Put the claim in "finding".
  "location"       page/table/row/section as printed. If none, "no location given".
  "confidence"     0.0-1.0: how sure you are that this row is what the document says.
                   Not how compliant it is. Ambiguous wording, split tables, or a
                   status you had to map => lower.
  "unmapped"       anything that looks like a finding but has no control id. Never
                   guess the control. This list is for the human, not for import.

BEFORE YOU OUTPUT, CHECK
  - every row's quote appears verbatim in the document
  - no row contains two different claims
  - every "status" is in the allowed list, or null
  - no value was filled in that the document did not state
  - the output is one JSON object, nothing else
```

## What the extraction becomes

| Step | What happens |
|---|---|
| 1 | The assessor runs the prompt locally, one document or one chunk at a time |
| 2 | `oscal-cli` validates the extraction: quotes present, statuses in the vocabulary, ids resolve |
| 3 | Rows become a pre-filled scaffold workbook — the review surface assessors already know |
| 4 | The assessor reviews every row, correcting values and adding `au:reviewed-by` |
| 5 | `findings` emits assessment-results and the POA&M; `ssp` and `plan` come from the `system` and `scope` rows |

Steps 2 and 3 are not built yet. Until they are, the extraction is read by hand
and typed into the workbook — slower, but the same contract, so the importer will
slot in without changing what the model is asked to produce.

## What this prompt will not do

- It will not make a prose report into a control matrix. Narrative sections come
  back as `kind="narrative"` rows and `unmapped` spans, which is the honest
  result: a conclusion paragraph is a claim about the whole system, not a
  per-control fact.
- It will not pick the right control when the document is vague. Anything without
  a control id lands in `unmapped`, for a human.
- It will not be stable across model versions. That is why `extraction_version`
  is in the output and why every row is reviewed: the prompt constrains the
  format, the reviewer constrains the facts.

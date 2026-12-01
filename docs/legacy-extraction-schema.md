# Legacy extraction: the intermediate schema

Auto-extraction from a client's legacy compliance store (PDFs, Word, Excel,
Confluence) converges on one uniform record shape before anything reaches the
OSCAL spine. This document is that contract: what an adapter must emit, how
`oscal-cli legacy` normalizes it, and how accepted rows hand to `ssp`.

## The pipeline in one diagram

```mermaid
flowchart LR
    PDF["PDF"] --> ADAPTER["adapter"]
    XLSX["XLSX"] --> ADAPTER
    DOCX["DOCX"] --> ADAPTER
    CONF["Confluence"] --> ADAPTER
    ADAPTER --> RAW["RawRow array<br/>(confidence per<br/>row)"]
    RAW --> NORM["oscal-cli legacy"]
    NORM --> ACCEPT{confidence ≥ threshold?}
    ACCEPT -- "yes" --> C["-- format<br/>controls"]
    ACCEPT -- "no" --> RQ["review_queue<br>(owner decides)"]
    C --> SSP["oscal-cli ssp"]
    SSP --> PLAN["System Security<br/>Plan"]
    PLAN --> VALIDATE["oscal- cli<br/>validate"]
    RQ -.->|reconcile, re-ingest| NORM
    style RQ stroke:#c33,stroke-width:2px
```

Every format converges on one uniform record shape; the review gate and the
`ssp` handoff behave identically regardless of source. That is the point of the
intermediate schema.

## Why a single intermediate shape

The source formats differ completely. Confluence gives you page trees; a PDF
gives you text lines; an XLSX gives you cells; a DOCX gives you headings and
tables. But every one of them is, at bottom, a set of statements of the form
"system X answers control Y with status Z, owned by P, classified C." If every
adapter emits that uniform shape, then the review gate, the confidence split,
and the `ssp` handoff behave identically regardless of format. That is the whole
point of the intermediate schema.

## The raw row (adapter output)

Every adapter emits an array of these objects:

```json
{
  "source": "excel:asset-register.xlsx",
  "system": "core-banking",
  "control_id": "ism-1405",
  "status": "Implemented",
  "owner": "app-team",
  "classification": "PROTECTED",
  "confidence": 0.95
}
```

| Field | Meaning | Required |
|---|---|---|
| `source` | Which legacy artifact the row came from (format + name) | yes |
| `system` | The asset/system this row is about | yes |
| `control_id` | The ISM control this row answers (e.g. `ism-1405`) | yes |
| `status` | Stated status (Implemented / Partially / Planned / etc.) | no |
| `owner` | The stated control owner | no |
| `classification` | Data classification (e.g. PROTECTED) | no |
| `confidence` | Adapter confidence, 0–1, that the row is correctly extracted | yes |

`confidence` is how the adapter signals certainty. A clean column match in an
XLSX scores high (0.9+). A control ID pattern-matched out of a scanned PDF
scores low (0.4 to 0.6). The adapter sets it; `legacy` acts on it.

## Normalization (what `legacy` does)

`oscal-cli legacy --input rows.json --threshold 0.8` produces two lists:

- **accepted**: rows at or above the threshold. These are ready to become
  `implemented-requirements`.
- **review_queue**: rows below the threshold, or rows that lost a conflict.
  Nothing here becomes load-bearing until an owner has looked at it.

Two behaviors matter:

**Conflicts are surfaced, never silently merged.** If two sources both claim a
`control_id` for the same `system`, `legacy` keeps the highest-confidence row
and puts the loser in the review queue flagged `"conflict": true`. A stale
status in Confluence must not silently win over a current Excel export, yet it
must not vanish either. The owner sees both and decides.

**Output is deterministic.** Identical input always yields identical JSON, so a
migration can be diffed across runs and re-verified after an owner edits a
review queue and re-ingests it.

## Handoff to the spine

`oscal-cli legacy --format controls` renders only the accepted rows as an OSCAL
control array (carrying `au:classification` forward), which pipes straight into
`ssp`:

```bash
oscal-cli legacy --input /tmp/adapter_rows.json --format controls \
  | oscal-cli ssp --controls - --system core-banking \
      --profile "#ISM_PROTECTED" --format json
```

`ssp` turns accepted rows into `implemented-requirements`; `validate` confirms
the result is structurally valid. The full path from legacy PDF/Excel/Confluence
to a validated System Security Plan is: **adapter → legacy → ssp → validate**.

## The boundary

The intermediate schema reflects *what a legacy source claims*. A row saying
`"status": "Implemented"` is a claim from an Excel cell, not proof. The review
gate and the cross-walk discipline exist precisely so that a stated status never
becomes an assessed fact without an owner's judgement behind it. Extraction
makes the data machine-readable; people decide what it means.

## Per-format adapter notes

The adapters themselves are a per-client step because they depend on the
client's actual source shapes, but the proven primitives are:

- **PDF:** `mutool draw -F text` for text; control IDs via `ISM-\d+`
  pattern. Low confidence by default; tables need row-anchoring heuristics.
- **XLSX:** treat as ZIP, read `xl/sharedStrings.xml` + sheet XML. Column
  headers ("Control", "Status", "Owner") map to the schema. High confidence on
  clean matches.
- **DOCX:** unzip and read `word/document.xml`; map heading/table structure.
- **Confluence:** REST API (`/rest/api/content`, `?expand=body.storage`) or
  space export to Markdown; the page tree and tables map to the schema.

Every adapter emits the same `RawRow` array, so the rest of the pipeline is
format-agnostic.
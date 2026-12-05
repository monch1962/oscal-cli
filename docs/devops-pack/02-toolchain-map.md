# Ch. 2 — The toolchain map: verbs to jobs

**Hat: White (facts).**

The CLI is a set of small verbs, each doing one job. This chapter maps every
verb to the thing you actually do, so you can reach for the right one without
reading help text. Two properties cut across all of them and are worth knowing
up front.

- **Every file argument accepts a local path, `-` for stdin, or an `http(s)://`
  URL.** So `curl URL | oscal-cli validate --file -` and `oscal-cli matrix
  --irap --catalog <URL>` both work. The pipeline-friendly shape is built in.
- **Every verb emits `text` by default and `json` when asked; `matrix` and
  `map` add `csv`; `matrix --irap` adds `xlsx`.** Pick the format for the
  consumer: JSON for CI and tooling, CSV for spreadsheets, text for a human.

## The map

```mermaid
flowchart TD
    subgraph READ["Read the<br/>rules"]
        APPLY["apply<br/>list controls for<br/>a baseline"]
        FETCH["fetch<br/>get a resolved<br/>ISM baseline"]
        DIFF["diff<br/>quarterly control<br/>change set"]
    end
    subgraph BUILD["Build the<br/>record"]
        LEGACY["legacy<br/>migrate messy<br/>store -> rows"]
        MATRIX["matrix<br/>traceability<br/>of controls"]
        MAP_V["map<br/>rego overlay<br/>to frameworks"]
        CDEF["component-def<br/>author a vendor<br/>component<wbr/>definition"]
        ASSESS["assess<br/>harvest hardening<br/>controls -><br/>scaffold"]
        SSP["ssp<br/>emit the system<br/>security plan"]
        PLAN_V["plan<br/>issue the<br/>assessment scope"]
    end
    subgraph CHECK["Keep it<br/>honest"]
        COMP["components<br/>diff register<br/>vs IaC"]
        VALID["validate<br/>structural<br/>conformance"]
        FIND["findings<br/>workbook to<br/>assessment-<br/>results"]
        STALE_V["stale<br/>is the recorded<br/>baseline current?"]
    end
    subgraph REPORT["Report and serve"]
        ROLLUP["rollup<br/>several systems<br/>side by side"]
        SERVE_V["serve<br/>every verb<br/>over HTTP"]
        VER["version<br/>which build<br/>wrote this"]
    end
    FETCH --> DIFF
    APPLY -.-> SSP
    LEGACY --> SSP
    MATRIX --> SSP
    MAP_V --> MATRIX
    COMP --> SSP
    CDEF --> VALID
    CDEF --> SSP
    ASSESS --> CDEF
    FIND --> VALID
    SSP --> PLAN_V
    PLAN_V --> FIND
    FIND --> ROLLUP
    SSP --> STALE_V
    style SSP fill:#afc,stroke:#0a0
    style COMP fill:#afc,stroke:#0a0
    style LEGACY fill:#afc,stroke:#0a0
    style CDEF fill:#afc,stroke:#0a0
    style ASSESS fill:#afc,stroke:#0a0
    style PLAN_V fill:#afc,stroke:#0a0
    style STALE_V fill:#afc,stroke:#0a0
```

Read the four clusters as stages of the pipeline:

1. **Read the rules.** `apply` lists the controls a baseline selects from a
   local catalog; `fetch` pulls a resolved baseline from the ASD mirror (live,
   needs network once) or derives the AESCSF catalogue from AEMO's workbook
   (`--aescsf`); `diff` names the control-level change set between two ISM
   releases (the quarterly churn).
2. **Build the record.** `legacy` normalises messy adapter rows into accepted vs
   review-queue; `matrix` renders the traceability matrix; `map` evaluates the
   Rego overlay so each row shows the frameworks a control contributes to;
   `component-def` authors an OSCAL component-definition per vendor/service from
   a directory tree (`assess` then harvests that definition's hardening
   controls into an assessor scaffold workbook); `ssp` emits the actual system
   security plan (optionally seeding its `system-components` from an authored
   `--component-def`); `plan` issues the assessment scope that imports that SSP.
   Your produce-able output is the highlighted node.
3. **Keep it honest.** `components` diffs the governed register against your
   IaC snapshot; `validate` checks a document's structural conformance
   (catalog, SSP, component-definition or assessment-results); `findings` turns
   a populated workbook into `assessment-results`; `stale` says whether the
   baseline a plan recorded is still the latest.
4. **Report and serve.** `rollup` puts several systems' assessment results side
   by side; `serve` exposes every verb over HTTP (loopback by default);
   `version` records which build wrote a document.

## Which verb for which job

- **"What controls apply to a PROTECTED system?"** → `apply --catalog
  testdata/ism-catalog.json --classification PROTECTED` (or `--mirror` for the
  live ASD baseline).
- **"What changed in the ISM this quarter?"** → `diff --old A --new B`, then
  the JSON form for CI.
- **"I need to migrate our spreadsheets into the spine."** → `legacy --input
  adapter_rows.json`, review the queue, then `--format controls` piped into
  `ssp`.
- **"Produce the system security plan."** → `ssp --controls inventory
  --system NAME --profile "#ISM_PROTECTED"`.
- **"Turn our service catalogue into an OSCAL component-definition."** →
  `component-def --dir data/services --provider aws --format json | validate
  --file -`.
- **"Give an assessor the hardening controls to record against."** → `assess
  --component-def kubernetes/kubernetes.component-definition.oscal.json
  --format xlsx --out /tmp/assess.xlsx`.
- **"Is my component register in step with Terraform?"** → `components
  --register register.json --state state.json`.
- **"Is this document well-formed?"** → `validate --file doc.json`.

## Why JSON output matters for CI

The moment a verb emits JSON, it becomes a pipeline stage. The migration
closes as **one pipe**:

```bash
oscal-cli legacy --input /tmp/adapter_rows.json --format controls \
  | oscal-cli ssp --controls - --system core-banking \
      --profile "#ISM_PROTECTED" --format json \
  | oscal-cli validate --file -
```

Take the time to recognise that pipe. It is the whole point of the format:
`legacy` yields controls, `ssp` wraps them into a plan, `validate` confirms the
plan is a conformant document, all without an intermediate file. The same shape
lets an IRAP matrix feed a dashboard or a quarterly ISM diff feed a ticket.

**Takeaway:** you reach for `legacy`, `ssp`, `components`, and `validate` most
days; `matrix`/`map` when a traceability question comes up; `fetch`/`diff` when
the ISM releases. Each is one job, pipe-friendly, and deterministic.

<!-- pack-nav -->
---
**Previous:** [← Ch. 1 — The OSCAL documents you will meet](01-oscal-documents.md) · **Next:** [Ch. 3 — The JSON you generate →](03-json-you-generate.md)
<!-- /pack-nav -->

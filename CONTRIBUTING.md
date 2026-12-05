# Contributing

Thanks for looking at `oscal-cli`. It is a demonstration-grade OSCAL toolchain
for the "one ISM spine, N Australian framework overlays" approach. Before you
open a PR, read this: it will save both of us a round-trip.

## What this project is and is not

- It is a **reference implementation and a vehicle for an architect review**. It
  proves that ASD's regulator-shipped ISM OSCAL can be ingested, baselined,
  diffed, and cross-mapped onto Australian frameworks mechanically.
- It is **not** a GRC platform, a compliance engine, or an assessment
  automation tool. It does not prove control effectiveness and it does not make
  the authorising-officer decision.
- Contributions that strengthen the *demonstration* are welcome. Contributions
  that move it toward "productised compliance" without an explicit go signal are
  likely to be declined.

## Working conventions (follow these exactly)

- **TDD.** Write the failing test first, show RED, then the smallest change to
  GREEN. New Go code ships with tests; the same discipline applies to behaviour
  changes in existing packages.
- **One branch per change, squash-merge to `main`, delete the branch.**
  Feature work happens on a branch off `main` (e.g. `feat/<verb>-thing`), is
  squash-merged to `main` in one commit, and the branch is deleted locally and
  remotely. Keep `main` linear.
- **Build against the real artifact, not the fixture.** The included flat
  fixtures (`testdata/ism-catalog*.json`) are for offline tests only and are a
  known simplification. The real ISM OSCAL is deeply nested `groups` with
  `applicability` props and pre-filtered resolved profiles. If a change assumes
  the flat shape, verify it against a freshly downloaded resolved profile from
  the ASD mirror before merging (see `--mirror`, `--version`, `--out`).
- **Gate every merge.** Before you request review or merge:
  ```bash
  go build ./...
  go vet ./...
  gofmt -l cmd/ internal/          # must print nothing
  go test ./... -count=1           # must be green
  opa check data/au_mapping.rego   # if you touched the overlay
  ```
- **Namespace every prop you invent.** A bare `props[].name` is constrained by
  the OSCAL models — `metadata` allows only `keywords`/`marking`, a finding only
  `marking`, a component a fixed list, a catalog control
  `alt-identifier`/`label`/`marking`/`sort-id`/`status` — and a name outside that
  set makes the whole document invalid. A namespaced prop is unconstrained. So:
  set `Name: "au:<thing>"` on `oscal.Prop` and let the boundary conversion emit
  `{"name":"<thing>","ns":"…/ns/au"}`. Six places have already learned this the
  hard way; see the "Namespaced props" section in README for the list.
- **Validate against the reference implementation, not just our `validate`.**
  `oscal-cli validate` is structural and misses the Metaschema constraint tier,
  which is where every real defect here has surfaced. Run
  `demo/scripts/reference-validate.sh <path-to-reference-oscal-cli>` before
  claiming a document is conformant.
- **Humanised prose.** README, docs, and architect-pack copy are run through the
  humanizer style gate (dash cadence, sentence-length variation) before they are
  shipped. If you add or edit prose, keep sentences varied in length and keep
  dash usage well under the gate limit.

## The policy/content caveat

`data/au_mapping.rego` and any ISM <-> PSPF / APRA / SOCI cross-walk are
**illustrative, not regulator-verified**. The ISM <-> framework judgement is
genuine on-going security work with an owner and a review cadence; this repo
makes it visible and versioned, it does not (and cannot) certify it. If you
improve the map, mark which parts you sourced from regulator materials and which
are analysis, so reviewers can check your reading.

## Reporting issues

Open an issue with a minimal repro: the exact verb + flags, the catalog you used
(fixture or a live `--mirror` fetch + version), the expected vs actual output,
and the `go test` / `opa check` state. If it is a security issue, see
SECURITY.md.

## Layout

```
cmd/oscal-cli/        CLI entry point (cmd_report.go holds report and publish) (apply | diff | matrix | map | ssp | plan | assess |
                      findings | rollup | stale | components | component-def | legacy |
                      fetch | validate | serve | version)
internal/oscal/       minimal OSCAL types (catalog, profile, props, metadata)
internal/report/        the report model: exceptions, summary, appendix, provenance
internal/docx/          report -> Markdown layout -> DOCX/HTML (pandoc)
internal/pdf/           report -> PDF via soffice or a Chromium print
internal/confluence/    report -> Confluence Cloud page (upsert + publish record)
internal/ingest/      load an ISM OSCAL catalog (flat or nested groups)
internal/resolve/     apply classification / Essential Eight baseline
internal/diff/        quarterly catalog change set
internal/render/      traceability matrix + IRAP scaffold (markdown text, JSON, CSV, XLSX)
internal/mapping/     evaluate a Rego overlay policy over control props
internal/ssp/         emit an OSCAL System Security Plan (deterministic UUIDs)
internal/ar/          assemble an OSCAL assessment-results document from findings
internal/aescsf/      derive the AESCSF catalog from AEMO's workbook (digest-locked, cached)
internal/findingsxlsx/ read a populated IRAP scaffold workbook back into findings
internal/legacy/      normalize adapter rows -> accepted/review-queue by confidence
internal/legacyxlsx/  reference XLSX connector (legacy --connector xlsx)
internal/legacypdf/   reference PDF connector (legacy --connector pdf)
internal/components/  diff a governed component register against an IaC snapshot
internal/validate/    structural conformance check on catalog / SSP / component-definition / assessment-results
internal/mirror/      resolve + fetch resolved-profile catalogs from the ASD GitHub mirror
testdata/             sample ISM catalog + controls for offline tests
data/work/            committed fixtures for walkthroughs (SSP inventory, components, IRAP scaffold)
data/aescsf/          AESCSF source lock + derivation notes (catalogue is fetched, not stored)
docs/frameworks.md    framework coverage table: overlay ids, props, support classes, gaps
```


# The CLI tour

Every verb, in the order a compliance year uses them, with the flags that
matter and a sample of what comes out. This is the long form of the
[README](../README.md); `oscal-cli help <verb>` prints that verb's flags, and
`oscal-cli help` prints every verb in one block.

<!-- docs-guard: every dispatch verb must appear below as `oscal-cli <verb>`.
     cmd/oscal-cli/docs_guard_test.go enforces it. -->

```bash
# ── Read the baseline ────────────────────────────────────────────────────
# List ISM controls in scope for a baseline (from a local catalog)
./bin/oscal-cli apply --catalog testdata/ism-catalog.json --classification PROTECTED
./bin/oscal-cli apply --catalog testdata/ism-catalog.json --classification PROTECTED --essential-eight ML2

# LIVE: resolved baselines from the ASD GitHub mirror (cached under build/ism)
./bin/oscal-cli fetch --classification PROTECTED --version v2026.06.18
./bin/oscal-cli fetch --classification PROTECTED   # latest (v2026.09.4)
./bin/oscal-cli apply --mirror --classification PROTECTED
./bin/oscal-cli apply --mirror --essential-eight ML1

# LIVE: derive the energy-sector AESCSF catalogues from AEMO's workbooks.
# Digest-pinned (data/aescsf/source.lock / core.lock), cached by digest; not committed.
./bin/oscal-cli fetch --aescsf        # v2 Lite (148 practices)
./bin/oscal-cli fetch --aescsf-core   # full V2 Framework Core (354 practices, MIL + SP per practice)

# ── Track the quarterly change ───────────────────────────────────────────
# Quarterly ISM delta (track releases without re-keying PDFs)
./bin/oscal-cli diff --old testdata/ism-catalog-old.json --new testdata/ism-catalog.json

# LIVE: the same delta between two fetched releases
./bin/oscal-cli diff --old build/ism/v2026.06.18/ISM_PROTECTED-baseline-resolved-profile_catalog.json \
  --new build/ism/ISM_PROTECTED-baseline-resolved-profile_catalog.json

# ── Build the record ─────────────────────────────────────────────────────
# The NIST profile-resolution engine: combine several catalogues (or nested
# profiles) into one deterministic assessed control list. An import selects by
# literal id, wildcard glob (matching), or include-all; merge (flat/as-is/
# custom), alter (adds/removes), and set-parameter directives tailor it. A
# profile imports another profile by href the same way it imports a catalogue.
./bin/oscal-cli resolve --profile testdata/resolve-composite/composite.profile.json
# a nested profile import, with-child-controls:no, merge.custom, set-parameters and alters
./bin/oscal-cli resolve --profile testdata/resolve-composite/full/top.profile.json --format json \
  | ./bin/oscal-cli validate --file -
# Author a profile from a catalogue + a control pick list (the author half of
# the author/resolve symmetry): fails if a picked control is not in the catalogue.
./bin/oscal-cli profile --catalog testdata/resolve-composite/cirmp.catalog.json \
  --controls CIRMP-S6,CIRMP-S8 --title "Supplier baseline" --version 2026-12 \
  | ./bin/oscal-cli validate --file - --full

# Author-facing traceability matrix (one control satisfying several frameworks)
./bin/oscal-cli matrix --controls testdata/controls-protected.json

# The framework view: a whole catalogue (e.g. SHIELD-AI) summarised as pillars,
# statements, maturity rubrics and ISM anchors — not a spreadsheet, a page.
./bin/oscal-cli summarise --catalog ../oscal-control-layer-registry/oscal/shield-ai.catalog.oscal.json
# ...or the same view as machine-readable rows for a dashboard
./bin/oscal-cli summarise --catalog ../oscal-control-layer-registry/oscal/shield-ai.catalog.oscal.json --format json

# LIVE: load a published catalogue straight from its URL — the flag fetches it
./bin/oscal-cli summarise --catalog \
  https://raw.githubusercontent.com/monch1962/oscal-control-layer-registry/main/oscal/shield-ai.catalog.oscal.json
# ...or pipe curl into stdin (needed when the URL needs auth headers; the tool
# sends none of its own — a token-gated mirror goes through `curl -H … |`)
curl -sL https://raw.githubusercontent.com/monch1962/oscal-control-layer-registry/main/oscal/shield-ai.catalog.oscal.json \
  | ./bin/oscal-cli summarise --catalog -
# Every FILE arg accepts the same transports: path, "-" for stdin, or http(s) URL

# Evaluate the Rego cross-framework overlay: 23 overlay ids, 16 frameworks
./bin/oscal-cli map --controls testdata/controls-au-frameworks.json --policy data/au_mapping.rego
# ...or emit the overlay as a native OSCAL Mapping document (the portable form)
./bin/oscal-cli map --controls testdata/controls-au-frameworks.json --policy data/au_mapping.rego \
  --format oscal | ./bin/oscal-cli validate --file - --full

# Emit an OSCAL System Security Plan from a control inventory
./bin/oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-prod --title "Meridian Core Banking" \
  --version 1.1 --profile "#ISM_PROTECTED" --baseline-version v2026.09.4 \
  --last-modified 2026-12-04T09:00:00Z     # omit it for the deterministic sentinel

# Reviewer-editable evidence pack from a resolved composite catalog (e.g. a
# CIRMP+AESCSF energy-supplier assessed control list): factual cells locked,
# assessor columns blank — the workbook an assessor completes and returns.
./bin/oscal-cli pack --catalog ../oscal-control-layer-registry/profiles/resolved/energy-sp-1.resolved-catalog.oscal.json
./bin/oscal-cli pack --catalog ../oscal-control-layer-registry/profiles/resolved/energy-sp-1.resolved-catalog.oscal.json \
  --format xlsx --out energy-supplier-evidence-pack.xlsx   # protected workbook; --out required

# ── Scope the assessment, then hand it out ───────────────────────────────
# Issue the assessment scope (an OSCAL assessment-plan) before the workbook goes out
./bin/oscal-cli plan --controls data/work/meridian-mutual-controls.json \
  --system meridian --ssp "./meridian.ssp.oscal.json" --format json

# Harvest a component-definition's hardening controls into an assessor workbook
./bin/oscal-cli assess --component-def data/work/kubernetes-hardening.component-definition.json --format text
./bin/oscal-cli assess --component-def data/work/kubernetes-hardening.component-definition.json \
  --format xlsx --out kubernetes-assess.xlsx

# ── Answer it ────────────────────────────────────────────────────────────
# The filled IRAP scaffold becomes an OSCAL assessment-results document
./bin/oscal-cli findings --catalog demo/docs/ism.catalog.oscal.json \
  --system meridian --input demo/data/meridian-irap-filled.xlsx --format text
# --poam emits the plan of action and milestones for what failed;
# --ssp FILE --exclude-inherited drops controls the SSP records as inherited.

# Several systems' results side by side, one row per system
./bin/oscal-cli rollup --ar demo/docs/meridian.assessment-results.oscal.json

# Score your own controls against an AESCSF Security Profile (the energy-sector
# self-assessment). --catalog is the V2 Framework Core catalogue; --target is
# the profile your criticality selects (the tool never derives it). Unasserted
# practices are recorded not-attained.
./bin/oscal-cli self-assess --catalog build/aescsf-core/current/aescsf-v2-core-catalog.oscal.json \
  --target sp-2 --system distribution-wa --statuses my-scores.json --rollup
# ...or issue the scope as an assessment-plan, or write the assessment-results doc
./bin/oscal-cli self-assess --catalog build/aescsf-core/current/aescsf-v2-core-catalog.oscal.json \
  --target sp-2 --system distribution-wa --plan plan.json --ssp ./distribution-wa.ssp.oscal.json
./bin/oscal-cli self-assess --catalog build/aescsf-core/current/aescsf-v2-core-catalog.oscal.json \
  --target sp-2 --system distribution-wa --out ar.json --format json

# ── Keep it current ──────────────────────────────────────────────────────
# Is the plan's recorded baseline version still the latest? (exits 1 when behind)
./bin/oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian --profile "#ISM_PROTECTED" --baseline-version v2026.06.18 --format json \
  | ./bin/oscal-cli stale --ssp - --latest v2026.09.4

# Component register against infrastructure-as-code: a change signal, not a write
./bin/oscal-cli components --register data/work/meridian-components.json \
  --state data/work/meridian-iac-state.json

# Author a component-definition per provider from a tree of one JSON per service
./bin/oscal-cli component-def --dir data/services --provider aws --format json

# ── Migrate the old store ────────────────────────────────────────────────
# Normalize adapter rows -> accepted vs review-queue by confidence, then hand
# accepted rows to ssp. See [legacy-extraction-schema](../legacy-extraction-schema.md).
./bin/oscal-cli legacy --input data/work/adapter_rows.json            # text summary
./bin/oscal-cli legacy --input data/work/adapter_rows.json --format json
./bin/oscal-cli legacy --input data/work/adapter_rows.json --format controls \
  | ./bin/oscal-cli ssp --controls - --system core-banking --profile "#ISM_PROTECTED" --format json

# ── Check it ─────────────────────────────────────────────────────────────
# Structural conformance (required elements present, ids unique; non-zero exit on failure)
./bin/oscal-cli validate --file testdata/ism-catalog.json
./bin/oscal-cli validate --file testdata/ism-catalog-irap.json

# ...or validate an SSP straight from a pipe
./bin/oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system core-banking --profile "#ISM_PROTECTED" --format json \
  | ./bin/oscal-cli validate --file -

# ── Serve, and pin what produced a document ──────────────────────────────
# Every verb over HTTP (loopback by default; a token is required beyond loopback)
./bin/oscal-cli serve -addr 127.0.0.1:8080
#   curl -s 127.0.0.1:8080/fetch?classification=PROTECTED
#   curl -s "127.0.0.1:8080/stale?ssp=...&latest=v2026.09.4"

# Which build produced a document
./bin/oscal-cli version

# The flag reference: one verb, or all of them
./bin/oscal-cli help plan
./bin/oscal-cli help
# The report model: what every branded document is rendered from
./bin/oscal-cli report --ar meridian.assessment-results.json --client "Example Client" \
  --marking PROTECTED --format json
./bin/oscal-cli report --ar meridian.assessment-results.json --format text

# ...as a standalone page, or as a Confluence page (see publish below)
./bin/oscal-cli report --ar meridian.assessment-results.json --format html \
  --brand report/brand/standard/brand.json --out meridian-report.html

# Read the plan of action back: what is past its deadline, most late first
# (the demo workbook carries no due dates, so this reports none; a client
# workbook that fills in due and severity lists them here)
./bin/oscal-cli overdue --poam meridian.poam.json --as-of 2026-06-30

# The client's remediation response, merged into the plan of action
./bin/oscal-cli remediate --poam meridian.poam.json \
  --input meridian.remediation-response.xlsx --out meridian.poam.json --by alice

# What changed since last year's assessment
./bin/oscal-cli trend --old meridian-2025.assessment-results.json \
  --new meridian-2026.assessment-results.json

# ...or the client document, through a brand pack (pandoc required)
./bin/oscal-cli report --ar meridian.assessment-results.json --client "Example Client" \
  --marking PROTECTED --format docx --brand report/brand/standard/brand.json \
  --out meridian-report.docx
./bin/oscal-cli report --ar meridian.assessment-results.json --format md \
  --brand report/brand/standard/brand.json
./bin/oscal-cli report --ar meridian.assessment-results.json --format pdf \
  --brand report/brand/standard/brand.json --out meridian-report.pdf
./bin/oscal-cli report --doctor
./bin/oscal-cli report --check-template --brand report/brand/standard/brand.json

# The report model as a Confluence Cloud page; the dry run needs no token
./bin/oscal-cli publish --ar meridian.assessment-results.json \
  --brand report/brand/standard/brand.json --space SEC \
  --base https://acme.atlassian.net --dry-run

```

## Machine-readable output

Every verb except `fetch` takes `--format`; `matrix` and `map` add `csv`;
`matrix --irap` and `assess` add `xlsx` (requires `--out`).

```bash
./bin/oscal-cli apply  --catalog testdata/ism-catalog.json --classification PROTECTED --format json
./bin/oscal-cli diff   --old testdata/ism-catalog-old.json --new testdata/ism-catalog.json --format json
./bin/oscal-cli matrix --controls testdata/controls-protected.json --format json
./bin/oscal-cli matrix --controls testdata/controls-protected.json --format csv
./bin/oscal-cli map    --controls testdata/controls-au-frameworks.json --policy data/au_mapping.rego --format json
./bin/oscal-cli map    --controls testdata/controls-au-frameworks.json --policy data/au_mapping.rego --format csv
./bin/oscal-cli rollup --ar demo/docs/meridian.assessment-results.oscal.json --format json
```

Inputs are a local path, `-` for stdin, or an `http(s)://` URL — a remote
catalogue can be handed to the flag directly (`--catalog https://…`) or piped
in with `curl -s … | oscal-cli … -`, and `fetch` prints where it wrote what it
downloaded (it is the one verb that caches on purpose).

## catalog — build a catalogue from your own controls

`oscal-cli catalog --file controls.tsv --title "My controls" --out cat.json`

The from-scratch authoring verb: you've identified your controls, this turns
them into a real, schema-valid OSCAL catalog. The input is a TSV with three
tab-separated columns per line — `id`, `title`, `statement` (or a JSON array of
`{id,title,prose}`). `--file -` reads from stdin, so it composes in a pipeline.
Each control's statement becomes its OSCAL `statement` part, and the emitted
catalog passes `validate --full` and resolves exactly like an imported one.

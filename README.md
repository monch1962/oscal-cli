# oscal-cli

A thin, demo-grade OSCAL toolchain for the **OSCAL-for-Australia** approach. It
closes the one-spine loop: ingest an ISM OSCAL catalog, apply a classification /
Essential Eight baseline, diff two ISM releases, render an author-facing
traceability matrix, evaluate a Rego cross-framework overlay, emit an OSCAL
System Security Plan, send an IRAP control-matrix scaffold to an assessor and
ingest the returned workbook as an OSCAL assessment-results document, migrate a
legacy compliance store into the spine, and signal component drift against
infrastructure-as-code.

It is intentionally **not** a GRC platform or compliance engine. It makes the
control-intake and cross-framework mapping discipline visible and versioned.

The verbs, in the order the spine is built:

`apply` (baseline) → `map` (cross-walk) → `ssp` (plan) → `matrix --irap`
(scaffold) → `findings` (assessment results), with `diff` (ISM delta),
`legacy` (migration), `components` (component-drift signal), `fetch` (mirror)
and `validate` (structural conformance) around the core. Each verb is small, is
deterministic (same input, same bytes), and describes or records rather than
certifies.

## Build

```bash
go build -o bin/oscal-cli ./cmd/oscal-cli
```

## Verbs

```bash
# List ISM controls in scope for a baseline (from a local catalog)
./bin/oscal-cli apply --catalog testdata/ism-catalog.json --classification PROTECTED
./bin/oscal-cli apply --catalog testdata/ism-catalog.json --classification PROTECTED --essential-eight ML2

# LIVE: fetch a resolved ISM baseline from the ASD GitHub mirror and list its controls
./bin/oscal-cli apply --mirror --classification PROTECTED
./bin/oscal-cli apply --mirror --essential-eight ML1

# Quarterly ISM delta (track releases without re-keying PDFs)
./bin/oscal-cli diff --old testdata/ism-catalog-old.json --new testdata/ism-catalog.json

# LIVE: diff two real ISM releases (track the quarterly churn against ASD's tags)
./bin/oscal-cli fetch --classification PROTECTED --version v2026.06.18
./bin/oscal-cli fetch --classification PROTECTED   # latest (v2026.09.4)
./bin/oscal-cli diff --old build/ism/v2026.06.18/ISM_PROTECTED-baseline-resolved-profile_catalog.json \
  --new build/ism/ISM_PROTECTED-baseline-resolved-profile_catalog.json

# Author-facing traceability matrix (one control satisfying several frameworks)
./bin/oscal-cli matrix --controls testdata/controls-protected.json

# Evaluate the Rego cross-framework overlay (one ISM control satisfying several frameworks)
./bin/oscal-cli map --controls testdata/controls-protected.json --policy data/au_mapping.rego

# Full AU coverage: 23 overlay ids across 16 frameworks, one fixture
./bin/oscal-cli map --controls testdata/controls-au-frameworks.json --policy data/au_mapping.rego

# Emit an OSCAL System Security Plan from a control inventory
./bin/oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-prod --title "Meridian Core Banking" \
  --version 1.1 --profile "#ISM_PROTECTED"

# Structural conformance check on a catalog or plan (missing/duplicate elements -> non-zero exit)
./bin/oscal-cli validate --file testdata/ism-catalog.json
./bin/oscal-cli validate --file testdata/ism-catalog-irap.json

# ...or validate an SSP straight from a pipe (ssp --format json | validate --file -)
./bin/oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system core-banking --profile "#ISM_PROTECTED" --format json \
  | ./bin/oscal-cli validate --file -

# Migrate a legacy compliance store (PDF/Word/Excel/Confluence) into the spine:
# normalize adapter rows -> accepted vs review-queue by confidence, then hand
# accepted rows to ssp. See docs/legacy-extraction-schema.md.
./bin/oscal-cli legacy --input data/work/adapter_rows.json            # text summary
./bin/oscal-cli legacy --input data/work/adapter_rows.json --format json
./bin/oscal-cli legacy --input data/work/adapter_rows.json --format controls \
  | ./bin/oscal-cli ssp --controls - --system core-banking --profile "#ISM_PROTECTED" --format json

# Machine-readable output (pipe into GRC tooling, CI, dashboards)
./bin/oscal-cli apply  --catalog testdata/ism-catalog.json --classification PROTECTED --format json
./bin/oscal-cli diff   --old testdata/ism-catalog-old.json --new testdata/ism-catalog.json --format json
./bin/oscal-cli matrix --controls testdata/controls-protected.json --format json
./bin/oscal-cli matrix --controls testdata/controls-protected.json --format csv
./bin/oscal-cli map    --controls testdata/controls-protected.json --policy data/au_mapping.rego --format json
./bin/oscal-cli map    --controls testdata/controls-protected.json --policy data/au_mapping.rego --format csv
```

Every verb supports `--format text` (default, human-readable) and `--format json`
(machine-readable); `matrix` and `map` additionally support `--format csv`
(RFC-4180 rows), and `matrix --irap` supports `--format xlsx` (a protected,
assessor-fillable workbook; see IRAP round-trip below). `ssp` renders an
OSCAL System Security Plan JSON document (or a
markdown summary in `text` mode), closing the catalog -> profile -> SSP spine:
it turns an in-scope control list into `implemented-requirements`, carrying each
control's AU props. The output is deterministic (stable UUIDs), so a plan can be
checksummed and diffed across revisions. It produces a *description*, never an
assertion of satisfaction. `validate` runs a structural conformance check on a
catalog or ssp document (required elements present and non-empty, control IDs
unique), accepting both the flat `controls` shape and the real ISM's nested
`groups`; it exits non-zero on any problem, so it can gate CI. `legacy`
normalizes rows extracted from a legacy compliance store (PDF/Word/Excel/
Confluence) into an accepted set and a human-review queue by a confidence
threshold, keeping the highest-confidence row on a conflict and surfacing the
loser for an owner to decide; its `--format controls` hands accepted rows to
`ssp`, closing the migration path. The `map --format json` output adds a `mapped_frameworks` array
per control showing which frameworks it satisfies, and `diff --format json`
emits the added/removed/changed id lists plus counts, so the quarterly ISM delta
can be consumed by automation rather than read from a terminal.

Every input flag accepts a local path, `-` (stdin), or an `http(s)://` URL.
This applies to the catalog, controls, policy, file, old/new and input
args, so a remote catalog ingests with no download step and the verbs pipe
together. Ingest a catalog straight from a URL (for example the SHIELD-AI
catalog on GitHub):

```bash
./bin/oscal-cli validate --file https://example.com/catalog.json
./bin/oscal-cli matrix --irap --catalog https://example.com/catalog.json
```

Use `-` for stdin so `legacy --format controls | ssp --controls -` and
`curl ... | validate --file -` work as one pipe.

## IRAP round-trip

`matrix --irap --format xlsx` emits a **protected** workbook an IRAP assessor
can fill in without breaking the structure. The factual columns
(`control_id`, `label`, `title`, `statement`, `applicability`,
`essential_eight`) are locked; only `implementation`, `evidence`,
`assessor_finding` and `auditor_notes` are editable. The sheet blocks
insert/delete of rows, columns and sheets, `assessor_finding` carries a
drop-down of the status vocabulary (`Satisfied`, `Not Satisfied`,
`Partially Satisfied`, `Not Assessed`), and an `Instructions` sheet states the
contract. The workbook is a scaffold, never an assessment: it lists the
controls in scope and records the assessor's view, it does not assert
implementation.

```bash
./bin/oscal-cli matrix --irap --catalog testdata/ism-catalog-irap.json \
  --format xlsx --out scaffold.xlsx     # xlsx is a binary ZIP: --out is required
```

Send the workbook to the assessor. When it comes back populated, `findings`
ingests it back into an OSCAL **assessment-results** document you can commit
and preserve:

```bash
./bin/oscal-cli findings --catalog testdata/ism-catalog-irap.json \
  --system core-banking --input scaffold.xlsx --format json
# --format text prints a per-status summary
```

The AR document is deterministic (same input always produces the same bytes),
so it diffs cleanly across revisions; each finding's uuid is derived from the
system+control+component identity, so editing one cell updates only that
finding. The record carries an honesty note: it is the assessor's recorded
view of each control, not a certification. The findings reader fails closed
if the workbook is not a recognised scaffold, and maps columns by cell
reference so an auditor who leaves a cell blank cannot silently shift the
data.

## System components change signal

`components` diffs a governed component register against an IaC state
snapshot, so a static register stays in step with infrastructure-as-code.

```bash
./bin/oscal-cli components --register data/work/meridian-components.json \
  --state data/work/meridian-iac-state.json
# stale: components the register claims but IaC no longer declares
# unmapped: resources IaC found that the register has not adopted
# changed: components whose type differs between register and IaC
```

The register and the snapshot are plain JSON arrays of `{"name","type"}` (an
optional `"address"` carries a stable IaC reference, e.g. a Terraform address
or ARN). Flatten your tool's output to that shape first (structure-coupled,
per use case), for example with Terraform:

```bash
terraform show -json | jq -r '.values.root_module.resources[] | {name, type, address}'
```

When an `address` is present on either side, `components` prints it beside
each drifted name, so a rename is visible as two rows sharing the intent
(`core-banking-db` stale, `core-banking-db-v2` unmapped, both under an
`aws:rds:db/` address) instead of opaque stale+unmapped noise. `--format json`
emits the same signal as
`{"stale":[],"unmapped":[],"changed":[],"address_by_key":{}}` for CI. Diffing
keys on the governed name only; the address is a human-join diagnostic, not a
match key.

It is a change signal only. It never writes to the register or the plan and
never claims a discovered resource satisfies a control; the governed register
stays the source of truth. Every input flag accepts a local path, `-`
(stdin), or an `http(s)://` URL.

The register's stable addresses can ride onto the SSP itself as OSCAL props:
`ssp --components name=uuid@terraform-address:<addr>` attaches the provenance
as `props` on the component in the emitted plan, the sanctioned OSCAL
extension surface for data the core model does not formally carry. Component
uuids are passed through verbatim (not validated), so linking an asset to a
stable per-subject identity stays the author's job. A value with no `@` keeps
the historical shape byte-identical.

### Component definitions

`component-def` authors an OSCAL component-definition per provider from a
directory tree of per-service files, so a governed service catalogue is
machine-manageable and diffable:

```bash
./bin/oscal-cli component-def --dir data/services --provider aws --format json |
  ./bin/oscal-cli validate --file -        # validate the authored document end to end
```

The tree is one small JSON per cloud service, grouped by provider dir
(`data/services/{aws,azure,gcp}/<service>.json`), each of the shape
`{"name","type","capability","controls"[]}` (name defaults to the filename;
everything else optional). `component-def --dir` emits one
`component-definition` per provider, or the named provider with `--provider`.
`--manifest FILE` is the flat-array compatibility fallback. Every component
states which controls it *supports*; nothing asserts the assembled solution
satisfies them.

`assess` turns a component-definition into an assessor scaffold workbook: it
harvests every `implemented-requirements` entry (the hardening control + its
provenance) and renders a locked factual workbook (domain, control-id,
source-id, source, description) with editable assessor columns and the same
`assessor_finding` status drop-down as the IRAP scaffold:

```bash
./bin/oscal-cli assess --component-def kubernetes/kubernetes.component-definition.oscal.json \
  --format xlsx --out /tmp/kubernetes-assess.xlsx
# ...or pipe from a generator, or view as text/json:
./bin/oscal-cli component-def --dir data/services --format json | ./bin/oscal-cli assess --component-def -
./bin/oscal-cli assess --component-def kubernetes/...json --format text
```

The workbook records what the catalogue says each security domain *supports*
and the assessor's view on it; nothing asserts implementation or certification.

`fetch` downloads a resolved-profile catalog (classification or Essential Eight)
from ASD's public mirror and caches it under `build/<version>/` (`build/` = latest):

```bash
./bin/oscal-cli fetch --classification PROTECTED          # latest (v2026.09.4), 1078 controls
./bin/oscal-cli fetch --classification PROTECTED --version v2026.06.18   # a tagged release, 1036
./bin/oscal-cli fetch --essential-eight ML1                # 47 controls
```

`fetch --aescsf` derives the AESCSF catalogue from AEMO's published workbook
instead of downloading an OSCAL artifact: it verifies the source digest against
`data/aescsf/source.lock`, extracts the practices, and caches the catalog by
digest under `build/aescsf/`. The catalogue is deliberately not committed
(licence and drift); only the extractor, the lock and a small fixture are.

```bash
./bin/oscal-cli fetch --aescsf                                  # conditional GET, digest-verified
./bin/oscal-cli fetch --aescsf --update                         # accept a changed upstream workbook
./bin/oscal-cli fetch --aescsf --from AESCSF-Toolkit-V2.xlsx     # air-gapped, lock untouched
./bin/oscal-cli matrix --irap --catalog build/aescsf/current/aescsf-v2-lite-catalog.oscal.json --format csv
```

The direct `apply --catalog` path (with `--essential-eight` re-filtering) works on
the included flat fixtures; for the live regulator-shipped baseline the resolved
profile catalog *already IS* the selected baseline (it uses `applicability` props,
not `au:*`), so `--mirror` lists all its controls.

## Run it in a container

`Dockerfile` builds a **scratch-with-certs** image: the static binary dropped
into an empty `scratch` base (~24 MB) with the CA certificate bundle copied
in so HTTPS still works. It is a pipe-friendly CLI, not a server, so ingest
stdin with `-i` and read results from stdout. The same image is consumed by
both Podman and Docker (they share the OCI format).

### Build

```bash
podman build -t oscal-cli .
# (or `docker build -t oscal-cli .` — the Dockerfile is engine-agnostic)
```

### Use

```bash
# stdin -> stdout, straight through the container (no mount needed)
curl -sL <catalog-url> | podman run -i --rm oscal-cli validate --file -
podman run -i --rm oscal-cli matrix --irap --catalog - \
  < data/shield-ai-catalog.oscal.json

# a local file: mount it read-only, then reference the mount path
podman run -i --rm -v "$PWD/data/shield-ai-catalog.oscal.json:/catalog.json:ro" \
  oscal-cli apply --catalog /catalog.json --classification PROTECTED

# URL ingestion and fetch still work (CA certs are baked in)
podman run -i --rm oscal-cli validate --file https://example.com/catalog.json
podman run -i --rm oscal-cli apply --mirror --classification PROTECTED
```

### What the scratch image does and does not include

- **HTTPS works.** The CA bundle is copied from the build stage, so URL
  ingestion, `fetch` and `apply --mirror` trust standard issuers.
- **No shell, no package manager.** It cannot install anything at runtime
  and you cannot `exec` into it for debugging. `--entrypoint /oscal-cli` is
  the only way to name the binary differently.
- **The PDF connector (`legacy --connector pdf`) is not functional here.**
  The out-of-the-box path shells out to `mutool`, which is not shipped, so
  it fails with `mutool not on PATH`. PDF extraction is per-use-case anyway
  (adapt the connector to each client's layout), so ship a compiled-in
  extractor if you need PDF text in the image. Every other verb is pure Go
  and needs nothing beyond what is copied in.

## Resolved-profile catalogs and flattening

The real ISM OSCAL published by ASD is deeply nested (catalog → groups → …
→ controls). `ingest` handles both shapes:

- flat `controls` arrays (the included fixtures), and
- nested `groups` (the real ISM), which it flattens into a single control list.

The mirror publishes a `-resolved-profile_catalog` per classification and per
Essential Eight level. These are *already filtered* to the baseline, so picking
the right artifact IS the selection step. No client-side re-mapping needed.

## Framework coverage

The spine is the ISM; every other Australian framework is an overlay over it,
never a separate control model. `data/au_mapping.rego` ships **23 overlay ids
across 16 frameworks** (4 pre-existing, 11 added in 2026, plus AESCSF), in three support classes:

- **A — spine-native** (a real OSCAL catalog): ISM, Essential Eight, and AESCSF
  (`fetch --aescsf`, derived from AEMO's workbook and cached by digest — not
  committed).
- **B — overlay-mappable**: PSPF, APRA CPS 234, SOCI CIRMP, Privacy Act/APPs,
  APRA CPS 230, the eight state/territory public-sector policies, Defence DSPF,
  Hosting Certification Framework, My Health Records s75, Digital ID
  accreditation, AU AI guidance, TEQSA, SOCI SoNS.
- **C — metadata-only**: Cyber Security Act 2024 reporting clocks and device
  standards — deadlines carried as props, not fake controls.

```bash
./bin/oscal-cli map --controls testdata/controls-au-frameworks.json --policy data/au_mapping.rego
```

`docs/frameworks.md` is the authoritative table (trigger props, custodians,
version, and the frameworks deliberately *not* covered and why — TSSR's
obligations have ceased; the Scams Prevention Framework codes are not final).

A mapping means a control **contributes to / overlaps with** an obligation. It
never means the control satisfies the framework: that call belongs to the
assessor and the authorising officer, on evidence.

## Design

Target: one OSCAL catalog (the ISM) + overlays, `props`-tagged with the AU
namespaces:

- `au:classification`: NC / OFFICIAL:Sensitive / PROTECTED / SECRET / TOP_SECRET
- `au:essential-eight`: ML1 | ML2 | ML3
- `au:sector`: energy | health | transport | finance | government | …
- `au:regulator`: asd | apra | home-affairs (PSPF) | cisc (SOCI)
- `apra:notification-hours`: 24 / 72 / 480 / 20-business-days (on assessment results)
- `cirmp:applicable`: baseline | enhanced

The cross-framework traceability matrix is generated by grouping controls by
their regulator/sector props: the same ISM control can satisfy ISM + PSPF +
CPS 234 + SOCI together, without duplication.

## Layout

```
cmd/oscal-cli/        CLI entry point (apply | diff | matrix | map | ssp | findings | components | component-def | assess | legacy | fetch | validate)
internal/oscal/       minimal OSCAL types (catalog, profile, props, metadata)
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

## License

[MIT](LICENSE). The software (Go toolchain, renderers, CLI) is MIT-licensed. The
overlay map (`data/au_mapping.rego`) and any ISM↔PSPF↔APRA↔SOCI cross-walk are
illustrative of the approach and are not regulator-verified; they are excluded
from the software licence (see LICENSE and CONTRIBUTING.md for the boundary).

See [docs/](docs/README.md) for the full documentation index — the five
persona packs, the client-ready migration plan, the connectors guide, and the
implementation plans. Also see
[CONTRIBUTING.md](CONTRIBUTING.md) for working conventions,
[SECURITY.md](SECURITY.md) for the supported threat model,
[docs/legacy-extraction-schema.md](docs/legacy-extraction-schema.md) for the
intermediate schema the `legacy` verb consumes, and
[docs/implementation-plan.md](docs/implementation-plan.md) for the client-ready
migration plan, and
[docs/oscal-training-pack/](docs/oscal-training-pack/README.md) for a
six-hats-structured OSCAL training pack for experienced security architects
(the OSCAL models, the AI RMF in OSCAL, adoption paths, and an honest
comparison against the alternatives), and
[docs/assessor-pack/](docs/assessor-pack/README.md) for the assessor's side of
the spine — the OSCAL models, who produces each JSON, the Excel feedback loop
that turns findings into an assessment-results document, and how the same JSON
drives stakeholder artefacts, and
[docs/devops-pack/](docs/devops-pack/README.md) for the
platform/DevOps engineer's side — how `legacy`, `ssp`, and `components`
operate the toolchain day to day, the migration path with its review queue,
and the drift signal against IaC, and
[docs/baseline-pack/](docs/baseline-pack/README.md) for the baseline and
cross-walk owner's side — owning the ISM baseline and the ISM-to-framework
cross-walk, absorbing the quarterly ISM diff, and the named-owner review
cadence that keeps the map honest, and
[docs/authorising-officer-pack/](docs/authorising-officer-pack/README.md) for
the authorising officer's side — reading the SSP, the assessment results, and
the cross-walk to make the approval call.
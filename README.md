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

# Emit an OSCAL System Security Plan from a control inventory
./bin/oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-prod --title "Meridian Core Banking" \
  --version 1.1 --profile "#ISM_PROTECTED" \
  --last-modified 2026-12-04T09:00:00Z     # omit it for the deterministic sentinel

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

Every verb except `fetch` (a one-line download summary) takes `--format`.
`text` is the default for the summary verbs (`apply`, `diff`, `matrix`, `map`,
`components`, `legacy`, `validate`, `stale`, `rollup`). Every verb that emits an
OSCAL **document** — `ssp`, `plan`, `findings`, `component-def` — defaults to
`json`, and `assess` defaults to its `xlsx` workbook. `--format json` is
machine-readable; `matrix` and `map` additionally support `--format csv`
(RFC-4180 rows), and `matrix --irap` supports `--format xlsx` (a protected,
assessor-fillable workbook; see IRAP round-trip below). `component-def --dir`
without `--provider` emits one record per provider: `json` is a single array
document, `jsonl` is one record per line, and both are readable by `assess` and
`ssp --component-def`. An unrecognised `--format` value is a usage error, not a
silent fallback. Every document the tool authors carries the four metadata keys
OSCAL requires — `title`, `last-modified`, `version`, `oscal-version` — with
`last-modified` resolved in this order: `--last-modified` (RFC 3339 with a
timezone), then `SOURCE_DATE_EPOCH`, then a fixed sentinel
(`1970-01-01T00:00:00Z`) that keeps output byte-identical across runs. When the
sentinel lands in an emitted document the CLI says so on stderr, so a placeholder
is never mistaken for the date the document was written. `oscal-version` is
stamped `1.2.3`, the model the fixtures and the ISM catalogs declare. `ssp` renders an
OSCAL System Security Plan JSON document (or a
markdown summary in `text` mode), closing the catalog -> profile -> SSP spine:
it turns an in-scope control list into `implemented-requirements`, carrying each
control's AU props. The output is deterministic (stable UUIDs), so a plan can be
checksummed and diffed across revisions. It produces a *description*, never an
assertion of satisfaction. `validate` runs a structural conformance check on a
catalog, system-security-plan, component-definition or assessment-results
document (required elements present and non-empty, control IDs unique; the three
authored types must also carry `last-modified` and `oscal-version`),
accepting both the flat `controls` shape and the real ISM's nested `groups`; it
exits non-zero on any problem — in text *and* `--format json` — so it can gate
CI. The check is structural: it does not run the Metaschema constraints the
reference implementation applies, so a document can pass here and still fail
`oscal-cli validate` from metaschema-framework (a missing `by-component`, a prop
name carrying a colon, a state outside the allowed values). The documents this
tool *emits* have been checked against that implementation; a document you
hand-edit has not, so run both when conformance is the thing you are relying on. `legacy`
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

## Exit codes

Every verb uses the same three codes, so a pipeline can branch on the result:

| Code | Meaning | Typical cause |
|---|---|---|
| 0 | the verb did what was asked | a document written, a check passed |
| 1 | the input was unusable | an invalid document, a fetch that failed, no controls in scope |
| 2 | the invocation was wrong | unknown verb, missing required flag, unknown `--format` or `--version` |

A 2 means fix the job; a 1 means look at the data.

## Checking against the reference implementation

`validate` here is structural: it does not run the Metaschema constraint tier, and
that tier is where real defects have hidden (an implemented-requirement with no
`by-component`, a prop name carrying a colon, a control with no `statement`). A
weekly workflow runs the committed documents through the reference
implementation instead:

```bash
demo/scripts/reference-validate.sh /path/to/reference/bin/oscal-cli
```

It pins the reference build by version *and* digest and validates every
committed document **with constraints on**. The SSP, the assessment plan and the
assessment results form a chain of relative imports (catalogue ← SSP ← plan ←
results) that resolve from where they are committed, so the weekly job checks
the chain end to end rather than one file at a time.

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

A row the assessor left without a determination produces no finding — OSCAL has only
`satisfied` and `not-satisfied`, and inventing either would assert something they did
not say. The control stays in `reviewed-controls`, and the result remarks record how
many were unassessed.

The AR document is deterministic (same input always produces the same bytes),
so it diffs cleanly across revisions; each finding's uuid is derived from the
system+control+component identity, so editing one cell updates only that
finding. The record carries an honesty note: it is the assessor's recorded
view of each control, not a certification.

Evidence is a label in the workbook. Point `--evidence-dir` at the artefacts and
each label becomes a machine-followable reference: the file whose name matches the
label (lower-cased, non-alphanumerics to dashes) is hashed, and the finding links
to it in `back-matter` with `sha256` and the file's date. The digest is stable
across machines; the date is the file's own modification time, so an evidence
run is reproducible in every field except `recorded-at` — which is a fact about
the file, not about the run. A label with no matching
file stays an *unverified reference* — the document says `assessor-recorded`
rather than inventing proof.

`--poam` turns the same workbook into the document the finding is only half of:
an OSCAL plan of action and milestones, one item per control the assessor did
not find satisfied, each carrying the control id, the assessor's status, their
evidence, and — when the workbook supplies them — the remediation owner and due
date (columns `owner` and `due`; both optional, and an item with neither is
still recorded rather than invented into a complete-looking plan). The findings reader fails closed
if the workbook is not a recognised scaffold, and maps columns by cell
reference so an auditor who leaves a cell blank cannot silently shift the
data.

## Portfolio view (`rollup`)

One assessment-results document answers for one system. `rollup` puts several
side by side:

```bash
./bin/oscal-cli rollup --ar meridian.json --ar core-banking.json --format text

system        scope  satisfied  not-satisfied  undetermined  last-modified
core-banking  12     10         1              1             1970-01-01T00:00:00Z
meridian      13     9          2              2             1970-01-01T00:00:00Z
```

`undetermined` is scope minus the findings the assessor actually recorded, so the
column an officer reads last is the one that says how much nobody looked at. A
document with no `system-id` still appears — as `(unidentified)` — because a
portfolio that refuses to load because of one old file helps nobody; a file that
is not assessment-results is an error, named, because silently skipping it would
make the view look complete.

## Namespaced props

Every prop this toolchain invents is namespaced. That is not decoration: a bare
`props[].name` is constrained by the model it sits in, and a name outside the
allowed set invalidates the whole document. Measured against OSCAL 1.2.3, the
constraints we have hit are:

| Where | Allowed bare names | Our props |
|---|---|---|
| `metadata.props` | `keywords`, `marking` | `generator`, `system-id`, `baseline-version`, `input-*` |
| finding `props` | `marking` | `implementation`, `evidence`, `assessor-status`, `assessor-finding` |
| component `props` | a fixed asset list (`inherited-uuid`, `label`, `asset-id`, …) | `capability` |
| catalog control `props` | `alt-identifier`, `label`, `marking`, `sort-id`, `status` | (none — provenance lives on the component-definition) |
| `poam-item.props` | `marking` | `control-id`, `owner`, `due`, `assessor-status`, `evidence`, `assessment-results-uuid` |
| `by-component.props` | `marking` | `inheritance` |

All of those are emitted as `{"name": "<local>", "ns": "https://github.com/monch1962/oscal-cli/ns/au"}`
and read back as `au:<local>` internally, because OSCAL prop names are tokens and
a colon is not allowed in one. Six separate defects came from getting this wrong;
treat the rule as a load-bearing invariant, not a style choice.

## What a document was computed from

Every `findings` run records its inputs by **digest**, not by path:

```json
"metadata": { "props": [
  { "name": "generator", "ns": "…/ns/au", "value": "oscal-cli dev" },
  { "name": "input-workbook", "ns": "…/ns/au", "value": "9f2c…" },
  { "name": "input-controls", "ns": "…/ns/au", "value": "41ab…" },
  { "name": "input-plan", "ns": "…/ns/au", "value": "7d0e…" }
] }
```

A path says where a file sat on one machine; a digest survives moving it and lets
a reader confirm they are looking at the same catalogue and workbook. Together
with `oscal-cli version` and the evidence digests, an assessment-results document
names its whole provenance chain without asserting anything about reality.

## The assessment plan (`plan`)

An assessment-results document has to name the plan it responds to. `plan` issues
that plan — the system security plan being assessed and the controls in scope —
before the workbook goes out:

```bash
./bin/oscal-cli plan --controls data/work/meridian-mutual-controls.json \
  --system meridian --ssp ./meridian.ssp.json > meridian.assessment-plan.json

./bin/oscal-cli findings --controls data/work/meridian-mutual-controls.json \
  --system meridian --input returned.xlsx --plan meridian.assessment-plan.json
```

`findings --plan` sets `import-ap` to the plan (a reference that resolves, not a
URN nobody serves) and refuses a workbook whose rows fall outside the plan's
scope — it fails, naming the control ids. Without `--plan` nothing changes.

The plan deliberately carries scope and nothing else: no tasks, assessment
platforms or evidence expectations, because this toolchain does not hold those
facts. Its remarks say so.

## Control inheritance

When `ssp --component-def` supplies a provider's definition, a control that
definition records is bound to **that component**, not to the system:

```json
"implemented-requirements": [{
  "control-id": "ism-1637",
  "by-components": [{
    "component-uuid": "<aws-kms uuid>",
    "implementation-status": { "state": "planned" },
    "props": [{ "name": "inheritance", "ns": "https://github.com/monch1962/oscal-cli/ns/au", "value": "inherited" }]
  }]
}]
```

The state stays the same non-assertive `planned` every requirement carries:
the component-definition records the control as *supported*, and this plan
records that claim without verifying it — the binding and the `inheritance`
prop carry the coverage signal, not an implementation assertion.

Everything else keeps the honest self-binding (`this-system`, `planned`) with a
description saying the plan does not characterise the implementation. Several
providers covering one control are all bound, ordered by component uuid, so the
output stays deterministic. The requirement's uuid is derived from (system,
control) and does not move when a provider is added; only the binding does.

The `inheritance` prop is namespaced because a bare prop name is constrained by
the model — the lesson that made every authored document invalid until it was
fixed.

An inherited control is the provider's to evidence, so `findings` can leave those
rows out — but only the SSP knows which they are, and the exclusion is reported
rather than silent:

```bash
./bin/oscal-cli findings --controls … --system meridian --input returned.xlsx \
  --ssp meridian.ssp.json --exclude-inherited
# note: excluded 1 inherited control(s): ism-0009
```

Without `--ssp` the flag is refused: a workbook cannot know what is inherited.

## Baseline staleness

An SSP built against an ISM release keeps claiming that baseline forever. Record
the version when you build, then check it in CI:

```bash
./bin/oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian --profile '#ISM_PROTECTED' --baseline-version v2026.09.4 \
  --format json > meridian.ssp.json

./bin/oscal-cli stale --ssp meridian.ssp.json --latest v2026.12.1
# stale: built for v2026.09.4, latest is v2026.12.1   (exit 1)
```

The version is a namespaced metadata prop, so it survives any tool that round-trips
OSCAL props. `stale` exits 1 when the plan is behind **and** when the plan records
no version at all: "cannot tell" is not "fresh", and a CI gate must not read it
that way. `--format json` gives `{recorded-baseline, latest-baseline, stale}` for
a dashboard.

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
`{"name","type","capability","controls"[],"source"}` (name defaults to the
filename; everything else optional). `source` is the URI of the control source
the `controls` ids belong to — OSCAL requires it on every
`control-implementation`, so it is mandatory for any service that lists
controls: set it
per file, or once for the whole tree with `--source`. `component-def --dir`
emits one `component-definition` per provider (each with its own document uuid)
as a single JSON array, or just the named provider with `--provider`;
`--format jsonl` gives one record per line. `--manifest FILE` is the flat-array
compatibility fallback. A service's controls become OSCAL
`control-implementations` / `implemented-requirements`, so the document is
readable by `validate`, `assess` and `ssp --component-def` (all three accept a
single document or the array). Every component states which
controls it *supports*; nothing asserts the assembled solution satisfies them.

`assess` turns a component-definition into an assessor scaffold workbook: it
harvests every `implemented-requirements` entry (the hardening control + its
provenance) and renders a locked factual workbook (domain, control-id,
source-id, source, description) with editable assessor columns and the same
`assessor_finding` status drop-down as the IRAP scaffold:

```bash
./bin/oscal-cli assess --component-def kubernetes/kubernetes.component-definition.oscal.json \
  --format xlsx --out /tmp/kubernetes-assess.xlsx
# ...or pipe from a generator, or view as text/json:
./bin/oscal-cli component-def --dir data/services --source "#ISM_PROTECTED" --format json \
  | ./bin/oscal-cli assess --component-def -
./bin/oscal-cli assess --component-def kubernetes/...json --format text
```

The workbook records what the catalogue says each security domain *supports*
and the assessor's view on it; nothing asserts implementation or certification.

`fetch` downloads a resolved-profile catalog (classification or Essential Eight)
from ASD's public mirror and caches it under `build/ism/<version>/`
(`build/ism/` = latest):

```bash
./bin/oscal-cli fetch --classification PROTECTED          # latest (v2026.09.4), 1077 controls
./bin/oscal-cli fetch --classification PROTECTED --version v2026.06.18   # a tagged release, 1035
./bin/oscal-cli fetch --essential-eight ML1                # 47 controls
```

The direct `apply --catalog` path (with `--essential-eight` re-filtering) works on
the included flat fixtures; for the live regulator-shipped baseline the resolved
profile catalog *already IS* the selected baseline (it uses `applicability` props,
not `au:*`), so `--mirror` lists all its controls.

## REST API (`serve`)

Every verb is also exposed over HTTP by `oscal-cli serve`, so a pipeline can
drive the same toolchain without a shell. It binds to `127.0.0.1:8080` by
default; binding beyond loopback **requires** `--token`, because the token is
the only access control it has. Inputs are documents, not paths: catalogs,
control arrays and policies travel as JSON in the request body (workbooks as
base64).

```bash
./bin/oscal-cli serve -addr 127.0.0.1:8080                          # loopback, no token needed
./bin/oscal-cli serve -addr 0.0.0.0:8080 --token "$SERVE_TOKEN"     # beyond loopback: token required
curl -s -H "Authorization: Bearer $SERVE_TOKEN" localhost:8080/validate -d '{"document": {...}}

# POST JSON to any endpoint; the document is the body, the format is a field.
curl -s localhost:8080/validate -d '{"document": {"catalog": {...}}}'
curl -s localhost:8080/ssp -d '{"controls": [...], "system": "core-banking", "profile": "#ISM_PROTECTED"}'
curl -s localhost:8080/plan -d '{"controls": [...], "system": "core-banking", "ssp": "meridian.ssp.oscal.json"}'
curl -s localhost:8080/rollup -d '{"ars": [{"name": "a.json", "data": {...}}]}'
curl -s localhost:8080/stale -d '{"ssp": {...}, "latest": "v2026.09.4"}'
curl -s localhost:8080/fetch?classification=PROTECTED      # GET, returns the catalog JSON
curl -s localhost:8080/version                             # GET, names the build
curl -s localhost:8080/ -o /dev/null                       # GET / lists every endpoint
```

Endpoints: `/apply` `/diff` `/matrix` `/matrix/irap` `/map` `/ssp` `/findings`
`/components` `/component-def` `/assess` `/legacy` `/validate` `/plan` `/rollup`
`/stale` `/version` `/fetch` — each mirrors the CLI verb of the same name, with
a `format` field selecting `text|csv|jsonl|xlsx` (default `json`). A request
body is capped at 64 MB and an unrecognised `format` is a 400, never a silent
fallback.

When `--token` is set, every request needs `Authorization: Bearer <token>`
(compared in constant time); a missing or wrong token is a 401 with
`WWW-Authenticate`. A 4xx body quotes your own error so you can fix the request;
a 5xx body is a stable message (`upstream fetch failed`, `internal error`) and the
detail goes to the server's stderr, so internal paths never reach a client.
Browser-initiated requests (any `Origin` header) are refused, and while bound to
loopback a non-loopback `Host` is refused too.

## Run it in a container

`Dockerfile` builds a **scratch-with-certs** image: the static binary dropped
into an empty `scratch` base (~24 MB) with the CA certificate bundle copied
in so HTTPS still works. It is a pipe-friendly CLI (with an opt-in loopback
`serve` verb), so ingest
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

## Design

Target: one OSCAL catalog (the ISM) + overlays, `props`-tagged in namespaces this
toolchain owns. OSCAL restricts a prop name to a token, so the namespace lives in
the prop's `ns` field and the name is only the local part — an emitted prop reads:

```json
{ "name": "classification", "ns": "https://github.com/monch1962/oscal-cli/ns/au", "value": "PROTECTED" }
```

The `prefix:name` shorthand below (and in the code) is a label, not the wire
name; the tool still accepts the old prefixed form on input, so existing
catalogues keep loading.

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
internal/findingsxlsx/ read a populated IRAP scaffold workbook back into findings
internal/legacy/      normalize adapter rows -> accepted/review-queue by confidence
internal/legacyxlsx/  reference XLSX connector (legacy --connector xlsx)
internal/legacypdf/   reference PDF connector (legacy --connector pdf)
internal/components/  diff a governed component register against an IaC snapshot
internal/validate/    structural conformance check on catalog / SSP / component-definition / assessment-results
internal/mirror/      resolve + fetch resolved-profile catalogs from the ASD GitHub mirror
testdata/             sample ISM catalog + controls for offline tests
data/work/            committed fixtures for walkthroughs (SSP inventory, components, IRAP scaffold)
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
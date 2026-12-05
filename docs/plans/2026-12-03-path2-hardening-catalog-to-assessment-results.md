# Path 2: turn the hardening instance-assessment workbook into OSCAL assessment-results

**Status: SPEC — not implemented. Held for approval.**
**Date:** 2026-12-03
**Note (2026-12-04):** the snippets below predate the assessment-results model
reshape. The shipped shape is the one in `docs/assessor-pack/08` — findings carry
`implementation`/`evidence`/`assessor-status` as props, the state lives in
`target.status`, and the honesty note is the result's `remarks`. Read the
`control-id`/`assessor-status` fields below as the workbook record, not the wire
document.
**Decision point owner:** the repo maintainer.

## The problem this closes

The instance-assessment pack demonstrates a hardening-catalogue flow
(`assess` -> locked scaffold -> you fill it -> commit-ready workbook) and an
ISM-aligned flow (`matrix --irap` -> fill -> `findings` -> assessment-results).
The hardening flow cannot currently land in OSCAL assessment-results because
`findings` **fails closed** on the catalogue's `cis-*` / `sh-*` control-ids —
they are not ISM controls in the catalogs `findings` was built for:

```
error: ar: finding references unknown control "cis-1.2.10"
```

Path 2 is the honest, direct route: ship a **hardening-controls OSCAL catalog**
that owns those control-ids, so the hardening workbook round-trips into
assessment-results exactly like the ISM one does.

## The Pygmalian finding that makes this cheap

Prototyping against the real artifact shows the *only* missing piece is the
catalog. Nothing else has to change:

- `findingsxlsx.Extract` locates the scaffold **by header row**
  (`control_id` + `assessor_finding`). The `assess` workbook's header is exactly
  `domain, control_id, source_id, source, control_description, implementation,
  evidence, assessor_finding, auditor_notes` — so it already extracts cleanly.
- `cmdFindings` builds only a control-id **key set** from `--catalog`
  (`mu[c.ID] = c.ID`) and `ar.Assemble` validates each finding's ControlID
  against it. The catalog need not be ISM-shaped or schema-complete; it must
  simply *own* the control-ids.
- `readCatalog` / `ingest.FlattenControls` accept **both** flat bottom-level
  `controls` arrays and nested `groups` — a minimal OSCAL catalog with a flat
  `controls` array is enough.
- `validate` recognises a `catalog` root key and passes a well-formed one.

So Path 2 is: author + commit the catalog, point
`findings --catalog <catalog>` at a filled hardening workbook, and the loop
closes. No new verb, no code change to `findings`/`assess`/`ar`.

## Proof of concept (real binary, committed-fixture shape)

Prototype catalog (`/tmp/hardening-catalog.prototype.json` in the PoC; would
land as `data/work/kubernetes-hardening.catalog.oscal.json`):

```json
{"catalog": {"uuid": "...", "metadata": {"title": "Kubernetes Hardening Controls (fixture slice)", "version": "0.1.0"},
  "controls": [
    {"id": "cis-1.2.10",  "title": "Ensure that the --enable-admission-plugins parameter is set to a value that does not include AlwaysAdmit",
     "props": [{"name":"source","value":"CIS Kubernetes Benchmark v2.0"},{"name":"source-id","value":"1.2.10"},{"name":"domain","value":"Admission Controller"}]},
    {"id": "cis-1.2.18", ...},
    {"id": "sh-admission-001", ...},
    {"id": "cis-5.4.1", ...}]}}
```

Grounded flow, run end to end against the real `bin/oscal-cli`:

```bash
oscal-cli validate --file /tmp/hardening-catalog.prototype.json
# ok: /tmp/hardening-catalog.prototype.json is a conformant catalog document
```

```bash
oscal-cli assess --component-def data/work/kubernetes-hardening.component-definition.json \
  --format xlsx --out /tmp/hardening-scaffold.xlsx
# wrote assessor scaffold workbook to /tmp/hardening-scaffold.xlsx (4 controls)
```

(A throwaway excelize program fills `implementation`, `evidence`,
`assessor_finding=Satisfied`, `auditor_notes` for each row — the assessment
record's judgement columns.)

```bash
oscal-cli findings --catalog /tmp/hardening-catalog.prototype.json \
  --system demo-a --input /tmp/hardening-scaffold-filled.xlsx --format json
```

```json
{"assessment-results": {
  "uuid": "…", "note": "Records the assessor's recorded view of each control; it does not assert implementation or certification.",
  "results": [{"findings": [
    {"control-id":"cis-1.2.10","assessor-status":"Satisfied", ...},
    {"control-id":"cis-1.2.18","assessor-status":"Satisfied", ...},
    {"control-id":"sh-admission-001","assessor-status":"Satisfied", ...},
    {"control-id":"cis-5.4.1","assessor-status":"Satisfied", ...}]}]}}
```

Verified with the real binary:

- the previous fail-closed error reproduces exactly with a non-owning catalog
  (`--catalog testdata/ism-catalog.json`) — the gate still fires;
- the owning hardening catalog yields a valid `assessment-results` with all 4
  findings and the honesty note inside the document;
- byte-identical on re-run (`cmp` of two runs = YES);
- a different `--system` changes the whole-AR uuid (identity = system + control
  + component), so the record is diffable and long-term-stable.

## The honesty contract, preserved

The hardening catalog owns `cis-*` / `sh-*` control-ids **with provenance
props** (`source` = CIS Kubernetes Benchmark v2.0 / NSA-CISA / etc., `source-id`
= the author's original id, `domain` = the component it lives in). It is a
catalog of *controls the hardening baselines cover* — it does not assert any
system satisfies them, and `ar.Assemble`'s honesty note travels inside every
emitted AR document exactly as it does in the ISM flow. A component-definition
still says *supports*; this catalog exists only so the *findings* that name the
controls can be validated against a baseline that owns them, and it is authored
from the catalogue's own provenance, never fabricated.

## Scope

- **In scope:** a committed OSCAL catalog carrying the packing fixture's four
  hardening controls (from the catalogue's own provenance props), with the
  round-trip command documented in the instance-assessment pack ch. 4/8 and its
  "honest limits" text updated to say this path now closes. A smoke gate (Go
  test) proving `findings --catalog <catalog>` no longer fails on the fixture's
  control-ids, and the non-owning-catalog error still does.
- **Out of scope (later / separate):** generating the **full 138-control**
  catalogue catalog from `cloud-services-OSCAL` (needs that repo's controls as
  the source, plus a uniqueness gate across the whole provider document), and
  the ISM cross-walk mapping hardening -> ISM controls (the Path-1 complement).
  The four-control fixture proves the mechanism and closes the pack's documented
  loop; the full catalogue catalog is a mechanical extension once this is
  approved.

## Decision points

1. **Where does the catalog live?** `data/work/kubernetes-hardening.catalog.oscal.json`
   (beside the fixture, simplest and what the pack's offline commands already
   point at) vs `kubernetes/` in cloud-services-OSCAL (the authoring repo). I
   recommend `data/work/` in oscal-cli for the fixture slice, consistent with
   how the pack already runs.
2. **Is a generator worth it now?** Hand-author the four-control fixture catalog
   (deterministic, committed) vs a `scripts/` generator producing it from the
   component-definition's `implemented-requirements`. I recommend committing the
   generated catalog (the kisan pattern: deterministic, byte-checkable) and
   skipping a generator until the full-138 case needs it.
3. **Does the pack's "round-trip does not close" prose change?** Yes — ch. 4 and
   8 must say the hardening workbook now lands in AR via `--catalog <hardening
   catalog>`, while the **full catalogue** (138 controls) still needs the
   real-source catalog (out of scope). The ISM mapping path remains for
   ISM-facing clients. I recommend the docs update ship with the catalog, so ch.
   6's "honest limits" stays current.
4. **Two separate catalogs (fixture + full) or one?** I recommend the fixture
   catalog now and one shared generation path when the full catalogue lands, so
   there is never a fixture/full codefork in the docs.

## Files touched when approved

- `data/work/kubernetes-hardening.catalog.oscal.json` (new, committed)
- a Go smoke test (e.g. `internal/ar/` or `cmd/oscal-cli/`) asserting the
  owning-catalog round-trip succeeds and the non-owning error still fires
- `docs/instance-assessment-pack/04-…`, `08-…`, `06-…` (round-trip prose +
  honest-limits update)
- README index if any pack chart/verb surface changes (none expected)

No change to `internal/ar`, `internal/findingsxlsx`, `cmd/oscal-cli/main.go`,
or the `findings`/`assess`/`validate` verbs.

## The ask

Approve or steer the four decision points (especially #1 and #2). On approval
I'll implement TDD on a branch, squeeze into a single merge commit, and push —
per the house rule, this spec holds until you say go.
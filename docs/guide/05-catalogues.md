# Catalogues, frameworks and drift

What the tool knows about the ISM and the frameworks around it, how resolved profiles are flattened, and the two signals for change.

## Framework coverage

The spine is the ISM; every other Australian framework is an overlay, never a
separate control model. `data/au_mapping.rego` covers **23 overlay ids across 16
frameworks** in three classes:

- **spine-native** — a real OSCAL catalogue: ISM, Essential Eight, AESCSF.
- **overlay-mappable** — obligations mapped onto ISM controls by `props`: PSPF,
  APRA CPS 234 and CPS 230, SOCI CIRMP and SoNS, Privacy Act/APPs, the eight
  state and territory public-sector policies, Defence DSPF, the Hosting
  Certification Framework, My Health Records s75, Digital ID accreditation,
  Australian AI guidance, and TEQSA.
- **metadata-only** — Cyber Security Act 2024 reporting clocks and device
  standards, carried as props rather than invented controls.

```bash
./bin/oscal-cli map --controls testdata/controls-au-frameworks.json --policy data/au_mapping.rego
```

[`docs/frameworks.md`](../frameworks.md) is the authoritative table: trigger
props, custodian, version, and the frameworks deliberately not covered (TSSR's
obligations ceased; the Scams Prevention Framework codes are not final).

AESCSF is the one catalogue that is neither ASD's nor committed. AEMO publishes
it as two workbooks, both XLSX, so `fetch` verifies the source digest against
`data/aescsf/source.lock` / `core.lock`, extracts the practices, and caches the
OSCAL catalogues under `build/` — licence and drift, not convenience (see
`data/aescsf/README.md`):

- **`fetch --aescsf`** — the v2 **Lite** self-assessment toolkit (148 practices).
  Each entry is a question with its maturity-band ladder; it is the assessment
  *instrument*, not the analysis catalogue (the analysis verbs scope on the Core's
  `sp-membership`, which Lite does not carry).
- **`fetch --aescsf-core`** — the full **V2 Framework Core** (354 practices, 11
  domains). Each control carries `aescsf:mil` and `aescsf:sp-membership`, so it is
  the catalogue `self-assess --target`, `plan`, `assess` and `matrix --irap` run on.

```bash
./bin/oscal-cli fetch --aescsf-core
./bin/oscal-cli validate --file build/aescsf-core/current/aescsf-v2-core-catalog.oscal.json --full
./bin/oscal-cli self-assess --catalog build/aescsf-core/current/aescsf-v2-core-catalog.oscal.json \
  --target sp-2 --system meridian --rollup
./bin/oscal-cli matrix --irap --catalog build/aescsf-core/current/aescsf-v2-core-catalog.oscal.json --format csv
```

A mapping means a control *contributes to* an obligation, never that it
*satisfies* the framework: that call belongs to the assessor and the authorising
officer.

## Resolved-profile catalogs and flattening

The real ISM OSCAL published by ASD is deeply nested (catalog → groups → …
→ controls). `ingest` handles both shapes:

- flat `controls` arrays (the included fixtures), and
- nested `groups` (the real ISM), which it flattens into a single control list.

The mirror publishes a `-resolved-profile_catalog` per classification and per
Essential Eight level. These are *already filtered* to the baseline, so picking
the right artifact IS the selection step. No client-side re-mapping needed.

## System components change signal

`components` diffs a governed component register against an IaC state snapshot,
so a static register stays in step with infrastructure-as-code:

```bash
./bin/oscal-cli components --register data/work/meridian-components.json \
  --state data/work/meridian-iac-state.json
# stale: components the register claims but IaC no longer declares
# unmapped: resources IaC found that the register has not adopted
# changed: components whose type differs between register and IaC
```

Both files are plain JSON arrays of `{"name","type"}`, with an optional
`"address"` holding a stable IaC reference (a Terraform address or ARN); flatten
your tool's output to that shape first. When an address is present on either
side it is printed beside each drifted name, so a rename reads as two rows
sharing an intent instead of opaque stale+unmapped noise. `--format json` emits
`{"stale":[],"unmapped":[],"changed":[],"address_by_key":{}}` for CI. Diffing
keys on the governed name only; the address is a human-join diagnostic.

It is a change signal only: it never writes to the register or the plan, and
never claims a discovered resource satisfies a control. Component addresses can
ride onto the SSP itself with `ssp --components name=uuid@terraform-address:<addr>`,
as OSCAL props — the sanctioned extension surface — with the uuid passed through
verbatim, because linking an asset to a stable identity stays the author's job.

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

Back to the [README](../../README.md).

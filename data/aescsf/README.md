# AESCSF v2 Lite — OSCAL catalog

`aescsf-v2-lite-catalog.oscal.json` is an OSCAL catalog of the Australian Energy
Sector Cyber Security Framework (AESCSF) v2 Lite practice set.

## Provenance

- **Source:** AEMO, *AESCSF Version 2 — Lite Framework* (2023) and the
  accompanying *Offline Lite Self-Assessment Toolkit* (2023).
  <https://www.aemo.com.au/initiatives/major-programs/cyber-security/aescsf-framework-and-resources>
- **Extracted:** 5 December 2026.
- **Shape:** 11 domain groups (`RISK`, `THIRD-PARTIES`, `ASSET`, `ARCHITECTURE`,
  `ACCESS`, `PROGRAM`, `THREAT`, `SITUATION`, `RESPONSE`, `WORKFORCE`,
  `PRIVACY`), 148 practice options. Each control carries the question it answers
  in `aescsf:question` and the practice text in `aescsf:practice`.
- **IDs:** `aescsf-<domain>-<nn>` (ordinal within the domain). UUIDs are
  deterministic (UUIDv5 of the id), so the document is byte-stable across
  regeneration and diffs cleanly.

## What is NOT applied

**Security Profile selection.** AESCSF places an organisation in SP-1, SP-2 or
SP-3 using the Electricity/Gas/Liquid-fuels Criticality Assessment Tools
(E-CAT / G-CAT / L-CAT), which remain in the source toolkit. This catalog carries
the **full Lite practice set**, not a profile-filtered subset; every control
therefore carries `aescsf:security-profile: not-applied`. Do not present the
catalog as "SP-1" — SP-1 is a 123-practice grouping selected by criticality, not
a property of the published practice list.

**Maturity banding.** The Lite toolkit's optional practice bands are not
modelled; the catalog is the practice set as published.

## Licence boundary

AESCSF is AEMO's framework and is **not** covered by this repository's MIT
licence. The catalog is a reference copy for interoperability, reproduced under
AEMO's published copyright permissions and with attribution. Do not present it
as an authoritative AESCSF distribution, and do not claim conformance to AESCSF
on the strength of this file. AEMO's disclaimer applies: the material is
provided "as is" and is not legal or business advice.

The same boundary already applies to `data/au_mapping.rego` and the ISM
cross-walk, which are illustrative of the approach rather than regulator-verified.

## Usage

```bash
# structural conformance
./bin/oscal-cli validate --file data/aescsf/aescsf-v2-lite-catalog.oscal.json

# assessor scaffold (CSV to stdout, XLSX to a file)
./bin/oscal-cli matrix --irap --catalog data/aescsf/aescsf-v2-lite-catalog.oscal.json --format csv
./bin/oscal-cli matrix --irap --catalog data/aescsf/aescsf-v2-lite-catalog.oscal.json \
  --format xlsx --out aescsf-scaffold.xlsx

# the energy-sector overlay tag on ISM controls
./bin/oscal-cli map --controls testdata/controls-au-frameworks.json --policy data/au_mapping.rego
```

The `aescsf` overlay in `data/au_mapping.rego` fires on `au:sector: energy` (or
an explicit `au:aescsf` prop), so an ISM control that contributes to the energy
sector's practices is visibly linked to this catalog.

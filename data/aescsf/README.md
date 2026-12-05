# AESCSF v2 Lite — derived, not stored

This directory holds the **recipe and the pin** for the AESCSF catalogue, not the
catalogue itself.

- `source.lock` — the committed record of which upstream workbook the catalogue
  was derived from: URL, ETag, Last-Modified, sha256, domain and practice
  counts, extractor version, fetch time.
- The extractor lives in `internal/aescsf/` and the fetch path is
  `oscal-cli fetch --aescsf`.

The derived catalogue and the source workbook are written under `build/aescsf/`
(gitignored), keyed by the source digest.

## Why it is not committed

1. **Licence.** AESCSF is AEMO's framework, distributed under AEMO's copyright
   permissions. It is not covered by this repository's MIT licence. A 214 KB
   copy of another regulator's practice text inside an MIT repo is avoidable
   redistribution.
2. **It is derived.** The source of truth is AEMO's workbook. Committing the
   output froze a 2023 snapshot with no drift signal.
3. **Determinism is preserved anyway.** The digest pin means the same source
   always produces the same bytes, so builds stay reproducible without the file
   being in git.

## Fetch

```bash
# derive (conditional GET; verifies the digest; caches by digest)
./bin/oscal-cli fetch --aescsf

# accept a changed upstream workbook deliberately
./bin/oscal-cli fetch --aescsf --update

# air-gapped: extract from a local workbook, committed lock untouched
./bin/oscal-cli fetch --aescsf --from /path/to/AESCSF-Lite-Offline-Toolkit-V2.xlsx
```

Output lands at `build/aescsf/<digest12>/` with the source workbook beside it,
plus `build/aescsf/current/` for a stable path:

```bash
./bin/oscal-cli validate --file build/aescsf/current/aescsf-v2-lite-catalog.oscal.json
./bin/oscal-cli matrix --irap --catalog build/aescsf/current/aescsf-v2-lite-catalog.oscal.json --format csv
```

## Provenance and change control

- Source: AEMO, *AESCSF Version 2 — Lite Framework* (2023) and the *Offline Lite
  Self-Assessment Toolkit* (2023).
  <https://www.aemo.com.au/initiatives/major-programs/cyber-security/aescsf-framework-and-resources>
- The extractor refuses to emit a catalogue unless it finds all 11 domain sheets
  and a practice count inside a sanity band (100–220). A layout change fails
  closed instead of producing a partial catalogue.
- A digest change in `source.lock` is the drift signal that AEMO changed the
  framework. Fetch refuses to silently adopt it; `--update` rewrites the lock and
  the diff is reviewed like any other change.
- Practice ids are derived from the practice text
  (`aescsf-<domain>-<sha1(practice)[:8]>`), so an insertion upstream does not
  renumber every practice after it.

## Offline use

`testdata/aescsf-fixture.json` is a hand-written 5-practice subset used by tests
and by documentation commands that must run without a network. It is labelled as
a fixture and must not be presented as the AESCSF catalogue.

## What is NOT applied

**Security Profile selection.** AESCSF places an organisation in SP-1, SP-2 or
SP-3 using the E-CAT / G-CAT / L-CAT criticality assessment, which remains in the
source toolkit. The catalogue carries the full Lite practice set, not a
profile-filtered subset; every control carries
`aescsf:security-profile: not-applied`. Do not present it as "SP-1" — SP-1 is a
criticality-selected 123-practice grouping, not a property of the published
practice list.

**Maturity banding.** The Lite toolkit's optional bands are not modelled; the
catalogue is the practice set as published.

## Licence boundary

The derived catalogue is a reference copy for interoperability, reproduced under
AEMO's published copyright permissions and with attribution. Do not present it as
an authoritative AESCSF distribution, and do not claim conformance to AESCSF on
the strength of this file. AEMO's disclaimer applies: the material is provided
"as is" and is not legal or business advice.

The same boundary already applies to `data/au_mapping.rego` and the ISM
cross-walk, which are illustrative of the approach rather than regulator-verified.

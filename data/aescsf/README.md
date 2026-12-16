# AESCSF — derived, not stored

This directory holds the **recipes and pins** for the AESCSF catalogues, not the
catalogues themselves.

- `source.lock` — the committed record of the upstream **v2 Lite** workbook the
  catalogue was derived from: URL, ETag, Last-Modified, sha256, domain and
  practice counts, extractor version, fetch time.
- `core.lock` — the same record for the full **V2 Framework Core** workbook
  (354 practices).
- The extractors live in `internal/aescsf/`; the fetch paths are
  `oscal-cli fetch --aescsf` (Lite) and `oscal-cli fetch --aescsf-core` (full Core).

The derived catalogues and source workbooks are written under `build/aescsf/`
(Lite) and `build/aescsf-core/` (full Core) — both gitignored, keyed by the
source digest.

## Two catalogues, two roles

The two catalogues are **not** two views of the same practices; they model
different AEMO artefacts, and only the Core feeds the analysis verbs.

- **`fetch --aescsf` (v2 Lite, 148)** is AEMO's *offline self-assessment toolkit*.
  Its controls are question+response units: the **rubric**, i.e. the maturity-band
  ladder an organisation picks from ("Identified (at minimum as a once-off
  activity)" → "…Treated in a prioritised manner…"). It models *how mature are
  you?*. It carries no `aescsf:mil` and no `aescsf:sp-membership`, so
  `self-assess --target sp-N`, `plan --target`, and `matrix --irap` produce no
  scoped result against it — those verbs run on the Core.
- **`fetch --aescsf-core` (V2 Framework Core, 354)** is AEMO's *authoritative
  practice catalogue*. Each control is a practice with its objective, published
  `aescsf:mil`, cumulative `aescsf:sp-membership`, and cross-framework references.
  It models *what to achieve*. This is the analysis catalogue: `self-assess`,
  `plan`, `assess`, `rollup`, `trend` and `matrix --irap` all scope on it.

So the Lite's value is the banded **rubric** it alone carries; the Core's value is
the **definitional** catalogue the tooling runs on. Neither supersedes the other.
If you derive only one, derive the Core — the whole security-profile assessment
flow depends on it.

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
# derive the v2 Lite catalogue (conditional GET; verifies the digest; caches)
./bin/oscal-cli fetch --aescsf

# derive the full V2 Framework Core catalogue (354 practices)
./bin/oscal-cli fetch --aescsf-core

# accept a changed upstream workbook deliberately
./bin/oscal-cli fetch --aescsf --update
./bin/oscal-cli fetch --aescsf-core --update

# air-gapped: extract from a local workbook, committed lock untouched
./bin/oscal-cli fetch --aescsf      --from /path/to/AESCSF-Lite-Offline-Toolkit-V2.xlsx
./bin/oscal-cli fetch --aescsf-core --from /path/to/the-aescsf-v2-core.xlsx
```

Output lands at `build/aescsf/<digest12>/` (Lite) and `build/aescsf-core/<digest12>/`
(full Core), each with the source workbook beside it, plus a `current/` symlink
for a stable path:

```bash
./bin/oscal-cli validate --file build/aescsf/current/aescsf-v2-lite-catalog.oscal.json
./bin/oscal-cli validate --file build/aescsf-core/current/aescsf-v2-core-catalog.oscal.json --full
./bin/oscal-cli self-assess --catalog build/aescsf-core/current/aescsf-v2-core-catalog.oscal.json \
  --target sp-2 --system meridian --rollup
```

## Provenance and change control

- Sources: AEMO, *AESCSF Version 2 — Lite Framework* (2023) / *Offline Lite
  Self-Assessment Toolkit* (2023), and *The AESCSF v2 Core* (2023, published
  13 Oct 2023). Both under the AESCSF Framework and Resources page:
  <https://www.aemo.com.au/initiatives/major-programs/cyber-security/aescsf-framework-and-resources>
- The Lite extractor refuses to emit a catalogue unless it finds all 11 domain
  sheets and a practice count inside a sanity band (100–220). The full-Core
  extractor requires the single flat sheet, every practice to carry a real MIL
  and Security Profile, and a count inside its band (350–360). A layout change
  fails closed instead of producing a partial catalogue.
- A digest change in `source.lock` / `core.lock` is the drift signal that AEMO
  changed the framework. Fetch refuses to silently adopt it; `--update` rewrites
  the lock and the diff is reviewed like any other change.
- Lite practice ids are derived from the practice text
  (`aescsf-<domain>-<sha1(practice)[:8]>`). Full-Core ids reuse AEMO's own stable
  ids (`aescsf-access-1a`), so both survive insertion upstream without renumbering.

## Offline use

`testdata/aescsf-fixture.json` is a hand-written 5-practice subset used by tests
and by documentation commands that must run without a network. It is labelled as
a fixture and must not be presented as the AESCSF catalogue.

## What is NOT applied

**Security Profile selection.** AESCSF places an organisation in SP-1, SP-2 or
SP-3 using the E-CAT / G-CAT / L-CAT criticality assessment, which is *your*
organisational decision and stays outside the tool. `self-assess --target` is the
input; the tool never derives an SP from a system's controls.

The full-Core catalogue carries `aescsf:sp-membership` (sp-1|sp-2|sp-3) and
`aescsf:mil` (mil-1|mil-2|mil-3) **as framework data AEMO publishes** — Option A
in the implementation plan: each practice's membership is read from the
workbook's Security Profile column, so there is no hand-maintained map to drift.
`self-assess --target sp-2` filters on cumulative membership (SP-2 = SP-1 + SP-2
practices), reproducing AEMO's published counts exactly (SP-1 = 123, SP-2 = 275,
SP-3 = 354). Every control still carries `aescsf:security-profile: not-applied`:
membership is "the practice belongs to these tiers in AEMO's framework", never
"your organisation is at this tier".

**Maturity banding.** The Lite catalogue *is* the banded rubric — each control maps
a question to its maturity-band ladder, so the "bands" are exactly what Lite
models. The full-Core catalogue instead carries each practice's published MIL as
`aescsf:mil` (framework data). The self-assessment records a self-claimed status,
not an adjudication of it: `self-assess` records what the assessor recorded and
never asserts a practice is implemented.

## Licence boundary

The derived catalogue is a reference copy for interoperability, reproduced under
AEMO's published copyright permissions and with attribution. Do not present it as
an authoritative AESCSF distribution, and do not claim conformance to AESCSF on
the strength of this file. AEMO's disclaimer applies: the material is provided
"as is" and is not legal or business advice.

The same boundary already applies to `data/au_mapping.rego` and the ISM
cross-walk, which are illustrative of the approach rather than regulator-verified.

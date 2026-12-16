# Australian framework coverage

The tool carries one spine (the ISM) and a set of overlays. This page is the
authoritative list of what the shipped policy (`data/au_mapping.rego`) actually
maps, what each overlay needs, and what it deliberately does not claim.

**Read this first:** a mapping means a control *contributes to / overlaps with*
an obligation. It never means the control *satisfies* the framework. That call
belongs to the assessor and the authorising officer, on evidence.

## Support classes

| Class | Meaning | How it appears |
|---|---|---|
| **A — spine-native** | The framework ships a real OSCAL catalog | `fetch` / `apply` / `diff` / `validate` |
| **B — overlay-mappable** | Obligations map onto ISM controls; the framework identity lives in `props` | a tag from `data/au_mapping.rego` |
| **C — metadata-only** | No control set; clocks and thresholds ride on assessment results | a `props` value, not a control |

## The overlays

| Overlay id | Framework | Custodian | Class | Triggers when… | As at |
|---|---|---|---|---|---|
| `essential-eight` | Essential Eight (ML1–ML3) | ASD | A | control carries `au:essential-eight` | v2026.09.4 |
| `pspf` | Protective Security Policy Framework | Home Affairs | B | control carries `au:classification` | 2023–25 |
| `apra-cps234` | CPS 234 Information Security | APRA | B | `au:regulator` includes `apra` | 1 Jul 2019 |
| `soci-cirmp` | SOCI CIRMP | CISC | B | `au:sector` in energy/transport/finance, or `cirmp:applicable: enhanced` | 2026 rules |
| `privacy-apps` | Privacy Act 1988 / APPs + NDB | OAIC | B+C | `au:privacy` present, or `au:regulator: oaic` | 2024 amendments |
| `apra-cps230` | CPS 230 Operational Risk | APRA | B+C | `au:regulator: apra`, or `au:critical-operation` present | 1 Jul 2025 |
| `cyber-security-act` | Cyber Security Act 2024 (reporting + device standards) | ASD / Home Affairs | C | `au:incident-reporting` or `au:device-standard` present | 30 May 2025 / 4 Mar 2026 |
| `nsw-csp` | NSW Cyber Security Policy | Digital NSW | B | `au:jurisdiction: nsw` | 2023-24 v6.0 |
| `vic-vpdss` | Victorian Protective Data Security Standards | OVIC | B | `au:jurisdiction: vic` | VPDSS 2.0 |
| `qld-is18` | Queensland Information Standard 18 | QLD Govt | B | `au:jurisdiction: qld` | IS18 |
| `sa-sacsf` | South Australian Cyber Security Framework | Security SA | B | `au:jurisdiction: sa` | SACSF |
| `wa-csp` | WA Government Cyber Security Policy | WA Govt | B | `au:jurisdiction: wa` | 2024 |
| `tas-csp` | Tasmanian Government Cyber Security Policy + TAS-PSPF | Tas Govt | B | `au:jurisdiction: tas` | INFOSEC-3 v2.1 (Dec 2025) |
| `act-csp` | ACT Government Cyber Security Policy | ACT Govt | B | `au:jurisdiction: act` | v3.5 (Nov 2025) |
| `nt-csp` | NT Government cyber security policy | NT Govt | B | `au:jurisdiction: nt` | — |
| `defence-dspf` | Defence Security Principles Framework (public portion) | Defence | B | `au:regulator: defence` | Public DSPF |
| `hosting-certification` | Hosting Certification Framework | DTA / AGA | B | `au:hosting` present | 2024 |
| `my-health-records` | My Health Records Act 2012 (s75) | ADHA | B | `au:health-record` present | s75 |
| `digital-id` | Digital ID Act 2024 + Accreditation Rules 2024 | Digital ID System | B | `au:digital-id` present | 2024 |
| `au-ai-guidance` | NAIC Guidance for AI Adoption / DTA AI policy | DISR / DTA | B | `au:ai-practice` present | Oct 2025 / Sep 2024 |
| `teqsa` | TEQSA HESF cyber requirements | TEQSA | B | `au:sector: education` | HESF |
| `soci-sons` | SOCI Systems of National Significance (ECSO) | CISC | B | `au:sons` present | 2024 |
| `aescsf` | AESCSF (energy sector) | AEMO | A+B | `au:sector: energy`, or `au:aescsf` present | v2 Lite 2023 (`fetch --aescsf`) and V2 Framework Core 2023 (`fetch --aescsf-core`) |

## Prop vocabulary

| Prop | Values | Notes |
|---|---|---|
| `au:classification` | NC · OFFICIAL:Sensitive · PROTECTED · SECRET · TOP_SECRET | PSPF scope |
| `au:essential-eight` | ML1 · ML2 · ML3 | maturity reporting |
| `au:sector` | energy · health · transport · finance · government · education · … | SOCI / sector overlays |
| `au:regulator` | asd · apra · home-affairs · cisc · oaic · defence · teqsa · aemo | overlay identity |
| `au:jurisdiction` | nsw · vic · qld · sa · wa · tas · act · nt | state/territory pack |
| `au:privacy` | app11 · app8 · app1-adm | specific APP obligation |
| `au:critical-operation` | free text / operation id | CPS 230 obligation level |
| `au:incident-reporting` | `ransomware-payment=72` | Cyber Security Act clock |
| `au:device-standard` | e.g. `smart-device-2026` | Cyber Security Act technical rule |
| `au:hosting` | certified · assured · strategic | HCF provenance only |
| `au:health-record` | `mhr-s75` | My Health Records |
| `au:digital-id` | `accreditation` | Digital ID rules |
| `au:ai-practice` | e.g. `naic-guidance` | AU AI guidance |
| `au:sons` | `enhanced-cyber-security-obligations` | SOCI SoNS |
| `au:aescsf` | e.g. `sp-1` | energy-sector practice link |
| `cirmp:applicable` | baseline · enhanced | SOCI CIRMP |
| `apra:notification-hours` | 24 · 72 · 480 · 20-business-days | assessment results |

## AESCSF catalog

The AESCSF catalogues are **derived at fetch time, not committed**. AEMO's sources
are XLSX self-assessment workbooks; `fetch --aescsf` (v2 Lite) and
`fetch --aescsf-core` (full V2 Framework Core, 354 practices) download them
(conditionally, by ETag), verify the digest against `data/aescsf/source.lock` /
`core.lock`, extract the practices, and cache the OSCAL catalog by digest under
`build/aescsf/` / `build/aescsf-core/`:

```bash
./bin/oscal-cli fetch --aescsf
./bin/oscal-cli fetch --aescsf-core
./bin/oscal-cli validate --file build/aescsf-core/current/aescsf-v2-core-catalog.oscal.json --full
./bin/oscal-cli self-assess --catalog build/aescsf-core/current/aescsf-v2-core-catalog.oscal.json \
  --target sp-2 --system meridian --rollup
```

The two catalogues are not redundant: **Lite** (148) is AEMO's offline
self-assessment *rubric* — each control a question with its maturity-band ladder
(no `sp-membership`/`mil`, and no analysis verb scopes on it); **Core** (354) is
the authoritative *practice catalogue* that `self-assess --target`, `plan`,
`assess`, `rollup`, `trend` and `matrix --irap` all run on. If you derive only
one, derive the Core — the whole security-profile flow depends on it.

The committed artefacts are the extractors (`internal/aescsf/`), the digest locks
(`data/aescsf/source.lock` / `core.lock`), and 5-practice fixtures
(`testdata/aescsf-fixture.json`, `testdata/aescsf-core-fixture.json`) so tests and
offline walkthroughs need no network. The full catalogues are not redistributed:
AESCSF is AEMO's and is outside this repository's MIT licence.

**Security Profile selection** (SP-1/2/3) is decided by the E-CAT/G-CAT/L-CAT
criticality assessment and is **your** input to `self-assess --target`, never
derived by the tool. The full-Core catalogue carries each practice's published
`aescsf:sp-membership` (sp-1/2/3, cumulative — the workbook's own Security
Profile column) and `aescsf:mil` as framework data, while `aescsf:security-profile`
stays `not-applied`. Membership is "which tiers AEMO places this practice in",
not "what tier your organisation is". See `data/aescsf/README.md` for provenance,
change control and the licence boundary.

## Not covered, and why

| Framework | Why not |
|---|---|
| **TSSR** (Telecommunications Act 1997 Part 14) | Obligations ceased; folded into SOCI |
| **Scams Prevention Framework Act 2025** | Codes not final (planned 1 Sep 2026 / 31 Mar 2027) — do not build against drafts |
| **NDIS Practice Standards**, **Aged Care Quality Standards 2025** | Care-quality frameworks with an information-management chapter; need custom catalogs, and the security subset is P2 |
| **NAA Information Management Standard** | Records governance, weak cyber anchor — P2 |
| **AML/CTF Tranche 2** | Financial-crime program obligations; only the security/record-keeping subset maps — P2 |
| **ISO 27001 / SOC 2 / NIST CSF / PCI DSS** | International, not AU — keep the AU regulatory claim clean; separate commercial pack if wanted |
| **ASIC RG 255 / Corporations Act**; maritime/aviation security | Legal conduct duties and physical security; no honest control mapping |

## Evidence status

All 23 overlay ids are exercised by `testdata/controls-au-frameworks.json`, and
`internal/mapping/au_policy_test.go` asserts the exact expected set per control
(an over-mapping fails the test as readily as a missing one).

Fixtures are still thinner than production: the original fixtures exercise only
the `finance` sector, `asd`/`apra` regulators and ML2. The AESCSF catalogue is the
exception — it is derived from AEMO's published workbook, so it carries real
regulator-published content rather than a fixture, and it is deliberately not
committed (see `data/aescsf/README.md`).

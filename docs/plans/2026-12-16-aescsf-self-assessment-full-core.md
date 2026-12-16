# AESCSF Self-Assessment Harness Implementation Plan — full-V2-Core (Validated)

> **For Hermes:** Use subagent-driven-development skill to implement this plan task-by-task.

**Goal:** Give an Australian energy network distributor an OSCAL-native `self-assess` verb: select the AESCSF practices their target Security Profile demands, let them self-score each (with a MIL claim, evidence-confidence, and an optional independent-reviewer override), and emit an OSCAL `assessment-results` document whose findings carry machine-checkable `evidence-ref`s into their IEC 62443 artefacts — wired into the existing `rollup`/`trend` cadence so maturity is a maintained system, not an annual event.

**Architecture:** Reuse the existing Lite-derived AESCSF catalogue and the existing AR-emission machinery in `internal/ar`. **Primary decision: additionally ingest the full AESCSF V2 Framework Core (354 practices) as a second, separately-pinned source** so SP-1/2/3 selection is honest. The new verb is a companion to `findings`/`assess` that changes the *vocabulary* (self-scored `attained/partial/not-attained` + MIL + confidence + reviewer override), not the pipeline. SP selection is an **input** (`--target sp-1|sp-2|sp-3`), never derived from the system by the tool. The IEC 62443 evidence chain rides as OSCAL back-matter resources referenced by `evidence-ref` props on each finding.

**Tech Stack:** Go 1.23+; existing `internal/aescsf`, `internal/ar`, `internal/trend`, `internal/oscal`, `internal/oscalmeta`; CLI verb in `cmd/oscal-cli/main.go`; repo gates: usage text (`usage_test.go`), `docs/tour/cli.md` (`docs_guard_test.go`), prose in `data/aescsf/README.md` and `docs/frameworks.md`.

---

## What Changed (validated v2 — supersedes `2026-12-16-aescsf-self-assessment-v2.md`)

| Dimension | Earlier draft | Validated plan (this file) |
|---|---|---|
| SP membership source | Key Decision A/B (extractor-derive vs curated map) | **Decided — ingest the full V2 Framework Core (354) as a second pinned source** |
| Does the Lite workbook carry SP membership? | Assumed (unchecked) | **Confirmed NO** — 148 practices; SP appears only as dashboard "percentage of SP-1 attained" metrics; per-practice SP tags absent (workbook inspected 2026-12-16) |
| Does the full V2 Core encode MIL+SP per practice? | Unverified | **Confirmed YES** — AEMO Quick Reference Guide: "Each Practice and Anti-Pattern has a corresponding Maturity Indicator Level (MIL) and Security Profile (SP)"; SP totals 123/275/354 verified |
| V2 Core source URL | Not applicable | **Unconfirmed — Phase 0 gate** — only 2019 (V1) xlsx surfaced in search; the V2 Full Assessment workbook's public fetch URL must be resolved before any build |
| `--target sp-2/3` on Lite catalogue | Planned | **Rejected as dishonest** — Lite is SP-1-only by construction |

## Source-of-Truth Seams (verified live 2026-12-16)

- `cmd/oscal-cli/main.go:1644` `cmdAssess` (closest existing verb); `main.go:1006` `cmdFindings`, `main.go:1208` `cmdPlan`, `main.go:1177` `cmdRollup`, `main.go:2113` `cmdTrend`, `main.go:425` `cmdResolve` (flag-pattern model)
- `cmd/oscal-cli/main.go:1794` `readCatalog(path string) (oscal.Catalog, error)` → `internal/ingest.CatalogFromBytes` (`internal/ingest/*.go:27`)
- `internal/oscal/types.go` `Catalog` (:6), `Control`/`Part`/`Prop` (:59/:77)
- `internal/aescsf/aescsf.go` — extractor: `Extract` (:120), `practicesFromRows` (:150), `newCatalog` (:212, hard-codes `aescsf:security-profile: not-applied` at :247/:269), `practiceID` (:288), `SourceURL`/`ExtractorVersion`/`MinPractices`/`MaxPractices` (:25-39)
- `data/aescsf/source.lock` — digest-pin record (URL/etag/sha256/domain+practice counts/extractor-version)
- `internal/ar/ar.go` — `Options` (:17), `Document` (:68), `AssessmentResults` (:117), `Result` (:136), `DocumentFinding` (:164, carries `Props []oscal.Prop` at :168), `FindingTarget` (:174), `ObjectiveStatus` (:185); `AssessmentResults.Metadata = oscalmeta.Metadata` (:133)
- `internal/trend/trend.go` — `Row` (:18), `Summary` (:32), `Result` (:42), `findingProps` (:54)
- `internal/oscal.DeriveUUID(parts ...string) string` (`internal/oscal/*.go:14`); `internal/oscalmeta.NewMetadata(title, version, published)`
- Inspected Lite workbook (2026-12-16, `build/aescsf/b4c7e36761b0/source.xlsx`): sheets = Home, E-CAT, G-CAT, L-CAT, Assessment Context (LITE), 11 domain sheets, Dashboard, two veryHidden (Calculations, Lookup); SP appears only as dashboard "percentage of SP-1 attained" strings — no per-practice membership column; derived catalog = 148 practices, all `security-profile: not-applied`.

## New Prop Vocabulary (the only new names)

On each self-assessment finding: `aescsf:status` ∈ `attained|partial|not-attained`; `aescsf:mil` ∈ `mil-1|mil-2|mil-3`; `aescsf:evidence-confidence` ∈ `low|medium|high`; `aescsf:reviewer-override` (optional, independent status); `aescsf:priority-practice` ∈ `true`; `aescsf:sp-membership` ∈ `sp-1|sp-2|sp-3` (from the full-V2-Core extractor). Evidence refs are RIDs into back-matter resources carrying the IEC 62443 artefact id.

---

## Phase 0 — Resolve the full V2 Framework Core source (hard gate, do FIRST)

The one unconfirmed fact that gates everything downstream. The premise of the whole decision is that AEMO publishes a fetchable *V2 Full Assessment / Framework Core* workbook that encodes MIL+SP per practice. **Task 0.0 confirms this before any build begins.**

### Task 0.0: Locate and verify the V2 Framework Core source workbook
**Objective:** find the canonical V2 Core workbook URL and confirm it carries per-practice MIL+SP; record it as a `source.lock` candidate.
**Files:** none initially (research); then `data/aescsf/` (new second source record).
**Step 1:** Fetch AEMO's "AESCSF framework and resources" page; locate the V2 Framework Core / Full Assessment workbook (the 2019 URL surfaced in search is V1 — do not use it). Cross-check `aescsf-v2-quick-reference-guide` for the canonical file name. Also confirm whether the V2 Full Assessment is a public download or only issued to registered participants.
**Step 2:** Download the candidate workbook; open it; confirm a per-practice column carrying MIL and SP values (the Quick Reference says it must). Count practices ≈ 354, domains = 11.
**Step 3:** Write a failing test capturing the discovered URL as the future `source.lock` (mirror `data/aescsf/source.lock` shape).
**Step 4:** Commit (`feat(aescsf): pin full V2 Framework Core source`).
**Hard-gate fallback:** If no public V2 Core workbook exists (only participant-issued), **STOP and report** rather than proceed; the plan then degrades to Lite-only SP-1 (documented in Phase 5 / honest edges) until the Core source is obtainable.

## Phase 1 — Full V2 Framework Core extractor (second pinned source)

### Task 1.1: Failing test for full-core extraction
**Objective:** pin that the V2 Core workbook yields 354 practices/anti-patterns across 11 domains, each carrying `aescsf:mil` and `aescsf:sp-membership`.
**Files:** `internal/aescsf/` new `core.go` + `core_test.go` (reuse the `Extract`/newCatalog pattern; do not reuse `practicesFromRows` blindly — the Core workbook layout differs).
**Step 1:** Failing test — feed the discovered Core workbook; assert 11 groups, 354 controls, every control has `aescsf:mil` ∈ {mil-1,mil-2,mil-3} and `aescsf:sp-membership` ∈ {sp-1,sp-2,sp-3}.
**Step 2:** Run `go test ./internal/aescsf/` → FAIL.
**Step 3:** Implement `ExtractCore(data, digest)` — domain sheets, MIL column, SP column, practice-id derivation (keep the `aescsf-<domain>-<sha1(practice)[:8]>` scheme so Lite and Core ids stay symmetric where a practice exists in both). Enforce a shape band (add a Core variant of `MinPractices`/`MaxPractices`, e.g. 320–390).
**Step 4:** PASS. **Step 5:** Commit (`feat(aescsf): derive full V2 Framework Core catalog with MIL + SP`).

### Task 1.2: Second source.lock + fetch path
**Objective:** `fetch --aescsf-core` (or `--aescsf full`) derives and pins the Core catalogue just like Lite, fail-closed on digest change, cached under `build/aescsf-core/<digest12>/`.
**Files:** modify `cmd/oscal-cli/main.go` (extend the existing `fetch --aescsf` func at ~:614), `data/aescsf/` new source record.
**Step 1:** Failing test — a wrapped `source.lock` for Core refuses to adopt a changed digest without `--update`.
**Step 2–4:** implement; mirror the existing Lite fetch path. **Step 5:** Commit.

### Task 1.3: Update `data/aescsf/README.md` honesty section
**Objective:** document the second source, its licence boundary, and that SP membership is now framework-derived (still not an org claim — selection remains an input).
**Files:** `data/aescsf/README.md`.
**Step 1–3:** prose + commit.

## Phase 2 — `self-assess` scope emission (SP-scoped practice list)

### Task 2.1: `cmdSelfAssess` scaffold + dispatch
Register `case "self-assess"` (dispatch switch, `main.go:114` area) + stub. **Step 1:** failing test in `cmd_harness_test.go` (run subprocess binary, expect non-zero on no args). **Step 2:** FAIL. **Step 3:** dispatch + stub. **Step 4:** PASS. **Step 5:** Commit.

### Task 2.2: `--plan` scope emission (reuse `cmdPlan` shape at :1208)
`self-assess --catalog core.oscal.json --target sp-2 --system S [--plan out.json]` emits an assessment-plan scoped to SP-2 membership + ACSC priority flags.
**Step 1:** failing test — emitted plan's control selection = exactly SP-2 membership from the Core fixture (`testdata/` new `aescsf-core-fixture.json` subset), includes `aescsf:sp-membership=sp-2` and `aescsf:priority-practice=true`.
**Step 2:** FAIL. **Step 3:** implement via `readCatalog` + the existing `planScope`-style helper (`main.go:1401` `planScope`). **Step 4:** PASS. **Step 5:** Commit.

## Phase 3 — `self-assess` AR emission

### Task 3.1: Finding status vocabulary in `internal/ar`
`DocumentFinding` already carries `Props []oscal.Prop` (:168) — the new props ride through; add a test asserting they round-trip. **Step 1:** failing test in `internal/ar/ar_test.go`. **Step 2:** verify whether already green (if green, tighten to reject nil/empty props); do not invent a failure. **Step 3:** trivial. **Step 5:** Commit.

### Task 3.2: `self-assess --out` emits the AR with evidence back-matter
`self-assess --catalog core.oscal.json --target sp-2 --system S --out ar.json` produces an OSCAL `assessment-results`; each SP-2 finding carries `status/mil/confidence` (+ optional `reviewer-override`), and `evidence-ref` RIDs resolve to back-matter `EvidenceResource`s holding IEC 62443 artefact ids.
**Step 1:** failing test — (a) every finding's `target` id ∈ SP-2 membership; (b) `validate.FullValidate` passes on the emitted AR; (c) every `evidence-ref` RID resolves to a back-matter resource; (d) deterministic uuid + oscalmeta stamping.
**Step 2:** FAIL. **Step 3:** implement; evidence input = `--evidence token=rid` repeatable flag (YAGNI: no per-practice TSV yet). **Step 4:** PASS. **Step 5:** Commit.

## Phase 4 — Weak-link roll-up + trend integration

### Task 4.1: Domain/overall MIL compute
`self-assess --rollup` prints per-domain lowest MIL, the overall lowest, and a boolean "SP-N attained" (all practices attained).
**Step 1:** failing test — a single `not-attained` practice fails the SP claim; mixed statuses roll up to expected domain MIN.
**Step 2–4:** pure function (trivial to test). **Step 5:** Commit.

### Task 4.2: Wire into `trend`
Verify two self-assessment AR snapshots diff like any ARs (`trend --old a1.json --new a2.json` shows `not-attained→attained` progress) without special-casing; fix `internal/trend` if `findingProps` (`trend.go:54`) chokes on the new props.
**Step 1:** failing test. **Step 3:** pass or fix. **Step 5:** Commit.

## Phase 5 — Repo gates + docs

### Task 5.1: usage text + Verbs table
Add `self-assess` synopsis + Verbs-table rows in `main.go` usage block; satisfy `TestUsageListsEveryVerbExactlyOnce`.

### Task 5.2: docs/tour/cli.md
Add a `self-assess` verb section; satisfy `TestTourDocumentsEveryVerb`.

### Task 5.3: frameworks.md + READMEs
Document the two-source stance (Lite + full Core), SP-membership being framework-derived, and the prop vocabulary. Keep spelling "selection is an input; mapping = contributes, not satisfies; not a certification."

### Task 5.4: Full suite + commit
`gofmt -w`, `go vet ./cmd/oscal-cli/`, `go test ./...` green → branch → `merge --no-ff` → push → delete branch.

---

## Honest scoping edges (deliberately out of scope)
- **No E-CAT/G-CAT ingestion.** Criticality is AEMO's proprietary output; `--target sp-1|sp-2|sp-3` is the input. A distributor's own E-CAT score → target-SP mapping is user guidance, not tool logic.
- **No conformance/certification claim.** Findings say "evidence retained for a self-claimed SP-N posture," never "SP-N compliant."
- **No MIL-ladder adjudication.** The tool records the self-claimed MIL characteristics as props; whether the claim is true is the reviewer-override's (human) job.
- **Licence boundary intact.** Both catalogues remain derived and uncommitted, pinned by digest.
- **Phase 0 is a hard gate.** If the V2 Core workbook is not publicly fetchable (only issued to registered participants), the plan degrades to Lite-only SP-1 and reports back before any extraction work.

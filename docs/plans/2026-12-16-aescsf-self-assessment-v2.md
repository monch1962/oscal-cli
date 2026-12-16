# AESCSF Self-Assessment Harness Implementation Plan

> **For Hermes:** Use subagent-driven-development skill to implement this plan task-by-task.

**Goal:** Give an Australian energy network distributor an OSCAL-native `self-assess` verb: select the AESCSF practices that their target Security Profile demands, let them self-score each with a maturity (MIL) claim, an evidence-confidence rating and an optional independent-reviewer override, and emit an OSCAL `assessment-results` document whose findings carry machine-checkable `evidence-ref`s into their IEC 62443 artefacts — wired into the existing `rollup`/`trend` cadence so maturity is a maintained system, not an annual event.

**Architecture:** Reuse the existing AESCSF catalogue (derived at fetch time by `fetch --aescsf`) and the existing AR-emission machinery in `internal/ar`. The new verb is a thin companion to `findings`/`assess` that changes the *vocabulary* (self-scored `attained/partial/not-attained` + MIL + confidence + reviewer override instead of assessor `Satisfied`), not the pipeline. SP selection is an **input** (`--target sp-1|sp-2|sp-3`), never derived from the system by the tool — preserving the repo rule that SP is a criticality-selected grouping, not a property of the practice list. The IEC 62443 evidence chain rides as OSCAL back-matter resources referenced by `evidence-ref` props on each finding, so the AR document *is* the machine-checkable chain.

**Tech Stack:** Go 1.23+; existing `internal/aescsf`, `internal/ar`, `internal/trend`, `internal/oscal`, `internal/oscalmeta`; CLI verb in `cmd/oscal-cli/main.go`; tests in `cmd_harness_test.go` / a new `self_assess_test.go`. Repo gates: usage text (`usage_test.go`), `docs/tour/cli.md` (`docs_guard_test.go`), `data/aescsf/README.md` and `docs/frameworks.md` prose.

**Source-of-truth seams (verified live 2026-12-16):**
- `cmd/oscal-cli/main.go:1644` `cmdAssess` — the closest existing verb; `main.go:1006` `cmdFindings`, `main.go:1208` `cmdPlan`, `main.go:1177` `cmdRollup`, `main.go:2113` `cmdTrend`, `main.go:425` `cmdResolve` (flag pattern model)
- `cmd/oscal-cli/main.go:1794` `readCatalog(path string) (oscal.Catalog, error)` → `internal/ingest.CatalogFromBytes` (`internal/ingest/*.go:27`)
- `internal/oscal/types.go` `Catalog` (:6), `Control`/`Part`/`Prop` (:59/:77); `Part.Name=="statement"` holds prose
- `internal/aescsf/aescsf.go:247,:269` — extractor currently emits `{Name:"aescsf:security-profile", Value:"not-applied"}` per practice (the base to change)
- `internal/ar/ar.go` — `Options` (:17), `Document` (:68), `AssessmentResults` (:117), `Result` (:136), `DocumentFinding` (:164, carries `Props []oscal.Prop` at :168), `FindingTarget` (:174), `ObjectiveStatus` (:185); `AssessmentResults.Metadata = oscalmeta.Metadata` (:133) so determination + stamping come free
- `internal/trend/trend.go` — `Row` (:18), `Summary` (:32, `closed/reopened/still-open/new/dropped`), `Result` (:42), `findingProps` (:54)
- `internal/oscal.DeriveUUID(parts ...string) string` (`internal/oscal/*.go:14`) — deterministic ids
- `internal/oscalmeta.Metadata` / `oscalmeta.NewMetadata(title, version, published)` — deterministic stamping
- `internal/mirror/mirror.go` + `internal/resolve/apply.go` — maturity-level mirroring precedents for the same style

**Prop vocabulary to introduce (the only new names):** on each self-assessment finding — `aescsf:status` ∈ `attained|partial|not-attained`; `aescsf:mil` ∈ `mil-1|mil-2|mil-3`; `aescsf:evidence-confidence` ∈ `low|medium|high`; `aescsf:reviewer-override` (optional, an independent status); `aescsf:priority-practice` ∈ `true` (ACSC priority flag, from the extractor). Evidence refs are RIDs into back-matter resources carrying the IEC 62443 artefact id.

---

## Key decision (review gate — pick ONE before implementing, default A)

SP practice membership currently lives only inside AEMO's workbook (Table 6-style grouping); the committed catalogue deliberately carries `security-profile: not-applied` because a *single* practice list cannot claim which SP applies to you. But membership itself is framework data, not an org claim.

- **Option A (default):** teach the extractor (`internal/aescsf/aescsf.go`) to read the workbook's own SP grouping and attach `aescsf:sp-membership: sp-1|sp-2|sp-3` per practice, while keeping `aescsf:security-profile: not-applied` for "your pick". `self-assess --target sp-2` then filters on membership. Source of truth stays AEMO's workbook; no hand-maintained map to drift.
- **Option B:** keep the extractor untouched; author a maintained `data/aescsf/sp-membership.json` mapping practice-id → `{sp-1,sp-2,sp-3}`. Pros: zero change to the derived-catalogue posture. Cons: a second, hand-maintained source of truth that can silently drift from the workbook; practice ids are content-hash derived (`aescsf-<domain>-<sha1(practice)[:8]>`), so the map is unreadable by humans.

Recommendation: **A** — the workbook is self-describing, extraction fails closed on layout change exactly like the domain/practice-count sanity band already does, and it preserves the honesty the README insists on.

---

## Phase 1 — Extractor emits SP membership (Option A)

### Task 1.1: Write failing test for SP membership extraction
**Objective:** pin that each practice now carries `aescsf:sp-membership`, falling back to `not-applied` on a layout change.
**Files:** Modify `internal/aescsf/aescsf_test.go` (create if absent — check `internal/aescsf/` for the existing test file first).
**Step 1:** Failing test — locate the existing extractor test fixture path (search `internal/aescsf/` for the `testdata` or workbook input it already uses), and assert an expected practice carries `Prop{Name:"aescsf:sp-membership"}` with one of `sp-1|sp-2|sp-3`.
**Step 2:** Run `go test ./internal/aescsf/` → FAIL (prop absent).
**Step 3:** In `internal/aescsf/aescsf.go` (near :247/:269) parse the SP grouping from the workbook sheet/metadata the extractor already reads; attach the prop. Keep `security-profile: not-applied` unchanged.
**Step 4:** Run → PASS. Update `data/aescsf/README.md` *"What is NOT applied"* section to say SP membership is carried as framework data; selection still isn't.
**Step 5:** Commit (`feat(aescsf): extract Security Profile membership per practice`).

## Phase 2 — `self-assess` scope emission (SP-scoped practice list)

### Task 2.1: `cmdSelfAssess` scaffold + dispatch
**Objective:** register `case "self-assess"` in the dispatch switch (`main.go`, `case "assess"` at :114) and a stub `cmdSelfAssess(args []string)` that errors on unknown flags.
**Files:** Modify `cmd/oscal-cli/main.go` (dispatch :114 area, usage comment :19/31 block, Verbs table :269, `formatAllowed` block).
**Step 1:** Failing test in `cmd_harness_test.go` (pattern: `TestCmdAssess...` — search for it): run the subprocess binary with `self-assess` and no args, expect non-zero exit + non-empty error.
**Step 2:** Run → FAIL (unknown verb).
**Step 3:** dispatch case + stub returning an error.
**Step 4:** Run → PASS. **Step 5:** Commit.
**Note:** this touches the repo gates deliberately — `usage_test.go` requires a synopsis row and Verbs-table row (`TestUsageListsEveryVerbExactlyOnce`), and `docs_guard_test.go` requires a `docs/tour/cli.md` section for every dispatchable verb (`TestTourDocumentsEveryVerb`). Handle those in Task 2.4/Phase 5.

### Task 2.2: `--plan` scope emission (reuse `cmdPlan` shape)
**Objective:** `self-assess --catalog CAT --target sp-2 --system S [--plan out-plan.json]` emits an OSCAL assessment-plan scoped to the SP-2 practice subset + ACSC priority flags.
**Files:** Modify `cmd/oscal-cli/main.go` (new func near `-m` helpers); test in `cmd_harness_test.go`.
**Step 1:** Failing test: assert the emitted plan's control selection = exactly the SP-2 membership from the fixture catalogue (`testdata/aescsf-fixture.json`), and that `au:aescsf:sp-membership=sp-2` and `aescsf:priority-practice=true` entries are included.
**Step 2:** Run → FAIL. **Step 3:** implement using `readCatalog` (`main.go:1794`) + the existing plan-scope emission helper (reuse `planScope`-style logic — grep `planScope` at `main.go:1401`).
**Step 4:** PASS. **Step 5:** Commit.

## Phase 3 — `self-assess` AR emission

### Task 3.1: Finding status vocabulary in `internal/ar`
**Objective:** the AR emitter accepts the new self-assessment props (`aescsf:status`, `aescsf:mil`, confidence, reviewer override) on a `DocumentFinding`.
**Files:** Modify `internal/ar/ar.go` (already carries `Props []oscal.Prop` at :168 — likely *no new struct fields needed*, the props ride through); test in `internal/ar/ar_test.go`.
**Step 1:** Failing test: build an AR via the `Options`/`Findings` path where a finding carries the four props, assert they round-trip into the JSON.
**Step 2:** FAIL → likely already green if props pass through — if green, tighten the assertion to reject a nil/empty prop not yet handled, or confirm the existing test and mark passing. (Verify first; do not invent a failure.)
**Step 3:** trivial. **Step 4:** PASS. **Step 5:** Commit.

### Task 3.2: `self-assess --out` emits the ROSCAL AR with evidence back-matter
**Objective:** full `self-assess --catalog CAT --target sp-2 --system S --out ar.json` produces an OSCAL `assessment-results`; each SP-2 finding carries `status/mil/confidence` (+ optional `reviewer-override`), and `evidence-ref` RIDs resolve to back-matter `EvidenceResource`s holding IEC 62443 artefact ids (zone/conduit/security-level).
**Files:** Modify `cmd/oscal-cli/main.go` (extend `cmdSelfAssess`), add back-matter builder; test in a new `cmd/oscal-cli/self_assess_test.go` (package `main`) or the harness.
**Step 1:** Failing test — assert: (a) every finding's `target` id ∈ SP-2 membership; (b) `ValidateCAT`-style structural check passes (`validate.FullValidate` on the emitted AR — grep how `cmdFindings` output is validated in tests); (c) every `evidence-ref` RID resolves to a back-matter resource; (d) deterministic uuid + `oscalmeta` stamping like the rest of the tooling.
**Step 2:** FAIL. **Step 3:** implement; evidence refs default to the artefact id carried by an `evidence-ref` input (CLI flag or per-practice TSV later — YAGNI: start with an empty/optional set and a `--evidence` repeatable `token=rid` flag).
**Step 4:** PASS. **Step 5:** Commit.

## Phase 4 — Weak-link roll-up + trend integration

### Task 4.1: Domain/overall MIL compute
**Objective:** `self-assess --rollup` (or a `rollup` mode) prints per-domain lowest MIL and the overall lowest, plus a boolean "SP-2 attained" (all practices attained).
**Files:** Modify `cmd/oscal-cli/main.go` (or `internal/trend`); test alongside Task 3.2.
**Step 1:** Failing test: mixed-status findings produce the expected domain MIN and overall MIN; a single `not-attained` practice fails the SP claim.
**Step 2–4:** implement cleanly (a pure function — trivial to test). **Step 5:** Commit.

### Task 4.2: Wire into `trend`
**Objective:** two self-assessment AR snapshots diff like any ARs — verify `trend --old a1.json --new a2.json` reports progress on the self-assessment props without special-casing.
**Files:** Test only, plus any `internal/trend` fix if the diff chokes on the new props (`findingProps` at `trend.go:54` is the seam).
**Step 1:** Failing test (search existing `TestTrend` patterns to mirror): a practice that moved `not-attained→attained` shows in the diff.
**Step 2:** PASS or fix. **Step 3:** Commit.

## Phase 5 — Repo gates + docs

### Task 5.1: usage text + Verbs table
Add `self-assess` synopsis row + Verbs-table row in `main.go` usage block; satisfy `TestUsageListsEveryVerbExactlyOnce`.

### Task 5.2: docs/tour/cli.md
Add a `self-assess` verb section; satisfy `TestTourDocumentsEveryVerb`.

### Task 5.3: frameworks.md + data/aescsf/README.md
Document the SP-membership stance (Option A) and the new prop vocabulary in `docs/frameworks.md` (SP selection still an input; mapping still = contributes, not satisfies). Keep the licence boundary and "not a certification" language intact.

### Task 5.4: Full suite + commit
`gofmt -w`, `go vet ./cmd/oscal-cli/`, `go test ./...` all green → commit on branch → `merge --no-ff` → push → delete branch (repo convention).

---

## Honest scoping edges (deliberately out of scope)
- **No E-CAT/G-CAT ingestion.** The criticality tool is AEMO's proprietary output; `--target sp-1|sp-2|sp-3` is the input. Documenting how the distributor's own E-CAT score maps to a target SP is user guidance, not tool logic.
- **No conformance/certification claim.** AR findings say "evidence retained for a self-claimed SP-2 posture," never "SP-2 compliant."
- **No MIL-ladder scoring engine.** The tool records the self-claimed MIL characteristics (performed/documented/governed) as props; it does not adjudicate whether the claim is true — that is the reviewer-override's job and stays a human decision.
- **Licence boundary intact.** Catalogue remains derived and uncommitted.

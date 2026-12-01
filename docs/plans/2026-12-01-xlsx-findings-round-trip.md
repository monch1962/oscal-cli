# XLSX Findings Round-Trip — Implementation Plan

> **For Hermes:** Use subagent-driven-development skill to implement this plan task-by-task.

**Goal:** Give the IRAP matrix an XLSX form whose key cells are locked so an auditor can fill findings without breaking the format, then ingest the populated workbook back into OSCAL as an **Assessment Results** document that is preserved long-term.

**Architecture:** Two new verbs plus one model addition. `matrix --irap --format xlsx` writes a protected workbook (factual cells locked, only the evidence columns editable, sheet structure protection on). `oscal-cli findings --input workbook.xlsx` (a new verb) reads the populated workbook and emits an OSCAL `assessment-results` document with deterministic per-finding UUIDs. The SSP gains `system-components` so findings can bind to named assets.

**Tech Stack:** Go (existing), `github.com/xuri/excelize/v2` (new dep — pure Go, MIT, needed because stdlib `archive/zip` cannot express OOXML cell-lock styles / `sheetProtection`), OPA/rego unaffected.

---

## Design decisions (read before implementing)

1. **Target model is Assessment Results, not the catalog.** The populated workbook records the auditor's per-control view. That is OSCAL's `assessment-results` model — a new document type in this repo (`internal/ar/`). The catalog stays normative and untouched. The SSP stays descriptive (it never asserts satisfaction). AR records what the auditor recorded.

2. **XLSX writer via excelize.** The repo's existing `legacyxlsx` is stdlib read-only and cannot write cell-lock styles. Cell protection is the whole point of this change, so we add `excelize/v2` (pure Go, no cgo, MIT). This is the one new dependency. The **reader** of the populated workbook stays stdlib (`archive/zip` + `encoding/xml`) and mirrors the `legacyxlsx` structure-coupled pattern, so the ingest path needs no new dependency.

3. **Provenance of a finding = identity.** Finding `uuid` derives from `sha256(join(system-uuid, control-uuid, component-or-"system", "|"))` truncated to 16 bytes with v4 + RFC 4122 bits set — the exact derivation `internal/ssp` already uses. Result: re-ingesting an unchanged workbook is byte-identical (diffable); changing one cell changes only that finding's UUID. This is what makes the AR document a tamper-evident long-term record.

4. **Locked cells protect the ingest contract.** Every factual cell (control_id, label, title, statement, applicability, essential_eight) is locked. The auditor may edit exactly: `implementation`, `evidence`, `assessor_finding` (and `auditor_notes`, a free-form column ignored by the ingester). Sheet structure protection blocks insert/delete of rows/columns/sheets. A `validation` dropdown on `assessor_finding` constrains values to a known status set so ingest stays clean.

5. **Honesty boundary carries into AR.** The ingester records the auditor's chosen status verbatim under `implementation-status`; it never derives a pass/fail. Empty cells remain absent (no fabricated findings). The AR `metadata` and a top-level `note` re-state "records the assessor's recorded view; does not assert implementation or certification."

6. **Scope boundary on asset binding.** The IRAP matrix is emitted per-system (it takes `--catalog` or `--controls`), so version 1 binds every finding to the **system** via `subject.system-uuid`. The SSP `system-components` addition and a per-asset column in the workbook are implemented (see Part B) but the ingester's primary path binds at system level; asset-level subject mapping is the stated follow-up.

---

## Part A — Assessment Results model + deterministic identity (TDD)

### Task A1: Create the minimal Assessment Results types

**Objective:** Add `internal/ar/` with the OSCAL `assessment-results` document shape we cross the boundary with.

**Files:**
- Create: `internal/ar/ar.go`
- Test: `internal/ar/ar_test.go`

**Step 1: Write failing test**

```go
func TestAssembleBuildsMinimalDocument(t *testing.T) {
	doc := Assemble(Options{
		SystemUUID:   "00000000-0000-4000-8000-000000000001",
		ControlUUIDs: map[string]string{"ism-0009": "00000000-0000-4000-8000-000000000009"},
		Title:        "Meridian IRAP 2026-12",
		Version:      "1",
	})
	var out map[string]any
	if err := json.Unmarshal(doc, &out); err != nil {
		t.Fatalf("AR is not JSON: %v", err)
	}
	if _, ok := out["assessment-results"]; !ok {
		t.Fatal("top-level key must be assessment-results")
	}
}
```

**Step 2: Run to verify failure**

Run: `cd ~/Projects/oscal-cli && go test ./internal/ar/`
Expected: FAIL — `package internal/ar is not in std` / compile error (package doesn't exist).

**Step 3: Implement**

```go
// Package ar assembles an OSCAL Assessment Results document from auditor
// findings. It records what the assessor recorded; it never asserts that a
// control is implemented (the IRAP boundary holds inside this package).
package ar

import (
	"encoding/json"
	"fmt"
	"hash/crc32" // placeholders removed by sha256 impl in A3
)

type Options struct {
	SystemUUID   string
	ControlUUIDs map[string]string // control id -> catalog control uuid
	Title        string
	Version      string
	Findings     []Finding
}

type Finding struct {
	ControlID         string
	ComponentID       string // "" = the system itself
	Implementation    string
	Evidence          string
	AssessorStatus    string // normalized status value
	AssessorFinding   string
}

// Assemble returns the serialized assessment-results document. Finding UUIDs
// are derived in FindingUUID (Task A3).
func Assemble(o Options) ([]byte, error) {
	// build results[0].findings, each with uuid, control-uuid lookup,
	// implementation-status from AssessorStatus, related-observation from
	// Evidence, description from AssessorFinding.
	return json.MarshalIndent(doc, "", "  ")
}
```

**Step 4: Run to verify pass**
Run: `go test ./internal/ar/`
Expected: PASS.

**Step 5: Commit**
```bash
git add internal/ar/ && git commit -m "feat(ar): assessment-results document shape"
```

### Task A2: Validate control IDs against the catalog

**Objective:** A finding's control-id must resolve against the referenced catalog; fail loudly otherwise.

**Files:**
- Modify: `internal/ar/ar.go`
- Modify: `internal/ar/ar_test.go`

**Step 1: Failing test**

```go
func TestUnknownControlIDRejected(t *testing.T) {
	_, err := Assemble(Options{
		SystemUUID:   "00000000-0000-4000-8000-000000000001",
		ControlUUIDs: map[string]string{"ism-0009": "00000000-0000-4000-8000-000000000009"},
		Findings:     []Finding{{ControlID: "ism-9999", AssessorStatus: "Satisfied"}},
	})
	if err == nil {
		t.Fatal("expected error for unknown control id")
	}
}
```

**Step 2:** Run — FAIL.
**Step 3:** In `Assemble`, look up each `Finding.ControlID` in `ControlUUIDs`; return `fmt.Errorf("ar: finding references unknown control %q", id)` on miss.
**Step 4:** Run — PASS.
**Step 5:** Commit `feat(ar): reject findings for unknown control ids`.

### Task A3: Deterministic finding UUIDs

**Objective:** Same (system, control, component) yields the same v4-conforming UUID so re-ingest is byte-identical.

**Files:**
- Modify: `internal/ar/ar.go`
- Modify: `internal/ar/ar_test.go`

**Step 1: Failing test**

```go
func TestFindingUUIDDeterministicAndStable(t *testing.T) {
	a := FindingUUID("sys-1", "ism-0009", "")
	b := FindingUUID("sys-1", "ism-0009", "")
	if a != b {
		t.Fatalf("expected deterministic uuid, got %s vs %s", a, b)
	}
	c := FindingUUID("sys-1", "ism-0009", "gateway")
	if c == a {
		t.Fatal("component must change the uuid")
	}
}
```

**Step 2:** Run — FAIL (function undefined).
**Step 3:** Implement using the exact SSP derivation (copy the digest logic from `internal/ssp/ssp.go`, keeping the sha256 → truncate 16 → set version/variant bits pattern):

```go
func FindingUUID(system, control, component string) string {
	ident := system + "|" + control
	if component != "" {
		ident += "|" + component
	}
	digest := sha256.Sum256([]byte("AR|" + ident))
	b := digest[:16]
	b[6] = (b[6] & 0x0F) | 0x40
	b[8] = (b[8] & 0x3F) | 0x80
	h := fmt.Sprintf("%x", b)
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}
```

**Step 4:** Run — PASS.
**Step 5:** Commit `feat(ar): deterministic finding uuids`.

---

## Part B — SSP system components (enables asset binding)

### Task B1: Add components to the SSP

**Objective:** `SystemImplementation` gains `system-components[]` (name + stable uuid) so findings and implemented-requirements can bind to a named asset.

**Files:**
- Modify: `internal/ssp/ssp.go`
- Modify: `internal/ssp/ssp_test.go`

**Step 1: failing test** — assert a populated `Components` slice appears as `system-components` in JSON.
**Step 2:** Run — FAIL.
**Step 3:** Add

```go
type SystemImplementation struct {
	UUID        string      `json:"uuid"`
	Description string      `json:"description"`
	Components  []Component `json:"system-components,omitempty"`
}
type Component struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}
```

and extend the `ssp` verb's `--system-components name=uuid,...` flag (additive; empty flag keeps current output byte-identical).
**Step 4:** Run — PASS. Re-run existing SSP determinism tests to confirm no regression on empty components.
**Step 5:** Commit `feat(ssp): system-components so findings bind to assets`.

---

## Part C — Protected XLSX writer (`matrix --irap --format xlsx`)

### Task C1: Add excelize dependency

**Files:**
- Modify: `go.mod`, `go.sum`

```bash
cd ~/Projects/oscal-cli && go get github.com/xuri/excelize/v2@v2.9.1 && go mod tidy
```
Run: `go build ./...`
Expected: builds clean. Commit `build: add excelize for xlsx write/protection`.

### Task C2: Write the protected workbook

**Objective:** `matrix --irap --format xlsx` produces a workbook with the 9 scaffold columns, locked factual cells, editable evidence cells, a status dropdown, and sheet protection.

**Files:**
- Create: `internal/render/irap_xlsx.go`
- Modify: `internal/render/irap.go` (add the xlsx case)
- Modify: `cmd/oscal-cli/main.go` (route `--format xlsx` from the matrix verb)
- Test: `internal/render/irap_xlsx_test.go`

**Step 1: failing test**

```go
func TestIRAPXLSXHasLockedAndEditableCells(t *testing.T) {
	data := IRAPXLSX([]IRAPRow{...sample row...})
	// workbook is a zip; assert a worksheet part exists and
	// contains the header cell "control_id".
}
```

**Step 2:** Run — FAIL.
**Step 3: implement** the sheet writer:

```go
hdr := []string{"control_id","label","title","statement","applicability",
    "essential_eight","implementation","evidence","assessor_finding","auditor_notes"}
editable := map[string]bool{"implementation":true,"evidence":true,
    "assessor_finding":true,"auditor_notes":true}

locked := f.NewStyle(&excelize.Style{Protection: &excelize.Protection{Locked: true}})
open   := f.NewStyle(&excelize.Style{Protection: &excelize.Protection{Locked: false}})
// apply locked style to every cell in the 9 factual columns;
// apply open style to the 4 editable columns.
```

Enable sheet protection so structure (insert/delete row/col/sheet) is blocked:
```go
f.ProtectSheet("IRAP Scaffold", &excelize.SheetProtectionOptions{
	SelectLockedCells: true, SelectUnlockedCells: true,
	FormatCells: false, InsertRows: false, DeleteRows: false,
	InsertColumns: false, DeleteColumns: false, DeleteSheet: false,
})
```
Add a `validation` list on the `assessor_finding` column:
`Satisfied,Not Satisfied,Partially Satisfied,Not Assessed`.
Add an "Instructions" sheet (fully locked) stating the contract: which cells are editable, the status vocabulary, and the "records the assessor's view, does not assert" line.
Write the `assessor_finding`-values and the explicit `note` footer into workbook `Properties` / a cell so the honesty boundary survives.

**Step 4:** Run — PASS (assert the zip contains `xl/worksheets/sheet1.xml` and the protection element; a locked-style assertion is covered in C3 by re-reading).
**Step 5:** Commit `feat(render): protected xlsx IRAP scaffold`.

### Task C3: Prove protection round-trips

**Objective:** A re-read (using the *same* stdlib parser) shows the factual cells intact and the editable cells authored.

**Files:**
- Modify: `internal/render/irap_xlsx_test.go`

Write a sample workbook with one finding in `evidence`, re-open it, assert `control_id` matches the original and `evidence` contains the authored text. This verifies the write path is parseable structure-coupled the same way the ingest will read it. Commit `test(render): xlsx scaffold round-trips through stdlib parser`.

---

## Part D — Findings ingest (`oscal-cli findings`)

### Task D1: XLSX findings reader (stdlib, structure-coupled)

**Objective:** Read a populated workbook -> `[]ar.Finding`, mirroring `legacyxlsx` (zip + xml, aliases, header locate).

**Files:**
- Create: `internal/findingsxlsx/findingsxlsx.go`
- Test: `internal/findingsxlsx/findingsxlsx_test.go`

**Step 1: failing test** — write a tiny valid XLSX fixture (build with `excelize` in the test, or a committed sample under `data/work/findings-sample.xlsx`), assert extract yields the expected rows with the status value intact.
**Step 2:** Run — FAIL (package absent).
**Step 3: implement** `Extract(data []byte, source string) ([]ar.Finding, error)`:
- parse `xl/sharedStrings.xml` and worksheet XML (reuse the decoders/direct pattern from `legacyxlsx`),
- locate a header row containing at least `control_id` and `assessor_finding`,
- map columns: `implementation` -> Implementation, `evidence` -> Evidence, `assessor_finding` -> AssessorFinding + normalized AssessorStatus, `auditor_notes` -> ignored, optional `component` -> ComponentID,
- require `control_id` non-empty; skip a row missing it (do not fabricate),
- return an error if no header row is found (the workbook is not our scaffold).
**Step 4:** Run — PASS.
**Step 5:** Commit `feat(findingsxlsx): read populated scaffold workbook`.

### Task D2: `findings` verb

**Objective:** `oscal-cli findings --controls FILE --system NAME --input wb.xlsx [--format text|json]` emits the AR document.

**Files:**
- Modify: `cmd/oscal-cli/main.go` (add verb + usage lines)
- Test: `cmd/oscal-cli/cmd_harness_test.go` (subprocess harness)

**Step 1: failing harness test** — run `findings --controls testdata/controls-protected.json --system meridian-core --input <sample.xlsx> --format json` and assert stdout parses to JSON carrying `assessment-results`, and exit 0.
**Step 2:** Run — FAIL (unknown verb).
**Step 3:** implement the verb: read controls for the control->uuid map, read workbook via `findingsxlsx.Extract`, call `ar.Assemble`, print the JSON (or a text summary).
**Step 4:** Run — PASS.
**Step 5:** Commit `feat(cli): findings verb emits assessment-results`.

### Task D3: Do-not-assert + determinism gate

**Objective:** Re-ingesting the same workbook is byte-identical, and the AR always carries the "records, not certification" note.

**Files:**
- Modify: `internal/ar/ar.go` (emit the note unconditionally in metadata + a document-level note)
- Test: `internal/ar/ar_test.go`

Test: ingest a fixture twice, assert the two AR bytes are equal (determinism). Assert the output contains `does not assert` (or `records the assessor`). Commit `feat(ar): determinism and honesty-note gate`.

### Task D4: Wire a check into the gate chain (mirroring the catalog freshness gate)

**Objective:** A test ingests `data/work/findings-sample.xlsx` and asserts the AR JSON is deterministic and control-IDs validate — so a change that breaks ingest fails loudly.

**Files:**
- Create: `tools/check_findings_roundtrip.py` (or a Go test depending on repo convention) — matches how `make check` runs the catalog freshness gate.
- Modify: `Makefile` (`check` invokes it).

Commit `chore: gate the findings round-trip`.

---

## Acceptance criteria (how we prove it works)

1. `oscal-cli matrix --irap --catalog <url> --format xlsx` writes a workbook; factual cells are locked, `implementation`/`evidence`/`assessor_finding` are editable, sheet structure is protected (verified by task C3 re-read).
2. Opening the workbook in LibreOffice/Excel, an auditor can fill the three evidence columns but cannot edit `control_id` or `statement`, insert/delete rows/columns, or remove the sheet.
3. `oscal-cli findings --controls ... --system ... --input <populated>.xlsx` emits a valid `assessment-results` JSON document; control-ids validate; deterministic (same input -> same bytes); carries the "records the assessor's view, does not assert" note.
4. Re-ingesting after the auditor changes only `evidence` changes only that finding's UUID; everything else is byte-identical (diffable long-term record).
5. `make check` is green including the new findings gate; `go vet ./...` clean; the new `internal/ar`, `internal/findingsxlsx` packages have per-package coverage (see existing coverage convention: 100%/≥94% targets).

## Verification commands (run after the final task)

```bash
cd ~/Projects/oscal-cli
go build -o bin/oscal-cli ./cmd/oscal-cli
go vet ./... && go test ./...                 # all packages ok
# write the protected workbook from the live catalog
oscal-cli matrix --irap --catalog ../shield-ai/data/shield-ai-catalog.oscal.json --format xlsx -o /tmp/scaffold.xlsx
# (human step) fill evidence in LibreOffice — not scriptable in CI
oscal-cli findings --controls data/work/meridian-mutual-controls.json \
  --system meridian-core --input /tmp/scaffold.xlsx --format json | head -40
make check                                      # gate chain, incl. findings round-trip
```

## Manual audit-step check (the user-facing proof)

1. `matrix --irap --format xlsx` -> open in LibreOffice.
2. Confirm: editing `control_id` or `title` is blocked; editing `evidence` works; inserting a column is blocked.
3. Fill `evidence` and `assessor_finding` (dropdown), save.
4. `findings ... --input <file>.xlsx` -> valid AR JSON; note present; re-run -> identical bytes.

## Risk register

- **excelize version drift** — pin in `go.mod`; it is the sole new dep and pure Go, so no platform risk.
- **Protection is advisory, not security** — cell-lock keeps honest auditors from breaking the format; it is not DRM. State this in the README/docs so it is not over-sold.
- **Structure-coupled reader** — the ingest reads the scaffold's column layout; a workbook the auditor re-arranges (e.g. a new column between evidence and assessor_finding) will fail loudly with "no header row found", which is the desired fail-closed behaviour (never silently mis-map).
- **Auditor changes a control_id** — blocked by the lock; if a client edits the XML directly to force it, the ingest fails validation (Task A2). Good.
# Wizard Full-OSCAL-Workflow Implementation Plan

> **For Hermes:** Use subagent-driven-development skill to implement this plan task-by-task.

**Goal:** Make the oscal-cli Web UI Wizard manage the entire OSCAL workflow — importing catalogues through to generating reports — for all six personas, with (a) human-readable documents renderable from **every** artefact, and (b) **detailed per-step instructions** (description + inputs + outputs) on every step.

**Architecture:** The Wizard is a single-page vanilla-JS front end (`cmd/oscal-cli/webui/index.html`, embedded via `//go:embed`) over the existing `serve` loopback HTTP API. All pipeline logic stays in `internal/*` (the anti-balloon rule). This plan adds: one new serve route for the missing verb (`POST /summarise`), a structured step-instruction layer in the wizard (description/inputs/outputs/renders), a per-artefact "view as document" affordance, and a CI-style test that keeps instructions honest against the real verb flags.

**Tech Stack:** Go 1.23+ (net/http, embed), vanilla JS (no build step), existing `internal/render/*` + `internal/ingest` + `internal/mapping` packages, `docs/webui/SPEC.md` as the normative spec.

**Source-of-truth seams (verified live this session):**
- `cmd/oscal-cli/serve.go:223-248` — route registration block (`mux.HandleFunc("POST /x", handleX)`)
- `cmd/oscal-cli/serve.go:256` `decodeJSON(w, r, &req)`; `serve.go:271` `reqFormat(w, got, allowed...)`; `serve.go:291` `apiError(w, code, err)`
- `cmd/oscal-cli/serve.go:343` `controlDoc(raw json.RawMessage) ([]oscal.Control, error)`
- `cmd/oscal-cli/main.go:1750` `readCatalog(path string) (oscal.Catalog, error)` → `ingest.CatalogFromBytes`; `main.go:1819` `readControls(path)`
- `cmd/oscal-cli/main.go:727` `cmdSummarise` (CLI impl — the model for the new handler; `formatAllowed("summarise", ..., "text", "json")` at main.go:734)
- `internal/render/shieldai.go:23` `ShieldAISummary(controls []oscal.Control) string`; `ShieldAISummaryJSON` same file
- `cmd/oscal-cli/webui/index.html` — `PERSONAS` (six presets), `VERBS` (25 verbs), `runStep(i)`, `stepBody(s)`, `validateIt(doc)`, `renderWizard()`
- New seam **TO-CREATE**: `catalogDoc(raw json.RawMessage) (oscal.Catalog, error)` in serve.go (mirrors `controlDoc`; unmarshal via `ingest.CatalogFromBytes`)
- `oscal.Catalog` type: `internal/oscal/types.go:6`

**Per-verb `--format` reality (verified, from main.go `formatAllowed` lines):**
summarise text/json · resolve text/json · apply text/json · map text/json/csv/oscal · diff text/json · matrix text(+xlsx for irap) · component-def json/jsonl/text · ssp json/text · findings json/text · rollup text/csv/json · plan json/text · stale text/json · components text/json · assess xlsx/json/text · legacy text/json/controls · trend text/json · remediate text/json · report text/json/md/html/docx/pdf

---

## Phase 1 — `POST /summarise` serve route (prerequisite: G1, H1)

The only verb without a route; the Wizard cannot render the *first* artefact (the catalogue) as a human page until this exists.

### Task 1.1: Add serve route registration + empty handler

**Objective:** register `POST /summarise` so the route exists and returns a proper 400 before logic lands.

**Files:** Modify `cmd/oscal-cli/serve.go` (route block ~:246, after `POST /stale`).

**Step 1: Write failing test** in `cmd/oscal-cli/serve_test.go` (pattern: existing `TestServeProfile`):

```go
func TestServeSummarise(t *testing.T) {
    res := doPOST(t, "/summarise", `{"catalog": {}}`)
    if res.Code != http.StatusBadRequest {
        t.Fatalf("empty catalog: got %d, want 400", res.Code)
    }
}
```
(Run `go test ./cmd/oscal-cli -run TestServeSummarise` → FAIL: route not matched / 404.)

**Step 2: Add the route** in the registration block:
```go
mux.HandleFunc("POST /summarise", handleSummarise)
```
plus a stub at the end of serve.go:
```go
func handleSummarise(w http.ResponseWriter, r *http.Request) {
    var req summariseReq
    if err := decodeJSON(w, r, &req); err != nil {
        apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
        return
    }
    apiError(w, http.StatusBadRequest, errors.New("summarise: catalog or controls required"))
}
```
and the request struct near the other req types:
```go
type summariseReq struct {
    Catalog  json.RawMessage `json:"catalog"`
    Controls json.RawMessage `json:"controls"`
    Format   string          `json:"format"`
}
```

**Step 3:** run test → PASS. Commit: `feat(serve): register POST /summarise route`.

### Task 1.2: Implement the handler (catalog + controls + format)

**Objective:** serve `ShieldAISummary`/`ShieldAISummaryJSON` over HTTP with the same mutually-exclusive catalog|controls contract the CLI has.

**Files:** Modify `cmd/oscal-cli/serve.go`; test in `cmd/oscal-cli/serve_test.go`.

**Step 1: Write failing tests** (RED):
- `POST /summarise` with a minimal valid catalog body `{"catalog": {"metadata": {...}, "groups": [...]}}` → 200, body contains the summary text; `format: json` → 200 valid JSON.
- Both `catalog` AND `controls` present → 400 (mutually exclusive, mirrors `cmdSummarise`'s `require((*catalog != "" || *controls != "") && !both, fs)`).
- `--format bogus` → 400 via `reqFormat`.

**Step 2: Implement** in `handleSummarise` (replace the stub body):

```go
format, ok := reqFormat(w, req.Format, "text", "json")
if !ok { return }

var ctrls []oscal.Control
switch {
case len(req.Catalog) > 0 && len(req.Controls) > 0:
    apiError(w, http.StatusBadRequest, errors.New("provide catalog or controls, not both")); return
case len(req.Catalog) > 0:
    sig, err := catalogDoc(req.Catalog)   // TO-CREATE (Task 1.3)
    if err != nil { apiError(w, http.StatusBadRequest, err); return }
    ctrls = sig.Catalog.Controls
case len(req.Controls) > 0:
    var err error
    ctrls, err = controlDoc(req.Controls)
    if err != nil { apiError(w, http.StatusBadRequest, err); return }
default:
    apiError(w, http.StatusBadRequest, errors.New("summarise: catalog or controls required")); return
}

if format == "json" {
    w.Header().Set("Content-Type", "application/json")
    fmt.Fprint(w, render.ShieldAISummaryJSON(ctrls))
    return
}
w.Header().Set("Content-Type", "text/plain; charset=utf-8")
fmt.Fprint(w, render.ShieldAISummary(ctrls))
```

**Step 3:** run tests → GREEN. Commit: `feat(serve): POST /summarise renders catalogue as human summary`.

### Task 1.3: Create `catalogDoc` helper

**Objective:** the serve-side catalogue loader (mirrors `readCatalog` but from a request body).

**Files:** `cmd/oscal-cli/serve.go`; add one test beside Task 1.2's catalog test.

**Step 1:** test: `catalogDoc([]byte(sample))` returns a catalog with the expected title; malformed JSON → error.
**Step 2:** implement:
```go
func catalogDoc(raw json.RawMessage) (oscal.Catalog, error) {
    if len(raw) == 0 { return oscal.Catalog{}, errors.New("catalog document is empty") }
    return ingest.CatalogFromBytes(raw)
}
```
(import `internal/ingest` if not already imported in serve.go — check first.)

**Step 3:** GREEN. Commit: `feat(serve): catalogDoc helper for POST /summarise`.

---

## Phase 2 — Step-instruction layer (W1-W4, H2, H3)

Add structured instruction metadata (description, inputs, outputs, renders) to every step, sourced from a shared step library (not hand-duplicated across personas).

### Task 2.1: Define the step library in the wizard

**Objective:** introduce a `STEP_LIBRARY` in `cmd/oscal-cli/webui/index.html`: one canonical entry per unique step (~18), each with `{ desc, inputs:[{artefact,format,note}], outputs:[{artefact,format}], renders:[{verb,format,label}] }`; persona presets reference library ids via a new `lib` field instead of carrying inline step text.

**Files:** `cmd/oscal-cli/webui/index.html`.

**Step 1:** add `STEP_LIBRARY` object above `PERSONAS` with entries for: fetch, apply, profile, resolve, map, validate, ssp, plan, assess, matrix/irap, findings, findings-poam, rollup, trend, stale, report, publish, diff, legacy, components, component-def, remediate, overdue (23 unique steps).
**Step 2:** refactor `PERSONAS` steps to `{lib:"fetch", cmd:"…", gate:"full", fields:[…]}` where `desc/inputs/outputs/renders` resolve from the library at render time (`renderStep`) — preserving every existing `cmd`, `fields`, `gate`, `ep` value verbatim. This is a pure refactor: **no user-visible behavior change before Task 2.2.**
**Step 3:** run the existing serve tests + manual smoke (`./bin/oscal-cli serve` → wizard renders) → no regression. Commit: `feat(webui): add STEP_LIBRARY, personas reference by id`.

### Task 2.2: Render the instruction card

**Objective:** every step shows description + inputs + outputs + renders above the form (the W1-W4 deliverables).

**Files:** `cmd/oscal-cli/webui/index.html` (`goStep(i)` / a new `instructionsHTML(s)`).

**Step 1:** in `goStep`, inject above the form:
```js
function instructionsHTML(s){
  const lib = STEP_LIBRARY[s.lib] || {};
  let html = `<div class="instr"><p>${lib.desc||''}</p>`;
  if(lib.inputs && lib.inputs.length){ html += `<h4>Inputs</h4><ul>`+lib.inputs.map(i=>`<li><b>${i.artefact}</b> (${i.format}) — ${i.note}</li>`).join('')+`</ul>`; }
  if(lib.outputs && lib.outputs.length){ html += `<h4>Output</h4><ul>`+lib.outputs.map(o=>`<li><b>${o.artefact}</b> (${o.format})</li>`).join('')+`</ul>`; }
  if(lib.renders && lib.renders.length){ html += `<h4>View as document</h4><ul>`+lib.renders.map(r=>`<li>${r.label} — <button onclick="renderArtefact('${r.verb}','${r.format}',...)" ...`/* filled in Task 3.x */)+`</ul>`; }
  return html+`</div>`;
}
```
(The renders buttons are wired in Phase 3; render the text list now, buttons come later.)

**Step 2:** smoke-test each persona in the browser; verify the instruction card appears on every step. Commit: `feat(webui): per-step instruction card (desc/inputs/outputs)`.

### Task 2.3: Instruction-honesty gate (H2)

**Objective:** a test that fails CI if any step's `fields` keys are not real flags of the named verb, so instructions cannot rot against `--help`.

**Files:** Create `cmd/oscal-cli/step_library_test.go`; possibly a `STEP_LIBRARY` extractor helper in serve.go to read the embed.

**Step 1 (RED):** test reads embedded `webui/index.html`, regex-extracts `{lib:"X", … fields:[{k:"…"}]}` pairs, and for each lib entry parses the real verb's flag names by invoking `cmdSummary`-style flag construction (use the same `flag.NewFlagSet(verb…` paths referenced in main.go — simplest is a helper `verbFlagNames(verb string) map[string]bool` that re-creates the FlagSet for each verb by calling the existing `cmd*` flag setup; if that's not separable, fall back to a **hand-maintained allowlist of flag names per verb** copied from `main.go` with a comment "keep in sync" and assert `k ∈ allowlist`). Assert every `k` is a real flag; fail on unknown keys.
**Step 2:** implement the extractor + allowlist; GREEN. Commit: `test: step instruction field keys must be real verb flags`.

---

## Phase 3 — Render-every-artefact affordance (G1-G11, H4)

Wire the "View as document" buttons: per artefact, call the existing serve route that can render it human-readably, using each verb's real `--format` set (verified above).

### Task 3.1: Artefact→render route map

**Objective:** a `RENDER_MAP` in index.html mapping every artefact to its human render(s):

| Artefact | Render verb → format | Handler status |
|---|---|---|
| Catalogue | `summarise → text` | **NEW (Phase 1)** |
| Profile | `summarise → text` (via catalog) | Phase 1 |
| Resolved list | `matrix → csv` | existing `/matrix` |
| Mapping doc | `map → csv` / `map → text` | existing `/map` |
| SSP | `ssp → text` | existing `/ssp` |
| Assessment plan | `plan → text` | existing `/plan` |
| Assessor workbook | `assess → json` overview or xlsx download | existing `/assess` |
| Assessment results | `report → md/html/docx/pdf` via brand | existing `/report` (rendered formats) |
| POA&M | `findings --poam → text` | existing `/findings` |
| Rollup / trend / stale views | `rollup→text·csv` / `trend→text` / `stale→text` | existing |

**Files:** `cmd/oscal-cli/webui/index.html` — add `RENDER_MAP` object; no backend change (all routes exist except `/summarise`).

**Step 1:** add `RENDER_MAP` (artefact → [{verb, ep, format, contentHint}]).
**Step 2:** commit: `feat(webui): artefact render map`.

### Task 3.2: `renderArtefact()` — the universal "view as document" action

**Objective:** one function that renders any artefact via its mapped route, with `--doctor`-style pre-flight for docx/pdf, mirroring the wizard's `validateIt` pattern.

**Files:** `cmd/oscal-cli/webui/index.html`.

**Step 1:** implement:
```js
async function renderArtefact(verb, format, doc){
  // doc = the artefact JSON from the current step's output field (or last produced body)
  if(format==="docx"||format==="pdf"){
    const docres = await fetch("/report", {method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({ar:doc, format, brand:"standard"})});
    // 400 with doctor pre-flight → show warning inline (H4)
  }
  // text/csv/json → postJSON → show in a side panel or download (xlsx)
}
```
**Step 2:** wire buttons from Task 2.2's `renders` list to call `renderArtefact` with the step's declared output artefact; for `report` formats, reuse the existing branded-report path and its pre-flight warning pattern (see §6.2 of SPEC).
**Step 3:** browser smoke-test: produce a catalogue → "View as document" → summary renders; produce AR → report renders md. Commit: `feat(webui): render-every-artefact affordance`.

### Task 3.3: Pre-flight for docx/pdf (H4)

**Objective:** the render affordance warns (not fails) when pandoc/libreoffice are missing.

**Files:** `cmd/oscal-cli/webui/index.html` (`renderArtefact` docx/pdf branch) + reuse existing `--doctor` logic: add `doctor` field to `/report` body; on non-200 with a doctor-class error, show `<div class="warn">` instead of a silent failure. Commit: `feat(webui): render pre-flight warnings (doctor)`.

---

## Phase 4 — Production gate triples & reports (G8, C3)

The one artefact family with a dedicated branded pipeline — verify the wizard's report step covers the full render chain (`report` json → md → html → docx → pdf) and that the gate-shield (dry-run → confirm) still holds when reached *through* the instruction card. This is primarily a test-completion phase: add missing serve_ tests for `/report` rendered formats if not already present (Task references `TestServeReportRendered` as existing — verify and extend with a `format:pdf` doctor-missing case that degrades with a warning, not a 500).

**Files:** `cmd/oscal-cli/serve_test.go`. Commit: `test: report rendered formats + doctor degradation`.

---

## Phase 5 — Documentation & spec alignment

### Task 5.1: Update `docs/webui/SPEC.md`

**Objective:** record the two new capabilities (per-step instructions with inputs/outputs; render-every-artefact affordance; `POST /summarise` route) in the normative spec chapters (sections 1–6), and update the backend-mapping table (add `summarise` row). Append a short "v2 additions" note with the user-story set (W1-W4, G1-G11, H1-H4).

**Files:** `docs/webui/SPEC.md`. Commit: `docs(webui): spec v2 additions (step instructions, render-every-artefact, POST /summarise)`.

### Task 5.2: Update `docs/guide/01-using-it.md`

**Objective:** document the wizard's new instruction layer + render affordance in the tour (one short section). Commit: `docs(guide): wizard instruction + render affordance`.

---

## Verification checklist (run before final merge)

```bash
export PATH=/usr/local/go/bin:$PATH
go test ./...          # expect: all packages pass (31 packages + new tests)
go vet ./...           # clean
./bin/oscal-cli serve --addr 127.0.0.1:16347
curl -s -X POST 127.0.0.1:16347/summarise -H 'Content-Type: application/json' -d '{"catalog": <any grouped catalog JSON>}' | head   # text summary
curl -s .../summarise ... -d '{"catalog": …, "controls": []}'   # 400 both-present
# browser: each persona → each step shows Instruction card; "View as document" on a catalogue renders summarise text; AR → report md
git push origin HEAD && merge (main=origin YES)
```

**Definition of done:** all 47 stories trace to implemented behaviour; Wizard runs the full workflow import→report for all six personas; every artefact has a human-readable render; every step shows description+inputs+outputs; CI enforces instruction-vs-flag honesty; SPEC records the v2 additions.

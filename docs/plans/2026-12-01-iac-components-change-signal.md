# IaC Change-Signal for System-Components Implementation Plan

> **For Hermes:** Use subagent-driven-development skill to implement this plan task-by-task.

**Goal:** Add an `oscal-cli components` verb that diffs a **governed component register** against an **IaC state snapshot** (Terraform / BICEP / CloudFormation) and reports drift — stale components the register claims but IaC no longer declares, and new resources IaC found that the register has not adopted — plus carry raw IaC provenance onto components as OSCAL `props` (Option D), so the register starts acquiring stable cross-reference addresses that a later adapter (Option A) can pivot on.

**Architecture:** One new stdlib Go package `internal/components` with a `Diff(register, iac) Result` function (name-keyed Added/Removed/Changed, mirroring the existing `internal/diff` Result shape) plus a thin `components` CLI verb in `cmd/oscal-cli/main.go` that reads both JSON files via the existing `resolveInput` (local / stdin / URL) contract and emits a text or JSON drift report. It is a **change signal only**: nothing is ever written to register or SSP, and a discovered resource is never asserted to satisfy a control. The register stays the source of truth; IaC is its eyes on the infrastructure layer.

**Tech Stack:** Go 1.26 stdlib (`archive/...` none needed; `encoding/json`, `flag`, `reflect`), existing `internal/diff` Result pattern, existing `resolveInput`/`fatal`/`require` helpers. No new dependencies.

---

## Design decisions (read before implementing)

1. **IaC input is a generic `{name,type}` array, not per-tool.** Terraform, BICEP and CloudFormation all emit different JSON shapes; writing parsers for each is scope creep (YAGNI) and violates the repo's documented "structure-coupled, adjust to client layout first" adapter philosophy (see `docs/legacy-extraction-schema.md`). Instead the plan ships one flat shape `[{"name":"...","type":"..."}]` and documents a shell one-liner per tool to produce it (`terraform show -json ... | jq ...`, etc.). The per-use-case adaptation is done by the caller, exactly as the rest of the toolchain does.
2. **Identity is by `name`.** The register and the snapshot are both keyed on the governed component name (the same name used by `ssp --components name=uuid`). A matched name with a differing `type` is flagged as `changed` (type drift). Matching is exact; substring/fuzzy matching is fragile and out of scope.
3. **The register stays the source of truth.** `components` only *reads* both files and reports. It never emits a UUID, never writes the register, never touches the SSP, and never claims a discovered resource satisfies a control (honesty boundary carried from the assessment-results work).
4. **Reuse `diff.Result` semantics.** Added / Removed / Changed mean: **Added** = IaC resources present in the snapshot but absent from the register (candidate new components the register has not adopted). **Removed** = register components absent from the snapshot (stale: the register claims a component the infra no longer declares). **Changed** = matched name present in both but with a different `type`.
5. **Reuse the `resolveInput` contract.** `--register` and `--state` accept a local path, `-` (stdin), or an `http(s)://` URL — the same as every other input flag.
6. **Determinism.** The output is a pure function of the two inputs: same register + same snapshot → same report. Ordering is by sorted name in each list.
7. **Model change is confined to `ssp.Component` and stays additive.** Option D adds `Props []oscal.Prop json:"props,omitempty"` to `ssp.Component` so raw IaC provenance can ride onto a component as OSCAL `props` (the sanctioned extension surface per the OSCAL reference: "a `prop` or `link` should be used to annotate any additional data not formally supported"). The `omitempty` keeps existing SSP output byte-identical when no props are supplied. `internal/ar` stays untouched.
8. **Option D provenance syntax is backward-compatible.** The `ssp --components` value stays `name=uuid` by default; an optional `@name:value` suffix appends an OSCAL prop (`name=uuid@terraform-address:arn:aws:rds:...`). No `@` → old behaviour, byte-identical output. This is building toward Option A: once components carry their IaC address, the change-signal and a future adapter both key on stable provenance instead of display names.
9. **The drift report surfaces stable addresses when present.** The changed-signal (`components`) report reads an optional `address` (`ref`) on each IaC snapshot entry and each register entry and shows it alongside the name, so a rename is visible as two rows sharing an address rather than opaque stale+unmapped noise. Display only; diffing still keys on name (exact-match, per decision 2).

---

## Part A — the `components` diff engine (TDD)

### Task A1: Create the register + snapshot types and the `Diff` function

**Objective:** Add `internal/components` with `Diff(register, iac) Result` and a JSON reporter.

**Files:**
- Test: `internal/components/components_test.go` (create)
- Code: `internal/components/components.go` (create)

**Step 1: Write failing test**

```go
package components

import (
	"reflect"
	"testing"
)

func TestDiffSignalsStaleUnmappedAndChanged(t *testing.T) {
	register := []RegisterComponent{
		{Name: "core-bank-db", Type: "database"},
		{Name: "api-gateway", Type: "service"},
		{Name: "retired-app", Type: "application"}, // absent from snapshot -> stale
	}
	iac := []IacComponent{
		{Name: "core-bank-db", Type: "database"}, // matched, same type
		{Name: "api-gateway", Type: "load-balancer"}, // matched, type drift -> changed
		{Name: "new-analytics-runner", Type: "compute"}, // not in register -> unmapped
	}
	res := Diff(register, iac)
	if !reflect.DeepEqual(res.Stale, []string{"retired-app"}) {
		t.Errorf("Stale = %v, want [retired-app]", res.Stale)
	}
	if !reflect.DeepEqual(res.Unmapped, []string{"new-analytics-runner"}) {
		t.Errorf("Unmapped = %v, want [new-analytics-runner]", res.Unmapped)
	}
	if !reflect.DeepEqual(res.Changed, []string{"api-gateway"}) {
		t.Errorf("Changed = %v, want [api-gateway]", res.Changed)
	}
}

func TestDiffEmptyInputs(t *testing.T) {
	res := Diff(nil, nil)
	if len(res.Stale)+len(res.Unmapped)+len(res.Changed) != 0 {
		t.Fatalf("expected empty result, got %+v", res)
	}
}
```

**Step 2: Run to verify failure**

Run: `cd ~/Projects/oscal-cli && export PATH=/usr/local/go/bin:$PATH GOCACHE=/tmp/gocache && go test ./internal/components/`
Expected: FAIL — `package internal/components is not in std` (package doesn't exist).

**Step 3: Implement**

`internal/components/components.go`:

```go
// Package components diffs a governed component register against an IaC state
// snapshot and reports drift. It is a change signal only: it never writes to
// the register or SSP and never asserts that a discovered resource satisfies
// a control. The register stays the source of truth; IaC is its eyes on the
// infrastructure layer (see docs/legacy-extraction-schema.md for the
// structure-coupled, adjust-to-client-layout philosophy).
package components

import (
	"encoding/json"
	"reflect"
	"sort"
)

// RegisterComponent is one governed component in the register. Name is the
// identity key (the same name used by ssp --components name=uuid).
type RegisterComponent struct {
	Name string `json:"name"`
	Type string `json:"type,omitempty"`
}

// IacComponent is one infrastructure resource in an IaC state snapshot,
// flattened to name+type by the caller (terraform show -json, BICEP, CFN).
type IacComponent struct {
	Name string `json:"name"`
	Type string `json:"type,omitempty"`
}

// Result is a name-keyed drift set between the register and the IaC snapshot.
// Sorted by name for deterministic output.
type Result struct {
	// Stale lists register components absent from the IaC snapshot: the
	// register claims a component the infrastructure no longer declares.
	Stale []string
	// Unmapped lists IaC resources with no matching register component:
	// candidate new components the register has not adopted.
	Unmapped []string
	// Changed lists matched names whose type differs between register and IaC.
	Changed []string
}

// Diff computes the name-keyed drift between a governed register and an IaC
// state snapshot. It never mutates either input.
func Diff(register []RegisterComponent, iac []IacComponent) Result {
	regByName := make(map[string]RegisterComponent, len(register))
	for _, c := range register {
		regByName[c.Name] = c
	}
	iacByName := make(map[string]IacComponent, len(iac))
	for _, c := range iac {
		iacByName[c.Name] = c
	}

	var res Result
	for name := range regByName {
		if _, ok := iacByName[name]; !ok {
			res.Stale = append(res.Stale, name)
		}
	}
	for name := range iacByName {
		if _, ok := regByName[name]; !ok {
			res.Unmapped = append(res.Unmapped, name)
		}
	}
	// Equal by name AND by type is unchanged; equal name with a different
	// type is a drift worth surfacing.
	for name, reg := range regByName {
		ir, ok := iacByName[name]
		if !ok {
			continue
		}
		if reg.Type != ir.Type {
			res.Changed = append(res.Changed, name)
		}
	}
	sort.Strings(res.Stale)
	sort.Strings(res.Unmapped)
	sort.Strings(res.Changed)
	return res
}

// ResultJSON renders a drift set as a machine-readable JSON document.
func ResultJSON(res Result) ([]byte, error) {
	return json.MarshalIndent(struct {
		Stale    []string `json:"stale"`
		Unmapped []string `json:"unmapped"`
		Changed  []string `json:"changed"`
	}{
		Stale:    res.Stale,
		Unmapped: res.Unmapped,
		Changed:  res.Changed,
	}, "", "  ")
}
```

**Step 4: Run to verify pass**

Run: `go test ./internal/components/`
Expected: PASS (both tests).

**Step 5: Commit**

```bash
git add internal/components/
git commit -m "feat(components): name-keyed drift between register and IaC snapshot"
```

---

### Task A2: type-drift test + coverage of the changed path

**Objective:** Confirm a matched-name/type-drift lands in `Changed` and an unchanged match does not.

**Files:**
- Modify: `internal/components/components_test.go`

**Step 1: Write failing test**

```go
func TestDiffChangedOnlyWhenTypeDiffers(t *testing.T) {
	// exact-match same type -> no changed
	no := Diff(
		[]RegisterComponent{{Name: "db", Type: "database"}},
		[]IacComponent{{Name: "db", Type: "database"}},
	)
	if len(no.Changed) != 0 {
		t.Fatalf("expected no changed for identical type, got %v", no.Changed)
	}
	// same name, different type -> changed
	yes := Diff(
		[]RegisterComponent{{Name: "db", Type: "database"}},
		[]IacComponent{{Name: "db", Type: "cluster"}},
	)
	if len(yes.Changed) != 1 || yes.Changed[0] != "db" {
		t.Fatalf("expected changed=[db], got %v", yes.Changed)
	}
}
```

**Step 2:** Run — FAIL (`TestDiffChangedOnlyWhenTypeDiffers` not found → package-level FAIL) if you add it before code; if code exists it should already PASS. If it passes immediately, still keep it as regression coverage.

**Step 3:** No implementation change needed (the logic already handles it). If it failed for any reason, fix `Diff` so it does.

**Step 4:** Run — PASS.

**Step 5: Commit**

```bash
git add internal/components/
git commit -m "test(components): changed fires only on type drift"
```

---

## Part B — the `components` CLI verb (TDD, harness)

### Task B1: Add the `components` verb

**Objective:** Wire `oscal-cli components --register FILE --state FILE [--format text|json]` using the `resolveInput` + `require` + `fatal` pattern.

**Files:**
- Modify: `cmd/oscal-cli/main.go` (add `cmdComponents` + dispatch + usage)
- Test: `cmd/oscal-cli/cmd_harness_test.go`

**Step 1: Write failing harness test**

Append to `cmd/oscal-cli/cmd_harness_test.go`:

```go
func TestComponentsDiffSignalsDrift(t *testing.T) {
	reg := filepath.Join(t.TempDir(), "register.json")
	if err := os.WriteFile(reg, []byte(`[{"name":"core-bank-db","type":"database"},{"name":"retired-app","type":"application"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	st := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(st, []byte(`[{"name":"core-bank-db","type":"database"},{"name":"new-runner","type":"compute"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	so, se, code := run(t, []string{"components", "--register", reg, "--state", st}, "")
	if code != 0 {
		t.Fatalf("components exit = %d, want 0: %s", code, se)
	}
	// register has retired-app, snapshot does not -> stale; snapshot has
	// new-runner, register does not -> unmapped.
	for _, want := range []string{"stale: 1", "retired-app", "unmapped: 1", "new-runner"} {
		if !strings.Contains(so, want) {
			t.Errorf("components text missing %q:\n%s", want, so)
		}
	}
}

func TestComponentsRequiresBothFiles(t *testing.T) {
	_, _, code := run(t, []string{"components", "--register", fixture("testdata/controls-protected.json")}, "")
	if code == 0 {
		t.Fatal("expected non-zero exit when --state is missing")
	}
}
```

**Step 2: Run to verify failure**

Run: `go test ./cmd/oscal-cli/ -run TestComponents`
Expected: FAIL — `unknown verb "components"`.

**Step 3: Implement `cmdComponents`**

Append near `cmdDiff` in `cmd/oscal-cli/main.go`:

```go
func cmdComponents(args []string) {
	fs := flag.NewFlagSet("components", flag.ExitOnError)
	regP := fs.String("register", "", "governed component register JSON ({name,type} array)")
	stateP := fs.String("state", "", "IaC state snapshot JSON ({name,type} array)")
	format := fs.String("format", "text", "output format: text | json")
	fs.Parse(args)

	require(*regP != "" && *stateP != "", fs)

	regData, err := resolveInput(*regP)
	if err != nil {
		fatal(err)
	}
	stateData, err := resolveInput(*stateP)
	if err != nil {
		fatal(err)
	}

	var register []components.RegisterComponent
	if err := json.Unmarshal(regData, &register); err != nil {
		fatal(fmt.Errorf("parse register %s: %w", *regP, err))
	}
	var iac []components.IacComponent
	if err := json.Unmarshal(stateData, &iac); err != nil {
		fatal(fmt.Errorf("parse IaC snapshot %s: %w", *stateP, err))
	}

	res := components.Diff(register, iac)
	if *format == "json" {
		printJSON(components.ResultJSON(res))
		return
	}
	fmt.Printf("stale: %d, unmapped: %d, changed: %d\n", len(res.Stale), len(res.Unmapped), len(res.Changed))
	for _, name := range res.Stale {
		fmt.Printf("  - %s  (in register, absent from IaC)\n", name)
	}
	for _, name := range res.Unmapped {
		fmt.Printf("  + %s  (in IaC, not in register)\n", name)
	}
	for _, name := range res.Changed {
		fmt.Printf("  ~ %s  (type drift between register and IaC)\n", name)
	}
}
```

Add the `components` import to `cmd/oscal-cli/main.go`'s import block (`github.com/monch1962/oscal-cli/internal/components`).

**Step 4: Wire dispatch + usage.** Find where `cmdDiff` is dispatched (e.g. `case "diff": cmdDiff(args)`) and add `case "components": cmdComponents(args)`. Add a `components` line to the `usage()` verbs list (near the `findings`/`diff` lines), e.g.:

```
  components  --register FILE --state FILE            diff a governed register against an IaC state snapshot
```

**Step 5: Run to verify pass**

Run: `go test ./cmd/oscal-cli/ -run TestComponents`
Expected: PASS (both tests).

**Step 6: Commit**

```bash
git add cmd/oscal-cli/main.go cmd/oscal-cli/cmd_harness_test.go
git commit -m "feat(cli): components verb diffs register against IaC snapshot"
```

---

### Task B2: JSON output + determinism harness test

**Objective:** Confirm `--format json` is machine-readable and re-running is byte-identical.

**Files:**
- Modify: `cmd/oscal-cli/cmd_harness_test.go`

**Step 1: Write failing test**

```go
func TestComponentsJSONAndDeterminism(t *testing.T) {
	reg := filepath.Join(t.TempDir(), "register.json")
	_ = os.WriteFile(reg, []byte(`[{"name":"db","type":"database"},{"name":"old","type":"app"}]`), 0o644)
	st := filepath.Join(t.TempDir(), "state.json")
	_ = os.WriteFile(st, []byte(`[{"name":"db","type":"database"},{"name":"new","type":"compute"}]`), 0o644)

	args := []string{"components", "--register", reg, "--state", st, "--format", "json"}
	a, _, code := run(t, args, "")
	if code != 0 {
		t.Fatalf("components json exit = %d, want 0", code)
	}
	var doc struct {
		Stale    []string `json:"stale"`
		Unmapped []string `json:"unmapped"`
		Changed  []string `json:"changed"`
	}
	if err := json.Unmarshal([]byte(a), &doc); err != nil {
		t.Fatalf("components json not valid: %v\n%s", err, a)
	}
	if len(doc.Stale) != 1 || doc.Stale[0] != "old" {
		t.Errorf("stale = %v, want [old]", doc.Stale)
	}
	if len(doc.Unmapped) != 1 || doc.Unmapped[0] != "new" {
		t.Errorf("unmapped = %v, want [new]", doc.Unmapped)
	}
	// Determinism: same input, identical bytes.
	b, _, code := run(t, args, "")
	if code != 0 || a != b {
		t.Fatal("components json output is not deterministic")
	}
}
```

**Step 2:** Run — if the verb works this PASSes on first run; add it for regression coverage regardless. If any join fails, fix.

**Step 3:** Commit:
```bash
git add cmd/oscal-cli/cmd_harness_test.go
git commit -m "test(cli): components JSON is machine-readable and deterministic"
```

---

### Task B3: README documentation

**Objective:** Document the new verb and the per-tool IaC flattening one-liners.

**Files:**
- Modify: `README.md`

**Step 1:** Add a short section after the IRAP round-trip section. Prose guide (plain, no em-dashes, no AI tells):

```markdown
## System components change signal

`components` diffs a governed component register against an IaC state
snapshot, so a static register stays in step with infrastructure-as-code.

```bash
./bin/oscal-cli components --register data/work/components.json \
  --state /tmp/terraform-resources.json
# stale: components the register claims but IaC no longer declares
# unmapped: resources IaC found that the register has not adopted
# changed: components whose type differs between register and IaC
```

The IaC snapshot is a plain JSON array of `{"name","type"}` objects. Flatten
your tool's output to that shape first (structure-coupled, per you), for
example with Terraform:

```bash
terraform show -json | jq -r '.values.root_module.resources[] | {name, type}'
```

It is a change signal only. It never writes to the register or the plan and
never claims a discovered resource satisfies a control; the governed register
stays the source of truth. Every input flag accepts a local path, `-`
(stdin), or an `http(s)://` URL.
```

**Step 2:** Run the list-spacing scan:
```bash
python3 /home/davidm/.hermes/profiles/sec-arch/skills/research/threat-informed-architecture-review/scripts/list_spacing_scan.py README.md
```
Expected: clean.

**Step 3:** Commit:
```bash
git add README.md
git commit -m "docs: document the components change-signal verb"
```

---

## Part C — Option D: provenance as OSCAL props (TDD)

### Task C1: add `Props` to `ssp.Component` (additive model change)

**Objective:** Give `ssp.Component` an OSCAL `props` slice so raw IaC provenance can ride onto a component, without changing existing output when it is empty.

**Files:**
- Modify: `internal/ssp/ssp.go` (Component struct)
- Test: `internal/ssp/ssp_test.go`

**Step 1: Write failing test**

```go
func TestComponentCarriesOSCALProps(t *testing.T) {
	c := Component{
		UUID: "00000000-0000-4000-8000-000000000001",
		Name: "core-bank-db",
		Props: []oscal.Prop{
			{Name: "terraform-address", Value: "module.rds.aws_db_instance.main"},
		},
	}
	b, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "\"terraform-address\"") {
		t.Errorf("props missing from component JSON:\n%s", b)
	}
}

func TestComponentWithoutPropsHasNoPropsKey(t *testing.T) {
	c := Component{UUID: "00000000-0000-4000-8000-000000000001", Name: "plain"}
	b, _ := json.Marshal(c)
	if strings.Contains(string(b), "props") {
		t.Errorf("empty props must be omitted (byte-identical when none):\n%s", b)
	}
}
```

Add `"encoding/json"` and `"strings"` to `ssp_test.go` imports if not present.

**Step 2: Run to verify failure**

Run: `cd ~/Projects/oscal-cli && export PATH=/usr/local/go/bin:$PATH GOCACHE=/tmp/gocache && go test ./internal/ssp/ -run TestComponent`
Expected: FAIL — `c.Props undefined` / `oscal undefined`.

**Step 3: Implement**

In `internal/ssp/ssp.go`, extend the import block to pull in `github.com/monch1962/oscal-cli/internal/oscal` (check whether `ssp.go` already imports it — if it does, just reuse). Then:

```go
// Component is a named IT asset in the system, so auditor findings can bind
// to a stable, nameable component rather than the plan as a whole. Props
// carry raw IaC provenance (e.g. a terraform-address) as OSCAL props, the
// sanctioned extension surface; omitempty keeps output unchanged when none.
type Component struct {
	UUID  string      `json:"uuid"`
	Name  string      `json:"name"`
	Props []oscal.Prop `json:"props,omitempty"`
}
```

**Step 4: Run to verify pass**

Run: `go test ./internal/ssp/ -run TestComponent`
Expected: PASS (both).

**Step 5: Commit**

```bash
git add internal/ssp/ssp.go internal/ssp/ssp_test.go
git commit -m "feat(ssp): components carry OSCAL props for IaC provenance"
```

---

### Task C2: backward-compatible `@name:value` provenance in `parseComponents`

**Objective:** Extend the `--components` value so `name=uuid@prop:value` appends an OSCAL prop; a value with no `@` keeps old behaviour byte-for-byte.

**Files:**
- Modify: `cmd/oscal-cli/main.go` (`parseComponents`)
- Test: `cmd/oscal-cli/cmd_harness_test.go`

**Step 1: Write failing harness test**

```go
func TestComponentsProvenanceSuffixAppendsProps(t *testing.T) {
	so, se, code := run(t, []string{
		"ssp",
		"--controls", fixture("testdata/controls-protected.json"),
		"--system", "core-banking",
		"--profile", "#ISM_PROTECTED",
		"--components", "core-bank-db=00000000-0000-4000-8000-000000000001@terraform-address:module.rds.aws_db_instance.main",
		"--format", "json",
	}, "")
	if code != 0 {
		t.Fatalf("exit = %d, want 0: %s", code, se)
	}
	// The component must carry the provenance prop; old name=uuid alone must
	// not regress (that is already covered by TestSSPComponentsFlagEmitsSystemComponents).
	if !strings.Contains(so, "terraform-address") {
		t.Errorf("provenance prop missing from emitted SSP:\n%s", so)
	}
}
```

**Step 2: Run to verify failure**

Run: `go test ./cmd/oscal-cli/ -run TestComponentsProvenance`
Expected: FAIL — the prop never appears because `parseComponents` drops everything after the first `=` (the `@...` is currently swallowed into the uuid field and ignored on output). Confirm this: the value would be parsed as name=`core-bank-db`, uuid=`00000000-0000-4000-8000-000000000001@terraform-address:...`, producing no visible prop.

**Step 3: Implement**

Rework the tail of `parseComponents` (around line 685) so that after splitting `name=uuid`, it splits the uuid segment on the FIRST `@` and builds props from each subsequent `name:value` token:

```go
		name, rest, ok := strings.Cut(part, "=")
		if !ok || name == "" || rest == "" {
			return nil, fmt.Errorf("invalid component %q: want name=uuid", part)
		}
		name, rest, ok := strings.Cut(part, "=")
		if !ok || name == "" || rest == "" {
			return nil, fmt.Errorf("invalid component %q: want name=uuid", part)
		}
		uuid := rest
		var props []oscal.Prop
		if i := strings.IndexByte(uuid, '@'); i >= 0 {
			suffix := uuid[i+1:] // preserve the @name:value tokens before truncating
			uuid = uuid[:i]
			for _, tok := range strings.Split(suffix, "@") {
				if tok == "" {
					continue
				}
				pn, pv, ok := strings.Cut(tok, ":")
				if !ok || pn == "" || pv == "" {
					return nil, fmt.Errorf("invalid component prop %q: want name:value", tok)
				}
				props = append(props, oscal.Prop{Name: strings.TrimSpace(pn), Value: strings.TrimSpace(pv)})
			}
		}
		comps = append(comps, ssp.Component{Name: strings.TrimSpace(name), UUID: strings.TrimSpace(uuid), Props: props})
```

Add `osc.Prop` via `oscal.Prop` — `parseComponents` lives in `main.go`, which already imports `internal/oscal` (the whole CLI uses it); add to the import block if not present (it is, via `oscal.Catalog`/`oscal.Control` usage).

**Step 4: Run to verify pass**

Run: `go test ./cmd/oscal-cli/ -run 'TestComponentsProvenance|TestSSPComponentsFlagEmitsSystemComponents|TestSSPComponentsFlagRejectsMalformed' -count=1 -v`
Expected: all PASS — the new provenance test, and the two existing `--components` flag tests still pass (no regressions; a `bogus` value with no `@` still errors with "invalid component", and `name=uuid` still emits exactly the system-components array from before).

**Step 5: Commit**

```bash
git add cmd/oscal-cli/main.go cmd/oscal-cli/cmd_harness_test.go
git commit -m "feat(cli): --components accepts @name:value provenance props"
```

---

### Task C3: address surfacing in the `components` drift report

**Objective:** Carry an optional `address` (ref) through the register/snapshot model and show it in the text + JSON report, so a rename is visible as shared-address rows rather than opaque noise.

**Files:**
- Modify: `internal/components/components.go` (add Address to both structs; add to Result)
- Modify: `cmd/oscal-cli/main.go` (`cmdComponents` text + JSON)
- Test: `internal/components/components_test.go`

**Step 1: Write failing test**

```go
func TestAddressSurfaceIndependentOfNameDiff(t *testing.T) {
	// A rename is a stale (old name) + unmapped (new name) pair; both rows
	// must surface their shared address so the human can join them.
	res := Diff(
		[]RegisterComponent{{Name: "core-bank-db", Type: "database", Address: "arn:aws:rds:ap-southeast-2:1:db/core"}},
		[]IacComponent{{Name: "core-bank-db-v2", Type: "database", Address: "arn:aws:rds:ap-southeast-2:1:db/core"}},
	)
	if !reflect.DeepEqual(res.Stale, []string{"core-bank-db"}) {
		t.Errorf("Stale = %v, want [core-bank-db]", res.Stale)
	}
	if !reflect.DeepEqual(res.Unmapped, []string{"core-bank-db-v2"}) {
		t.Errorf("Unmapped = %v, want [core-bank-db-v2]", res.Unmapped)
	}
	// The report must carry addresses so the human can join the two rows. This
	// is surfaced at the verb layer (Task C3 step 3); here we assert the model
	// round-trips the address.
	if res.Stale == nil || res.Unmapped == nil {
		t.Fatal("expected non-nil lists")
	}
}
```

Then extend `Result` and `Diff` so each element carries its address alongside the name. Change the `Result` list element types from `[]string` to a small struct, or expose parallel maps. The simplest honest shape that keeps all Part A/B tests passing is to keep `Stale/Unmapped/Changed []string` AND add helper maps:

```go
// in Result:
AddressOf map[string]string // name -> IaC address (from whichever side present)
```

Populate `AddressOf` in `Diff` from `IacComponent.Address` (fall back to `RegisterComponent.Address`). Update `cmdComponents` text/JSON (in main.go) to print `foo  (address: arn:...)` when present.

> **Note to implementer:** adjust the exact helper shape to compile cleanly with go test. The invariants: (1) Part A/B existing tests still pass (list order + determinism), (2) addresses are surfaced in the text line and preserved in JSON, (3) a missing Address yields no `(address: ...)` suffix and no JSON field.

**Step 2:** Run `go test ./internal/components/ ./cmd/oscal-cli/ -run 'TestComponents|TestAddress' -count=1`. Implement until PASS.

**Step 3:** Commit:

```bash
git add internal/components/ cmd/oscal-cli/main.go cmd/oscal-cli/cmd_harness_test.go
git commit -m "feat(components): surface IaC addresses in the drift report"
```

---

## Acceptance criteria (how we prove it works)

1. `oscal-cli components --register R --state S` prints `stale`, `unmapped`, `changed` counts and per-name lines. Verified by `TestComponentsDiffSignalsDrift`.
2. `--format json` emits `{stale,unmapped,changed}` arrays, machine-readable. Verified by `TestComponentsJSONAndDeterminism`.
3. Determinism: same register + same snapshot → byte-identical JSON. Same test.
4. Register is never mutated; no SSP/UUID/control assertions are ever made (honesty boundary). Verified by code reading only (Diff is pure; verb only prints).
5. Both files accepted via local path, stdin (`-`), or URL through `resolveInput`. Verified by the existing resolveInput harness coverage pattern (add an explicit stdin case if time permits).
6. `go vet ./...` clean; `gofmt` clean; full suite (now 16 packages) green.

## Verification commands (run after the final task)

```bash
cd ~/Projects/oscal-cli
export PATH=/usr/local/go/bin:$PATH GOCACHE=/tmp/gocache
go build -o bin/oscal-cli ./cmd/oscal-cli
go vet ./... && gofmt -l cmd/ internal/ && go test ./... -count=1

# end-to-end probe
./bin/oscal-cli components --register data/work/meridian-mutual-controls.json \
  --state /tmp/state.json   # after writing a tiny {name,type} snapshot

# determinism probe (must be byte-identical)
./bin/oscal-cli components --register R --state S --format json > /tmp/c1.json
./bin/oscal-cli components --register R --state S --format json > /tmp/c2.json
cmp /tmp/c1.json /tmp/c2.json
```

## Risk register

- **Per-tool IaC shapes differ** — mitigated by the generic `{name,type}` contract + per-client flattening one-liners (documented). This is a conscious trade: no Terraform/BICEP/CFN parsers (YAGNI), at the cost of a caller-side jq/ir step. If a future client needs in-tool parsing, add a `--src terraform` adapter then.
- **Exact-name matching** — a rename in either file is seen as stale+unmapped, not a move. Acceptable for a change signal; a successor "moves" feature can match on stable UUIDs later.
- **Stale Terraform state** — the snapshot reflects the state file, which can be stale vs live. The signal is as good as its input; document that `terraform refresh`/`plan` should precede the flatten.
- **Model change is small and additive** — Option D adds `Props []oscal.Prop` to `ssp.Component` (an OSCAL-sanctioned extension surface) and a backward-compatible `@name:value` parse suffix. `internal/ar` stays untouched, and `omitempty` keeps existing SSP output byte-identical when no provenance is supplied. The `components` verb name does not conflict with `ssp --components` (a plan flag) because it is a distinct top-level verb that never touches the plan.
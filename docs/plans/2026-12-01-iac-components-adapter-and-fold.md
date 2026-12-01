# IaC Adapter-and-Fold for System-Components: Implementation Plan (Option A)

> **For Hermes:** Use subagent-driven-development skill to implement this plan task-by-task.

**Goal:** Add an `oscal-cli components --adopt` mode that turns raw IaC state (Terraform / BICEP / CloudFormation, flattened by the caller) into a **candidate governed-component register** for human adoption. It selects and aggregates the hundreds of churning raw resources IaC declares down to a small set of stable, nameable business components, maps each into the OSCAL controlled `type` vocabulary, assigns a stable deterministic uuid, and attaches raw IaC provenance as OSCAL `props` — then emits a candidate register, never mutating the governed one. This is the piece the change-signal verb (shipped) was built to support: the register stays the source of truth, IaC becomes its eyes, and the drift signal closes the loop by showing what the candidate register would change.

**Architecture:** Extend the existing stdlib `internal/components` package and the `components` CLI verb. New: an `adopt` (candidate register generator) that takes the same generic `[{name,type,address}]` snapshot shape the change-signal already accepts, runs deterministic selection + aggregation rules against a small, caller-shipped mapping, and emits `CandidateComponent` rows; plus a `--dry-run` confessional diff that shows exactly which governed-register rows the adoption would change (stale / unmapped / type-drift / new). Reuses `resolveInput` (local / stdin / URL) and the `ssp --components @name:value` syntax already on main. No new dependencies.

**Tech Stack:** Go 1.26 stdlib (`encoding/json`, `sort`, `regexp`, `strings`, `hash`), existing `internal/components` types, existing `components` verb, existing `ssp.Component.Props` / `parseComponents` `@name:value` suffix (shipped). **No new dependencies.** Deterministic sha256→v4 uuid derivation reusing the existing identity discipline (see the findings/ar derivation style).

---

## Design decisions (read before implementing)

1. **IaC input stays the generic `{name,type[,address]}` array — this plan adds NO per-tool parsers.** Option A must not become the Terraform/BICEP/CFN parsers the change-signal plan explicitly deferred as scope creep (YAGNI). The caller continues to flatten one tool's shape into the generic array (the documented jq one-liners). What Option A *adds* is the selection/aggregation/uuid-meaning **over** that array: turning raw `aws_instance.web0..web99` into one governed `web-tier` component.

2. **Adoption is explicit, not automatic.** IaC declares raw resources; OSCAL needs stable, governed, nameable components (the model's "per-subject stable uuid" requirement, and the granularity mismatch: hundreds of churning resources vs a dozen stable components). So `--adopt` produces a **candidate register** the human reviews and adopts — it never writes the governed register or the SSP. The governed register and the SSP stay the source of truth; the candidate register is a proposal. This is the same honesty boundary the change-signal verb already holds (never writes, never asserts).

3. **Selection + aggregation is rule-driven, caller-shipped, deterministic.** A small mapping contract — how to bucket raw resources into components — is expressed as data shipped by the caller, not hardcoded per tool. The rules are:
   - **selection:** which raw resources are worth governing (bucketed by a `selector` key on the snapshot row, or by a caller regex over the name/address);
   - **aggregation:** a set of raw resources that share a governed identity (one business component) collapse to one row, with their addresses collected;
   - the component `type` is mapped through a small controlled vocabulary map (see decision 4).
   The mapping is plain JSON, versioned beside the register, so the same code serves any tool / any client — the adaptation is data, not code.

4. **Component `type` is forced into the OSCAL controlled vocabulary.** OSCAL's component `type` is an enumerated set (software, hardware, service, process, procedure, plan, policy, system, …). A provider type (`aws_instance`, `azurerm_virtual_machine`) is NOT already one. The aggregation mapping therefore also carries a `type` per governed component, defaulting to `software`/`service`; the generator rejects (or flags) a governance row whose type is not in the accepted vocabulary rather than inventing one. This is a hard requirement from the model.

5. **Stable uuid is derived, not reused.** Each governed component gets a deterministic uuid from `sha256(system-name | component-name | provider)` (system defaults to match the register's system key), formatted as a v4/RFC-4122 identifier, exactly the deterministic-identity discipline the SSP and findings already use. Re-deriving the same candidate against the same inputs always yields the same uuid, so adoption is idempotent and diffable. This is a *fresh* derived identity — raw ARNs/addresses are the provenance props, never the uuid (the model forbids a churning resource id as a per-subject identity).

6. **Provenance rides as `props` on the candidate row, reusing the shipped syntax.** Each candidate component carries its raw IaC addresses as OSCAL props (e.g. `terraform-address`), matching what `ssp --components name=uuid@prop:value` already accepts — so the candidate register is *literally* the value you'd pass to `ssp --components`. No new CLI surface for carrying provenance; the shipped parser handles it.

7. **`--dry-run` makes adoption a review, and it reuses the change-signal.** Before adopting, `components --adopt ... --dry-run` diffs the candidate register against the current governed register using the SAME `Diff` semantics already shipped (stale / unmapped / changed / address_by_key). The human sees what adoption would change; adopting without `--dry-run` still only *writes the candidate register to a file you name* — never the governed one.

8. **Determinism is a contract, not a bonus.** Same snapshot + same mapping → same candidate register bytes, always. Aggregation order and uuid derivation are both deterministic; the output is sorted by component name. This is what makes candidate registers diffable across runs and safe to version beside the governed register.

9. **No control assertions, ever.** A candidate component's `type`/`props` describe what it *is* and where it *lives* in IaC; nothing in Option A links a component to a control or asserts a control is satisfied. Control binding stays the SSP / assessment layer's concern. Honesty boundary identical to the rest of the toolchain.

---

## Part A — the candidate-register model + aggregation rules (TDD)

### Task A1: `CandidateComponent` type + the selection/aggregation engine

**Objective:** Add the candidate model and the deterministic bucket-and-aggregate function in `internal/components`.

**Files:**
- Test: `internal/components/adopt_test.go` (create)
- Code: `internal/components/adopt.go` (create)

**Step 1: Write failing test**

```go
package components

import "testing"

func TestAdoptAggregatesBySelectorAndSorts(t *testing.T) {
	// Five churning raw resources, two governed components.
	snap := []IacComponent{
		{Name: "web0", Type: "aws_instance", Address: "aws:ec2:i-0"},
		{Name: "web1", Type: "aws_instance", Address: "aws:ec2:i-1"},
		{Name: "db0", Type: "aws_db_instance", Address: "aws:rds:db:a"},
		{Name: "db1", Type: "aws_db_instance", Address: "aws:rds:db:b"},
		{Name: "api", Type: "aws_lambda_function", Address: "aws:lambda:fn/api"},
	}
	m := AdoptMapping{
		Rules: []AdoptRule{
			{Selector: `^web\d+$`, Name: "web-tier", Type: "service"},
			{Selector: `^db\d+$`, Name: "db-tier", Type: "database"},
			{Selector: `^api$`, Name: "api", Type: "software"},
		},
	}
	got, err := Adopt(snap, m, "meridian-core")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d candidates, want 3", len(got))
	}
	// deterministic name order
	if got[0].Name != "api" || got[1].Name != "db-tier" || got[2].Name != "web-tier" {
		t.Fatalf("names not sorted: %+v", got)
	}
	if len(got[1].Addresses) != 2 || len(got[2].Addresses) != 2 {
		t.Errorf("addresses not aggregated: %+v", got)
	}
	if got[0].Type != "software" {
		t.Errorf("type = %q, want software (mapped, not raw aws_lambda_function)", got[0].Type)
	}
}
```

Define in `adopt.go`:

```go
// AdoptMapping is caller-shipped data: how raw IaC resources become governed
// components. Versioned beside the register; the adaptation is data, not code.
type AdoptMapping struct {
	TypeVocabulary []string   `json:"type_vocabulary"` // allowed OSCAL component types
	Rules          []AdoptRule `json:"rules"`
}

// AdoptRule buckets raw resources into one governed component.
type AdoptRule struct {
	Selector string `json:"selector"` // regexp matched against the raw name
	Name     string `json:"name"`
	Type     string `json:"type"`
}

// CandidateComponent is one proposed governed component for human adoption.
type CandidateComponent struct {
	UUID      string   `json:"uuid"`
	Name      string   `json:"name"`
	Type      string   `json:"type"`
	Addresses []string `json:"addresses,omitempty"`
}

// Adopt runs the deterministic selection + aggregation over a snapshot and
// returns a sorted candidate register. It never writes anything.
func Adopt(snap []IacComponent, m AdoptMapping, system string) ([]CandidateComponent, error)
```

Rules to implement deterministically:
- iterate the snapshot **in slice order** (the caller's flattening is already stable; if you prefer, sort the snapshot copy by name first for belt-and-braces — pick one and state it);
- for each raw resource, find the FIRST rule whose `Selector` regexp matches the resource name; an unmatched resource is skipped (marked unmappable by the verb, not an error — see Part B);
- aggregate: all resources landing on the same `Name` collapse to one candidate with the union of their `Addresses` (dedupe, sort);
- `type`: must be in `m.TypeVocabulary` when the vocabulary is non-empty — else return an error naming the offending rule (fail closed rather than invent a type);
- uuid: `sha256(system | name | first-address)` → 16 bytes → v4 bits, RFC-4122 formatted (extract a `DeriveComponentUUID(system, name, addr)` helper so it's testable and matches the existing identity-discipline style).

**Step 2:** Run `go test ./internal/components/ -run TestAdopt -count=1` — expect RED (undefined symbols). Implement until PASS.

**Step 3: Commit:**

```bash
git add internal/components/adopt.go internal/components/adopt_test.go
git commit -m "feat(components): candidate-register model + deterministic aggregation rules"
```

### Task A2: vocabulary rejection + derive-uuid determinism

**Objective:** Pin the two hard correctness properties: fail-closed on a non-vocabulary type, and byte-identical uuid derivation.

**Step 1: Write failing tests**

```go
func TestAdoptRejectsTypeOutsideVocabulary(t *testing.T) {
	// A rule whose type is not in the vocabulary must fail closed, never
	// quietly invent a type an assessor later has to dismantle.
	snap := []IacComponent{{Name: "x", Type: "aws_thing"}}
	m := AdoptMapping{
		TypeVocabulary: []string{"software", "service"},
		Rules:          []AdoptRule{{Selector: `^x$`, Name: "x", Type: "widget"}},
	}
	if _, err := Adopt(snap, m, "sys"); err == nil {
		t.Fatal("expected error for type outside vocabulary")
	}
}

func TestDeriveComponentUUIDStable(t *testing.T) {
	a := DeriveComponentUUID("meridian-core", "web-tier", "aws:ec2:i-0")
	b := DeriveComponentUUID("meridian-core", "web-tier", "aws:ec2:i-0")
	if a != b {
		t.Fatalf("uuid not deterministic: %s vs %s", a, b)
	}
	// empty vocabulary (caller ships none) -> any type allowed (decide + state it)
}
```

**Step 2:** Run `-run 'TestAdoptRejectsTypeOutsideVocabulary|TestDeriveComponentUUIDStable'` until PASS.

**Step 3: Commit** as `feat(components): fail closed on non-vocabulary types; add deterministic uuid derivation`.

---

## Part B — the `--adopt` / `--dry-run` verb surface (TDD)

### Task B1: `components --adopt --state S --mapping M` prints/emits a candidate register

**Objective:** Wire the engine into the existing `components` verb.

**Files:**
- Modify: `cmd/oscal-cli/main.go` (`cmdComponents` gains `--adopt` / `--mapping` / `--out` / `--dry-run` flags)
- Test: `cmd/oscal-cli/cmd_harness_test.go`

**Step 1: Write failing harness test**

Using the subprocess harness pattern (`run(t, args, "")` → stdout/stderr/exit):

```go
func TestComponentsAdoptEmitCandidates(t *testing.T) {
	snap := filepath.Join(t.TempDir(), "snap.json")
	_ = os.WriteFile(snap, []byte(`[
		{"name":"web0","type":"aws_instance","address":"aws:ec2:i-0"},
		{"name":"web1","type":"aws_instance","address":"aws:ec2:i-1"},
		{"name":"db0","type":"aws_db_instance","address":"aws:rds:db:a"},
		{"name":"db1","type":"aws_db_instance","address":"aws:rds:db:b"},
		{"name":"api","type":"aws_lambda_function","address":"aws:lambda:fn/api"}
	]`), 0o644)
	mpp := filepath.Join(t.TempDir(), "mapping.json")
	_ = os.WriteFile(mpp, []byte(`{
		"type_vocabulary": ["service","database","software"],
		"rules": [
			{"selector":"^web\\d+$","name":"web-tier","type":"service"},
			{"selector":"^db\\d+$","name":"db-tier","type":"database"},
			{"selector":"^api$","name":"api","type":"software"}
		]
	}`), 0o644)
	so, _, code := run(t, []string{"components", "--adopt", "--state", snap, "--mapping", mpp}, "")
	if code != 0 {
		t.Fatalf("--adopt exit=%d, want 0\n%s", code, so)
	}
	// three candidates, deterministic, types mapped to the vocabulary
	for _, want := range []string{"web-tier", "db-tier", "api"} {
		if !strings.Contains(so, want) { t.Errorf("candidate %q missing:\n%s", want, so) }
	}
	if strings.Contains(so, `"aws_instance"`) { t.Errorf("raw type leaked: %s", so) }
}

func TestComponentsAdoptDryRunDiffsAgainstRegister(t *testing.T) {
	// --dry-run with an (existing) governed register must show what adoption
	// would change, reusing change-signal semantics.
	reg := filepath.Join(t.TempDir(), "register.json")
	_ = os.WriteFile(reg, []byte(`[{"name":"web-tier","type":"service"},{"name":"api","type":"software"}]`), 0o644)
	// snap declares db-tier (unmapped today) -> dry-run must name it as a would-be add
	...
}
```

**Step 2:** Run harness until PASS. Behavior contract:
- `components --adopt --state S --mapping M` with **no `--out`** prints the candidate register as text (name / type / uuid / addresses) or JSON (`--format json`), to stdout;
- `--out PATH` **writes the candidate register JSON to PATH** (this is the only write, and to a file the caller names — never the governed register);
- `--dry-run` (with an optional `--register R` to diff against) prints the change-signal diff the candidate would introduce, using the existing `Diff`;
- `--format json` is deterministic bytes (add a determinism assertion in the harness).

**Step 3: Commit** as `feat(cli): components --adopt emits candidate register; --dry-run diffs before adopting`.

### Task B2: stdin / URL inputs + missing-flag guard

**Objective:** `--state` / `--mapping` / `--register` all honor `resolveInput` (local / `-` / URL), and missing args fail with the usage guard (exit 2), matching every other verb.

- Add a harness case reading `--state -` from stdin and a `--mapping` URL served by the existing httptest harness fixture pattern.
- Add a case asserting missing `--mapping` → non-zero exit.
- Commit as `feat(cli): --adopt inputs accept local/stdin/URL`.

---

## Part C — documentation + honesty boundary

### Task C1: README + walkthrough

- README "System components change signal" section gains an "adopting from IaC" subsection: the `--adopt` flow, the mapping file shape, the deterministic-uuid note, and the explicit "candidate, never the governed register / never a control assertion" boundary.
- Walkthrough (`docs/architect-pack/09-walkthrough-meridian-year.md`) Stage 5 gains the adoption step: after the drift signal shows `new-risk-engine` unmapped, `components --adopt` proposes the candidate row for the human to adopt.
- Commit as `docs: document the components --adopt candidate flow`.

### Task C2: honest-limits note

- In the walkthrough + skill reference `references/system-components-iac-source.md`: restate that (1) `status`/`responsible-role` are curation IaC cannot supply and stay human, (2) a rename is stale+unmapped unless a later stable-uuid `--moves` mode joins it, (3) the generic contract means a caller-side jq/ir step for each tool.
- Commit as `docs: honest limits of IaC adoption`.

---

## Acceptance criteria (how we prove it works)

1. `components --adopt --state S --mapping M` prints candidate components with mapped `type`, derived uuid, aggregated addresses; deterministic order.
2. `--out PATH` writes the candidate register to the named file; the governed register (when `--register` given with `--dry-run`) is never written.
3. `--dry-run --register R` diffs candidate vs governance using the existing stale/unmapped/changed semantics.
4. A rule whose type is outside the vocabulary fails closed (error), never invents a type.
5. Same snapshot + mapping → byte-identical candidate JSON (determinism asserted in tests).
6. `--state`, `--mapping`, `--register` accept local path, stdin (`-`), URL via `resolveInput`.
7. No candidate component ever carries a control assertion; nothing links a component to a control.
8. `go vet ./...` clean; `gofmt` clean; full suite green (expect a new package count — internal/components stays one package, so still 16 unless a test-only helper splits).

## Verification commands (run after the final task)

```bash
cd ~/Projects/oscal-cli
export PATH=/usr/local/go/bin:$PATH GOCACHE=/tmp/gocache
go build -o bin/oscal-cli ./cmd/oscal-cli
go vet ./... && gofmt -l cmd/ internal/ && go test ./... -count=1

# end-to-end probe (reuse the drift fixtures already committed)
./bin/oscal-cli components --adopt --state data/work/meridian-iac-state.json \
  --mapping /tmp/mapping.json                     # human-readable candidates
./bin/oscal-cli components --adopt --state data/work/meridian-iac-state.json \
  --mapping /tmp/mapping.json --format json       # machine-readable
./bin/oscal-cli components --adopt --state data/work/meridian-iac-state.json \
  --mapping /tmp/mapping.json --dry-run --register data/work/meridian-components.json

# determinism probe (byte-identical)
./bin/oscal-cli components --adopt --state S --mapping M --format json > /tmp/a1.json
./bin/oscal-cli components --adopt --state S --mapping M --format json > /tmp/a2.json
cmp /tmp/a1.json /tmp/a2.json
```

## Risk register

- **Per-tool IaC shapes differ** — still mitigated by the generic `{name,type,address}` contract + caller-side flattening (unchanged from the change-signal plan). Option A adds selection/aggregation *over* the generic array, not parsers per tool. If a future client truly needs in-tool parsing, that is a separate `--src` adapter, not part of this plan.
- **Granularity mismatch is the whole point of the mapping** — a wrong mapping over-aggregates (two unrelated business systems collapse) or under-aggregates (still churning). Mitigation: `--dry-run` shows the candidate next to the governed register, and the mapping is caller-shipped, versioned data they own.
- **Regex selector footgun** — a bad `Selector` matches nothing (components silently ungoverned, shown as skipped) or too much (wrong bucket). The verb must surface skipped/unmatched resources (count in text, list in JSON) so a silent mismatch is impossible.
- **Vocabulary drift** — OSCAL's type vocabulary is stable, but if it changes the caller's `type_vocabulary` list is just data to update; the engine fails closed on unknown types, so the register never carries an invented one.
- **Identity churn is deliberately NOT carried** — raw ARN/address/instance-id is provenance, never the uuid; the derived uuid stays stable per governed component. This is the model's "per-subject stable identity" requirement, not an implementation shortcut.
- **Scope discipline** — this plan is a *candidate generator + dry-run reviewer*. The `--moves` stable-uuid join feature and any `--src <tool>` parsers are explicitly out of scope and deferred, exactly as the change-signal plan's risk register noted.
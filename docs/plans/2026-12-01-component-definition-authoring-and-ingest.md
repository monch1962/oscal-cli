# Component-Definition Authoring + Ingest Implementation Plan

> **For Hermes:** Use subagent-driven-development skill to implement this plan task-by-task.
> This is the Path A implementation for the recorded decision
> `docs/plans/2026-12-01-cloud-service-controls-as-components.md`.

**Goal:** Add the missing Path A toolchain — a `component-def` verb that authors
a conformant OSCAL component-definition document from a flat per-service-type
manifest, and a `--component-def` ingest on `ssp` so a solution's system-security
plan is composed from the chosen service components (and their supported
controls), closing the "review at cloud-service-instance level" flow.

**Architecture:** One new stdlib Go package `internal/componentdef` that turns a
flat `{name,type,capability,controls[]}` manifest into a deterministic
`component-definition` OSCAL document (components + capabilities), plus a thin
`component-def` CLI verb; then a backward-compatible `ssp --component-def FILE
[--capability NAME]` ingest that seeds the plan's `system-components` from the
definition's components and records which component `_supports_` which control.
Same honesty boundary as everywhere: a component says a capability is
*supported*; it never asserts the solution satisfies a control.

**Tech Stack:** Go 1.26 stdlib (`encoding/json`, `flag`), existing
`internal/ssp.Component`, `internal/oscal.Prop`, the sha256→v4 UUID derivation,
and the shared `resolveInput` / `require` / `fatal` helpers. No new
dependencies.

---

## Design decisions (read before implementing)

1. **The definitions are authored from a FLAT manifest, not the full schema.**
   The repo's documented philosophy (structure-coupled, thin, demo-grade) means
   a service-component author writes a small flat array, not the sprawling
   OSCAL component-definition schema. Manifest shape, one object per service
   type:
   ```json
   [
     { "name": "aws-kms", "type": "service", "capability": "key-management",
       "controls": ["ism-1405", "ism-1634"] },
     { "name": "aws-s3", "type": "service", "capability": "object-storage",
       "controls": ["ism-1405", "ism-1984"] }
   ]
   ```
   Every field except `name` is optional. `capability` groups components that
   combine to satisfy controls no single one covers; it generates a capability
   entry whose `incorporates-components` references the member uuids.
2. **Determinism is the integrity property.** Component and capability uuids
   derive from the same sha256→v4 derivation the SSP uses: uuid of a component
   = sha256(`component|<name>|<type>|<capability>`) set to v4 bits; capability
   uuid = sha256(`capability|<capability>`). Identical manifest → byte-identical
   `component-definition`. This makes the file diffable across revisions, the
   same evolution-safe property as every other verb.
3. **The component says *supports*, never *satisfies*.** Each `control-id` in a
   component's `implemented-requirements` is a statement that this component
   can help satisfy it; nothing asserts the assembled solution satisfies it.
   The emitted document carries an explicit "describes what each component
   supports; it does not assert implementation or certification" note, the same
   footer as assessment-results.
4. **Ingest is additive and backward-compatible.** `ssp` currently takes
   `--components name=uuid@prop:value`. The new `--component-def FILE
   [--capability NAME]` flag, when supplied, parses the definition, selects the
   given capability's component set (or all components if `--capability` is
   omitted), and emits those as `system-components` — seeding the plan's
   boundary from the definition's uuids. Existing `--components` behaviour is
   unchanged when `--component-def` is absent (byte-identical output). The two
   flags do not need to both be usable at once; mutual exclusion is an error.
5. **The definition is emitted only by `component-def`; `ssp` never writes
   one.** Authoring and composing are separate verbs with separate provenance.
   `ssp` only *reads* a definition; it never re-authors it.
6. **`validate` accepts the new document type.** `component-definition`
   becomes a third recognised type in the structural conformance check, so an
   authored file can be verified end to end with the same discipline as catalog
   and system-security-plan.
7. **Reuse the `resolveInput` contract.** Both `component-def --manifest` and
   `ssp --component-def` accept a local path, `-` (stdin), or an `http(s)://`
   URL — the same as every other input flag.

---

## Part A — the `component-def` authoring verb (TDD)

### Task A1: Create the manifest + document types and the `Build` function

**Objective:** Add `internal/componentdef` with `Build(manifest) Document` that
produces a deterministic OSCAL component-definition document.

**Files:**
- Test: `internal/componentdef/componentdef_test.go` (create)
- Code: `internal/componentdef/componentdef.go` (create)

**Step 1: Write failing test**

```go
package componentdef

import (
    "encoding/json"
    "reflect"
    "testing"
)

func TestBuildProducesComponentsAndCapabilities(t *testing.T) {
    m := Manifest{
        {Name: "aws-kms", Type: "service", Capability: "key-management",
         Controls: []string{"ism-1405", "ism-1634"}},
        {Name: "aws-s3", Type: "service", Capability: "object-storage",
         Controls: []string{"ism-1405", "ism-1984"}},
    }
    doc := Build(m)
    if doc.ComponentDefinition == nil {
        t.Fatal("expected component-definition document")
    }
    if len(doc.ComponentDefinition.Components) != 2 {
        t.Fatalf("components = %d, want 2", len(doc.ComponentDefinition.Components))
    }
    // capability grouping: both components reference their capability
    if len(doc.ComponentDefinition.Capabilities) != 2 {
        t.Fatalf("capabilities = %d, want 2", len(doc.ComponentDefinition.Capabilities))
    }
    // each component declares the controls it supports
    if !reflect.DeepEqual(doc.ComponentDefinition.Components[0].SupportedControls,
        []string{"ism-1405", "ism-1634"}) {
        t.Errorf("kms supported = %v, want [ism-1405 ism-1634]",
            doc.ComponentDefinition.Components[0].SupportedControls)
    }
}

func TestBuildIsDeterministic(t *testing.T) {
    m := Manifest{{Name: "aws-kms", Type: "service", Capability: "key-management",
                   Controls: []string{"ism-1405"}}}
    a, _ := json.Marshal(Build(m))
    b, _ := json.Marshal(Build(m))
    if string(a) != string(b) {
        t.Fatal("component-definition output is not deterministic")
    }
}
```

**Step 2: Run to verify failure**

Run: `cd ~/Projects/oscal-cli && export PATH=/usr/local/go/bin:$PATH GOCACHE=/tmp/gocache && go test ./internal/componentdef/`
Expected: FAIL — `package internal/componentdef is not in std`.

**Step 3: Implement**

`internal/componentdef/componentdef.go`:

```go
// Package componentdef authors an OSCAL component-definition document from a
// flat per-service-type manifest. A component states which controls it
// *supports*; nothing here asserts the assembled solution satisfies them.
// Output is deterministic (stable UUIDs) so the file can be diffed across
// revisions.
package componentdef

import (
    "crypto/sha256"
    "encoding/json"
    "fmt"
    "sort"
    "strings"

    "github.com/monch1962/oscal-cli/internal/oscal"
)

// ManifestControl is one service type the organisation governs.
type ManifestControl struct {
    Name       string   `json:"name"`
    Type       string   `json:"type,omitempty"`
    Capability string   `json:"capability,omitempty"`
    Controls   []string `json:"controls,omitempty"`
}

// Manifest is the flat input array of service types.
type Manifest []ManifestControl

// Document is the top-level OSCAL component-definition envelope.
type Document struct {
    ComponentDefinition ComponentDefinition `json:"component-definition"`
}

// ComponentDefinition narrows the OSCAL model to what this tool authors.
type ComponentDefinition struct {
    UUID         string       `json:"uuid"`
    Metadata     Metadata     `json:"metadata"`
    Components   []Component  `json:"components,omitempty"`
    Capabilities []Capability `json:"capabilities,omitempty"`
}

// Metadata is the title/version block.
type Metadata struct {
    Title   string `json:"title"`
    Version string `json:"version"`
}

// Component is one service type and the controls it supports.
type Component struct {
    UUID               string       `json:"uuid"`
    Type               string       `json:"type"`
    Title              string       `json:"title"`
    Description        string       `json:"description"`
    Props              []oscal.Prop `json:"props,omitempty"`
    SupportedControls  []string     `json:"controls,omitempty"`
    Capabilities       []string     `json:"capabilities,omitempty"`
}

// Capability groups components that combine to satisfy controls.
type Capability struct {
    UUID                string   `json:"uuid"`
    Name                string   `json:"name"`
    Description         string   `json:"description"`
    IncorporatedComponents []string `json:"incorporates-components,omitempty"`
}
```

*(The repository's UUID derivation helper is `uuidFrom(parts ...string)` in
`internal/ssp/ssp.go:141` — it sha256-joins the parts and sets the v4 bits.
`Build` calls `uuidFrom("component", name, type, capability)` for each
component and `uuidFrom("capability", name)` for each capability. Reuse it:
if `internal/componentdef` cannot import it unexported, extract it to a shared
`internal/oscal` helper rather than copy-pasting the derivation. `Build` also
sorts each supported-control list and the component set, and populates the
capability `incorporates-components` from member component uuids.)*

**Step 4: Run to verify pass**

Run: `go test ./internal/componentdef/`
Expected: PASS (both tests).

**Step 5: Commit**

```bash
git add internal/componentdef/
git commit -m "feat(componentdef): author a deterministic OSCAL component-definition from a manifest"
```

---

### Task A2: the `component-def` CLI verb

**Objective:** Wire `oscal-cli component-def --manifest FILE [--format text|json]`
using the `resolveInput` + `require` + `fatal` pattern.

**Files:**
- Modify: `cmd/oscal-cli/main.go` (add `cmdComponentDef` + dispatch + usage)
- Test: `cmd/oscal-cli/cmd_harness_test.go`

**Step 1: Write failing harness test**

```go
func TestComponentDefEmitsCompliantDocument(t *testing.T) {
    manifest := filepath.Join(t.TempDir(), "manifest.json")
    if err := os.WriteFile(manifest, []byte(`[
      {"name":"aws-kms","type":"service","capability":"key-management","controls":["ism-1405","ism-1634"]},
      {"name":"aws-s3","type":"service","capability":"object-storage","controls":["ism-1405","ism-1984"]}
    ]`), 0o644); err != nil {
        t.Fatal(err)
    }
    so, se, code := run(t, []string{"component-def", "--manifest", manifest, "--format", "json"}, "")
    if code != 0 {
        t.Fatalf("component-def exit = %d, want 0: %s", code, se)
    }
    var doc struct {
        ComponentDefinition struct {
            Components []struct {
                Title string `json:"title"`
            } `json:"components"`
        } `json:"component-definition"`
    }
    if err := json.Unmarshal([]byte(so), &doc); err != nil {
        t.Fatalf("component-def json not valid: %v\n%s", err, so)
    }
    if len(doc.ComponentDefinition.Components) != 2 {
        t.Errorf("components = %d, want 2", len(doc.ComponentDefinition.Components))
    }
}
```

**Step 2: Run to verify failure**

Run: `go test ./cmd/oscal-cli/ -run TestComponentDef`
Expected: FAIL — `unknown verb "component-def"`.

**Step 3: Implement `cmdComponentDef`**

Append near `cmdComponents` in `cmd/oscal-cli/main.go` (import `internal/componentdef`
if not already via the new package's test):

```go
func cmdComponentDef(args []string) {
    fs := flag.NewFlagSet("component-def", flag.ExitOnError)
    manifestP := fs.String("manifest", "", "per-service-type manifest JSON ({name,type,capability,controls} array)")
    format := fs.String("format", "json", "output format: json | text")
    fs.Parse(args)

    require(*manifestP != "", fs)

    data, err := resolveInput(*manifestP)
    if err != nil {
        fatal(err)
    }
    var m componentdef.Manifest
    if err := json.Unmarshal(data, &m); err != nil {
        fatal(fmt.Errorf("parse manifest %s: %w", *manifestP, err))
    }
    doc := componentdef.Build(m)
    if *format == "text" {
        for _, c := range doc.ComponentDefinition.Components {
            fmt.Printf("component %s (%s) supports: %s\n", c.Title, c.UUID,
                strings.Join(c.SupportedControls, ", "))
        }
        return
    }
    printJSON(componentdef.DocumentJSON(doc))
}
```

*(Follow the repo's established JSON pattern exactly: add a
`func DocumentJSON(doc Document) ([]byte, error)` to `internal/componentdef`
(the analogue of `components.ResultJSON` returning `([]byte, error)`), then
`fmt.Stringer`-style call sites do `printJSON(componentdef.DocumentJSON(doc))`
— matching `cmdComponents`'s `printJSON(components.ResultJSON(res))`. There is
NO `mustMarshal` helper in this repo; do not invent one.)*

**Step 4: Wire dispatch + usage.** Add `case "component-def": cmdComponentDef(args)`
in the dispatch, and a line in `usage()`:
```
  component-def --manifest FILE   author an OSCAL component-definition from a service-type manifest
```
Also add the verb to the `main.go` package doc-comment Verbs list AND the README
Verbs block (they drift independently — grep `component-def` across the tree
before committing).

**Step 5: Run to verify pass**

Run: `go test ./cmd/oscal-cli/ -run TestComponentDef`
Expected: PASS.

**Step 6: Commit**

```bash
git add cmd/oscal-cli/main.go cmd/oscal-cli/cmd_harness_test.go README.md
git commit -m "feat(cli): component-def verb authors a component-definition from a manifest"
```

---

### Task A3: `validate` accepts `component-definition`

**Objective:** Make `validate` recognise the new document type so an authored
file passes the same structural conformance as catalog/SSP.

**Files:**
- Modify: `internal/validate/validate.go`
- Test: `internal/validate/validate_test.go`

**Step 1: Write failing test** — validated against `component-definition` root
key, requiring `uuid`, `metadata.title/version`, and a non-empty `components`
array; a non-`component-definition` root still rejects.

**Step 2:** Run — FAIL (`component-definition is not a known OSCAL document...`).

**Step 3:** Extend the dispatch in `validate.go` from the two known root keys to
three (`catalog`, `system-security-plan`, `component-definition`); implement the
`component-definition` branch checking a non-empty `components` array and
metadata presence, reusing the existing `requireMetadata` style helper.

**Step 4:** Run — PASS.

**Step 5: Commit**

```bash
git add internal/validate/validate.go internal/validate/validate_test.go
git commit -m "feat(validate): recognize component-definition documents"
```

---

## Part B — the `ssp` component-definition ingest (TDD)

### Task B1: parse a component-definition into components

**Objective:** Add `componentdef.ParseComponents(data) ([]ssp.Component, error)`
that reads a `component-definition` document and flattens its components (with
their uuids and any `capability` reference as a prop) into the `ssp.Component`
shape `ssp` already understands.

**Files:**
- Modify: `internal/componentdef/componentdef.go`
- Test: `internal/componentdef/componentdef_test.go`

**Step 1:** Failing test — feed a built document, assert the returned
`[]ssp.Component` carries each component's uuid, name, and a `capability` prop;
an invalid root (e.g. `catalog`) errors.

**Step 2:** Run — FAIL (`ParseComponents undefined`).

**Step 3:** Implement: unmarshal into `Document`, map each `Component`
`{uuid, title -> name, capability -> prop}` to `ssp.Component{UUID, Name, Props}`.

**Step 4:** Run — PASS.

**Step 5: Commit**

```bash
git add internal/componentdef/componentdef.go internal/componentdef/componentdef_test.go
git commit -m "feat(componentdef): flatten a definition into SSP components"
```

---

### Task B2: `ssp --component-def FILE [--capability NAME]` seeds system-components

**Objective:** When `--component-def` is supplied (and `--components` is not),
`ssp` emits `system-components` from the definition's component set (all, or a
named capability's members); supplying both is an error.

**Files:**
- Modify: `cmd/oscal-cli/main.go` (`cmdSsp` + `parseComponents` area)
- Test: `cmd/oscal-cli/cmd_harness_test.go`

**Step 1:** Failing harness test — an authored definition, run `ssp
--controls <fixture> --component-def <def>` and assert the emitted plan's
`system-components` matches the definition's uuids; a `--capability` filter
selects only that capability's members; `--components` + `--component-def` exits
non-zero.

**Step 2:** Run — FAIL (`flag provided but not defined: -component-def`).

**Step 3:** Implement: add `--component-def` + `--capability` flags to `cmdSsp`;
when `--component-def` is set, resolve+parse via `componentdef.ParseComponents`,
optionally filter to the named capability's component uuids (componentdef
exposes `CapabilityComponents(doc, name)`); reject if `--components` also set.
Assigning a `capability` prop keeps provenance visible on the component.

**Step 4:** Run — PASS.

**Step 5: Commit**

```bash
git add cmd/oscal-cli/main.go cmd/oscal-cli/cmd_harness_test.go
git commit -m "feat(cli): ssp --component-def composes the plan's components from a definition"
```

---

### Task B3: README + implementation-pack documentation

**Objective:** Document the author→validate→compose loop with paste-and-run
commands and real output, plus a component-definition diagram.

**Files:**
- Modify: `README.md` (Verbs block + a short section)
- Modify: `docs/implementation-pack/04-components-and-iac.md` (or a new chapter
  bullet) pointing at the authoring flow
- Mermaid: label lines ≤ ~14 chars / ≤116px (the GitHub 120px clip budget —
  audit and fix before merging)

**Step 1:** Write a short section after the components drift section:
"Component definitions" — `component-def` authors a definition per service type;
`ssp --component-def` composes the plan's components from it and record
capability props. Include the manifest shape and the paste-and-run flow:
`oscal-cli component-def --manifest ... --format json | oscal-cli validate --file -`.

**Step 2:** Run the list-spacing scan on the changed docs.

**Step 3:** Commit:
```bash
git add README.md docs/implementation-pack/
git commit -m "docs: document the component-definition authoring + ingest flow"
```

---

## Acceptance criteria (how we prove it works)

1. `oscal-cli component-def --manifest M --format json` emits a conformant
   `component-definition` with components + capabilities; `--format text` lists
   each component and its supported controls.
2. Determinism: same manifest twice → byte-identical JSON (verified by
   `TestBuildIsDeterministic` + a harness `cmp`).
3. `oscal-cli validate --file out.json` confirms the authored file is a
   conformant `component-definition`.
4. `oscal-cli ssp --controls <inv> --component-def <def> [--capability C]`
   emits `system-components` from the definition, seeded by capability.
5. Existing `ssp` output is byte-identical when `--component-def` is absent
   (the `TestEmptyComponentsKeepSSPByteIdenticalShape` regression still passes).
6. `--components` and `--component-def` together exit non-zero (mutual
   exclusion).
7. `go vet ./...` clean; `gofmt` clean; full suite (now ~17 packages) green.
8. Every generated mermaid label line ≤116px (no GitHub truncation).

## Verification commands (run after the final task)

```bash
cd ~/Projects/oscal-cli
export PATH=/usr/local/go/bin:$PATH GOCACHE=/tmp/gocache
go build -o bin/oscal-cli ./cmd/oscal-cli
go vet ./... && gofmt -l cmd/ internal/ && go test ./... -count=1

# end-to-end: author, validate, compose
cat > /tmp/manifest.json <<'EOF'
[{"name":"aws-kms","type":"service","capability":"key-management","controls":["ism-1405"]},
 {"name":"aws-s3","type":"service","capability":"object-storage","controls":["ism-1984"]}]
EOF
./bin/oscal-cli component-def --manifest /tmp/manifest.json --format json > /tmp/cd.json
./bin/oscal-cli validate --file /tmp/cd.json
./bin/oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-core --profile "#ISM_PROTECTED" --component-def /tmp/cd.json --format json \
  | grep -A3 system-components

# determinism (must be byte-identical)
./bin/oscal-cli component-def --manifest /tmp/manifest.json --format json > /tmp/a.json
./bin/oscal-cli component-def --manifest /tmp/manifest.json --format json > /tmp/b.json
cmp /tmp/a.json /tmp/b.json
```

## Risk register

- **Shape drift vs the real component-definition schema** — mitigated by the
  same structure-coupled philosophy as everything else: the tool authors the
  shape it reads, validated by our own `validate`, not a full NIST metaschema
  conformance run. If a workstation needs full schema conformance, that is a
  separate stronger validator, not a change to this authoring surface.
- **Capability semantics over-reach** — a capability references member uuids
  and is assigned by the flat manifest's `capability` field. It describes a
  grouping; it does not assert the grouping in truth satisfies a control.
- **`--components` vs `--component-def` interplay** — kept mutually exclusive;
  the flag parser rejects both set. Guards against a plan double-seeding its
  boundary from two sources.
- **UUID stability across renames** — a component's uuid derives from
  name+type+capability, so renames change identity (same as the IaC
  name-keyed drift). Surfaces as stale+unmapped in `components`, never a silent
  identity merge. This is accepted and documented (the `address`/capability
  props give a stable cross-reference to join on).
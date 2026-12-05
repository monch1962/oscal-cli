# Component-Definition Authoring + Ingest Implementation Plan

> **For Hermes:** Use subagent-driven-development skill to implement this plan task-by-task.
> This is the Path A implementation for the recorded decision
> `docs/plans/2026-12-01-cloud-service-controls-as-components.md`.

> **As-built (2026-12-04).** Three things landed differently from the wording
> below, recorded here so a reader does not re-implement the gaps:
> (1) each per-service file may carry an optional `source` — the control source
> URI OSCAL requires on every `control-implementation` — and
> `component-def --source URI` supplies it for a whole tree that omits it; a
> component that lists controls with neither is an error, not a document with an
> empty href. (2) The document uuid is provider-scoped, so aws and gcp documents
> are not one identity. (3) `--dir` without `--provider` emits one JSON array
> (`--format jsonl` for a record per line) rather than concatenated objects, and
> `assess` / `ssp --component-def` accept either shape. The `controls[]` input
> field is unchanged; its output is now OSCAL `control-implementations` /
> `implemented-requirements`, as decision 3 specified. (4) Capability members are
> OSCAL objects (`{"component-uuid", "description"}`), not bare uuid strings —
> the string form is schema-invalid and made the reference validator spin for
> minutes instead of failing fast. (5) Every authored document now stamps
> `metadata.last-modified` and `metadata.oscal-version`, both of which OSCAL
> requires; the stamp is deterministic by default.

**Goal:** Add the missing Path A toolchain — a `component-def` verb that authors
a conformant OSCAL component-definition document **from a directory tree of small
per-service JSON files** (one file per cloud service, grouped by provider:
`aws/ azure/ gcp/`), and a `--component-def` ingest on `ssp` so a solution's
system-security plan is composed from the chosen service components (and their
supported controls), closing the "review at cloud-service-instance level" flow.

**Architecture:** One new stdlib Go package `internal/componentdef` that walks a
provider directory tree of `{name,type,capability,controls[]}` files, aggregates
them in a deterministic order, and turns them into a `component-definition` OSCAL
document (components + capabilities — one document per provider). A thin
`component-def` CLI verb exposes **`--dir TREE`** (primary) with
**`--manifest FILE`** retained as a compatibility fallback. Then a
backward-compatible `ssp --component-def FILE [--capability NAME]` ingest that
seeds the plan's `system-components` from the definition's components and records
which component `_supports_` which control. Same honesty boundary as everywhere:
a component says a capability is *supported*; it never asserts the solution
satisfies a control.

**Tech Stack:** Go 1.26 stdlib (`encoding/json`, `flag`), existing
`internal/ssp.Component`, `internal/oscal.Prop`, the sha256→v4 UUID derivation,
and the shared `resolveInput` / `require` / `fatal` helpers. No new
dependencies.

---

## Design decisions (read before implementing)

1. **The definitions are authored from a DIRECTORY TREE of small per-service
   files, not the full schema, and not one giant file.** The repo's documented
   philosophy (structure-coupled, thin, demo-grade) plus the estate shape
   (~900 services × ~20 controls each across AWS/Azure/GCP, evolving per
   service over time) selects for **one small JSON per service, grouped by
   provider**. Each file is a single object (not an array), named by its
   service:
   ```
   data/services/aws/aws-kms.json
   data/services/aws/aws-s3.json
   data/services/azure/az-storage.json
   data/services/gcp/gcs-bucket.json
   ```
   The file shape — one object with optional `type`, optional `capability`,
   and a `controls[]` array:
   ```json
   { "name": "aws-kms", "type": "service", "capability": "key-management",
     "controls": ["ism-1405", "ism-1634"] }
   ```
   Every field except `name` is optional. `capability` groups components that
   combine to satisfy controls no single one covers; it generates a capability
   entry whose `incorporates-components` references the member uuids. The verb
   aggregates the tree in a deterministic order (lexicographic by
   `relative-path`), producing **one `component-definition` per top-level
   provider directory**. `--manifest FILE` (a flat array of the same object
   shape) is retained as a compatibility fallback for one-off authoring, but
   the directory tree is the primary path the docs and README show.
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
7. **Reuse `resolveInput` for files; `--dir` reads a local or `file://`
   directory tree.** `component-def --manifest FILE` and `ssp --component-def`
   accept a local path, `-` (stdin), or an `http(s)://` URL — the same as every
   other input flag. `--dir` is directory-scoped: it accepts a local directory
   or a `file://` directory. A bare `http(s)://` is rejected with a clear
   error (a remote aggregation needs an explicit manifest/`--dir` of a prior
   fetch — the driver signs for remote provenance, the tree stays local).

---

## Part A — the `component-def` authoring verb (TDD)

### Task A1: Create the types + the `Build` (manifest) and `BuildTree` (dir) functions

**Objective:** Add `internal/componentdef` with two authoring entry points that
produce a deterministic OSCAL component-definition document:
- `Build(manifest Manifest) Document` — the flat-array fallback (one-off
  authoring, `--manifest`).
- `BuildTree(root string) ([]TreeDoc, error)` — the primary path. It walks a
  directory tree of per-service `{name,type,capability,controls[]}` files,
  aggregates them in lexicographic `relative-path` order within each **top-level
  provider directory**, and returns one `Document` per provider.

**Files:**
- Test: `internal/componentdef/componentdef_test.go` (create)
- Code: `internal/componentdef/componentdef.go`, `internal/componentdef/tree.go` (create)

**Step 1: Write failing test**

```go
package componentdef

import (
    "encoding/json"
    "os"
    "path/filepath"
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

func TestBuildTreeGroupsByProvider(t *testing.T) {
    root := t.TempDir()
    writeTF(t, root, "aws/aws-kms.json", `{"name":"aws-kms","type":"service","capability":"key-management","controls":["ism-1405"]}`)
    writeTF(t, root, "aws/aws-s3.json", `{"name":"aws-s3","type":"service","capability":"object-storage","controls":["ism-1984"]}`)
    writeTF(t, root, "gcp/gcs.json", `{"name":"gcs","type":"service","capability":"object-storage","controls":["ism-1984"]}`)

    docs, err := BuildTree(root)
    if err != nil {
        t.Fatal(err)
    }
    if len(docs) != 2 { // aws, gcp
        t.Fatalf("tree docs = %d, want 2 (aws + gcp)", len(docs))
    }
    // aws doc carries both its services, lexicographic
    aws := docs[0] // lexicographic: aws first
    if len(aws.ComponentDefinition.Components) != 2 {
        t.Fatalf("aws components = %d, want 2", len(aws.ComponentDefinition.Components))
    }
    // gcp doc has its single service
    gcp := docs[1]
    if len(gcp.ComponentDefinition.Components) != 1 {
        t.Fatalf("gcp components = %d, want 1", len(gcp.ComponentDefinition.Components))
    }
}

func writeTF(t *testing.T, root, rel, body string) {
    t.Helper()
    p := filepath.Join(root, filepath.FromSlash(rel))
    if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
        t.Fatal(err)
    }
    if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
        t.Fatal(err)
    }
}
```

**Step 2: Run to verify failure**

Run: `cd ~/Projects/oscal-cli && export PATH=/usr/local/go/bin:$PATH GOCACHE=/tmp/gocache && go test ./internal/componentdef/`
Expected: FAIL — `package internal/componentdef is not in std`.

**Step 3: Implement**

`internal/componentdef/componentdef.go`:

```go
// Package componentdef authors an OSCAL component-definition document.
// BuildTree walks a provider directory tree of per-service files (primary);
// Build accepts a flat manifest array (compatibility fallback). A component
// states which controls it *supports*; nothing here asserts the assembled
// solution satisfies them. Output is deterministic (stable UUIDs) so the file
// can be diffed across revisions.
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

**Tree walker (`tree.go`):** `BuildTree(root)` uses `filepath.WalkDir` over
`root`, skipping non-`.json` files and hidden dirs. Each top-level
subdirectory of `root` is a **provider** (`aws/`, `azure/`, `gcp/`); any files
directly in `root` (not under a provider dir) are an error. Provider dirs are
ordered lexicographically; within each, files are ordered lexicographically by
relative path. It emits one `TreeDoc{Provider string; Document Document}` per
provider. A deterministic run → byte-identical bytes for the order-dependent
`DocumentJSON` across runs (the `TestBuildTreeGroupsByProvider` + a
tree-determinism assertion cover this). No remote fetching in `BuildTree` —
the driver resolves any `file://` prefix before calling it.

**Step 4: Run to verify pass**

Run: `go test ./internal/componentdef/`
Expected: PASS (both tests).

**Step 5: Commit**

```bash
git add internal/componentdef/
git commit -m "feat(componentdef): author deterministic component-definitions from a provider dir tree (BuildTree) or flat manifest (Build)"
```

---

### Task A2: the `component-def` CLI verb

**Objective:** Wire `oscal-cli component-def --dir TREE [--provider NAME]`
(primary) and `oscal-cli component-def --manifest FILE` (fallback), each with
`[--format text|json]`, using the `resolveInput` + `require` + `fatal` pattern.

**Files:**
- Modify: `cmd/oscal-cli/main.go` (add `cmdComponentDef` + dispatch + usage)
- Test: `cmd/oscal-cli/cmd_harness_test.go`

**Step 1: Write failing harness test** — a `--dir` run over a real provider tree:

```go
func TestComponentDefDirEmitsProviderDocs(t *testing.T) {
    root := t.TempDir()
    write := func(rel, body string) {
        t.Helper()
        p := filepath.Join(root, filepath.FromSlash(rel))
        if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil { t.Fatal(err) }
        if err := os.WriteFile(p, []byte(body), 0o644); err != nil { t.Fatal(err) }
    }
    write("aws/aws-kms.json", `{"name":"aws-kms","type":"service","capability":"key-management","controls":["ism-1405"]}`)
    write("aws/aws-s3.json", `{"name":"aws-s3","type":"service","capability":"object-storage","controls":["ism-1984"]}`)
    write("gcp/gcs.json", `{"name":"gcs","type":"service","capability":"object-storage","controls":["ism-1984"]}`)

    so, se, code := run(t, []string{"component-def", "--dir", root, "--provider", "aws", "--format", "json"}, "")
    if code != 0 {
        t.Fatalf("component-def exit = %d, want 0: %s", code, se)
    }
    var doc struct {
        ComponentDefinition struct {
            Components []struct{ Title string `json:"title"` } `json:"components"`
        } `json:"component-definition"`
    }
    if err := json.Unmarshal([]byte(so), &doc); err != nil {
        t.Fatalf("component-def json not valid: %v\n%s", err, so)
    }
    if len(doc.ComponentDefinition.Components) != 2 {
        t.Errorf("aws components = %d, want 2", len(doc.ComponentDefinition.Components))
    }
}
```

*(Add a second case asserting `--dir` without `--provider` emits gzip-wrapped
`JSON Lines` of `{provider, component-definition}` — one record per provider —
and that `--dir` + `--manifest` together exit non-zero. Match whatever the
multi-doc stdout format the repo chooses; the shape here is
`{"provider":"aws",...}` per line.)*

**Step 2: Run to verify failure**

Run: `go test ./cmd/oscal-cli/ -run TestComponentDef`
Expected: FAIL — `unknown verb "component-def"`.

**Step 3: Implement `cmdComponentDef`**

Append near `cmdComponents` in `cmd/oscal-cli/main.go` (import `internal/componentdef`
if not already via the new package's test):

```go
func cmdComponentDef(args []string) {
    fs := flag.NewFlagSet("component-def", flag.ExitOnError)
    dirP := fs.String("dir", "", "service-type JSON tree (one file per service, grouped by provider dir)")
    providerP := fs.String("provider", "", "emit only this provider's component-definition (single doc)")
    manifestP := fs.String("manifest", "", "flat per-service-type manifest JSON array (compatibility fallback)")
    format := fs.String("format", "json", "output format: json | text")
    fs.Parse(args)

    if (*dirP == "") == (*manifestP == "") {
        fatal(fmt.Errorf("component-def: specify exactly one of --dir or --manifest"))
    }
    if *manifestP != "" {
        data, err := resolveInput(*manifestP)
        if err != nil { fatal(err) }
        var m componentdef.Manifest
        if err := json.Unmarshal(data, &m); err != nil { fatal(fmt.Errorf("parse manifest %s: %w", *manifestP, err)) }
        emit(cmdComponentDefPrint(componentdef.Build(m), *format))
        return
    }
    tree, err := componentdef.BuildTree(*dirP)
    if err != nil { fatal(err) }
    if *providerP != "" {
        for _, td := range tree {
            if td.Provider == *providerP {
                emit(cmdComponentDefPrint(td.Document, *format))
                return
            }
        }
        fatal(fmt.Errorf("component-def: provider %q not found under %s", *providerP, *dirP))
    }
    for _, td := range tree { // JSONL: one {provider, component-definition} per provider
        printJSON(componentdef.TreeDocJSON(td))
    }
}
```

*(Add the small `cmdComponentDefPrint(doc, format)` helper that renders `text`
as `component <title> (<uuid>) supports: <controls>` per component, else the
json; and `emit` that prints or exits — keep it trivial. The `--dir`+`--provider`
case prints exactly one document; `--dir` alone prints one record per provider.
Follow the repo's JSON pattern exactly: `DocumentJSON(doc)` returns
`([]byte, error)` (analogue of `components.ResultJSON`), `TreeDocJSON(td)`
likewise, and the printer is `printJSON(componentdef.XxxJSON(...))` —
matching `cmdComponents`'s `printJSON(components.ResultJSON(res))`. There is
NO `mustMarshal` helper in this repo; do not invent one.)*

**Step 4: Wire dispatch + usage.** Add `case "component-def": cmdComponentDef(args)`
in the dispatch, and a line in `usage()`:
```
  component-def --dir TREE [--provider NAME]   author a component-definition per provider from a service-type tree
  component-def --manifest FILE                  (compatibility) author from a flat manifest array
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
git commit -m "feat(cli): component-def verb authors per-provider component-definitions from a service-type tree"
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

### Task B3: README + devops-pack documentation

**Objective:** Document the author→validate→compose loop with paste-and-run
commands and real output, plus a component-definition diagram.

**Files:**
- Modify: `README.md` (Verbs block + a short section)
- Modify: `docs/devops-pack/04-components-and-iac.md` (or a new chapter
  bullet) pointing at the authoring flow
- Mermaid: label lines ≤ ~14 chars / ≤116px (the GitHub 120px clip budget —
  audit and fix before merging)

**Step 1:** Write a short section after the components drift section:
"Component definitions" — `component-def --dir` authors one component-definition
per provider from a tree of per-service files; `ssp --component-def` composes the
plan's components from it and records capability props. Show the tree shape
(`data/services/{aws,azure,gcp}/<service>.json`) and the paste-and-run flow:
`oscal-cli component-def --dir data/services --provider aws --format json | oscal-cli validate --file -`.

**Step 2:** Run the list-spacing scan on the changed docs.

**Step 3:** Commit:
```bash
git add README.md docs/devops-pack/
git commit -m "docs: document the component-definition authoring + ingest flow"
```

---

## Acceptance criteria (how we prove it works)

1. `oscal-cli component-def --dir TREE [--provider NAME] --format json` emits a
   conformant `component-definition` per provider (or the named one) with
   components + capabilities; `--format text` lists each component and its
   supported controls. `--manifest M` still works as the compatibility fallback.
2. Determinism: same tree twice → byte-identical JSON (verified by the A1 tree
   test + a harness `cmp`); grouping is lexicographic by provider dir, then by
   relative file path.
3. `oscal-cli validate --file out.json` confirms the authored file is a
   conformant `component-definition`.
4. `oscal-cli ssp --controls <inv> --component-def <def> [--capability C]`
   emits `system-components` from the definition, seeded by capability.
5. Existing `ssp` output is byte-identical when `--component-def` is absent
   (the `TestEmptyComponentsKeepSSPByteIdenticalShape` regression still passes).
6. `--components` and `--component-def` together exit non-zero (mutual
   exclusion); `--dir` and `--manifest` together exit non-zero (mutual
   exclusion).
7. `go vet ./...` clean; `gofmt` clean; full suite (now ~17 packages) green.
8. Every generated mermaid label line ≤116px (no GitHub truncation).

## Verification commands (run after the final task)

```bash
cd ~/Projects/oscal-cli
export PATH=/usr/local/go/bin:$PATH GOCACHE=/tmp/gocache
go build -o bin/oscal-cli ./cmd/oscal-cli
go vet ./... && gofmt -l cmd/ internal/ && go test ./... -count=1

# end-to-end: author (tree), validate, compose
mkdir -p /tmp/services/aws /tmp/services/gcp
cat > /tmp/services/aws/aws-kms.json <<'EOF'
{"name":"aws-kms","type":"service","capability":"key-management","controls":["ism-1405"]}
EOF
cat > /tmp/services/aws/aws-s3.json <<'EOF'
{"name":"aws-s3","type":"service","capability":"object-storage","controls":["ism-1984"]}
EOF
cat > /tmp/services/gcp/gcs.json <<'EOF'
{"name":"gcs","type":"service","capability":"object-storage","controls":["ism-1984"]}
EOF
./bin/oscal-cli component-def --dir /tmp/services --provider aws --format json > /tmp/cd.json
./bin/oscal-cli validate --file /tmp/cd.json
./bin/oscal-cli ssp --controls data/work/meridian-mutual-controls.json \
  --system meridian-core --profile "#ISM_PROTECTED" --component-def /tmp/cd.json --format json \
  | grep -A3 system-components

# determinism (must be byte-identical)
./bin/oscal-cli component-def --dir /tmp/services --provider aws --format json > /tmp/a.json
./bin/oscal-cli component-def --dir /tmp/services --provider aws --format json > /tmp/b.json
cmp /tmp/a.json /tmp/b.json

# manifest fallback still works
cat > /tmp/manifest.json <<'EOF'
[{"name":"aws-kms","type":"service","capability":"key-management","controls":["ism-1405"]},
 {"name":"aws-s3","type":"service","capability":"object-storage","controls":["ism-1984"]}]
EOF
./bin/oscal-cli component-def --manifest /tmp/manifest.json --format json | \
  ./bin/oscal-cli validate --file - || true
```

## Risk register

- **Shape drift vs the real component-definition schema** — mitigated by the
  same structure-coupled philosophy as everything else: the tool authors the
  shape it reads, validated by our own `validate`, not a full NIST metaschema
  conformance run. If a workstation needs full schema conformance, that is a
  separate stronger validator, not a change to this authoring surface.
- **Capability semantics over-reach** — a capability references member uuids
  and is assigned by a file's `capability` field. It describes a grouping; it
  does not assert the grouping in truth satisfies a control.
- **`--components` vs `--component-def` interplay** — kept mutually exclusive;
  the flag parser rejects both set. Guards against a plan double-seeding its
  boundary from two sources. Likewise `--dir` and `--manifest` are mutually
  exclusive on `component-def`; the parser rejects both set.
- **Tree ordering is authoritative** — per-service files must be aggregated in
  a stable order, or output churns on every run. Lexicographic by provider dir
  then relative path is the fixed rule; any reordering is a breaking change
  (determinism tests catch it).
- **UUID stability across renames** — a component's uuid derives from
  name+type+capability, so renames change identity (same as the IaC
  name-keyed drift). Surfaces as stale+unmapped in `components`, never a silent
  identity merge. This is accepted and documented (the `address`/capability
  props give a stable cross-reference to join on).
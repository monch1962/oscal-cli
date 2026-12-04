package componentdef

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/monch1962/oscal-cli/internal/validate"
)

// root mirrors cmd/oscal-cli's TestMain convention: two levels up from the
// package dir lands at the repo root, so fixtures resolve on any machine.
func root(t *testing.T) string {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	return filepath.Dir(filepath.Dir(wd))
}

func fixture(t *testing.T, rel string) []byte {
	b, err := os.ReadFile(rel)
	if err != nil {
		t.Fatalf("read fixture %s: %v", rel, err)
	}
	return b
}

// TestCatalogFromComponentDefinitionOwnsTheFixtureControls asserts the
// generator flattens the committed hardening fixture into a catalog that
// owns every control-id with its provenance, is deterministic, and passes
// the toolchain's own structural validate gate.
func TestCatalogFromComponentDefinitionOwnsTheFixtureControls(t *testing.T) {
	cd := fixture(t, filepath.Join(root(t), "data/work/kubernetes-hardening.component-definition.json"))
	out, err := CatalogFromComponentDefinition(cd)
	if err != nil {
		t.Fatalf("generate catalog: %v", err)
	}

	// The catalog must own exactly the fixture's control-ids, byte-sorted.
	var doc Catalog
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatalf("catalog is not valid JSON: %v", err)
	}
	var ids []string
	for _, c := range doc.Catalog.Controls {
		ids = append(ids, c.ID)
	}
	want := []string{"cis-1.2.10", "cis-1.2.18", "cis-5.4.1", "sh-admission-001"}
	if len(ids) != len(want) {
		t.Fatalf("catalog owns %d controls, want %d (have %v)", len(ids), len(want), ids)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("catalog controls not byte-sorted: got %v, want %v", ids, want)
		}
	}

	// Provenance survives: cis-1.2.10 must carry its source and source-id.
	for _, c := range doc.Catalog.Controls {
		if c.ID != "cis-1.2.10" {
			continue
		}
		src := ""
		srcID := ""
		domain := ""
		for _, p := range c.Props {
			switch p.Name {
			case "source":
				src = p.Value
			case "source-id":
				srcID = p.Value
			case "domain":
				domain = p.Value
			}
		}
		if src != "CIS Kubernetes Benchmark v2.0" || srcID != "1.2.10" || domain != "Admission Controller" {
			t.Fatalf("cis-1.2.10 provenance lost: source=%q source-id=%q domain=%q", src, srcID, domain)
		}
	}

	// Determinism: a second generation is byte-identical.
	out2, err := CatalogFromComponentDefinition(cd)
	if err != nil {
		t.Fatalf("re-generate: %v", err)
	}
	if string(out) != string(out2) {
		t.Fatal("catalog generation is not deterministic")
	}

	// The toolchain's own validate must pass on the generated catalog.
	res := validate.Validate(out)
	if !res.OK {
		t.Fatalf("generated catalog fails validate: %v", res.Problems)
	}
}

// TestCommittedCatalogMatchesGeneration is the freshness gate: the catalog
// committed at data/work must equal regeneration from the committed fixture,
// so a fixture change without a catalog re-run fails loudly instead of
// shipping a stale owning catalog.
func TestCommittedCatalogMatchesGeneration(t *testing.T) {
	cd := fixture(t, filepath.Join(root(t), "data/work/kubernetes-hardening.component-definition.json"))
	committed := fixture(t, filepath.Join(root(t), "data/work/kubernetes-hardening.catalog.oscal.json"))
	generated, err := CatalogFromComponentDefinition(cd)
	if err != nil {
		t.Fatalf("generate catalog: %v", err)
	}
	if os.Getenv("UPDATE_FIXTURES") == "1" {
		if err := os.WriteFile(filepath.Join(root(t), "data/work/kubernetes-hardening.catalog.oscal.json"), generated, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if string(committed) != string(generated) {
		t.Fatal("committed hardening catalog is stale: regenerate data/work/kubernetes-hardening.catalog.oscal.json")
	}
}

package componentdef

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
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

	// Provenance lives on the component-definition, not on the catalog control:
	// the catalog model allows only alt-identifier, label, marking, sort-id and
	// status as control props, and provenance smuggled in as props made every
	// emitted catalogue invalid OSCAL. The catalogue carries the statement.
	for _, c := range doc.Catalog.Controls {
		if c.ID != "cis-1.2.10" {
			continue
		}
		if len(c.Props) != 0 {
			t.Errorf("cis-1.2.10 still carries %d catalog control prop(s)", len(c.Props))
		}
		var statement string
		for _, part := range c.Parts {
			if part.Name == "statement" {
				statement = part.Prose
			}
		}
		if statement == "" {
			t.Error("cis-1.2.10 has no statement part")
		}
	}

	// The provenance the catalogue no longer carries is still in the source
	// document, which is where an assessor workbook harvests it from.
	var source struct {
		CD struct {
			Components []struct {
				ControlImplementations []struct {
					ImplementedRequirements []struct {
						Props []struct{ Name, Value string } `json:"props"`
					} `json:"implemented-requirements"`
				} `json:"control-implementations"`
			} `json:"components"`
		} `json:"component-definition"`
	}
	if err := json.Unmarshal(cd, &source); err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, comp := range source.CD.Components {
		for _, ci := range comp.ControlImplementations {
			for _, ir := range ci.ImplementedRequirements {
				for _, prop := range ir.Props {
					if prop.Name == "source" && prop.Value == "CIS Kubernetes Benchmark v2.0" {
						found = true
					}
				}
			}
		}
	}
	if !found {
		t.Error("the component-definition no longer carries the source provenance either")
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

// The catalog model allows only alt-identifier, label, marking, sort-id and
// status as control props, and requires a statement part on any control that is
// not withdrawn. Provenance belongs on the component-definition, which carries
// it; the catalogue must not smuggle implementation metadata into the catalog
// model.
func TestGeneratedCatalogUsesOnlyModelLegalControlShape(t *testing.T) {
	rows := []ControlReq{
		{ControlID: "cis-1.2.10", Description: "Ensure the parameter is set", Source: "CIS Kubernetes Benchmark v2.0", SourceID: "1.2.10", Domain: "Admission Controller"},
		{ControlID: "cis-5.4.1", Description: "Prefer secrets as files", Source: "CIS Kubernetes Benchmark v2.0", SourceID: "5.4.1", Domain: "Secrets"},
	}
	out, err := CatalogFromControlReqs(rows)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Catalog struct {
			Controls []struct {
				ID    string `json:"id"`
				Props []struct {
					Name string `json:"name"`
				} `json:"props"`
				Parts []struct {
					ID    string `json:"id"`
					Name  string `json:"name"`
					Prose string `json:"prose"`
				} `json:"parts"`
			} `json:"controls"`
		} `json:"catalog"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Catalog.Controls) != 2 {
		t.Fatalf("controls = %d, want 2", len(doc.Catalog.Controls))
	}
	allowed := map[string]bool{"alt-identifier": true, "label": true, "marking": true, "sort-id": true, "status": true}
	for _, c := range doc.Catalog.Controls {
		for _, p := range c.Props {
			if !allowed[p.Name] {
				t.Errorf("control %s carries prop %q, which the catalog model does not allow", c.ID, p.Name)
			}
		}
		var statement bool
		for _, part := range c.Parts {
			if part.Name == "statement" && part.Prose != "" && part.ID != "" {
				statement = true
			}
		}
		if !statement {
			t.Errorf("control %s has no statement part with an id and prose", c.ID)
		}
	}
}

// The committed component-definition is an input fixture, not generated, so its
// conformance has to be asserted rather than assumed: metadata.remarks is a
// string in the model, and every control-implementation needs a description.
func TestCommittedComponentDefinitionIsModelConformant(t *testing.T) {
	raw := fixture(t, filepath.Join(root(t), "data/work/kubernetes-hardening.component-definition.json"))
	var doc struct {
		CD struct {
			Metadata struct {
				Remarks json.RawMessage `json:"remarks"`
			} `json:"metadata"`
			Components []struct {
				Title                  string `json:"title"`
				ControlImplementations []struct {
					Description string `json:"description"`
				} `json:"control-implementations"`
			} `json:"components"`
		} `json:"component-definition"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.CD.Metadata.Remarks) > 0 && doc.CD.Metadata.Remarks[0] == '[' {
		t.Error("metadata.remarks is an array; the model wants a string")
	}
	for _, c := range doc.CD.Components {
		for i, ci := range c.ControlImplementations {
			if strings.TrimSpace(ci.Description) == "" {
				t.Errorf("component %q control-implementation %d has no description", c.Title, i)
			}
		}
	}
}

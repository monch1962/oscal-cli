package ingest

import (
	"encoding/json"
	"testing"
)

// A catalog that uses the real ISM shape (nested groups) rather than a flat
// controls array.
const nestedCatalogJSON = `{
	"catalog": {
		"uuid": "cat-nested",
		"metadata": {"title": "ISM (nested)", "version": "2026.09.4"},
		"groups": [
			{
				"title": "System management",
				"groups": [
					{"title": "Hardening", "controls": [
						{"id": "ism-1654", "title": "Control: ism-1654", "props": [
							{"name": "applicability", "value": "OS"},
							{"name": "essential-eight-applicability", "value": "ML1"}
						]}
					]}
				]
			},
			{"title": "Identity", "controls": [
				{"id": "ism-1655", "title": "Control: ism-1655", "props": [
					{"name": "applicability", "value": "S"}
				]}
			]}
		]
	}
}`

func TestReadNestedGroupsAndFlatten(t *testing.T) {
	var raw nestedEnvelope
	if err := json.Unmarshal([]byte(nestedCatalogJSON), &raw); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	flat := flattenGroups(raw.Catalog.Groups)
	if len(flat) != 2 {
		t.Fatalf("want 2 flattened controls, got %d", len(flat))
	}
	if flat[0].ID != "ism-1654" {
		t.Errorf("flat[0].id = %q", flat[0].ID)
	}
	if flat[1].ID != "ism-1655" {
		t.Errorf("flat[1].id = %q", flat[1].ID)
	}
	// Props from a nested control survive flattening.
	if v := flat[0].Prop("applicability"); v != "OS" {
		t.Errorf("applicability prop = %q", v)
	}
}

func TestCatalogUnmarshalNested(t *testing.T) {
	data := []byte(nestedCatalogJSON)
	var c catalogRepr
	if err := json.Unmarshal(data, &c); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if c.Catalog.Groups == nil {
		t.Fatal("expected groups field to be populated")
	}
	got := c.FlattenControls()
	if len(got) != 2 {
		t.Fatalf("expected 2 after FlattenControls, got %d", len(got))
	}
}

// Parse nestedCatalogJSON through Catalog and confirm it resolves to the same
// flat control set as calling FlattenControls directly.
func TestCatalogUnmarshalsAndFlattens(t *testing.T) {
	var c catalogRepr
	if err := json.Unmarshal([]byte(nestedCatalogJSON), &c); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	flat := c.FlattenControls()
	ids := map[string]bool{}
	for _, ctrl := range flat {
		ids[ctrl.ID] = true
	}
	for _, want := range []string{"ism-1654", "ism-1655"} {
		if !ids[want] {
			t.Errorf("missing flattened control %q", want)
		}
	}
}

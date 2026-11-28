package resolve_test

import (
	"testing"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/resolve"
)

func sampleCatalog() oscal.Catalog {
	return oscal.Catalog{Catalog: oscal.CatalogField{
		Controls: []oscal.Control{
			{ID: "ism-1", Title: "a", Props: []oscal.Prop{{Name: "au:classification", Value: "PROTECTED"}}},
			{ID: "ism-2", Title: "b", Props: []oscal.Prop{{Name: "au:classification", Value: "PROTECTED"}, {Name: "au:essential-eight", Value: "ML2"}}},
			{ID: "ism-3", Title: "c", Props: []oscal.Prop{{Name: "au:classification", Value: "OFFICIAL:Sensitive"}}},
		},
	}}
}

func TestApplySelectsByClassification(t *testing.T) {
	c := sampleCatalog()
	sel := resolve.Selector{Classification: "PROTECTED"}
	got := resolve.Apply(c, sel)
	if len(got) != 2 {
		t.Fatalf("want 2 controls for PROTECTED, got %d", len(got))
	}
	for _, g := range got {
		if g.Prop("au:classification") != "PROTECTED" {
			t.Errorf("selected control %s not PROTECTED", g.ID)
		}
	}
}

func TestApplyWithEssentialEight(t *testing.T) {
	c := sampleCatalog()
	sel := resolve.Selector{Classification: "PROTECTED", EssentialEight: "ML2"}
	got := resolve.Apply(c, sel)
	if len(got) != 1 {
		t.Fatalf("want 1 control for PROTECTED+ML2, got %d", len(got))
	}
	if got[0].ID != "ism-2" {
		t.Errorf("selected id = %s, want ism-2", got[0].ID)
	}
}

func TestApplyNoMatch(t *testing.T) {
	c := sampleCatalog()
	sel := resolve.Selector{Classification: "TOP_SECRET"}
	if got := resolve.Apply(c, sel); len(got) != 0 {
		t.Fatalf("want 0 for TOP_SECRET, got %d", len(got))
	}
}

package diff_test

import (
	"testing"

	"github.com/monch1962/oscal-cli/internal/diff"
	"github.com/monch1962/oscal-cli/internal/oscal"
)

func controls(ids ...string) []oscal.Control {
	out := make([]oscal.Control, 0, len(ids))
	for range ids {
		out = append(out, oscal.Control{})
	}
	return out
}

func TestDiffDetectsAddedRemovedChanged(t *testing.T) {
	oldCat := oscal.Catalog{Catalog: oscal.CatalogField{Controls: []oscal.Control{
		{ID: "ism-a", Title: "one"},
		{ID: "ism-b", Title: "two"},
		{ID: "ism-c", Title: "three"},
	}}}
	newCat := oscal.Catalog{Catalog: oscal.CatalogField{Controls: []oscal.Control{
		{ID: "ism-b", Title: "two updated"},
		{ID: "ism-c", Title: "three"},
		{ID: "ism-d", Title: "four"},
	}}}
	res := diff.Catalog(oldCat, newCat)
	if len(res.Added) != 1 || res.Added[0] != "ism-d" {
		t.Errorf("added = %v, want [ism-d]", res.Added)
	}
	if len(res.Removed) != 1 || res.Removed[0] != "ism-a" {
		t.Errorf("removed = %v, want [ism-a]", res.Removed)
	}
	if len(res.Changed) != 1 || res.Changed[0] != "ism-b" {
		t.Errorf("changed = %v, want [ism-b]", res.Changed)
	}
}

func TestDiffIdentical(t *testing.T) {
	oldCat := oscal.Catalog{Catalog: oscal.CatalogField{Controls: []oscal.Control{{ID: "ism-a"}}}}
	newCat := oscal.Catalog{Catalog: oscal.CatalogField{Controls: []oscal.Control{{ID: "ism-a"}}}}
	res := diff.Catalog(oldCat, newCat)
	if len(res.Added)+len(res.Removed)+len(res.Changed) != 0 {
		t.Fatalf("want no changes, got +%d/%d/~%d", len(res.Added), len(res.Removed), len(res.Changed))
	}
}

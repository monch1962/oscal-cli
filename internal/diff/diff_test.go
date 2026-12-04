package diff_test

import (
	"reflect"
	"testing"

	"github.com/monch1962/oscal-cli/internal/diff"
	"github.com/monch1962/oscal-cli/internal/oscal"
)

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

// TestDiffOutputIsSorted pins the determinism contract: the Added/Removed/
// Changed lists are built from map iteration, which Go randomises per run, so
// without sorting every diff run emits different bytes.
func TestDiffOutputIsSorted(t *testing.T) {
	oldCat := oscal.Catalog{Catalog: oscal.CatalogField{Controls: []oscal.Control{
		{ID: "ism-1", Title: "one"}, {ID: "ism-3", Title: "three"},
		{ID: "ism-5", Title: "five"}, {ID: "ism-7", Title: "seven"},
	}}}
	newCat := oscal.Catalog{Catalog: oscal.CatalogField{Controls: []oscal.Control{
		{ID: "ism-3", Title: "three updated"}, {ID: "ism-7", Title: "seven updated"},
		{ID: "ism-9", Title: "nine"}, {ID: "ism-11", Title: "eleven"},
	}}}
	res := diff.Catalog(oldCat, newCat)
	wantAdded := []string{"ism-11", "ism-9"}
	wantRemoved := []string{"ism-1", "ism-5"}
	wantChanged := []string{"ism-3", "ism-7"}
	if !reflect.DeepEqual(res.Added, wantAdded) {
		t.Errorf("added = %v, want sorted %v", res.Added, wantAdded)
	}
	if !reflect.DeepEqual(res.Removed, wantRemoved) {
		t.Errorf("removed = %v, want sorted %v", res.Removed, wantRemoved)
	}
	if !reflect.DeepEqual(res.Changed, wantChanged) {
		t.Errorf("changed = %v, want sorted %v", res.Changed, wantChanged)
	}
}

package main

import (
	"encoding/json"
	"testing"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/resolve"
)

// TestResolvedCatalogBuildsGroupsFromMergeCustom: when the profile's
// merge.custom names groups, resolvedCatalog emits catalog.groups in declared
// order with each group's controls in the declared with-ids order, and the
// declared group id/title travel through. This is the mechanical contract a
// registry profile relies on to reproduce its resolved catalog byte-for-byte.
func TestResolvedCatalogBuildsGroupsFromMergeCustom(t *testing.T) {
	merge := &resolve.Merge{Custom: &resolve.MergeCustom{Groups: []*resolve.MergeGroup{
		{ID: "cyber-enhanced", Title: "Cyber (enhanced)", WithIds: []string{"c1", "c2"}},
		{ID: "capability", Title: "Capability", WithIds: []string{"d1"}},
	}}}
	controls := []oscal.Control{
		{ID: "c1", Title: "patch", Class: "obligation"},
		{ID: "c2", Title: "legacy"},
		{ID: "d1", Title: "change"},
	}
	cat := resolvedCatalog("profiles/x.profile.oscal.json", resolve.Metadata{}, merge, controls).Catalog

	if len(cat.Groups) != 2 {
		t.Fatalf("got %d groups, want 2", len(cat.Groups))
	}
	if cat.Groups[0].ID != "cyber-enhanced" || cat.Groups[0].Title != "Cyber (enhanced)" {
		t.Errorf("group 0 id/title lost: %+v", cat.Groups[0])
	}
	if len(cat.Groups[0].Controls) != 2 || cat.Groups[0].Controls[0].ID != "c1" || cat.Groups[0].Controls[1].ID != "c2" {
		t.Errorf("group 0 control order/identity wrong: %+v", cat.Groups[0].Controls)
	}
	if len(cat.Groups[1].Controls) != 1 || cat.Groups[1].Controls[0].ID != "d1" {
		t.Errorf("group 1 controls wrong: %+v", cat.Groups[1].Controls)
	}
	if len(cat.Controls) != 0 {
		t.Errorf("flat remainder should be empty when all controls are placed: %+v", cat.Controls)
	}
}

// TestResolvedCatalogKeepsUnplacedControlsFlat: a resolved control that
// merge.custom does not place into any named group must still appear in the
// flat remainder, so a withdrawn id never silently vanishes from the assessed
// set.
func TestResolvedCatalogKeepsUnplacedControlsFlat(t *testing.T) {
	merge := &resolve.Merge{Custom: &resolve.MergeCustom{Groups: []*resolve.MergeGroup{
		{ID: "g", Title: "G", WithIds: []string{"c1"}},
	}}}
	controls := []oscal.Control{{ID: "c1", Title: "one"}, {ID: "c2", Title: "unplaced"}}
	cat := resolvedCatalog("p.json", resolve.Metadata{}, merge, controls).Catalog

	if len(cat.Groups) != 1 || len(cat.Groups[0].Controls) != 1 {
		t.Fatalf("group wrong: %+v", cat.Groups)
	}
	if len(cat.Controls) != 1 || cat.Controls[0].ID != "c2" {
		t.Errorf("unplaced control not in flat remainder: %+v", cat.Controls)
	}
}

// TestResolvedCatalogWithoutMergeStaysFlat: a profile with no merge.custom
// keeps the original flat catalog.controls form (no groups), so existing
// resolve output bytes are unchanged — the compatibility contract.
func TestResolvedCatalogWithoutMergeStaysFlat(t *testing.T) {
	controls := []oscal.Control{{ID: "a", Title: "A"}, {ID: "b", Title: "B"}}
	cat := resolvedCatalog("p.json", resolve.Metadata{}, nil, controls).Catalog
	if len(cat.Groups) != 0 {
		t.Errorf("no merge should emit no groups, got %d", len(cat.Groups))
	}
	if len(cat.Controls) != 2 || cat.Controls[0].ID != "a" {
		t.Fatalf("flat controls wrong: %+v", cat.Controls)
	}
}

// TestResolvedCatalogForwardsProfileMetadata: the profile's optional title,
// last-modified/published, and props are forwarded onto the emitted catalog
// (falling back to generic defaults when absent). This is how an authored
// profile stamps its own identity + registry tags without the CLI knowing it.
func TestResolvedCatalogForwardsProfileMetadata(t *testing.T) {
	meta := resolve.Metadata{
		Title:        "Essential Energy — s.8A(2)(a)-(b) (resolved set)",
		Version:      "2026-12",
		Published:    "2026-12-15T00:00:00Z",
		LastModified: "2026-12-15T00:00:00Z",
		Props: []oscal.Prop{
			{Name: "status", Value: "unofficial"},
			{Name: "resolved-from", Value: "essential-energy-vuln-patch"},
		},
	}
	cat := resolvedCatalog("p.json", meta, nil, []oscal.Control{{ID: "a", Title: "A"}}).Catalog

	if cat.Metadata.Title != meta.Title {
		t.Errorf("title not forwarded: %q", cat.Metadata.Title)
	}
	if cat.Metadata.Version != "2026-12" {
		t.Errorf("version not forwarded: %q", cat.Metadata.Version)
	}
	if cat.Metadata.LastModified != "2026-12-15T00:00:00Z" {
		t.Errorf("last-modified not forwarded: %q", cat.Metadata.LastModified)
	}
	if len(cat.Metadata.Props) != 2 || cat.Metadata.Props[0].Name != "status" {
		t.Errorf("props not forwarded: %+v", cat.Metadata.Props)
	}
}

// TestResolvedCatalogPreservesControlFidelity: the emitted catalog carries the
// full control content the source shipped — class, links, parts with their own
// props — so nothing is dropped on the way to the resolved form.
func TestResolvedCatalogPreservesControlFidelity(t *testing.T) {
	controls := []oscal.Control{{
		ID:    "threat-1l",
		Title: "Vulnerability monitoring",
		Class: "practice",
		Props: []oscal.Prop{{Name: "domain", Value: "THREAT"}},
		Links: []oscal.Link{{HRef: "#ref-1", Rel: "reference", Text: "ISM"}},
		Parts: []oscal.Part{{ID: "smt", Name: "statement", Class: "obligation-statement",
			Props: []oscal.Prop{{Name: "citation", Value: "Rules, s.8A"}}, Prose: "body"}},
	}}
	cat := resolvedCatalog("p.json", resolve.Metadata{}, nil, controls).Catalog
	c := cat.Controls[0]

	if c.Class != "practice" {
		t.Errorf("class dropped: %q", c.Class)
	}
	if len(c.Links) != 1 || c.Links[0].HRef != "#ref-1" {
		t.Errorf("links dropped: %+v", c.Links)
	}
	p := c.Parts[0]
	if p.Class != "obligation-statement" || len(p.Props) != 1 {
		t.Errorf("part class/props dropped: %+v", p)
	}
}

// TestResolvedCatalogJSONIsIndentedDeterministic: resolvedCatalogJSON renders
// the same catalog identically across calls — the determinism contract a
// registry's drift gate relies on.
func TestResolvedCatalogJSONIsIndentedDeterministic(t *testing.T) {
	controls := []oscal.Control{{ID: "a", Title: "A"}, {ID: "b", Title: "B"}}
	meta := resolve.Metadata{Title: "t", Version: "v", LastModified: "2026-12-15T00:00:00Z"}
	b1, err := resolvedCatalogJSON("p.json", meta, nil, controls)
	if err != nil {
		t.Fatal(err)
	}
	b2, err := resolvedCatalogJSON("p.json", meta, nil, controls)
	if err != nil {
		t.Fatal(err)
	}
	if string(b1) != string(b2) {
		t.Error("resolvedCatalogJSON not byte-deterministic")
	}
	if !json.Valid(b1) {
		t.Error("resolvedCatalogJSON output not valid JSON")
	}
}

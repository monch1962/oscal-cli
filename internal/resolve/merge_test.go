package resolve_test

import (
	"testing"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/resolve"
)

// TestResolveMergeCombinesDeduplicatesAcrossImports: with the default (flat)
// merge, a control with the same id appearing in two imports must be merged
// into ONE entry, not duplicated. This is the NIST merge/combine behaviour.
func TestResolveMergeFlatDeduplicatesAcrossImports(t *testing.T) {
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "a.json", Include: []*resolve.Select{{WithIDs: []string{"c1", "c2"}}}},
				{Href: "b.json", Include: []*resolve.Select{{WithIDs: []string{"c2", "c3"}}}},
			},
		},
	}
	docs := map[string]oscal.Catalog{
		"a.json": makeDoc(oscal.Control{ID: "c1", Title: "one"}, oscal.Control{ID: "c2", Title: "two"}),
		"b.json": makeDoc(oscal.Control{ID: "c2", Title: "two-b"}, oscal.Control{ID: "c3", Title: "three"}),
	}
	// The CLI emits a flat OSCAL catalog (no merge element), so the default
	// merge = combine duplicates: c2 appears once.
	res, err := resolve.Resolve(profile, fakeLoader(docs))
	noErr(t, err)
	if len(res) != 3 {
		t.Fatalf("flat merge should dedupe c2: got %d controls (%v), want 3", len(res), idsOf(res))
	}
	seen := map[string]int{}
	for _, c := range res {
		seen[c.ID]++
	}
	if seen["c2"] != 1 {
		t.Errorf("c2 appeared %d times, want 1 (deduped): %v", seen["c2"], idsOf(res))
	}
	// first-import wins for the merged control's content
	for _, c := range res {
		if c.ID == "c2" && c.Title != "two" {
			t.Errorf("merged c2 title = %q, want the first import's %q", c.Title, "two")
		}
	}
}

// TestResolveMergeKeepsOrderAcrossImports: deduping must not reorder the first
// appearance; import order then selection order within each import holds.
func TestResolveMergeFlatPreservesFirstAppearanceOrder(t *testing.T) {
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "a.json", Include: []*resolve.Select{{WithIDs: []string{"x1", "x2"}}}},
				{Href: "b.json", Include: []*resolve.Select{{WithIDs: []string{"x1", "x3"}}}},
			},
		},
	}
	docs := map[string]oscal.Catalog{
		"a.json": makeDoc(oscal.Control{ID: "x1"}, oscal.Control{ID: "x2"}),
		"b.json": makeDoc(oscal.Control{ID: "x1"}, oscal.Control{ID: "x3"}),
	}
	res, err := resolve.Resolve(profile, fakeLoader(docs))
	noErr(t, err)
	want := []string{"x1", "x2", "x3"}
	for i, id := range want {
		if res[i].ID != id {
			t.Fatalf("order[%d] = %q, want %q (first-appearance): %v", i, res[i].ID, id, idsOf(res))
		}
	}
}

// TestResolveMergeCustomGrouping: merge.custom places selected controls into
// named groups (the NIST custom/insert-controls directive), still one flat
// control list but tagged by group.
func TestResolveMergeCustomGrouping(t *testing.T) {
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "c.json", Include: []*resolve.Select{{WithIDs: []string{"a1", "a2"}}}},
			},
			Merge: &resolve.Merge{
				Custom: &resolve.MergeCustom{
					Groups: []*resolve.MergeGroup{
						{Title: "Cyber", WithIds: []string{"a1"}},
						{Title: "Physical", WithIds: []string{"a2"}},
					},
				},
			},
		},
	}
	docs := map[string]oscal.Catalog{
		"c.json": makeDoc(oscal.Control{ID: "a1", Title: "cyber ctrl"}, oscal.Control{ID: "a2", Title: "physical ctrl"}),
	}
	res, err := resolve.Resolve(profile, fakeLoader(docs))
	noErr(t, err)
	if len(res) != 2 {
		t.Fatalf("custom grouping got %d controls, want 2: %v", len(res), idsOf(res))
	}
	// group assignment rides on a prop so downstream tooling can render it
	by := map[string]string{}
	for _, c := range res {
		by[c.ID] = c.Prop("x-group")
	}
	if by["a1"] != "Cyber" || by["a2"] != "Physical" {
		t.Errorf("custom grouping not applied: %v", by)
	}
}

// TestResolveMergeAsIsGroups(): merge.as-is retains each import's provenance
// as a group tag instead of a flat first-appearance merge.
func TestResolveMergeAsIsGroups(t *testing.T) {
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "a.json", Include: []*resolve.Select{{WithIDs: []string{"c1"}}}},
				{Href: "b.json", Include: []*resolve.Select{{WithIDs: []string{"c2"}}}},
			},
			Merge: &resolve.Merge{AsIs: true},
		},
	}
	docs := map[string]oscal.Catalog{
		"a.json": makeDoc(oscal.Control{ID: "c1"}),
		"b.json": makeDoc(oscal.Control{ID: "c2"}),
	}
	res, err := resolve.Resolve(profile, fakeLoader(docs))
	noErr(t, err)
	if len(res) != 2 {
		t.Fatalf("as-is merge got %d controls, want 2: %v", len(res), idsOf(res))
	}
	// each control tagged with its source import group
	for _, c := range res {
		g := c.Prop("x-group")
		if g == "" {
			t.Errorf("as-is merge left control %s without a group tag", c.ID)
		}
	}
}

// TestResolveMergeCustomNISTInsertControls: a custom group that selects its
// controls via the NIST profile-schema form (group.insert-controls[].include-
// controls[].with-ids) places the controls into the named group — the shape a
// NIST-valid profile uses, so the profile passes the pinned schema headline.
func TestResolveMergeCustomNISTInsertControls(t *testing.T) {
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "c.json", Include: []*resolve.Select{{WithIDs: []string{"a1", "a2"}}}},
			},
			Merge: &resolve.Merge{
				Custom: &resolve.MergeCustom{
					Groups: []*resolve.MergeGroup{
						{ID: "cyber", Title: "Cyber", InsertControls: []resolve.InsertControls{
							{IncludeControls: []struct {
								WithIds []string `json:"with-ids,omitempty"`
							}{{WithIds: []string{"a1"}}}},
						}},
					},
				},
			},
		},
	}
	docs := map[string]oscal.Catalog{
		"c.json": makeDoc(oscal.Control{ID: "a1", Title: "cyber ctrl"}, oscal.Control{ID: "a2", Title: "other"}),
	}
	res, err := resolve.Resolve(profile, fakeLoader(docs))
	noErr(t, err)
	if len(res) != 2 {
		t.Fatalf("got %d controls, want 2", len(res))
	}
	if got := res[0].Prop("x-group"); got != "Cyber" {
		t.Errorf("NIST insert-controls group tag = %q, want Cyber", got)
	}
}

// TestResolveMergeCombineOffKeepsDuplicates: combine=false (the rare case)
// keeps same-id controls from different imports as separate rows.
func TestResolveMergeCombineOffKeepsDuplicates(t *testing.T) {
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "a.json", Include: []*resolve.Select{{WithIDs: []string{"c1"}}}},
				{Href: "b.json", Include: []*resolve.Select{{WithIDs: []string{"c1"}}}},
			},
			Merge: &resolve.Merge{Combine: func(b bool) *bool { return &b }(false)},
		},
	}
	docs := map[string]oscal.Catalog{
		"a.json": makeDoc(oscal.Control{ID: "c1", Title: "first"}),
		"b.json": makeDoc(oscal.Control{ID: "c1", Title: "second"}),
	}
	res, err := resolve.Resolve(profile, fakeLoader(docs))
	noErr(t, err)
	if len(res) != 2 {
		t.Fatalf("combine=false should keep both duplicate rows: got %d (%v)", len(res), idsOf(res))
	}
}

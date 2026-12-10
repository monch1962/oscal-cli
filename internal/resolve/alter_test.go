package resolve_test

import (
	"testing"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/resolve"
)

// TestResolveAlterAddsProp: an alter.adds prop is attached to the targeted
// control at resolution time (the crosswalk use-case).
func TestResolveAlterAddsProp(t *testing.T) {
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "c.json", Include: []*resolve.Select{{WithIDs: []string{"CIRMP-S8B"}}}},
			},
			Modify: &resolve.Modify{
				Alters: []resolve.Alter{
					{
						ControlID: "CIRMP-S8B",
						Adds: []resolve.Addition{
							{Props: []oscal.Prop{{Name: "aescsf-contributes-to", Value: "access-1h,access-1i"}}},
						},
					},
				},
			},
		},
	}
	docs := map[string]oscal.Catalog{
		"c.json": makeDoc(oscal.Control{ID: "CIRMP-S8B", Title: "credential compromise"}),
	}
	res, err := resolve.Resolve(profile, fakeLoader(docs))
	noErr(t, err)
	if len(res) != 1 {
		t.Fatalf("got %d controls, want 1", len(res))
	}
	if got := res[0].Prop("aescsf-contributes-to"); got != "access-1h,access-1i" {
		t.Errorf("alter did not add the crosswalk prop: %q", got)
	}
}

// TestResolveAlterAddsTitle: an alter.adds.title changes the control's title.
func TestResolveAlterAddsTitle(t *testing.T) {
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "c.json", Include: []*resolve.Select{{WithIDs: []string{"c1"}}}},
			},
			Modify: &resolve.Modify{
				Alters: []resolve.Alter{
					{ControlID: "c1", Adds: []resolve.Addition{{Title: "Tailored title"}}},
				},
			},
		},
	}
	docs := map[string]oscal.Catalog{
		"c.json": makeDoc(oscal.Control{ID: "c1", Title: "original"}),
	}
	res, err := resolve.Resolve(profile, fakeLoader(docs))
	noErr(t, err)
	if res[0].Title != "Tailored title" {
		t.Errorf("alter.adds.title did not apply: %q", res[0].Title)
	}
}

// TestResolveAlterRemovesByID: an alter.removes by-id drops a part.
func TestResolveAlterRemovesByID(t *testing.T) {
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "c.json", Include: []*resolve.Select{{WithIDs: []string{"c1"}}}},
			},
			Modify: &resolve.Modify{
				Alters: []resolve.Alter{
					{
						ControlID: "c1",
						Removes:   []resolve.Removal{{ByID: "guidance"}},
					},
				},
			},
		},
	}
	docs := map[string]oscal.Catalog{
		"c.json": makeDoc(oscal.Control{
			ID:    "c1",
			Props: []oscal.Prop{{Name: "mer", Value: "x"}},
			Parts: []oscal.Part{{ID: "guidance", Name: "guidance", Prose: "remove me"}},
		}),
	}
	res, err := resolve.Resolve(profile, fakeLoader(docs))
	noErr(t, err)
	for _, p := range res[0].Parts {
		if p.ID == "guidance" {
			t.Errorf("alter.removes by-id did not drop the guidance part")
		}
	}
}

// TestResolveAlterRemovesByClass: an alter.removes by-class drops every prop
// with that class.
func TestResolveAlterRemovesByClass(t *testing.T) {
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "c.json", Include: []*resolve.Select{{WithIDs: []string{"c1"}}}},
			},
			Modify: &resolve.Modify{
				Alters: []resolve.Alter{
					{ControlID: "c1", Removes: []resolve.Removal{{ByClass: "class"}}},
				},
			},
		},
	}
	// the catalog model has no class on Prop; model removal by class using a
	// prop whose name carries a class token, mirroring OSCAL's "remove all the
	// props that declare this class" — here we drop props named class:legacy.
	docs := map[string]oscal.Catalog{
		"c.json": makeDoc(oscal.Control{
			ID: "c1",
			Props: []oscal.Prop{
				{Name: "class:legacy", Value: "old"},
				{Name: "keep", Value: "new"},
			},
		}),
	}
	res, err := resolve.Resolve(profile, fakeLoader(docs))
	noErr(t, err)
	for _, p := range res[0].Props {
		if p.Name == "class:legacy" {
			t.Errorf("alter.removes by-class left class:legacy prop behind")
		}
	}
}

// TestResolveAlterRemovesByName: removes.by-name drops props with that name.
func TestResolveAlterRemovesByName(t *testing.T) {
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "c.json", Include: []*resolve.Select{{WithIDs: []string{"c1"}}}},
			},
			Modify: &resolve.Modify{
				Alters: []resolve.Alter{
					{ControlID: "c1", Removes: []resolve.Removal{{ByName: "status"}}},
				},
			},
		},
	}
	docs := map[string]oscal.Catalog{
		"c.json": makeDoc(oscal.Control{
			ID: "c1",
			Props: []oscal.Prop{
				{Name: "status", Value: "draft"},
				{Name: "keep", Value: "yeah"},
			},
		}),
	}
	res, err := resolve.Resolve(profile, fakeLoader(docs))
	noErr(t, err)
	for _, p := range res[0].Props {
		if p.Name == "status" {
			t.Errorf("alter.removes by-name left status prop behind")
		}
		if p.Name == "keep" {
			return // passed
		}
	}
	t.Fatalf("keep prop was also removed: %v", res[0].Props)
}

// TestResolveAlterRemovesPartByName: removes.by-name drops parts by name, the
// by-name path over a part (the removeParts by-id path is covered above).
func TestResolveAlterRemovesPartByName(t *testing.T) {
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "c.json", Include: []*resolve.Select{{WithIDs: []string{"c1"}}}},
			},
			Modify: &resolve.Modify{
				Alters: []resolve.Alter{
					{ControlID: "c1", Removes: []resolve.Removal{{ByName: "objective"}}},
				},
			},
		},
	}
	docs := map[string]oscal.Catalog{
		"c.json": makeDoc(oscal.Control{
			ID: "c1",
			Parts: []oscal.Part{
				{ID: "stmt", Name: "statement", Prose: "keep"},
				{ID: "obj", Name: "objective", Prose: "drop"},
			},
		}),
	}
	res, err := resolve.Resolve(profile, fakeLoader(docs))
	noErr(t, err)
	if len(res) != 1 {
		t.Fatalf("expected 1 control, got %d", len(res))
	}
	if len(res[0].Parts) != 1 || res[0].Parts[0].Name != "statement" {
		t.Errorf("removes.by-name should keep only the statement part, got %+v", res[0].Parts)
	}
}

// TestResolveAlterTargetsUnselectedIsError: an alter whose control-id is not
// selected by any import must not silently pass.
func TestResolveAlterTargetsUnselectedIsError(t *testing.T) {
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "c.json", Include: []*resolve.Select{{WithIDs: []string{"c1"}}}},
			},
			Modify: &resolve.Modify{
				Alters: []resolve.Alter{{ControlID: "ghost", Adds: []resolve.Addition{{Title: "x"}}}},
			},
		},
	}
	docs := map[string]oscal.Catalog{"c.json": makeDoc(oscal.Control{ID: "c1"})}
	res, err := resolve.Resolve(profile, fakeLoader(docs))
	// strict: an alter to a control not in scope is an error, not silently
	// ignored (mirrors the anti-dangling-reference gate).
	if err == nil {
		// noErr does not apply; this branch should NOT be reached — report
		t.Fatalf("expected error altering unselected control, got %d controls and nil err", len(res))
	}
}

package resolve_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/monch1962/oscal-cli/internal/resolve"
)

// TestResolveNestedProfileImport: a profile can import ANOTHER profile; the
// import's selection then applies to the nested profile's RESOLVED control
// set, and modifications (alters) from the nested profile carry through.
func TestResolveNestedProfileImport(t *testing.T) {
	dir := t.TempDir()

	// catalogue with three controls
	writeFixture(t, dir, "catalog.json", `{"catalog":{"uuid":"a","metadata":{"title":"c","version":"1"},
		"controls":[
			{"id":"c1","title":"one"},
			{"id":"c2","title":"two"},
			{"id":"c3","title":"three"}]}}`)

	// nested profile: selects c1,c2 and alters c1's title
	writeFixture(t, dir, "sub.profile.json", `{"profile":{"uuid":"s","metadata":{"title":"sub","version":"1"},
		"imports":[{"href":"catalog.json","include-controls":[{"with-ids":["c1","c2"]}]}],
		"modify":{"alters":[{"control-id":"c1","adds":[{"title":"one (tailored)"}]}]}}}`)

	// parent profile imports the nested PROFILE, selecting only c1 from it
	parent := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "sub.profile.json", Include: []*resolve.Select{{WithIDs: []string{"c1"}}}},
			},
		},
	}

	res, err := resolve.ResolveAt(dir, parent)
	noErr(t, err)
	if len(res) != 1 {
		t.Fatalf("parent should see only c1 from the nested resolved set, got %d (%v)", len(res), idsOf(res))
	}
	if res[0].ID != "c1" {
		t.Fatalf("got %q, want c1", res[0].ID)
	}
	if res[0].Title != "one (tailored)" {
		t.Errorf("nested profile's alter did not carry through: title=%q", res[0].Title)
	}
}

// TestResolveIncludeAll: an import with include-all selects the entire
// catalogue, minus any exclude-controls.
func TestResolveSelectsIncludeAll(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir, "catalog.json", `{"catalog":{"uuid":"a","metadata":{"title":"c","version":"1"},
		"controls":[{"id":"c1"},{"id":"c2"},{"id":"c3"}]}}`)
	p := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "catalog.json", IncludeAll: true, Exclude: []*resolve.Select{{WithIDs: []string{"c2"}}}},
			},
		},
	}
	res, err := resolve.ResolveAt(dir, p)
	noErr(t, err)
	if len(res) != 2 {
		t.Fatalf("include-all minus c2 should be 2 controls, got %v", idsOf(res))
	}
}

// TestResolveSelectsByMatching: a with-ids selection may use a wildcard
// pattern (matching) to bring in every control whose id matches.
func TestResolveSelectsByMatching(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir, "catalog.json", `{"catalog":{"uuid":"a","metadata":{"title":"c","version":"1"},
		"controls":[{"id":"access-1a"},{"id":"access-2b"},{"id":"architecture-9c"}]}}`)
	p := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "catalog.json", Include: []*resolve.Select{{Match: []string{"access-*"}}}},
			},
		},
	}
	res, err := resolve.ResolveAt(dir, p)
	noErr(t, err)
	if len(res) != 2 {
		t.Fatalf("matching access-* should select 2 controls, got %v", idsOf(res))
	}
	for _, c := range res {
		if len(c.ID) < 7 || c.ID[:6] != "access" {
			t.Errorf("matching selected an out-of-pattern control %q", c.ID)
		}
	}
}

// TestResolveSelectsWithChildControls: with-child-controls:no drops any
// control that is a child (has a dotted id tail) when its parent is selected.
func TestResolveSelectsWithChildControls(t *testing.T) {
	dir := t.TempDir()
	writeFixture(t, dir, "catalog.json", `{"catalog":{"uuid":"a","metadata":{"title":"c","version":"1"},
		"controls":[{"id":"ac-1"},{"id":"ac-1.1"},{"id":"ac-1.2"},{"id":"other"}]}}`)
	p := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "catalog.json", Include: []*resolve.Select{{WithIDs: []string{"ac-1"}, WithChildControls: "no"}}},
			},
		},
	}
	res, err := resolve.ResolveAt(dir, p)
	noErr(t, err)
	if len(res) != 1 || res[0].ID != "ac-1" {
		t.Fatalf("with-child-controls:no should keep only ac-1, got %v", idsOf(res))
	}
}

func writeFixture(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

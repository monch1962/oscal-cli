package resolve_test

import (
	"testing"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/resolve"
)

// makeDoc builds an OSCAL catalog document from a control list, so a fake
// loader can hand the resolver a "sibling catalogue" without touching disk.
func makeDoc(controls ...oscal.Control) oscal.Catalog {
	return oscal.Catalog{Catalog: oscal.CatalogField{
		Metadata: oscal.Metadata{Title: "sibling", Version: "1"},
		Controls: controls,
	}}
}

func noErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// loader resolves import hrefs to catalog documents for the test.
func fakeLoader(docs map[string]oscal.Catalog) resolve.Loader {
	return func(href string) ([]oscal.Control, error) {
		d, ok := docs[href]
		if !ok {
			// empty; caller handles missing in the CLI layer. Return nil, nil
			// would be a silent gap, so surface it as an error like production.
			return nil, &resolve.MissingImportError{Href: href}
		}
		return d.Catalog.Controls, nil
	}
}

func TestResolveSelectsAcrossTwoCatalogs(t *testing.T) {
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{Href: "cirmp.catalog.json", Include: []*resolve.Select{{WithIDs: []string{"CIRMP-S6", "CIRMP-S7"}}}},
				{Href: "aescsf.catalog.json", Include: []*resolve.Select{{WithIDs: []string{"access-1h", "access-1i"}}}},
			},
		},
	}
	docs := map[string]oscal.Catalog{
		"cirmp.catalog.json": makeDoc(
			oscal.Control{ID: "CIRMP-S6", Title: "material risk"},
			oscal.Control{ID: "CIRMP-S7", Title: "all hazards"},
			oscal.Control{ID: "CIRMP-S8", Title: "cyber"},
		),
		"aescsf.catalog.json": makeDoc(
			oscal.Control{ID: "access-1h", Title: "mfa"},
			oscal.Control{ID: "access-1i", Title: "mfa for all"},
			oscal.Control{ID: "access-9z", Title: "unselected"},
		),
	}

	got, err := resolve.Resolve(profile, fakeLoader(docs))
	noErr(t, err)

	want := map[string]bool{"CIRMP-S6": true, "CIRMP-S7": true, "access-1h": true, "access-1i": true}
	if len(got) != len(want) {
		t.Fatalf("resolved %d controls, want %d: ids=%v", len(got), len(want), idsOf(got))
	}
	for _, c := range got {
		if !want[c.ID] {
			t.Errorf("unexpected selected control %q", c.ID)
		}
	}
	// order preserves import order, then selection order within each import
	if got[0].ID != "CIRMP-S6" || got[1].ID != "CIRMP-S7" {
		t.Errorf("unexpected order: %v", idsOf(got))
	}
}

func TestResolveExcludeRemovesFromSelected(t *testing.T) {
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{
				{
					Href:    "cirmp.catalog.json",
					Include: []*resolve.Select{{WithIDs: []string{"CIRMP-S6", "CIRMP-S7"}}},
					Exclude: []*resolve.Select{{WithIDs: []string{"CIRMP-S6"}}},
				},
			},
		},
	}
	docs := map[string]oscal.Catalog{
		"cirmp.catalog.json": makeDoc(
			oscal.Control{ID: "CIRMP-S6", Title: "material risk"},
			oscal.Control{ID: "CIRMP-S7", Title: "all hazards"},
		),
	}
	got, err := resolve.Resolve(profile, fakeLoader(docs))
	noErr(t, err)
	if len(got) != 1 || got[0].ID != "CIRMP-S7" {
		t.Fatalf("exclude failed: got %v", idsOf(got))
	}
}

func TestResolveImportAll(t *testing.T) {
	// an import with no include/exclude selects the entire catalogue
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{{Href: "soci.catalog.json"}},
		},
	}
	docs := map[string]oscal.Catalog{
		"soci.catalog.json": makeDoc(
			oscal.Control{ID: "SOCI-30AC"}, oscal.Control{ID: "SOCI-30AD"}, oscal.Control{ID: "SOCI-30AE"},
		),
	}
	got, err := resolve.Resolve(profile, fakeLoader(docs))
	noErr(t, err)
	if len(got) != 3 {
		t.Fatalf("import-all resolved %d, want 3: %v", len(got), idsOf(got))
	}
}

func TestResolveMissingImportErrors(t *testing.T) {
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{{Href: "missing.catalog.json"}},
		},
	}
	_, err := resolve.Resolve(profile, fakeLoader(map[string]oscal.Catalog{}))
	if err == nil {
		t.Fatal("expected error for missing import, got nil")
	}
}

func TestResolveSkipsUnresolvableImport(t *testing.T) {
	// per-import resilience: an import that fails to load yields an error
	// (strict, not silent empty), so a wrong href can never silently shrink
	// the assessed list.
	profile := resolve.Profile{
		Profile: resolve.ProfileBody{
			Imports: []resolve.Import{{Href: "nope.json"}},
		},
	}
	_, err := resolve.Resolve(profile, fakeLoader(map[string]oscal.Catalog{}))
	if err == nil {
		t.Fatal("strict resolver must fail on an unresolvable import")
	}
}

func idsOf(controls []oscal.Control) []string {
	out := make([]string, len(controls))
	for i, c := range controls {
		out[i] = c.ID
	}
	return out
}

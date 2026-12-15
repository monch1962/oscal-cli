package main

// Test-first for the profile authoring verb: turn a catalog + a control pick
// list into an OSCAL profile that imports that catalog and selects those
// controls — the author↔resolve symmetry. Every selected control must exist in
// the referenced catalog (anti-dangling gate), or the authoring fails loudly.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/resolve"
)

// writeTempFile writes content to an absolute path (used for catalog fixtures).
func writeTempFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o600)
}

// writeTempCatalog writes a catalog fixture to a temp file and returns its
// path.
func writeTempCatalog(t *testing.T, doc string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "cat.catalog.json")
	if err := writeTempFile(p, doc); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestProfileAuthorBuildsImportSelection(t *testing.T) {
	cat := `{"catalog":{"uuid":"c1","metadata":{"title":"c","version":"1"},
	  "controls":[
	    {"id":"CIRMP-S6","title":"Material risk"},
	    {"id":"CIRMP-S7","title":"All hazards"},
	    {"id":"CIRMP-S8","title":"Cyber hazards"}]}}`
	file := writeTempCatalog(t, cat)

	doc, err := profileAuthor(ProfileOptions{
		Catalog:    file,
		Title:      "Electricity supplier baseline",
		Version:    "2026-12",
		ControlIDs: []string{"CIRMP-S6", "CIRMP-S8"},
	})
	if err != nil {
		t.Fatal(err)
	}
	var out struct {
		Profile struct {
			UUID    string `json:"uuid"`
			Imports []struct {
				Href    string `json:"href"`
				Include []struct {
					WithIDs []string `json:"with-ids"`
				} `json:"include-controls"`
			} `json:"imports"`
		} `json:"profile"`
	}
	if err := json.Unmarshal(doc, &out); err != nil {
		t.Fatalf("profile is not valid JSON: %v\n%s", err, doc)
	}
	if out.Profile.UUID == "" {
		t.Error("profile has no uuid")
	}
	if len(out.Profile.Imports) != 1 || out.Profile.Imports[0].Href != filepath.Base(file) {
		t.Errorf("imports = %+v, want one import referencing the catalog basename", out.Profile.Imports)
	}
	if len(out.Profile.Imports[0].Include) == 0 {
		t.Fatal("no include-controls selection")
	}
	got := strings.Join(out.Profile.Imports[0].Include[0].WithIDs, ",")
	if got != "CIRMP-S6,CIRMP-S8" {
		t.Errorf("with-ids = %v, want [CIRMP-S6 CIRMP-S8]", got)
	}
}

func TestProfileAuthorRejectsDanglingSelection(t *testing.T) {
	cat := `{"catalog":{"uuid":"c1","metadata":{"title":"c","version":"1"},
	  "controls":[{"id":"CIRMP-S6","title":"Material risk"}]}}`
	file := writeTempCatalog(t, cat)
	_, err := profileAuthor(ProfileOptions{
		Catalog:    file,
		Title:      "b",
		Version:    "1",
		ControlIDs: []string{"CIRMP-S6", "NOPE-X"},
	})
	if err == nil || !strings.Contains(err.Error(), "NOPE-X") {
		t.Fatalf("expected an error naming the dangling control, got: %v", err)
	}
}

// --- multi-catalogue + bespoke authoring (the wizard's phase-1 engine) ---

func writeTempCatalogNamed(t *testing.T, name, doc string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := writeTempFile(p, doc); err != nil {
		t.Fatal(err)
	}
	return p
}

const ismCat = `{"catalog":{"uuid":"ism","metadata":{"title":"ISM controls","version":"1"},
  "controls":[
    {"id":"ism-1","title":"Logging"},
    {"id":"ism-2","title":"Identity"}]}}`

const aesscat = `{"catalog":{"uuid":"aes","metadata":{"title":"AESCSF","version":"2"},
  "controls":[
    {"id":"threat-1l","title":"Vuln monitoring"},
    {"id":"asset-3d","title":"Asset inventory"}]}}`

// TestProfileAuthorMultiEmitsImports: two catalogues become two imports in the
// order the wizard listed them, each selecting only that catalogue's controls.
func TestProfileAuthorMultiEmitsImports(t *testing.T) {
	a := writeTempCatalogNamed(t, "ism.catalog.json", ismCat)
	b := writeTempCatalogNamed(t, "aescsf.catalog.json", aesscat)

	doc, err := profileAuthorMulti(ProfilePicks{
		Title:   "Combined baseline",
		Version: "2026-12",
		Catalogues: []CataloguePick{
			{Path: a, ControlIDs: []string{"ism-1", "ism-2"}},
			{Path: b, ControlIDs: []string{"threat-1l"}},
		},
	})
	if err != nil {
		t.Fatalf("profileAuthorMulti: %v", err)
	}
	var out struct {
		Profile struct {
			Imports []struct {
				Href    string `json:"href"`
				Include []struct {
					WithIDs []string `json:"with-ids"`
				} `json:"include-controls"`
			} `json:"imports"`
			Merge struct {
				Custom struct {
					Groups []struct{} `json:"groups"`
				} `json:"custom"`
			} `json:"merge"`
		} `json:"profile"`
	}
	if err := json.Unmarshal(doc, &out); err != nil {
		t.Fatalf("profile is not valid JSON: %v\n%s", err, doc)
	}
	if len(out.Profile.Imports) != 2 {
		t.Fatalf("got %d imports, want 2\n%s", len(out.Profile.Imports), doc)
	}
	if out.Profile.Imports[0].Href != "ism.catalog.json" ||
		out.Profile.Imports[1].Href != "aescsf.catalog.json" {
		t.Errorf("import hrefs = %q, %q; want ism then aescsf order", out.Profile.Imports[0].Href, out.Profile.Imports[1].Href)
	}
	got0 := strings.Join(out.Profile.Imports[0].Include[0].WithIDs, ",")
	got1 := strings.Join(out.Profile.Imports[1].Include[0].WithIDs, ",")
	if got0 != "ism-1,ism-2" || got1 != "threat-1l" {
		t.Errorf("with-ids per import = (%s) / (%s)", got0, got1)
	}
	// More than one source -> a merge.custom is auto-added so resolve groups by
	// the same sources the wizard showed.
	if len(out.Profile.Merge.Custom.Groups) != 2 {
		t.Errorf("multi-source profile should carry a merge.custom with a group per source, got %d groups", len(out.Profile.Merge.Custom.Groups))
	}
}

// TestProfileAuthorMultiRejectsDangling: the anti-dangling gate applies per
// catalogue — a pick in one catalogue that its catalogue does not carry fails.
func TestProfileAuthorMultiRejectsDangling(t *testing.T) {
	a := writeTempCatalogNamed(t, "ism.catalog.json", ismCat)
	b := writeTempCatalogNamed(t, "aescsf.catalog.json", aesscat)
	_, err := profileAuthorMulti(ProfilePicks{
		Title: "b", Version: "1",
		Catalogues: []CataloguePick{
			{Path: a, ControlIDs: []string{"ism-1", "NOPE-X"}},
			{Path: b, ControlIDs: []string{"threat-1l"}},
		},
	})
	if err == nil || !strings.Contains(err.Error(), "NOPE-X") {
		t.Fatalf("expected dangling pick from import to fail loudly, got: %v", err)
	}
}

// TestProfileAuthorMultiResolvesRoundTrip: the real proof — a multi-source +
// bespoke profile authored by profileAuthorMulti, when handed to the resolve
// engine (the author->resolve symmetry), yields the same controls grouped by
// the same sources the wizard presented.
func TestProfileAuthorMultiResolvesRoundTrip(t *testing.T) {
	dir := t.TempDir()
	write := func(name, doc string) {
		t.Helper()
		if err := writeTempFile(filepath.Join(dir, name), doc); err != nil {
			t.Fatal(err)
		}
	}
	write("ism.catalog.json", ismCat)
	write("aescsf.catalog.json", aesscat)
	write("bespoke.catalog.json",
		`{"catalog":{"uuid":"b1","metadata":{"title":"Org bespoke","version":"1"},
		  "controls":[{"id":"org-1","title":"SecOps runbook"}]}}`)

	a := filepath.Join(dir, "ism.catalog.json")
	b := filepath.Join(dir, "aescsf.catalog.json")
	bs := filepath.Join(dir, "bespoke.catalog.json")

	profileBytes, err := profileAuthorMulti(ProfilePicks{
		Title: "T", Version: "1",
		Catalogues: []CataloguePick{
			{Path: a, ControlIDs: []string{"ism-1"}},
			{Path: b, ControlIDs: []string{"threat-1l", "asset-3d"}},
		},
		Bespoke: &BespokePick{Path: bs},
	})
	if err != nil {
		t.Fatalf("author multi: %v", err)
	}
	write("combined.profile.json", string(profileBytes))

	var prof resolve.Profile
	if err := json.Unmarshal(profileBytes, &prof); err != nil {
		t.Fatalf("authored profile does not parse: %v", err)
	}
	got, err := resolve.ResolveAt(dir, prof)
	if err != nil {
		t.Fatalf("resolve authored profile: %v", err)
	}
	// all four expected controls resolve (would reject the bespoke id that is
	// not in either source catalogue unless the bespoke import is real)
	want := map[string]bool{"ism-1": true, "threat-1l": true, "asset-3d": true, "org-1": true}
	if len(got) != len(want) {
		t.Fatalf("resolved %d controls, want %d: %+v", len(got), len(want), ids(got))
	}
	for _, c := range got {
		if !want[c.ID] {
			t.Errorf("unexpected resolved control %q", c.ID)
		}
	}
}

// TestBespokeCatalogFromControls: a typed bespoke-control list becomes a real
// OSCAL catalog document byte-deterministically (same controls always build
// the same bytes, with a correct v4-format uuid), ready to be a companion
// catalogue that resolve honours.
func TestBespokeCatalogFromControls(t *testing.T) {
	doc, err := bespokeCatalogDoc("bespoke", []bespokeControl{
		{ID: "org-1", Title: "SecOps runbook"},
		{ID: "org-2", Title: "Vendor let-slips"},
	})
	if err != nil {
		t.Fatalf("bespokeCatalogDoc: %v", err)
	}
	var out struct {
		Catalog struct {
			UUID     string `json:"uuid"`
			Metadata struct {
				Title string `json:"title"`
			} `json:"metadata"`
			Controls []struct {
				ID    string `json:"id"`
				Title string `json:"title"`
			} `json:"controls"`
		} `json:"catalog"`
	}
	if err := json.Unmarshal(doc, &out); err != nil {
		t.Fatalf("not valid json: %v\n%s", err, doc)
	}
	if out.Catalog.UUID == "" || !uuidLike(out.Catalog.UUID) {
		t.Errorf("bespoke catalog uuid = %q, want a v4-format uuid", out.Catalog.UUID)
	}
	if out.Catalog.Metadata.Title == "" {
		t.Error("bespoke catalog has no metadata.title")
	}
	if len(out.Catalog.Controls) != 2 {
		t.Fatalf("bespoke catalog carries %d controls, want 2", len(out.Catalog.Controls))
	}
	if out.Catalog.Controls[0].ID != "org-1" || out.Catalog.Controls[1].Title != "Vendor let-slips" {
		t.Errorf("bespoke controls out of order/fields: %+v", out.Catalog.Controls)
	}
	// byte-determinism: same seed+controls -> identical bytes
	again, err := bespokeCatalogDoc("bespoke", []bespokeControl{{ID: "org-1", Title: "SecOps runbook"}, {ID: "org-2", Title: "Vendor let-slips"}})
	if err != nil {
		t.Fatal(err)
	}
	if string(again) != string(doc) {
		t.Error("bespokeCatalogDoc is not byte-deterministic for the same inputs")
	}
	// a different seed yields a different uuid
	other, _ := bespokeCatalogDoc("other", []bespokeControl{{ID: "org-1", Title: "SecOps runbook"}})
	if strings.Contains(string(other), out.Catalog.UUID) {
		t.Error("a different bespoke seed should not reuse the same uuid")
	}
}

// uuidLike is a lenient UUID shape check (8-4-4-4-12 hex).
func uuidLike(s string) bool {
	for i, r := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if r != '-' {
				return false
			}
			continue
		}
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f') {
			return false
		}
	}
	return len(s) == 36
}

func ids(controls []oscal.Control) []string {
	out := make([]string, 0, len(controls))
	for _, c := range controls {
		out = append(out, c.ID)
	}
	return out
}

// TestProfileAuthorBespokeEmitsCompanionImport: a bespoke (organisation-
// specific) controls catalogue is imported too, selecting all its controls — a
// legal home for "additional bespoke controls" that resolve honours.
func TestProfileAuthorBespokeEmitsCompanionImport(t *testing.T) {
	a := writeTempCatalogNamed(t, "ism.catalog.json", ismCat)
	bespoke := writeTempCatalogNamed(t, "bespoke.catalog.json",
		`{"catalog":{"uuid":"b1","metadata":{"title":"Org bespoke","version":"1"},
		  "controls":[
		    {"id":"org-1","title":"SecOps runbook"},
		    {"id":"org-2","title":"Vendor let-slips"}]}}`)

	doc, err := profileAuthorMulti(ProfilePicks{
		Title: "T", Version: "1",
		Catalogues: []CataloguePick{{Path: a, ControlIDs: []string{"ism-1"}}},
		Bespoke:    &BespokePick{Path: bespoke},
	})
	if err != nil {
		t.Fatalf("profileAuthorMulti with bespoke: %v", err)
	}
	var out struct {
		Profile struct {
			Imports []struct {
				Href    string `json:"href"`
				Include []struct {
					WithIDs []string `json:"with-ids"`
				} `json:"include-controls"`
			} `json:"imports"`
		} `json:"profile"`
	}
	if err := json.Unmarshal(doc, &out); err != nil {
		t.Fatalf("not valid json: %v\n%s", err, doc)
	}
	if len(out.Profile.Imports) != 2 {
		t.Fatalf("got %d imports, want 2 (source + bespoke)\n%s", len(out.Profile.Imports), doc)
	}
	last := out.Profile.Imports[len(out.Profile.Imports)-1]
	if last.Href != "bespoke.catalog.json" {
		t.Errorf("bespoke import href = %q, want bespoke.catalog.json", last.Href)
	}
	got := strings.Join(last.Include[0].WithIDs, ",")
	if got != "org-1,org-2" {
		t.Errorf("bespoke selects all its controls, got %q", got)
	}
}

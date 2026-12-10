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

package resolve_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/monch1962/oscal-cli/internal/resolve"
)

// TestFileLoaderResolvesRelativeToBase exercises the real on-disk catalogue
// loader: import hrefs stray relative to --base (the profile's directory).
func TestFileLoaderResolvesRelativeToBase(t *testing.T) {
	dir := t.TempDir()
	// a sibling catalogue with a flat controls array (the CIRMP/AESCSF shape)
	cat := `{"catalog":{"uuid":"x","metadata":{"title":"cirmp","version":"1"},
	  "controls":[{"id":"CIRMP-S6","title":"material risk"},
	              {"id":"CIRMP-S7","title":"all hazards"}]}}`
	if err := os.WriteFile(filepath.Join(dir, "cirmp.catalog.json"), []byte(cat), 0o644); err != nil {
		t.Fatal(err)
	}

	load := resolve.FileLoader(filepath.Join(dir, "full.profile.json"))
	controls, err := load("cirmp.catalog.json")
	noErr(t, err)
	if len(controls) != 2 && controls[0].ID != "CIRMP-S6" {
		t.Fatalf("expected 2 controls from sibling catalogue, got %d (%v)", len(controls), controls)
	}
}

func TestFileLoaderMissingHrefError(t *testing.T) {
	dir := t.TempDir()
	load := resolve.FileLoader(filepath.Join(dir, "profile.json"))
	_, err := load("nowhere.json")
	if err == nil {
		t.Fatal("expected error loading a missing catalogue")
	}
}

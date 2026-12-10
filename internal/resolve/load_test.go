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

	load := resolve.FileLoader(dir)
	controls, err := load("cirmp.catalog.json")
	noErr(t, err)
	if len(controls) != 2 && controls[0].ID != "CIRMP-S6" {
		t.Fatalf("expected 2 controls from sibling catalogue, got %d (%v)", len(controls), controls)
	}
}

// TestFileLoaderAcceptsAbsoluteHref: an import href that is already absolute
// is used as-is, not re-joined onto the base directory.
func TestFileLoaderAcceptsAbsoluteHref(t *testing.T) {
	dir := t.TempDir()
	cat := `{"catalog":{"uuid":"x","metadata":{"title":"c","version":"1"},
	  "controls":[{"id":"CIRMP-S6","title":"material risk"}]}}`
	abs := filepath.Join(dir, "abs.catalog.json")
	if err := os.WriteFile(abs, []byte(cat), 0o644); err != nil {
		t.Fatal(err)
	}

	// a loader based FAR AWAY from the catalogue — only the absolute href
	// path (the hrefPath abs branch) can reach it.
	remote, err := os.MkdirTemp("", "far")
	if err != nil {
		t.Fatal(err)
	}
	load := resolve.FileLoader(remote)
	controls, err := load(abs)
	noErr(t, err)
	if len(controls) != 1 || controls[0].ID != "CIRMP-S6" {
		t.Fatalf("absolute href not honoured: got %d controls (%v)", len(controls), controls)
	}
}

func TestFileLoaderMissingHrefError(t *testing.T) {
	dir := t.TempDir()
	load := resolve.FileLoader(dir)
	_, err := load("nowhere.json")
	if err == nil {
		t.Fatal("expected error loading a missing catalogue")
	}
}

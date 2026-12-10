package main_test

import (
	"strings"
	"testing"
)

// TestValidateFullRejectsNonConformant: --full runs the pinned NIST JSON Schema
// against the document, so a catalog missing the mandatory metadata (oscal-
// version, last-modified) is rejected even though the structural check passes.
func TestValidateFullRejectsNonConformant(t *testing.T) {
	dir := t.TempDir()
	// structurally fine: uuid + metadata(title,version) + a control.
	doc := `{"catalog":{"uuid":"11111111-1111-4111-8111-111111111111",
	  "metadata":{"title":"ISM","version":"v2026.09.4"},
	  "controls":[{"id":"ism-1405","title":"Centralised event logging implemented"}]}}`
	if err := writeTemp(dir, "c.catalog.json", doc); err != nil {
		t.Fatal(err)
	}
	so, se, code := run(t, []string{"validate", "--file", dir + "/c.catalog.json", "--full"}, "")
	if code == 0 {
		t.Fatalf("validate --full exit = %d, want 1 for a schema-non-conformant catalog", code)
	}
	if !strings.Contains(se, "oscal-version") {
		t.Errorf("validate --full stderr should name the missing oscal-version, got:\n%s\n%s", so, se)
	}
}

// TestValidateFullAcceptsConformant: a catalog carrying the full mandatory
// metadata passes --full.
func TestValidateFullAcceptsConformant(t *testing.T) {
	dir := t.TempDir()
	doc := `{"catalog":{"uuid":"11111111-1111-4111-8111-111111111111",
	  "metadata":{"title":"ISM","version":"v2026.09.4",
	    "last-modified":"2026-11-01T00:00:00Z","oscal-version":"1.2.3"},
	  "controls":[{"id":"ism-1405","title":"Centralised event logging implemented"}]}}`
	if err := writeTemp(dir, "c.catalog.json", doc); err != nil {
		t.Fatal(err)
	}
	_, se, code := run(t, []string{"validate", "--file", dir + "/c.catalog.json", "--full"}, "")
	if code != 0 {
		t.Fatalf("validate --full exit = %d, want 0 for a schema-conformant catalog: %s", code, se)
	}
}

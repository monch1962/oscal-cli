package ingest_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/monch1962/oscal-cli/internal/ingest"
)

func writeFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

const catalogJSON = `{
	"catalog": {
		"uuid": "cat-ism",
		"metadata": {"title": "ISM", "version": "2026.09.4"},
		"controls": [
			{"id": "ism-1637", "title": "asset register", "props": [
				{"name": "au:classification", "value": "PROTECTED"},
				{"name": "au:regulator", "value": "apra"}
			]},
			{"id": "ism-1638", "title": "name", "props": [
				{"name": "au:classification", "value": "OFFICIAL:Sensitive"}
			]}
		]
	}
}`

func TestIngestLoadsCatalog(t *testing.T) {
	dir := writeFixture(t, map[string]string{"catalog.json": catalogJSON})
	cat, err := ingest.Catalog(filepath.Join(dir, "catalog.json"))
	if err != nil {
		t.Fatalf("ingest: %v", err)
	}
	if len(cat.Catalog.Controls) != 2 {
		t.Fatalf("want 2 controls, got %d", len(cat.Catalog.Controls))
	}
	if got := cat.Catalog.Controls[0].Prop("au:classification"); got != "PROTECTED" {
		t.Errorf("classification prop = %q", got)
	}
}

func TestIngestMissingFile(t *testing.T) {
	if _, err := ingest.Catalog("/does/not/exist.json"); err == nil {
		t.Fatal("want error for missing file")
	}
}

func TestIngestEmptyCatalog(t *testing.T) {
	dir := writeFixture(t, map[string]string{"catalog.json": `{"catalog":{"uuid":"x"}}`})
	cat, err := ingest.Catalog(filepath.Join(dir, "catalog.json"))
	if err != nil {
		t.Fatalf("ingest: %v", err)
	}
	if len(cat.Catalog.Controls) != 0 {
		t.Fatalf("want 0 controls, got %d", len(cat.Catalog.Controls))
	}
}

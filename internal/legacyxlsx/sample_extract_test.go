package legacyxlsx

import (
	"os"
	"path/filepath"
	"testing"
)

// fixture returns the absolute path of a repo fixture file. The test working
// directory is this package's dir (<root>/internal/legacyxlsx/), so the repo
// root is two levels up — the same convention as the CLI harness.
func fixture(rel string) string {
	wd, _ := os.Getwd()
	return filepath.Join(filepath.Dir(filepath.Dir(wd)), rel)
}

func TestRefSampleXLSX(t *testing.T) {
	data, err := os.ReadFile(fixture("data/work/meridian-asset-register.xlsx"))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := Extract(data, "excel:meridian-asset-register.xlsx")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("extracted %d rows", len(rows))
	for _, r := range rows {
		t.Logf("  %s %s %s conf=%.2f owner=%s class=%s", r.System, r.ControlID, r.Status, r.Confidence, r.Owner, r.Classification)
	}
	if len(rows) != 7 {
		t.Fatalf("want 7 rows, got %d", len(rows))
	}
}

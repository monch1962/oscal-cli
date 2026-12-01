package legacyxlsx

import (
	"os"
	"testing"
)

func TestRefSampleXLSX(t *testing.T) {
	data, err := os.ReadFile("/home/davidm/Projects/oscal-cli/data/work/meridian-asset-register.xlsx")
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

package legacypdf

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/monch1962/oscal-cli/internal/legacy"
)

// fixture returns the absolute path of a repo fixture file. The test working
// directory is this package's dir (<root>/internal/legacypdf/), so the repo
// root is two levels up — the same convention as the CLI harness.
func fixture(rel string) string {
	wd, _ := os.Getwd()
	return filepath.Join(filepath.Dir(filepath.Dir(wd)), rel)
}

// The PDF connector's parse layer is structure-coupled: it reads the text
// layer produced by mutool and attributes columns by position relative to an
// ISM id. These tests pin that behaviour so an adapter author knows exactly
// what the structure assumption is before they adapt it.

const sampleText = `Meridian Mutual - Policy Review Register (extract)

Control status return for the quarterly policy review.

Control
System
Status
Owner

ism-0043
core-banking
Partially
sec-ops

ism-0141
core-banking
Implemented
sec-ops

ism-1507
core-banking
Implemented
iam-team

Reviewed by the CISO office.`

func TestParseAttributionsByStructure(t *testing.T) {
	rows, err := Parse(sampleText, "pdf:meridian-policy-review.pdf")
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	// The header block (Control/System/Status/Owner has no ism id) is skipped;
	// the three ism rows are attributed by the lines that follow each id.
	if len(rows) != 3 {
		t.Fatalf("got %d rows, want 3 (header block skipped, footer skipped)", len(rows))
	}
	want := []legacy.RawRow{
		{Source: "pdf:meridian-policy-review.pdf", System: "core-banking", ControlID: "ism-0043", Status: "Partially", Owner: "sec-ops"},
		{Source: "pdf:meridian-policy-review.pdf", System: "core-banking", ControlID: "ism-0141", Status: "Implemented", Owner: "sec-ops"},
		{Source: "pdf:meridian-policy-review.pdf", System: "core-banking", ControlID: "ism-1507", Status: "Implemented", Owner: "iam-team"},
	}
	for i, w := range want {
		got := rows[i]
		if got.System != w.System || got.ControlID != w.ControlID || got.Status != w.Status || got.Owner != w.Owner {
			t.Errorf("row %d mismatch:\n got %+v\nwant %+v", i, got, w)
		}
	}
}

func TestParseConfidenceLowerThanXLSX(t *testing.T) {
	rows, _ := Parse(sampleText, "pdf:meridian-policy-review.pdf")
	// PDF text is layout, not structure, so clean rows score lower than a
	// spreadsheet's (0.95) and may sit at or just past the 0.80 threshold.
	for i, r := range rows {
		if r.Confidence > 0.90 {
			t.Errorf("row %d confidence = %.2f, want <= 0.90 (PDF never out-scores a clean spreadsheet)", i, r.Confidence)
		}
		if r.Confidence < 0.60 {
			t.Errorf("row %d confidence = %.2f, too low for a structurally clean row", i, r.Confidence)
		}
	}
}

func TestParseBlankLineTolerance(t *testing.T) {
	// The mutool layer sometimes collapses blank lines away; parsing must
	// recover the same rows from a version without the blank separators.
	collapsed := strings.Replace(sampleText, "\n\n", "\n", -1)
	rows, err := Parse(collapsed, "pdf:a.pdf")
	if err != nil {
		t.Fatalf("Parse error on collapsed text: %v", err)
	}
	if len(rows) != 3 {
		t.Errorf("collapsed text yielded %d rows, want 3", len(rows))
	}
}

func TestParseUnknownStatusDoesNotClaimCredit(t *testing.T) {
	text := "Control\nSystem\nStatus\nOwner\n\nism-0999\ncore-banking\nBlue\nsec-ops\n"
	rows, _ := Parse(text, "pdf:b.pdf")
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	if rows[0].Status != "Blue" {
		t.Errorf("status = %q, want Blue preserved verbatim", rows[0].Status)
	}
	// Unknown status: no known-status credit, so confidence sits below the
	// known-status case.
	known, _ := Parse(sampleText, "pdf:b.pdf")
	if rows[0].Confidence >= known[0].Confidence {
		t.Errorf("unknown-status confidence %.2f should be < known-status %.2f",
			rows[0].Confidence, known[0].Confidence)
	}
}

func TestParseNextIDStopsFieldGather(t *testing.T) {
	// A block with no blank separator before the next ism id must still stop
	// at the id; the following id becomes its own row, not a field of this one.
	text := "ism-0001\ncore-banking\nImplemented\nsec-ops\nism-0002\ncore-banking\nPlanned\niam-team\n"
	rows, err := Parse(text, "pdf:a.pdf")
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2 (ids separated with no blank line)", len(rows))
	}
	if rows[0].ControlID != "ism-0001" || rows[0].Owner != "sec-ops" {
		t.Errorf("row 0 = %+v, want ism-0001/sec-ops", rows[0])
	}
	if rows[1].ControlID != "ism-0002" || rows[1].Owner != "iam-team" {
		t.Errorf("row 1 = %+v, want ism-0002/iam-team", rows[1])
	}
}

func TestParseBlankAfterFieldsEndsBlock(t *testing.T) {
	// A blank line terminates a partial block; a lone id after it must not
	// inherit the previous row's fields (it becomes its own empty-fields row).
	text := "ism-0003\ncore-banking\nImplemented\n\nism-0004\n"
	rows, _ := Parse(text, "pdf:a.pdf")
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2 (ism-0003 block then lone ism-0004)", len(rows))
	}
	if rows[0].System != "core-banking" || rows[0].Status != "Implemented" {
		t.Errorf("row 0 = %+v, want core-banking/Implemented", rows[0])
	}
	if rows[1].ControlID != "ism-0004" || rows[1].System != "" {
		t.Errorf("row 1 = %+v, want ism-0004 with empty fields", rows[1])
	}
}

func TestParseDeterministic(t *testing.T) {
	a, _ := Parse(sampleText, "pdf:a.pdf")
	b, _ := Parse(sampleText, "pdf:a.pdf")
	if !reflect.DeepEqual(a, b) {
		t.Error("Parse is not deterministic; two runs differ")
	}
}

func TestExtractReadsRealPDFEndToEnd(t *testing.T) {
	if !mutoolAvailable() {
		t.Skip("mutool not on PATH; skipping end-to-end PDF extraction")
	}
	data, err := os.ReadFile(fixture("data/work/meridian-policy-review.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	rows, err := Extract(data, "pdf:meridian-policy-review.pdf")
	if err != nil {
		t.Fatalf("Extract error: %v", err)
	}
	if len(rows) == 0 {
		t.Fatal("extracted 0 rows from the sample PDF")
	}
	// The committed sample has 8 ism rows; every one must survive.
	if len(rows) != 8 {
		t.Errorf("got %d rows, want 8 from meridian-policy-review.pdf", len(rows))
	}
	if rows[0].ControlID != "ism-0043" || rows[0].System != "core-banking" {
		t.Errorf("first row wrong: %+v", rows[0])
	}
	// The extracted rows must feed the pipeline (drop-in for legacy.Normalize).
	cr, err := legacy.Normalize(rows, legacy.Options{Threshold: 0.80})
	if err != nil {
		t.Fatalf("legacy.Normalize on PDF rows failed: %v", err)
	}
	t.Logf("normalized: accepted=%d review_queue=%d", len(cr.Accepted), len(cr.ReviewQueue))
}

package xlsxread

import (
	"archive/zip"
	"bytes"
	"testing"
)

func TestCellColIndex(t *testing.T) {
	// Bijective base-26: A=0 ... Z=25, AA=26, AB=27. The reference's row digits
	// and any suffix after the columns are ignored; a reference with no column
	// letters (some writers omit r on shared/inline cells) reports not-found so
	// the caller falls back to the slice index.
	cases := []struct {
		ref   string
		col   int
		found bool
	}{
		{"A1", 0, true},
		{"B2", 1, true},
		{"Z1", 25, true},
		{"AA3", 26, true},
		{"AB4", 27, true},
		{"AAA1", 702, true},
		{"", 0, false},
		{"1", 0, false}, // row-only reference, no column letters
	}
	for _, tc := range cases {
		col, found := cellColIndex(tc.ref)
		if col != tc.col || found != tc.found {
			t.Errorf("cellColIndex(%q) = (%d, %v), want (%d, %v)", tc.ref, col, found, tc.col, tc.found)
		}
	}
}

func TestCellString(t *testing.T) {
	cases := []struct {
		name   string
		c      cell
		shared []string
		want   string
	}{
		{"shared index resolves", cell{Type: "s", Value: "0"}, []string{"hello"}, "hello"},
		{"out-of-range index is empty, not the raw index", cell{Type: "s", Value: "9"}, []string{"only"}, ""},
		{"non-numeric shared index is empty too", cell{Type: "s", Value: "x"}, []string{"only"}, ""},
		{"inline string resolves", cell{InlineStr: &cellText{Text: "inline"}}, nil, "inline"},
		{"plain value passthrough", cell{Value: "7"}, nil, "7"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := cellString(tc.c, tc.shared); got != tc.want {
				t.Errorf("cellString(%+v) = %q, want %q", tc.c, got, tc.want)
			}
		})
	}
}

// TestSheetsRejectsOversizedEntry pins the decompression bound: a workbook
// whose worksheet (or shared-strings table) declares a huge uncompressed size
// must be rejected before it is read into memory.
func TestSheetsRejectsOversizedEntry(t *testing.T) {
	old := maxEntryBytes
	maxEntryBytes = 1000
	defer func() { maxEntryBytes = old }()

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("xl/worksheets/sheet1.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(bytes.Repeat([]byte("a"), 2000)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	if _, err := Sheets(buf.Bytes()); err == nil {
		t.Fatal("want error for a worksheet exceeding the decompression cap, got nil")
	}
}

// TestSheetsAcceptsWorkbookAtCap pins that a worksheet within the cap still
// parses, so the bound is a limit and not a blanket rejection.
func TestSheetsAcceptsWorkbookAtCap(t *testing.T) {
	old := maxEntryBytes
	maxEntryBytes = 1000
	defer func() { maxEntryBytes = old }()

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("xl/worksheets/sheet1.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(`<?xml version="1.0"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData></sheetData></worksheet>`)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	sheets, err := Sheets(buf.Bytes())
	if err != nil {
		t.Fatalf("Sheets: %v", err)
	}
	if len(sheets) != 1 {
		t.Fatalf("got %d sheets, want 1", len(sheets))
	}
}

// The readers fail closed on a header they do not recognise; that decision lives
// in these two functions, so they are tested directly rather than only through
// the two workbook readers above them.
func TestAliasForIsCaseAndSpaceInsensitive(t *testing.T) {
	aliases := map[string][]string{"control": {"control_id", "control id", "control"}}
	for _, h := range []string{"control_id", "  Control ID ", "CONTROL"} {
		if got := AliasFor(h, aliases); got != "control" {
			t.Errorf("AliasFor(%q) = %q, want control", h, got)
		}
	}
	if got := AliasFor("auditor_notes", aliases); got != "" {
		t.Errorf("AliasFor(unknown) = %q, want empty", got)
	}
}

func TestLocateHeaderRequiresEveryColumn(t *testing.T) {
	aliases := map[string][]string{
		"control":  {"control_id"},
		"assessor": {"assessor_finding"},
	}
	grid := [][]string{
		{"title", "some preamble"},
		{"control_id", "assessor_finding"},
		{"ism-0009", "Satisfied"},
	}
	row, cols := LocateHeader(grid, aliases, "control", "assessor")
	if row != 1 {
		t.Fatalf("header row = %d, want 1", row)
	}
	if cols["control"] != 0 || cols["assessor"] != 1 {
		t.Errorf("column map = %v", cols)
	}

	// A header missing a required column must not be accepted, or a workbook with
	// the wrong shape would be read as if it had the right one.
	if row, _ := LocateHeader([][]string{{"control_id"}}, aliases, "control", "assessor"); row != -1 {
		t.Errorf("LocateHeader accepted a header missing a required column (row %d)", row)
	}
}

package xlsxread

import (
	"archive/zip"
	"bytes"
	"testing"
)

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

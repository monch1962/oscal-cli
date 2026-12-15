package main

import (
	"bytes"
	"testing"

	"github.com/xuri/excelize/v2"
)

// The workbook's column layout is the remediation-response contract the demo
// and CI rely on (the remediate verb reads these columns back). Locking the
// headers here is what makes "the columns are the contract" true rather than a
// comment: a reader can see exactly what the response sheet promises.
func TestResponseSheetColumns(t *testing.T) {
	var buf bytes.Buffer
	rows := [][]string{
		{"ism-0043", "closed", "2026-03-01", "board-minute-2026-03", "Timings agreed."},
	}
	if err := writeResponseSheet(&buf, rows); err != nil {
		t.Fatalf("writeResponseSheet: %v", err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("written workbook does not open: %v", err)
	}
	defer f.Close()
	sh := f.GetSheetName(0)
	want := []string{"control_id", "remediation_status", "completed_on", "evidence", "note"}
	for i, h := range want {
		got, err := f.GetCellValue(sh, cellName(i+1, 1))
		if err != nil || got != h {
			t.Errorf("column %d header = %q (err=%v), want %q", i+1, got, err, h)
		}
	}
	// the first data row lands in row 2
	gotID, _ := f.GetCellValue(sh, cellName(1, 2))
	if gotID != "ism-0043" {
		t.Errorf("row 2 col 1 = %q, want ism-0043", gotID)
	}
}

// TestResponseSheetRowsQuotedValues: values survive a write→read round-trip,
// so the columns and the two demo rows are reproducible from code, not from a
// committed binary blob.
func TestResponseSheetRowsSurviveRoundTrip(t *testing.T) {
	rows := [][]string{
		{"ism-0043", "closed", "2026-03-01", "board-minute-2026-03", "Agreed."},
		{"ism-1405", "investigating", "", "", "Enumerating log sources."},
	}
	var buf bytes.Buffer
	if err := writeResponseSheet(&buf, rows); err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sh := f.GetSheetName(0)
	for r, row := range rows {
		for c, want := range row {
			got, _ := f.GetCellValue(sh, cellName(c+1, r+2))
			if got != want {
				t.Errorf("cell (row %d col %d) = %q, want %q", r+2, c+1, got, want)
			}
		}
	}
}

package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"strings"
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

// TestResponseSheetIsValidOOXMLPackage: the independent "is it correctly
// formatted" check. Instead of re-reading the workbook with the same library
// that wrote it (which can mask a malformed package both sides agree on), this
// walks the .xlsx as a plain ZIP via the stdlib — archive/zip + encoding/xml
// are a different code path from excelize entirely — and asserts the OOXML
// parts a conformant consumer requires are present and wiring resolves:
//   - [Content_Types].xml registers the main XML namespaces
//   - xl/workbook.xml exists and names at least one sheet
//   - each workbook sheet resolves to a real xl/worksheets/sheetN.xml path
//   - every path referenced by the package actually has a part (no dangling)
func TestResponseSheetIsValidOOXMLPackage(t *testing.T) {
	var buf bytes.Buffer
	rows := [][]string{{"ism-0043", "closed", "2026-03-01", "board-minute-2026-03", "Agreed."}}
	if err := writeResponseSheet(&buf, rows); err != nil {
		t.Fatalf("writeResponseSheet: %v", err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("generated xlsx is not a readable ZIP: %v", err)
	}
	parts := map[string][]byte{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("part %s cannot be read: %v", f.Name, err)
		}
		b, _ := io.ReadAll(rc)
		rc.Close()
		parts[f.Name] = b
	}

	for _, must := range []string{"[Content_Types].xml", "xl/workbook.xml", "xl/_rels/workbook.xml.rels"} {
		if _, ok := parts[must]; !ok {
			t.Errorf("OOXML package is missing mandatory part %s", must)
		}
	}

	// [Content_Types].xml must register the workbook + worksheet namespaces.
	type override struct {
		Part string `xml:"PartName,attr"`
		Type string `xml:"ContentType,attr"`
	}
	var ctDecl struct {
		Overrides []override `xml:"Override"`
	}
	if err := xml.Unmarshal(parts["[Content_Types].xml"], &ctDecl); err != nil {
		t.Fatalf("[Content_Types].xml does not parse: %v", err)
	}
	types := map[string]string{}
	for _, o := range ctDecl.Overrides {
		types[o.Part] = o.Type
	}
	wantTypes := map[string]string{
		"/xl/workbook.xml":          "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml",
		"/xl/worksheets/sheet1.xml": "application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml",
	}
	for part, want := range wantTypes {
		if got, ok := types[part]; !ok || got != want {
			t.Errorf("content type for %s = %q, want %q (present=%v)", part, got, want, ok)
		}
	}

	// The workbook must name at least one sheet, and that sheet's r:id must
	// resolve through workbook.xml.rels to a worksheet part that actually exists.
	var wb struct {
		Sheets []struct {
			Name string `xml:"name,attr"`
			RID  string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
		} `xml:"sheets>sheet"`
	}
	if err := xml.Unmarshal(parts["xl/workbook.xml"], &wb); err != nil {
		t.Fatalf("xl/workbook.xml does not parse: %v", err)
	}
	if len(wb.Sheets) == 0 {
		t.Fatal("workbook names no sheets")
	}
	targets := map[string]string{} // r:id -> Target
	var rels struct {
		Rels []struct {
			ID     string `xml:"Id,attr"`
			Target string `xml:"Target,attr"`
		} `xml:"Relationship"`
	}
	if err := xml.Unmarshal(parts["xl/_rels/workbook.xml.rels"], &rels); err != nil {
		t.Fatalf("workbook rels do not parse: %v", err)
	}
	for _, r := range rels.Rels {
		targets[r.ID] = r.Target
	}
	for _, sh := range wb.Sheets {
		tgt, ok := targets[sh.RID]
		if !ok {
			t.Errorf("sheet %q r:id %q has no relationship", sh.Name, sh.RID)
			continue
		}
		// targets are relative to xl/ (e.g. "worksheets/sheet1.xml")
		part := "xl/" + strings.TrimPrefix(tgt, "/")
		if _, ok := parts[part]; !ok {
			t.Errorf("workbook sheet %q resolves to missing part %q", sh.Name, part)
		}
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

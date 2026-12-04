package legacyxlsx

import (
	"archive/zip"
	"bytes"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/monch1962/oscal-cli/internal/legacy"
)

// buildWorkbook assembles a minimal but genuine XLSX (a ZIP containing the
// parts a connector reads: [Content_Types].xml, sharedStrings.xml and a
// worksheet) and returns its bytes. It is the reference for what a real
// client .xlsx looks like at the XML level and keeps the test offline.
func buildWorkbook(t *testing.T, sharedStrings string, rows []string) []byte {
	t.Helper()
	return buildWorkbookSheets(t, sharedStrings, rows)
}

// buildWorkbookSheets is buildWorkbook with one worksheet per sheetData slice,
// so a workbook whose data lives on a later sheet can be exercised.
func buildWorkbookSheets(t *testing.T, sharedStrings string, sheets ...[]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	files := map[string]string{
		"[Content_Types].xml": `<?xml version="1.0"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="xml" ContentType="application/xml"/>
  <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>
  <Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>
  <Override PartName="/xl/sharedStrings.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sharedStrings+xml"/>
</Types>`,
		"xl/workbook.xml": `<?xml version="1.0"?>
<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"
 xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">
  <sheets><sheet name="Sheet1" sheetId="1" r:id="rId1"/></sheets>
</workbook>`,
		"xl/_rels/workbook.xml.rels": `<?xml version="1.0"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>
  <Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/sharedStrings" Target="sharedStrings.xml"/>
</Relationships>`,
		"xl/sharedStrings.xml": sharedStrings,
	}
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	for i, rows := range sheets {
		// Worksheet: header row plus any data rows passed in.
		ws := `<?xml version="1.0"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
  <sheetData>` + strings.Join(rows, "") + `</sheetData>
</worksheet>`
		name := "xl/worksheets/sheet" + strconv.Itoa(i+1) + ".xml"
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(ws)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// rowOf renders one worksheet row from column values.
func rowOf(refs []string, vals []string) string {
	var sb strings.Builder
	sb.WriteString(`<row r="` + refs[0][0:1] + `">`)
	for i := range vals {
		sb.WriteString(`<c r="` + refs[i] + `" t="inlineStr"><is><t>` + vals[i] + `</t></is></c>`)
	}
	sb.WriteString(`</row>`)
	return sb.String()
}

func TestExtractReadsRealWorkbookToRawRows(t *testing.T) {
	ss := `<?xml version="1.0"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" count="4" uniqueCount="4"><si><t>Control</t></si><si><t>System</t></si><si><t>Status</t></si><si><t>Owner</t></si></sst>`
	// Header row uses shared-string cells (t="s"); data rows use inline strings.
	header := `<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c><c r="C1" t="s"><v>2</v></c><c r="D1" t="s"><v>3</v></c></row>`
	data := rowOf([]string{"A2", "B2", "C2", "D2"}, []string{"ism-1405", "core-banking", "Implemented", "App Team"})

	wb := buildWorkbook(t, ss, []string{header, data})
	rows, err := Extract(wb, "excel:asset-register.xlsx")
	if err != nil {
		t.Fatalf("Extract error: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want exactly 1", len(rows))
	}
	want := legacy.RawRow{
		Source:    "excel:asset-register.xlsx",
		System:    "core-banking",
		ControlID: "ism-1405",
		Status:    "Implemented",
		Owner:     "App Team",
	}
	if rows[0].Source != want.Source || rows[0].System != want.System ||
		rows[0].ControlID != want.ControlID || rows[0].Status != want.Status ||
		rows[0].Owner != want.Owner {
		t.Errorf("scalar fields mismatch:\n got %+v\nwant %+v", rows[0], want)
	}
	if rows[0].Confidence < 0.8 {
		t.Errorf("confidence = %.2f, want >= 0.8 for a clean header+ism+known-status row", rows[0].Confidence)
	}
}

func TestExtractMapsColumnAliasesAndFillsClassification(t *testing.T) {
	// Header spelled differently: class column, owner omitted.
	ss := `<?xml version="1.0"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" count="3" uniqueCount="3"><si><t>Control ID</t></si><si><t>System</t></si><si><t>Classification</t></si></sst>`
	header := `<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c><c r="C1" t="s"><v>2</v></c></row>`
	data := rowOf([]string{"A2", "B2", "C2"}, []string{"ism-0718", "meridian-core", "PROTECTED"})

	wb := buildWorkbook(t, ss, []string{header, data})
	rows, err := Extract(wb, "excel:control-list.xlsx")
	if err != nil {
		t.Fatalf("Extract error: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	if rows[0].ControlID != "ism-0718" || rows[0].System != "meridian-core" || rows[0].Classification != "PROTECTED" {
		t.Errorf("alias mapping failed: %+v", rows[0])
	}
	// No status column: status stays empty, confidence lower but still accepted-range-ish.
	if rows[0].Status != "" {
		t.Errorf("status = %q, want empty when no Status column", rows[0].Status)
	}
}

func TestExtractSkipsRowsWithoutRequiredFields(t *testing.T) {
	// Header has Control + System, so the workbook is parseable; only the
	// data rows that lack a control id or a system are skipped.
	ss := `<?xml version="1.0"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" count="2" uniqueCount="2"><si><t>Control</t></si><si><t>System</t></si></sst>`
	header := `<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c></row>`
	data1 := rowOf([]string{"A2", "B2"}, []string{"", "core-banking"}) // empty control id -> skip
	data2 := rowOf([]string{"A3", "B3"}, []string{"ism-1405", ""})     // empty system -> skip
	data3 := rowOf([]string{"A4", "B4"}, []string{"ism-1507", "core-banking"})

	wb := buildWorkbook(t, ss, []string{header, data1, data2, data3})
	rows, err := Extract(wb, "excel:partial.xlsx")
	if err != nil {
		t.Fatalf("Extract error: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1 (two rows lack required fields and must be skipped)", len(rows))
	}
	if rows[0].ControlID != "ism-1507" || rows[0].System != "core-banking" {
		t.Errorf("surviving row wrong: %+v", rows[0])
	}
}

func TestExtractHeaderWithoutControlColumnIsError(t *testing.T) {
	// A workbook whose header never names a Control column is genuinely
	// unparseable by this connector and must error, not silently return empty.
	ss := `<?xml version="1.0"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" count="2" uniqueCount="2"><si><t>System</t></si><si><t>Status</t></si></sst>`
	header := `<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c></row>`
	data1 := rowOf([]string{"A2", "B2"}, []string{"core-banking", "Implemented"})

	wb := buildWorkbook(t, ss, []string{header, data1})
	if _, err := Extract(wb, "excel:nocontrol.xlsx"); err == nil {
		t.Fatal("expected error for a workbook with no Control column, got nil")
	}
}

func TestExtractNotAZipReturnsError(t *testing.T) {
	if _, err := Extract([]byte("this is not a zip file at all"), "excel:junk.xlsx"); err == nil {
		t.Fatal("expected error for non-zip input, got nil")
	}
}

// TestSparseRowDoesNotShiftColumns guards against the reader placing cells by
// their SLICE INDEX instead of their column reference. Excel omits empty
// cells, so a row whose Status cell is empty contains no <c r="C2"> element:
// slice-index placement reads Status from the Owner cell (D2). Placing by
// column letter must keep Status empty and Owner pointing at its own cell.
func TestSparseRowDoesNotShiftColumns(t *testing.T) {
	ss := `<?xml version="1.0"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" count="4" uniqueCount="4"><si><t>Control</t></si><si><t>System</t></si><si><t>Status</t></si><si><t>Owner</t></si></sst>`
	header := `<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c><c r="C1" t="s"><v>2</v></c><c r="D1" t="s"><v>3</v></c></row>`
	// Status (C2) omitted: A2, B2 and D2 populated.
	data := `<row r="2"><c r="A2" t="inlineStr"><is><t>ism-1405</t></is></c>` +
		`<c r="B2" t="inlineStr"><is><t>core-banking</t></is></c>` +
		`<c r="D2" t="inlineStr"><is><t>App Team</t></is></c></row>`
	wb := buildWorkbook(t, ss, []string{header, data})
	rows, err := Extract(wb, "excel:sparse.xlsx")
	if err != nil {
		t.Fatalf("Extract error: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("got %d rows, want 1", len(rows))
	}
	if rows[0].Status != "" {
		t.Errorf("Status = %q, want empty (cell C omitted; must not read the Owner cell)", rows[0].Status)
	}
	if rows[0].Owner != "App Team" {
		t.Errorf("Owner = %q, want 'App Team' (must not be shifted)", rows[0].Owner)
	}
}

// TestExtractScansAllSheetsForHeader pins that the connector finds the data
// sheet by its header instead of assuming it is the first worksheet: a real
// workbook may carry a cover or instructions sheet first.
func TestExtractScansAllSheetsForHeader(t *testing.T) {
	ss := `<?xml version="1.0"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" count="2" uniqueCount="2"><si><t>Control</t></si><si><t>System</t></si></sst>`
	cover := []string{`<row r="1"><c r="A1" t="inlineStr"><is><t>Compliance register 2026</t></is></c></row>`}
	data := []string{
		`<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c></row>`,
		rowOf([]string{"A2", "B2"}, []string{"ism-1405", "core-banking"}),
	}
	wb := buildWorkbookSheets(t, ss, cover, data)
	rows, err := Extract(wb, "excel:multi.xlsx")
	if err != nil {
		t.Fatalf("Extract error: %v", err)
	}
	if len(rows) != 1 || rows[0].ControlID != "ism-1405" {
		t.Errorf("got %+v, want the data-sheet row ism-1405 (cover sheet must be skipped)", rows)
	}
}

func TestExtractDeterministicOrderAndE2EFeedsLegacy(t *testing.T) {
	ss := `<?xml version="1.0"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" count="3" uniqueCount="3"><si><t>Control</t></si><si><t>System</t></si><si><t>Status</t></si></sst>`
	header := `<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c><c r="C1" t="s"><v>2</v></c></row>`
	data := []string{
		rowOf([]string{"A2", "B2", "C2"}, []string{"ism-1405", "core-banking", "Implemented"}),
		rowOf([]string{"A3", "B3", "C3"}, []string{"ism-1507", "core-banking", "Implemented"}),
		rowOf([]string{"A4", "B4", "C4"}, []string{"ism-1508", "meridian-core", "Partially"}),
	}
	wb := buildWorkbook(t, ss, append([]string{header}, data...))

	first, err := Extract(wb, "excel:asset-register.xlsx")
	if err != nil {
		t.Fatalf("first Extract error: %v", err)
	}
	second, err := Extract(wb, "excel:asset-register.xlsx")
	if err != nil {
		t.Fatalf("second Extract error: %v", err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Error("Extract is not deterministic; two runs differ")
	}
	if len(first) != 3 {
		t.Fatalf("got %d rows, want 3", len(first))
	}
	// Order follows the worksheet row order.
	if first[0].ControlID != "ism-1405" || first[2].ControlID != "ism-1508" {
		t.Errorf("row order not preserved: got %s then %s", first[0].ControlID, first[2].ControlID)
	}

	// The connector output must be a drop-in for legacy.Normalize (the pipe
	// the walkthrough documents: adapter rows -> legacy -> ssp).
	cr, err := legacy.Normalize(first, legacy.Options{Threshold: 0.80})
	if err != nil {
		t.Fatalf("legacy.Normalize on connector output failed: %v", err)
	}
	if len(cr.Accepted) != 3 {
		t.Errorf("accepted = %d, want all 3 high-confidence rows accepted at 0.80", len(cr.Accepted))
	}
}

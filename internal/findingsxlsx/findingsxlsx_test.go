package findingsxlsx

import (
	"archive/zip"
	"bytes"
	"github.com/xuri/excelize/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// buildWorkbook assembles a minimal but genuine XLSX (a ZIP containing the
// parts the reader consumes: sharedStrings.xml and sheet1.xml) and returns
// its bytes. It mirrors the legacyxlsx test fixture so the findings reader is
// exercised against the same structure-coupled XML shape a real client .xlsx
// presents.
func buildWorkbook(t *testing.T, sharedStrings string, sheetData string) []byte {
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
	ws := `<?xml version="1.0"?>
<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">
  <sheetData>` + sheetData + `</sheetData>
</worksheet>`
	w, err := zw.Create("xl/worksheets/sheet1.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(ws)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// rowOf renders one worksheet row from column values as inline strings.
func rowOf(refs []string, vals []string) string {
	var sb strings.Builder
	sb.WriteString(`<row r="` + refs[0][0:1] + `">`)
	for i := range vals {
		sb.WriteString(`<c r="` + refs[i] + `" t="inlineStr"><is><t>` + vals[i] + `</t></is></c>`)
	}
	sb.WriteString(`</row>`)
	return sb.String()
}

// irapHeader renders the IRAP scaffold header (shared-string cells, the form
// real Excel writes when the value repeats).
func irapHeader() (string, string) {
	ss := `<?xml version="1.0"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" count="8" uniqueCount="8"><si><t>control_id</t></si><si><t>label</t></si><si><t>title</t></si><si><t>statement</t></si><si><t>applicability</t></si><si><t>implementation</t></si><si><t>evidence</t></si><si><t>assessor_finding</t></si><si><t>auditor_notes</t></si></sst>`
	header := `<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c><c r="C1" t="s"><v>2</v></c><c r="D1" t="s"><v>3</v></c><c r="E1" t="s"><v>4</v></c><c r="F1" t="s"><v>5</v></c><c r="G1" t="s"><v>6</v></c><c r="H1" t="s"><v>7</v></c><c r="I1" t="s"><v>8</v></c></row>`
	return ss, header
}

var wbRefs = []string{"A", "B", "C", "D", "E", "F", "G", "H", "I"}

func TestExtractReturnsFindingsWithStatus(t *testing.T) {
	ss, header := irapHeader()
	data := rowOf(cellRefs(wbRefs, 2), []string{"ism-0009", "", "", "", "", "controls all access", "audit log S3-2026", "Satisfied", ""})
	wb := buildWorkbook(t, ss, header+data)
	got, err := Extract(wb, "excel:IRAP-2026.xlsx")
	if err != nil {
		t.Fatalf("Extract error: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d findings, want exactly 1", len(got))
	}
	f := got[0]
	if f.ControlID != "ism-0009" {
		t.Errorf("ControlID = %q, want ism-0009", f.ControlID)
	}
	if f.Evidence != "audit log S3-2026" {
		t.Errorf("Evidence = %q, want audit log S3-2026", f.Evidence)
	}
	if f.AssessorFinding != "Satisfied" {
		t.Errorf("AssessorFinding = %q, want Satisfied", f.AssessorFinding)
	}
	if f.AssessorStatus != "Satisfied" {
		t.Errorf("AssessorStatus = %q, want Satisfied", f.AssessorStatus)
	}
}

// TestSparseRowDoesNotShiftColumns guards against the reader re-deriving a
// row's column from the SLICE INDEX of each <c> element. Real Excel writers
// omit empty cells, so a row with empty implementation (column F) contains no
// <c r="F..."> element; the evidence (G) and assessor_finding (H) values then
// arrive with only 3 cells. Placing them by column letter must keep Evidence
// and AssessorFinding pointing at exactly their own columns rather than
// shifting/dropping them.
func TestSparseRowDoesNotShiftColumns(t *testing.T) {
	ss, header := irapHeader()
	// Control (A), evidence (G) and assessor_finding (H) populated; the
	// implementation cell (F) and every in-between empty cell are OMITTED,
	// exactly as a real Excel writer emits a sparse row.
	data := `<row r="2"><c r="A2" t="inlineStr"><is><t>ism-0009</t></is></c>` +
		`<c r="G2" t="inlineStr"><is><t>the evidence</t></is></c>` +
		`<c r="H2" t="inlineStr"><is><t>Satisfied</t></is></c></row>`
	wb := buildWorkbook(t, ss, header+data)
	got, err := Extract(wb, "excel:IRAP-sparse.xlsx")
	if err != nil {
		t.Fatalf("Extract error: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d findings, want exactly 1", len(got))
	}
	f := got[0]
	if f.ControlID != "ism-0009" {
		t.Errorf("ControlID = %q, want ism-0009", f.ControlID)
	}
	if f.Implementation != "" {
		t.Errorf("Implementation = %q, want empty (cell F omitted)", f.Implementation)
	}
	if f.Evidence != "the evidence" {
		t.Errorf("Evidence = %q, want 'the evidence' (must not be dropped or shifted)", f.Evidence)
	}
	if f.AssessorFinding != "Satisfied" {
		t.Errorf("AssessorFinding = %q, want 'Satisfied' (must not be shifted)", f.AssessorFinding)
	}
	if f.AssessorStatus != "Satisfied" {
		t.Errorf("AssessorStatus = %q, want Satisfied", f.AssessorStatus)
	}
}

func TestEmptyCellsStayAbsent(t *testing.T) {
	ss, header := irapHeader()
	data := rowOf(cellRefs(wbRefs, 2), []string{"ism-0009", "", "", "", "", "", "", "", ""})
	wb := buildWorkbook(t, ss, header+data)
	got, err := Extract(wb, "excel:IRAP-2026.xlsx")
	if err != nil {
		t.Fatalf("Extract error: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d findings, want 1", len(got))
	}
	f := got[0]
	if f.Implementation != "" || f.Evidence != "" || f.AssessorFinding != "" || f.AssessorStatus != "" {
		t.Errorf("absent cells must stay absent (empty), got %+v", f)
	}
}

func TestMissingHeaderFailsClosed(t *testing.T) {
	ss := `<?xml version="1.0"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" count="2" uniqueCount="2"><si><t>name</t></si><si><t>note</t></si></sst>`
	header := `<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c></row>`
	data := rowOf([]string{"A2", "B2"}, []string{"client-a", "some note"})
	wb := buildWorkbook(t, ss, header+data)
	if _, err := Extract(wb, "excel:not-irap.xlsx"); err == nil {
		t.Fatal("expected error for workbook without IRAP scaffold header, got nil")
	}
}

func TestUnknownStatusPreservedNotFabricated(t *testing.T) {
	ss, header := irapHeader()
	data := rowOf(cellRefs(wbRefs, 2), []string{"ism-0009", "", "", "", "", "", "", "Needs work", ""})
	wb := buildWorkbook(t, ss, header+data)
	got, err := Extract(wb, "excel:IRAP-2026.xlsx")
	if err != nil {
		t.Fatalf("Extract error: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d findings, want 1", len(got))
	}
	f := got[0]
	if f.AssessorFinding != "Needs work" {
		t.Errorf("AssessorFinding = %q, want the raw 'Needs work' preserved", f.AssessorFinding)
	}
	if f.AssessorStatus != "Not Assessed" {
		t.Errorf("AssessorStatus = %q, want Not Assessed for an unrecognised finding, never a fabricated Satisfied/Not Satisfied", f.AssessorStatus)
	}
}

func TestSkipsRowMissingControlID(t *testing.T) {
	ss, header := irapHeader()
	data1 := rowOf(cellRefs(wbRefs, 2), []string{"", "", "", "", "", "", "", "Satisfied", ""})
	data2 := rowOf(cellRefs(wbRefs, 3), []string{"ism-1507", "", "", "", "", "", "evidence", "Partially Satisfied", ""})
	wb := buildWorkbook(t, ss, header+data1+data2)
	got, err := Extract(wb, "excel:IRAP-2026.xlsx")
	if err != nil {
		t.Fatalf("Extract error: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d findings, want 1 (row without control_id must be skipped)", len(got))
	}
	if got[0].ControlID != "ism-1507" {
		t.Errorf("surviving row wrong: %+v", got[0])
	}
}

func TestExtractNotAZipReturnsError(t *testing.T) {
	if _, err := Extract([]byte("this is not a zip file at all"), "excel:junk.xlsx"); err == nil {
		t.Fatal("expected error for non-zip input, got nil")
	}
}

// cellRefs builds the Nth-row cell references (A2,B2,... for rown=2).
func cellRefs(letters []string, rown int) []string {
	refs := make([]string, len(letters))
	for i, l := range letters {
		refs[i] = l + strconv.Itoa(rown)
	}
	return refs
}

// A workbook may carry the remediation fields a plan of action needs. They are
// optional: a scaffold without them still reads, and their absence is not an
// error — but when present they must reach the finding verbatim.
func TestExtractReadsOwnerAndDue(t *testing.T) {
	ss := `<?xml version="1.0"?><sst xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" count="10" uniqueCount="10"><si><t>control_id</t></si><si><t>implementation</t></si><si><t>evidence</t></si><si><t>assessor_finding</t></si><si><t>owner</t></si><si><t>due</t></si><si><t>ism-0043</t></si><si><t>Exercise the plan</t></si><si><t>Exercise report</t></si><si><t>Not Satisfied</t></si></sst>`
	header := `<row r="1"><c r="A1" t="s"><v>0</v></c><c r="B1" t="s"><v>1</v></c><c r="C1" t="s"><v>2</v></c><c r="D1" t="s"><v>3</v></c><c r="E1" t="s"><v>4</v></c><c r="F1" t="s"><v>5</v></c></row>`
	data := `<row r="2"><c r="A2" t="s"><v>6</v></c><c r="B2" t="s"><v>7</v></c><c r="C2" t="s"><v>8</v></c><c r="D2" t="s"><v>9</v></c><c r="E2" t="inlineStr"><is><t>jane.doe</t></is></c><c r="F2" t="inlineStr"><is><t>2027-03-31</t></is></c></row>`

	rows, err := Extract(buildWorkbook(t, ss, header+data), "excel:remediation.xlsx")
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows = %d, want 1", len(rows))
	}
	if rows[0].Owner != "jane.doe" {
		t.Errorf("owner = %q, want jane.doe", rows[0].Owner)
	}
	if rows[0].Due != "2027-03-31" {
		t.Errorf("due = %q, want 2027-03-31", rows[0].Due)
	}
}

// The same workbook without those columns still reads: remediation fields are
// an addition, not a new requirement on the scaffold.
func TestExtractWithoutOwnerAndDueIsFine(t *testing.T) {
	ss, header := irapHeader()
	rows, err := Extract(buildWorkbook(t, ss, header+rowOf(wbRefs, []string{
		"ism-0009", "", "", "", "", "", "", "Satisfied", "",
	})), "excel:IRAP-2026.xlsx")
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("rows = %d, want 1", len(rows))
	}
	if rows[0].Owner != "" || rows[0].Due != "" {
		t.Errorf("owner/due = %q/%q, want empty", rows[0].Owner, rows[0].Due)
	}
}

// Remediation and risk columns are optional: a scaffold without them reads as
// before, and a workbook that carries them records what it was given.
func TestReadsRiskAndRemediationColumns(t *testing.T) {
	f := excelize.NewFile()
	sh := f.GetSheetName(0)
	headers := []string{"control_id", "implementation", "evidence", "assessor_finding",
		"owner", "due date", "likelihood", "impact", "severity"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sh, cell, h)
	}
	row := []string{"ism-0009", "impl", "ev", "Not Satisfied",
		"alice@example.com", "2026-01-31", "High", "Medium", "high"}
	for i, v := range row {
		cell, _ := excelize.CoordinatesToCellName(i+1, 2)
		f.SetCellValue(sh, cell, v)
	}
	path := filepath.Join(t.TempDir(), "wb.xlsx")
	if err := f.SaveAs(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Extract(data, "wb.xlsx")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("findings = %d", len(got))
	}
	g := got[0]
	if g.Owner != "alice@example.com" || g.Due != "2026-01-31" {
		t.Errorf("remediation = %q / %q", g.Owner, g.Due)
	}
	if g.Likelihood != "High" || g.Impact != "Medium" || g.Severity != "high" {
		t.Errorf("risk = %q / %q / %q", g.Likelihood, g.Impact, g.Severity)
	}
}

// Round-trip coverage for the IRAP XLSX scaffold. The reader side deliberately
// uses only the stdlib (zip + encoding/xml), not excelize, mirroring the
// internal/legacyxlsx ingest path — so these tests prove that whatever a real
// auditor fills in can be read back by the plain-zip parser that consumes it.
package render_test

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"path"
	"strconv"
	"strings"
	"testing"

	"github.com/monch1962/oscal-cli/internal/render"
)

// ---- stdlib-only .xlsx reader (zip + xml), independent of excelize ----

type workbookDoc struct {
	Sheets sheets `xml:"sheets"`
}

type sheets struct {
	List []wbSheet `xml:"sheet"`
}

type wbSheet struct {
	Name string `xml:"name,attr"`
	RID  string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
}

type relsDoc struct {
	Rels []wbRel `xml:"Relationship"`
}

type wbRel struct {
	ID     string `xml:"Id,attr"`
	Target string `xml:"Target,attr"`
}

type ssEntry struct {
	Text string  `xml:"t"`
	Runs []ssRun `xml:"r>t"`
}

type ssRun struct {
	Text string `xml:",chardata"`
}

type wsCell struct {
	Type  string `xml:"t,attr"`
	Value string `xml:"v"`
	Is    *ssRun `xml:"is"`
}

type wsRow struct {
	Cells []wsCell `xml:"c"`
}

type wsDoc struct {
	SheetData struct {
		Rows []wsRow `xml:"row"`
	} `xml:"sheetData"`
}

// sheetOf surfaces the worksheet XML for a named sheet (resolving the sheet
// name -> r:id -> rels target, exactly as an ingest reader must) and returns
// the raw XML plus the cells resolved to display text.
func sheetOf(t *testing.T, data []byte, name string) ([][]string, string) {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("open .xlsx as zip: %v", err)
	}

	var wb workbookDoc
	if err := xml.Unmarshal(mustRead(t, zr, "xl/workbook.xml"), &wb); err != nil {
		t.Fatalf("parse workbook.xml: %v", err)
	}
	rid := ""
	for _, s := range wb.Sheets.List {
		if s.Name == name {
			rid = s.RID
		}
	}
	if rid == "" {
		t.Fatalf("sheet %q not present in workbook.xml (%+v)", name, wb.Sheets.List)
	}

	var rels relsDoc
	if err := xml.Unmarshal(mustRead(t, zr, "xl/_rels/workbook.xml.rels"), &rels); err != nil {
		t.Fatalf("parse workbook.xml.rels: %v", err)
	}
	target := ""
	for _, r := range rels.Rels {
		if r.ID == rid {
			target = r.Target
		}
	}
	if target == "" {
		t.Fatalf("no rel target for r:%s", rid)
	}
	wsPath := target
	if !strings.HasPrefix(target, "xl/") {
		wsPath = path.Join("xl", target)
	}
	raw := string(mustRead(t, zr, wsPath))

	shared := readSharedStrings(t, zr)

	var ws wsDoc
	if err := xml.Unmarshal([]byte(raw), &ws); err != nil {
		t.Fatalf("parse %s: %v", wsPath, err)
	}
	grid := make([][]string, 0, len(ws.SheetData.Rows))
	for _, r := range ws.SheetData.Rows {
		vals := make([]string, len(r.Cells))
		for i, c := range r.Cells {
			vals[i] = cellString(c, shared)
		}
		grid = append(grid, vals)
	}
	return grid, raw
}

func readSharedStrings(t *testing.T, zr *zip.Reader) []string {
	t.Helper()
	zf, ok := zipFile(zr, "xl/sharedStrings.xml")
	if !ok {
		return nil
	}
	rc, err := zf.Open()
	if err != nil {
		t.Fatalf("open sharedStrings: %v", err)
	}
	defer rc.Close()
	dec := xml.NewDecoder(rc)
	var out []string
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("parse sharedStrings: %v", err)
		}
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "si" {
			var ss ssEntry
			if err := dec.DecodeElement(&ss, &se); err != nil {
				t.Fatalf("decode <si>: %v", err)
			}
			txt := ss.Text
			if txt == "" {
				for _, r := range ss.Runs {
					txt += r.Text
				}
			}
			out = append(out, txt)
		}
	}
	return out
}

func cellString(c wsCell, shared []string) string {
	switch {
	case c.Type == "s" && c.Value != "":
		idx, err := strconv.Atoi(c.Value)
		if err == nil && idx >= 0 && idx < len(shared) {
			return shared[idx]
		}
		return c.Value
	case c.Is != nil:
		return c.Is.Text
	default:
		return c.Value
	}
}

func zipFile(zr *zip.Reader, p string) (*zip.File, bool) {
	for _, zf := range zr.File {
		if zf.Name == p {
			return zf, true
		}
	}
	return nil, false
}

func mustRead(t *testing.T, zr *zip.Reader, p string) []byte {
	t.Helper()
	zf, ok := zipFile(zr, p)
	if !ok {
		t.Fatalf("zip missing %s", p)
	}
	rc, err := zf.Open()
	if err != nil {
		t.Fatalf("open %s: %v", p, err)
	}
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("read %s: %v", p, err)
	}
	return b
}

// ---- the tests ----

func TestIRAPXLSXRoundTripReadByStdlib(t *testing.T) {
	rows := []render.IRAPRow{
		{
			ControlID:      "ism-0009",
			Label:          "NC",
			Title:          "Control: ism-0009",
			Statement:      "System owners identify supplementary controls.",
			Applicability:  []string{"NC", "P"},
			EssentialEight: []string{"ML2"},
		},
		{
			ControlID: "ism-0043",
			Label:     "P",
			Title:     "Control: ism-0043",
			Statement: "Systems have a cyber security incident response plan.",
		},
	}
	data, err := render.IRAPXLSX(rows)
	if err != nil {
		t.Fatalf("IRAPXLSX: %v", err)
	}
	grid, _ := sheetOf(t, data, "IRAP Scaffold")
	if len(grid) == 0 {
		t.Fatal("no rows read from the workbook")
	}

	// Header row carries the exact CSV header plus the audit column.
	joined := strings.Join(grid[0], "|")
	for _, h := range []string{"control_id", "label", "title", "statement", "applicability", "essential_eight", "implementation", "evidence", "assessor_finding", "auditor_notes"} {
		if !strings.Contains(joined, h) {
			t.Errorf("header missing %q:\n%v", h, grid[0])
		}
	}

	// Every control id appears in a data row.
	seen := map[string]bool{}
	for _, r := range grid[1:] {
		for _, c := range r {
			if strings.HasPrefix(c, "ism-") {
				seen[c] = true
			}
		}
	}
	for _, id := range []string{"ism-0009", "ism-0043"} {
		if !seen[id] {
			t.Errorf("control %q not found in workbook data rows", id)
		}
	}
}

func TestIRAPXLSXSheetIsProtected(t *testing.T) {
	rows := []render.IRAPRow{
		{ControlID: "ism-0009", Label: "NC", Title: "Control: ism-0009", Statement: "Some statement."},
	}
	data, err := render.IRAPXLSX(rows)
	if err != nil {
		t.Fatalf("IRAPXLSX: %v", err)
	}
	_, raw := sheetOf(t, data, "IRAP Scaffold")
	if !strings.Contains(raw, "<sheetProtection ") {
		t.Errorf("worksheet XML missing <sheetProtection ...> element:\n%s", raw)
	}
}

func TestIRAPXLSXBlankEvidenceNotFabricated(t *testing.T) {
	rows := []render.IRAPRow{
		{
			ControlID:       "ism-0009",
			Label:           "NC",
			Title:           "Control: ism-0009",
			Statement:       "Some statement.",
			Implementation:  "mapped control value",
			Evidence:        "", // blank on purpose
			AssessorFinding: "",
		},
	}
	data, err := render.IRAPXLSX(rows)
	if err != nil {
		t.Fatalf("IRAPXLSX: %v", err)
	}
	grid, _ := sheetOf(t, data, "IRAP Scaffold")
	if len(grid) < 2 {
		t.Fatal("expected a header plus at least one data row")
	}
	row := grid[1]

	// The implementation value must be present (it was populated)...
	foundImpl := false
	for _, c := range row {
		if c == "mapped control value" {
			foundImpl = true
		}
	}
	if !foundImpl {
		t.Errorf("populated implementation value missing from row:\n%v", row)
	}

	// ...and the evidence cell must NOT carry a fabricated placeholder. It may
	// be absent entirely (the writer skips empty cells); if present it must be
	// the empty string.
	for i, c := range row {
		if i == 7 && strings.TrimSpace(c) != "" {
			t.Errorf("evidence cell (idx 7) fabricated text %q for blank input:\n%v", c, row)
		}
	}
}

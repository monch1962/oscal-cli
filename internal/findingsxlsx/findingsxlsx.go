// Package findingsxlsx reads a populated IRAP scaffold workbook (the shape
// rendered by internal/render/irap_xlsx.go) and returns the auditor's
// recorded findings as []ar.Finding, ready to become an OSCAL Assessment
// Results document. It mirrors the legacyxlsx connector's structure-coupled,
// stdlib-only pattern:
//
//	XLSX is a ZIP -> read xl/sharedStrings.xml (shared string table), then
//	scan the worksheets to locate the one with the IRAP header row -> map
//	columns onto the ar.Finding schema -> emit one finding per populated row.
//	A workbook may carry extra sheets (Instructions, Notes), so the scaffold
//	sheet is found by its header, not assumed to be the first worksheet.
//
// It deliberately pulls in no third-party package: it handles the shared-string
// (t="s") and inline-string (t="inlineStr") cell forms that real Excel writes,
// and aliases header spellings the way legacyxlsx does.
//
// The findings reader FAILS CLOSED: if no header row naming at least
// 'control_id' and 'assessor_finding' is found, extraction errors rather than
// silently returning an empty result. It is also honest: the auditor's
// assessor_finding text is preserved verbatim, a known status vocabulary is
// folded into AssessorStatus, and an unrecognised value lands in
// AssessorStatus as 'Not Assessed' rather than being fabricated into a
// Satisfied/Not Satisfied. Rows without a control_id are skipped, and empty
// cells stay absent. Extraction is deterministic: the same workbook always
// yields the same findings in worksheet order.
package findingsxlsx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/monch1962/oscal-cli/internal/ar"
)

// Column aliases matched (case-insensitively) against a header cell, mirroring
// legacyxlsx's adaptation surface. control_id and assessor_finding are the two
// columns whose presence makes a header the IRAP scaffold header.
var columnAliases = map[string][]string{
	"control":         {"control_id", "control id", "controlid", "control"},
	"implementation":  {"implementation"},
	"evidence":        {"evidence"},
	"assessorFinding": {"assessor_finding", "assessor finding", "assessorfinding"},
	"component":       {"component", "component_id", "component id"},
}

// statusVocab is the closed set of assessor statuses the reader recognises.
// Both spellings matter: "Partially Satisfied" is one term, "Not Satisfied"
// and "Not Assessed" are their own terms.
var statusVocab = []string{
	"Satisfied",
	"Not Satisfied",
	"Partially Satisfied",
	"Not Assessed",
}

var notAssessed = "Not Assessed"

// Extract reads a real .xlsx (a ZIP of OOXML parts) and returns the auditor's
// per-control findings as []ar.Finding, one per populated workbook row. source
// is the workbook identity (e.g. the file name) used in error messages.
func Extract(data []byte, source string) ([]ar.Finding, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("findingsxlsx: %s: open .xlsx as zip: %w", source, err)
	}
	shared, err := readSharedStrings(zr)
	if err != nil {
		return nil, err
	}
	// Scan every worksheet for the one that IS the IRAP scaffold. A workbook
	// may carry extra sheets (the renderer adds an Instructions and a Notes
	// sheet; the scaffold sheet is not guaranteed to be written first), so the
	// reader must locate the sheet with the IRAP header rather than assume it
	// is the first entry.
	for _, f := range zr.File {
		if !strings.HasPrefix(f.Name, "xl/worksheets/") || !strings.HasSuffix(f.Name, ".xml") {
			continue
		}
		findings, err := readWorksheet(f, shared, source)
		// A non-scaffold sheet has no IRAP header row (or is otherwise not in
		// the expected layout), so it is skipped; the loop keeps looking.
		if err != nil {
			continue
		}
		return findings, nil
	}
	return nil, fmt.Errorf("findingsxlsx: %s: no IRAP scaffold worksheet found under xl/worksheets/", source)
}

// sharedString holds one entry of the shared strings table.
type sharedString struct {
	Inlines []inlineText `xml:"r>t"`
	Text    string       `xml:"t"`
}

type inlineText struct {
	Text string `xml:",chardata"`
}

func readSharedStrings(zr *zip.Reader) ([]string, error) {
	var f *zip.File
	for _, zf := range zr.File {
		if zf.Name == "xl/sharedStrings.xml" {
			f = zf
			break
		}
	}
	if f == nil {
		// A shared string table is optional (inline-only workbooks are valid);
		// the caller falls back to inline string cells.
		return nil, nil
	}
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("findingsxlsx: open sharedStrings: %w", err)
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
			return nil, fmt.Errorf("findingsxlsx: parse sharedStrings: %w", err)
		}
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "si" {
			var si sharedString
			if err := dec.DecodeElement(&si, &se); err != nil {
				return nil, fmt.Errorf("findingsxlsx: decode <si>: %w", err)
			}
			txt := si.Text
			if txt == "" {
				for _, run := range si.Inlines {
					txt += run.Text
				}
			}
			out = append(out, txt)
		}
	}
	return out, nil
}

// cell is a worksheet cell; v may carry a shared-string index (t="s") or an
// inline string (t="inlineStr").
type cell struct {
	Ref       string    `xml:"r,attr"`
	Type      string    `xml:"t,attr"`
	Value     string    `xml:"v"`
	InlineStr *cellText `xml:"is"`
}

type cellText struct {
	Text string `xml:"t"`
}

type row struct {
	Cells []cell `xml:"c"`
}

type worksheet struct {
	SheetData sheetData `xml:"sheetData"`
}

type sheetData struct {
	Rows []row `xml:"row"`
}

func readWorksheet(f *zip.File, shared []string, source string) ([]ar.Finding, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("findingsxlsx: %s: open worksheet %s: %w", source, f.Name, err)
	}
	defer rc.Close()
	var ws worksheet
	if err := xml.NewDecoder(rc).Decode(&ws); err != nil {
		return nil, fmt.Errorf("findingsxlsx: %s: parse worksheet %s: %w", source, f.Name, err)
	}
	sd := ws.SheetData

	// Resolve every cell to its displayed text, placing each cell at the
	// column given by its Ref's column letters (A,B,...,AA,AB,...). Real Excel
	// writers omit empty cells, so a row's <c> elements need not be contiguous;
	// using the cell's own column keeps every value in its true column and an
	// omitted empty cell simply stays empty instead of shifting its neighbours
	// left. A cell with no Ref falls back to its slice index (some writers
	// omit r on shared/inline-string cells).
	grid := make([][]string, 0, len(sd.Rows))
	for _, r := range sd.Rows {
		vals := make([]string, len(r.Cells))
		for i, c := range r.Cells {
			idx, ok := cellColIndex(c.Ref)
			if !ok {
				idx = i
			}
			if idx >= len(vals) {
				grown := make([]string, idx+1)
				copy(grown, vals)
				vals = grown
			}
			vals[idx] = cellString(c, shared)
		}
		grid = append(grid, vals)
	}
	if len(grid) == 0 {
		return nil, fmt.Errorf("findingsxlsx: %s: workbook has no rows", source)
	}

	// Header row is the first row that names at least control_id and
	// assessor_finding.
	headerIdx, colIdx := locateHeader(grid)
	if headerIdx < 0 {
		return nil, fmt.Errorf("findingsxlsx: %s: no IRAP scaffold header row found (workbook not in the expected layout)", source)
	}

	var out []ar.Finding
	for r := headerIdx + 1; r < len(grid); r++ {
		f, ok := buildFinding(grid[r], colIdx)
		if ok {
			out = append(out, f)
		}
	}
	return out, nil
}

// cellColIndex resolves a cell reference's leading column letters (e.g. "A1"
// -> 0, "B2" -> 1, "AA3" -> 26, "AB4" -> 27) to a 0-based column index using
// bijective base-26 numbering (A=0, Z=25, AA=26). It returns false when the
// reference carries no column letters (some writers omit a cell's r attribute
// on shared/inline-string cells), leaving the caller to fall back to the
// slice index.
func cellColIndex(ref string) (int, bool) {
	if ref == "" {
		return 0, false
	}
	col := 0
	seen := false
	for i := 0; i < len(ref); i++ {
		ch := ref[i]
		if ch < 'A' || ch > 'Z' {
			break
		}
		col = col*26 + int(ch-'A'+1)
		seen = true
	}
	if !seen {
		return 0, false
	}
	return col - 1, true
}

func cellString(c cell, shared []string) string {
	switch {
	case c.Type == "s" && c.Value != "":
		idx, err := strconv.Atoi(c.Value)
		if err == nil && idx >= 0 && idx < len(shared) {
			return shared[idx]
		}
		return c.Value
	case c.InlineStr != nil:
		return c.InlineStr.Text
	default:
		return c.Value
	}
}

// aliasFor returns the canonical column key for a header spelling, or "" if
// the header is not recognised.
func aliasFor(h string) string {
	l := strings.ToLower(strings.TrimSpace(h))
	for key, aliases := range columnAliases {
		for _, a := range aliases {
			if l == a {
				return key
			}
		}
	}
	return ""
}

// locateHeader finds the first row in which at least 'control_id' and
// 'assessor_finding' columns are recognised, and returns that row index plus
// the column map. No such row means FAIL CLOSED: the workbook is not an IRAP
// scaffold.
func locateHeader(grid [][]string) (int, map[string]int) {
	for i, cells := range grid {
		colIdx := map[string]int{}
		for ci, h := range cells {
			if k := aliasFor(h); k != "" {
				if _, dup := colIdx[k]; !dup {
					colIdx[k] = ci
				}
			}
		}
		if _, ok := colIdx["control"]; ok {
			if _, ok2 := colIdx["assessorFinding"]; !ok2 {
				continue
			}
			return i, colIdx
		}
	}
	return -1, nil
}

// buildFinding turns one data row into an ar.Finding, returning (finding, ok).
// ok is false when the required control_id is missing, in which case the row
// is skipped.
func buildFinding(cells []string, colIdx map[string]int) (ar.Finding, bool) {
	cellAt := func(key string) string {
		i, ok := colIdx[key]
		if !ok || i < 0 || i >= len(cells) {
			return ""
		}
		return strings.TrimSpace(cells[i])
	}
	controlID := cellAt("control")
	if controlID == "" {
		return ar.Finding{}, false
	}
	assessorFinding := cellAt("assessorFinding")

	return ar.Finding{
		ControlID:       controlID,
		ComponentID:     cellAt("component"), // "" = the system itself
		Implementation:  cellAt("implementation"),
		Evidence:        cellAt("evidence"),
		AssessorStatus:  normalizeStatus(assessorFinding),
		AssessorFinding: assessorFinding, // raw, verbatim; never fabricated
	}, true
}

// normalizeStatus folds an assessor_finding value into the closed status
// vocabulary, case-insensitively and trimmed. A recognised term maps to its
// canonical spelling; an unrecognised value maps to 'Not Assessed' (the raw
// value is preserved separately in AssessorFinding and never dropped). An
// empty value stays empty — an absent cell stays absent.
func normalizeStatus(raw string) string {
	l := strings.ToLower(strings.TrimSpace(raw))
	if l == "" {
		return ""
	}
	for _, v := range statusVocab {
		if l == strings.ToLower(v) {
			return v
		}
	}
	return notAssessed
}

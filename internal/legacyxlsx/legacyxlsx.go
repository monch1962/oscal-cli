// Package legacyxlsx is a reference XLSX connector: it reads a genuine Excel
// workbook (a ZIP of XML parts) and emits []legacy.RawRow, the uniform shape
// the 'legacy' normalization gate consumes. It exists so an engineer adapting
// a connector to a client's file format has working, stdlib-only code to copy
// that end-to-end variation of the documented primitive:
//
//	XLSX is a ZIP -> read xl/sharedStrings.xml (shared string table) and the
//	worksheet XML -> map column headers onto the RawRow schema -> emit rows
//	with a per-row confidence.
//
// It is deliberately a thin reference, not a full OOXML parser: it handles the
// shared-string and inline-string cell forms that cover common client exports,
// aliases header spellings, and scores each row's confidence. The score is
// coarse and explained so an adapter author can adjust it for their source:
//
//	base 0.50                       (extraction is never certain)
//	+0.15  a Control column was located
//	+0.15  a System   column was located
//	+0.10  a Status column was located AND the value is a known status
//	+0.05  an Owner    column was populated
//	+0.05  a Classification column was populated
//	cap   0.95                        (never 1.00; something may be misread)
//
// A clean export (header row present, control id and system populated, known
// status) therefore lands around 0.90-0.95 and clears the default 0.80
// threshold; a row whose control id did not pattern-match or whose status is
// unusual lands lower and may go to the review queue, which is the desired
// behaviour.
//
// Required fields are ControlID and System; a data row missing either is
// skipped rather than emitted as a low-confidence claim. Rows are emitted in
// worksheet order, and extraction is deterministic: the same workbook always
// yields the same rows (the package declares no map that would randomise
// order).
package legacyxlsx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/monch1962/oscal-cli/internal/legacy"
)

var ismPattern = regexp.MustCompile(`^ism-\d+$`)

// knownStatuses are the status values the ISM-oriented schema recognises; an
// unknown Status value costs confidence rather than being trusted blindly.
var knownStatuses = map[string]bool{
	"Implemented":     true,
	"Partially":       true,
	"Planned":         true,
	"Not Implemented": true,
	"Pending":         true,
}

// Column aliases matched (case-insensitively) against a header cell. Adding a
// client's spelling here is the documented way to adapt the connector.
var columnAliases = map[string][]string{
	"control":  {"control", "controlid", "control id", "control_id", "ism", "iso"},
	"system":   {"system", "asset", "asset name", "system name", "name"},
	"status":   {"status", "state", "implemented", "implementation status"},
	"owner":    {"owner", "control owner", "owner team", "responsible"},
	"classify": {"classification", "class", "data classification", "level"},
}

// Extract reads a real .xlsx (a ZIP of OOXML parts) and returns the control
// claims it contains as adapter rows, one per populated workbook row. source
// is recorded on every row so a merged migration can be traced to the file.
func Extract(data []byte, source string) ([]legacy.RawRow, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("legacyxlsx: open .xlsx as zip: %w", err)
	}
	shared, err := readSharedStrings(zr)
	if err != nil {
		return nil, err
	}
	for _, f := range zr.File {
		if !strings.HasPrefix(f.Name, "xl/worksheets/") || !strings.HasSuffix(f.Name, ".xml") {
			continue
		}
		return readWorksheet(f, shared, source)
	}
	return nil, errors.New("legacyxlsx: no worksheet found under xl/worksheets/")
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
		// Workbook without a shared strings table is valid (inline-only); the
		// caller falls back to inline string cells.
		return nil, nil
	}
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("legacyxlsx: open sharedStrings: %w", err)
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
			return nil, fmt.Errorf("legacyxlsx: parse sharedStrings: %w", err)
		}
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "si" {
			var si sharedString
			if err := dec.DecodeElement(&si, &se); err != nil {
				return nil, fmt.Errorf("legacyxlsx: decode <si>: %w", err)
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

func readWorksheet(f *zip.File, shared []string, source string) ([]legacy.RawRow, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("legacyxlsx: open worksheet %s: %w", f.Name, err)
	}
	defer rc.Close()
	var ws worksheet
	if err := xml.NewDecoder(rc).Decode(&ws); err != nil {
		return nil, fmt.Errorf("legacyxlsx: parse worksheet %s: %w", f.Name, err)
	}
	sd := ws.SheetData

	// Resolve every cell to its displayed text.
	grid := make([][]string, 0, len(sd.Rows))
	for _, r := range sd.Rows {
		vals := make([]string, len(r.Cells))
		for i, c := range r.Cells {
			vals[i] = cellString(c, shared)
		}
		grid = append(grid, vals)
	}
	if len(grid) == 0 {
		return nil, nil
	}

	// Header row is the first row that yields at least two column matches.
	headerIdx, colIdx := locateHeader(grid)
	if headerIdx < 0 {
		return nil, errors.New("legacyxlsx: no header row found (need at least Control and System columns)")
	}

	var out []legacy.RawRow
	for r := headerIdx + 1; r < len(grid); r++ {
		rr, ok := buildRow(grid[r], colIdx, source)
		if ok {
			out = append(out, rr)
		}
	}
	return out, nil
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

// locateHeader finds the first row in which at least Control and System
// columns are recognised, and returns that row index plus the column map.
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
			if _, ok2 := colIdx["system"]; !ok2 {
				continue
			}
			return i, colIdx
		}
	}
	return -1, nil
}

// buildRow turns one data row into a RawRow, returning (row, ok). ok is false
// when a required field (control id, system) is missing, in which case the row
// is skipped rather than emitted as a low-confidence claim.
func buildRow(cells []string, colIdx map[string]int, source string) (legacy.RawRow, bool) {
	cellAt := func(key string) string {
		i, ok := colIdx[key]
		if !ok || i < 0 || i >= len(cells) {
			return ""
		}
		return strings.TrimSpace(cells[i])
	}
	controlID := cellAt("control")
	system := cellAt("system")
	if controlID == "" || system == "" {
		return legacy.RawRow{}, false
	}
	status := cellAt("status")
	owner := cellAt("owner")
	classify := cellAt("classify")

	conf := 0.50
	if controlID != "" {
		conf += 0.15
	}
	if system != "" {
		conf += 0.15
	}
	if status != "" && knownStatuses[status] {
		conf += 0.10
	}
	if owner != "" {
		conf += 0.05
	}
	if classify != "" {
		conf += 0.05
	}
	if !ismPattern.MatchString(controlID) {
		conf -= 0.15
	}
	if conf > 0.95 {
		conf = 0.95
	}
	if conf < 0.0 {
		conf = 0.0
	}

	return legacy.RawRow{
		Source:         source,
		System:         system,
		ControlID:      controlID,
		Status:         status,
		Owner:          owner,
		Classification: classify,
		Confidence:     conf,
	}, true
}

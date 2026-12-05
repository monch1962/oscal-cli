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
// The ZIP/XML plumbing (shared strings, cell placement by column reference,
// header location) is shared with the findings reader in internal/xlsxread;
// this package is the schema mapping: which columns are required (Control,
// System), how header spellings alias, and how a row scores its confidence.
// The score is coarse and explained so an adapter author can adjust it for
// their source:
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
	"fmt"
	"regexp"
	"strings"

	"github.com/monch1962/oscal-cli/internal/legacy"
	"github.com/monch1962/oscal-cli/internal/xlsxread"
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

// columnAliases matched (case-insensitively) against a header cell. Adding a
// client's spelling here is the documented way to adapt the connector.
var columnAliases = map[string][]string{
	"control":  {"control", "controlid", "control id", "control_id", "ism", "iso"},
	"system":   {"system", "asset", "asset name", "system name", "name"},
	"status":   {"status", "state", "implemented", "implementation status"},
	"owner":    {"owner", "control owner", "owner team", "responsible"},
	"classify": {"classification", "class", "data classification", "level"},
}

// Extract reads a real .xlsx (a ZIP of OOXML parts) and returns the control
// claims it contains as adapter rows, one per populated workbook row. The data
// sheet is found by its Control/System header, so a cover or instructions
// sheet earlier in the workbook is skipped. source is recorded on every row so
// a merged migration can be traced to the file.
func Extract(data []byte, source string) ([]legacy.RawRow, error) {
	sheets, err := xlsxread.Sheets(data)
	if err != nil {
		return nil, fmt.Errorf("legacyxlsx: %v", err)
	}
	for _, grid := range sheets {
		headerIdx, colIdx := xlsxread.LocateHeader(grid, columnAliases, "control", "system")
		if headerIdx < 0 {
			continue
		}
		var out []legacy.RawRow
		for r := headerIdx + 1; r < len(grid); r++ {
			if rr, ok := buildRow(grid[r], colIdx, source); ok {
				out = append(out, rr)
			}
		}
		return out, nil
	}
	return nil, fmt.Errorf("legacyxlsx: no worksheet with Control and System header columns found")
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

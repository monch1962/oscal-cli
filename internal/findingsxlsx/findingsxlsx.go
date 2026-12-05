// Package findingsxlsx reads a populated IRAP scaffold workbook (the shape
// rendered by internal/render/irap_xlsx.go) and returns the auditor's
// recorded findings as []ar.Finding, ready to become an OSCAL Assessment
// Results document. The ZIP/XML plumbing (shared strings, cell placement by
// column reference, header location) is shared with the legacy connector in
// internal/xlsxread; this package maps the IRAP scaffold's columns onto the
// ar.Finding schema.
//
// It deliberately pulls in no third-party package: it handles the shared-string
// (t="s") and inline-string (t="inlineStr") cell forms that real Excel writes,
// and aliases header spellings.
//
// The findings reader FAILS CLOSED: if no worksheet names at least 'control_id'
// and 'assessor_finding', extraction errors rather than silently returning an
// empty result. It is also honest: the auditor's assessor_finding text is
// preserved verbatim, a known status vocabulary is folded into AssessorStatus,
// and an unrecognised value lands in AssessorStatus as 'Not Assessed' rather
// than being fabricated into a Satisfied/Not Satisfied. Rows without a
// control_id are skipped, and empty cells stay absent. Extraction is
// deterministic: the same workbook always yields the same findings in
// worksheet order.
package findingsxlsx

import (
	"fmt"
	"strings"

	"github.com/monch1962/oscal-cli/internal/ar"
	"github.com/monch1962/oscal-cli/internal/xlsxread"
)

// columnAliases matched (case-insensitively) against a header cell. control_id
// and assessor_finding are the two columns whose presence makes a header the
// IRAP scaffold header.
var columnAliases = map[string][]string{
	"control":         {"control_id", "control id", "controlid", "control"},
	"implementation":  {"implementation"},
	"evidence":        {"evidence"},
	"assessorFinding": {"assessor_finding", "assessor finding", "assessorfinding"},
	"component":       {"component", "component_id", "component id"},
	"owner":           {"owner", "remediation owner", "remediation_owner", "action owner"},
	"due":             {"due", "due date", "due_date", "target date"},
	"likelihood":      {"likelihood", "probability"},
	"impact":          {"impact", "consequence"},
	"severity":        {"severity", "risk rating", "risk_rating", "rating"},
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
// is the workbook identity (e.g. the file name) used in error messages. The
// scaffold sheet is found by its header, so extra sheets (Instructions, Notes)
// are skipped.
func Extract(data []byte, source string) ([]ar.Finding, error) {
	sheets, err := xlsxread.Sheets(data)
	if err != nil {
		return nil, fmt.Errorf("findingsxlsx: %s: %v", source, err)
	}
	for _, grid := range sheets {
		headerIdx, colIdx := xlsxread.LocateHeader(grid, columnAliases, "control", "assessorFinding")
		if headerIdx < 0 {
			continue
		}
		var out []ar.Finding
		for r := headerIdx + 1; r < len(grid); r++ {
			if f, ok := buildFinding(grid[r], colIdx); ok {
				out = append(out, f)
			}
		}
		return out, nil
	}
	return nil, fmt.Errorf("findingsxlsx: %s: no IRAP scaffold worksheet found", source)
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
		Owner:           cellAt("owner"),
		Due:             cellAt("due"),
		Likelihood:      cellAt("likelihood"),
		Impact:          cellAt("impact"),
		Severity:        cellAt("severity"),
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

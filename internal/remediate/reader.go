package remediate

// The client-facing half: a spreadsheet, because that is what clients fill in.

import (
	"fmt"
	"strings"

	"github.com/monch1962/oscal-cli/internal/xlsxread"
)

// columnAliases are matched case-insensitively against header cells. control and
// status are the two columns whose presence identifies a response sheet.
var columnAliases = map[string][]string{
	"control":   {"control_id", "control id", "controlid", "control"},
	"status":    {"remediation_status", "remediation status", "status"},
	"completed": {"completed_on", "completed on", "completed", "completion date", "done on"},
	"evidence":  {"evidence", "evidence reference"},
	"note":      {"note", "comment", "comments", "remarks"},
}

// ReadResponses reads the response workbook. Rows with no control id are
// skipped (a spacer or a note row); a sheet with no header is not accepted,
// because reading the wrong sheet silently is worse than failing.
func ReadResponses(data []byte, source string) ([]Row, error) {
	sheets, err := xlsxread.Sheets(data)
	if err != nil {
		return nil, fmt.Errorf("remediate: %s: %v", source, err)
	}
	for _, grid := range sheets {
		headerIdx, colIdx := xlsxread.LocateHeader(grid, columnAliases, "control", "status")
		if headerIdx < 0 {
			continue
		}
		var out []Row
		for r := headerIdx + 1; r < len(grid); r++ {
			cells := grid[r]
			id := strings.TrimSpace(cell(cells, colIdx, "control"))
			if id == "" {
				continue
			}
			out = append(out, Row{
				ControlID:   id,
				Status:      strings.TrimSpace(cell(cells, colIdx, "status")),
				CompletedOn: strings.TrimSpace(cell(cells, colIdx, "completed")),
				Evidence:    strings.TrimSpace(cell(cells, colIdx, "evidence")),
				Note:        strings.TrimSpace(cell(cells, colIdx, "note")),
			})
		}
		if len(out) == 0 {
			return nil, fmt.Errorf("remediate: %s: the response sheet has a header but no rows", source)
		}
		return out, nil
	}
	return nil, fmt.Errorf("remediate: %s: no response sheet found (needs control_id and status columns)", source)
}

func cell(cells []string, colIdx map[string]int, key string) string {
	i, ok := colIdx[key]
	if !ok || i >= len(cells) {
		return ""
	}
	return cells[i]
}

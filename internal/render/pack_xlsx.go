package render

import (
	"strings"
)

// packXLSX is the evidence-pack scaffold: a protected workbook an assessor
// can complete without breaking the structure. Factual columns (control_id,
// source, group, title, statement, citation, crosswalk) are locked;
// implementation / evidence / assessor_finding / auditor_notes are unlocked.
// The assessor_finding column carries the same closed status vocabulary as
// the IRAP scaffold, so a future ingest path can consume it without
// reconciliation.
//
// It records what the assessed control list contains and the analyst
// crosswalk; it does not assert that anything is implemented or certified.
var packXLSXHeaders = []string{
	"control_id", "source", "group", "title", "statement", "citation",
	"crosswalk", "implementation", "evidence", "assessor_finding", "auditor_notes",
}

// packFactColumns = number of locked factual columns; everything from
// implementation onward is the assessor's.
const packFactColumns = 7

var packInstructions = []string{
	"Evidence-pack scaffold",
	"",
	"Cells you may edit: implementation, evidence, assessor_finding and auditor_notes.",
	"All other cells (control_id, source, group, title, statement, citation, crosswalk) are locked.",
	"",
	"assessor_finding values (use the drop-down):",
	"Satisfied / Not Satisfied / Partially Satisfied / Not Assessed",
	"",
	"Each row is one control in the assessed list. source is the instrument the",
	"control came from (CIRMP / SOCI / AESCSF); crosswalk lists the AESCSF v2",
	"controls the analyst maps onto the obligation where one exists.",
	"",
	"This scaffold describes the assessed control list; completing it does not by",
	"itself certify compliance — the assessor's finding is recorded per control",
	"and the supporting evidence must survive independent review.",
}

// PackXLSX renders the workbook via the shared scaffold writer.
func PackXLSX(rows []PackRow) ([]byte, error) {
	values := make([][]string, len(rows))
	for i, r := range rows {
		values[i] = []string{
			r.ControlID, r.Source, r.Group, r.Title, r.Statement, r.Citation,
			strings.Join(r.Crosswalk, "; "),
			r.Implementation, r.Evidence, r.AssessorFinding, r.AuditorNotes,
		}
	}
	return writeScaffold("Evidence Pack", packXLSXHeaders, packFactColumns, values, packInstructions)
}

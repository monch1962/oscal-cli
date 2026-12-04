// Assessor XLSX rendering for component-definition hardening controls: a
// protected workbook an assessor can complete without breaking the structure.
// Factual columns (domain, control-id, source-id, source, control description)
// are locked; implementation / evidence / assessor_finding / auditor_notes are
// unlocked so the assessor can record their view. The assessor_finding column
// carries the same closed status vocabulary as the IRAP scaffold, so a future
// ingest path can consume it without reconciliation.
//
// It records what the component-definition says each security domain supports
// and the assessor's view on it; it does not assert that anything is
// implemented or certified.
package render

import (
	"github.com/monch1962/oscal-cli/internal/componentdef"
)

// assessorXLSXHeaders line up with the data model and the assessor's columns,
// matching how the IRAP scaffold is laid out (facts locked, view editable).
var assessorXLSXHeaders = []string{
	"domain", "control_id", "source_id", "source", "control_description",
	"implementation", "evidence", "assessor_finding", "auditor_notes",
}

// assessorFactColumns = number of locked factual columns (0-indexed into the
// header slice); everything from implementation onward is the assessor's.
const assessorFactColumns = 5

// assessorInstructions states the contract with the component-hardening
// assessor.
var assessorInstructions = []string{
	"Component hardening assessor scaffold",
	"",
	"Cells you may edit: implementation, evidence, assessor_finding and auditor_notes.",
	"All other cells (domain, control_id, source_id, source, control_description) are locked.",
	"",
	"assessor_finding values (use the drop-down):",
	"Satisfied / Not Satisfied / Partially Satisfied / Not Assessed",
	"",
	"Each row is one control the component-definition records as supported by the",
	"security domain in 'domain'. The description and provenance (source, source_id)",
	"come from the component-definition; the assessor records their view.",
	"",
	"This records the assessor's view on the catalogue; it does not assert implementation",
	"or certification.",
}

// AssessorXLSX builds a protected .xlsx scaffold from harvested component
// controls and returns its bytes. Fact rows are locked; the assessor columns
// are editable and constrained to the status vocabulary.
func AssessorXLSX(reqs []componentdef.ControlReq) ([]byte, error) {
	values := make([][]string, len(reqs))
	for i, r := range reqs {
		values[i] = []string{
			r.Domain, r.ControlID, r.SourceID, r.Source, r.Description,
			"", "", "", "",
		}
	}
	return writeScaffold("Assessor Scaffold", assessorXLSXHeaders, assessorFactColumns, values, assessorInstructions)
}

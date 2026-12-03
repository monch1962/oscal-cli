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
	"bytes"
	"strconv"

	"github.com/monch1962/oscal-cli/internal/componentdef"
	"github.com/xuri/excelize/v2"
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

// AssessorXLSX builds a protected .xlsx scaffold from harvested component
// controls and returns its bytes. Fact rows are locked; the assessor columns
// are editable and constrained to the status vocabulary.
func AssessorXLSX(reqs []componentdef.ControlReq) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	if err := f.SetSheetName("Sheet1", "Assessor Scaffold"); err != nil {
		return nil, err
	}
	if _, err := f.NewSheet("Instructions"); err != nil {
		return nil, err
	}
	if _, err := f.NewSheet("Notes"); err != nil {
		return nil, err
	}

	locked, err := f.NewStyle(&excelize.Style{Protection: &excelize.Protection{Locked: true}})
	if err != nil {
		return nil, err
	}
	editable, err := f.NewStyle(&excelize.Style{Protection: &excelize.Protection{Locked: false}})
	if err != nil {
		return nil, err
	}

	sheet := "Assessor Scaffold"
	for col, h := range assessorXLSXHeaders {
		cell := colName(col) + "1"
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return nil, err
		}
		if err := f.SetCellStyle(sheet, cell, cell, locked); err != nil {
			return nil, err
		}
	}

	for ri, r := range reqs {
		rowNum := ri + 2 // header occupies row 1
		facts := []string{
			r.Domain, r.ControlID, r.SourceID, r.Source, r.Description,
		}
		for col := 0; col < assessorFactColumns; col++ {
			cell := colName(col) + strconv.Itoa(rowNum)
			if err := f.SetCellValue(sheet, cell, facts[col]); err != nil {
				return nil, err
			}
		}
		// Lock the factual block; assessor columns start at index 5 (F).
		if err := f.SetCellStyle(sheet, colName(0)+strconv.Itoa(rowNum), colName(assessorFactColumns-1)+strconv.Itoa(rowNum), locked); err != nil {
			return nil, err
		}
		if err := f.SetCellStyle(sheet, "F"+strconv.Itoa(rowNum), "I"+strconv.Itoa(rowNum), editable); err != nil {
			return nil, err
		}
	}

	// Constrain the assessor_finding column (H) to the ingest vocabulary.
	if len(reqs) > 0 {
		dv := excelize.NewDataValidation(true)
		dv.SetSqref("H2:H" + strconv.Itoa(len(reqs)+1))
		if err := dv.SetDropList(assessorStatusVocabulary); err != nil {
			return nil, err
		}
		dv.ShowErrorMessage = true
		dv.ErrorTitle = strPtr("Invalid assessor finding")
		dv.Error = strPtr("assessor_finding must be one of: Satisfied, Not Satisfied, Partially Satisfied, Not Assessed.")
		if err := f.AddDataValidation(sheet, dv); err != nil {
			return nil, err
		}
	}

	// Instructions: locked, describing the contract with the assessor.
	instr := []string{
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
	for i, line := range instr {
		cell := "A" + strconv.Itoa(i+1)
		if err := f.SetCellValue("Instructions", cell, line); err != nil {
			return nil, err
		}
		if err := f.SetCellStyle("Instructions", cell, cell, locked); err != nil {
			return nil, err
		}
	}

	if err := f.SetCellValue("Notes", "A1", "Assessor notes (editable):"); err != nil {
		return nil, err
	}

	protect := func(s string) error {
		return f.ProtectSheet(s, &excelize.SheetProtectionOptions{
			SelectLockedCells:   true,
			SelectUnlockedCells: true,
			FormatCells:         false,
			InsertRows:          false,
			DeleteRows:          false,
			InsertColumns:       false,
			DeleteColumns:       false,
		})
	}
	for _, s := range []string{sheet, "Instructions"} {
		if err := protect(s); err != nil {
			return nil, err
		}
	}

	var buf bytes.Buffer
	if _, err := f.WriteTo(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

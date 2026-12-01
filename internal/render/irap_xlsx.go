// XLSX rendering of the IRAP control-matrix scaffold: a protected workbook an
// IRAP assessor can fill in without breaking the structure. Factual columns
// are locked; implementation / evidence / assessor_finding / auditor_notes are
// unlocked so the assessor can record their view. The assessor_finding column
// carries a drop-down of the status vocabulary so the ingest path stays clean.
//
// It is still a scaffold, never an assessment: it lists the controls in scope
// and records the assessor's view; it does not assert implementation.
package render

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// irapXLSXHeaders matches the CSV header in IRAPCSV plus the auditor-facing
// audit column, so the workbook columns line up with the ingest schema.
var irapXLSXHeaders = []string{
	"control_id", "label", "title", "statement", "applicability",
	"essential_eight", "implementation", "evidence", "assessor_finding", "auditor_notes",
}

// irapFactColumns are the locked, auto-filled factual columns (0-indexed into
// irapXLSXHeaders). Everything from implementation onward is the assessor's.
const irapFactColumns = 6

// assessorStatusVocabulary is the closed set of assessor_finding values the
// ingest path accepts; enforced by a list validation on the workbook column.
var assessorStatusVocabulary = []string{
	"Satisfied", "Not Satisfied", "Partially Satisfied", "Not Assessed",
}

// IRAPXLSX builds a protected .xlsx scaffold and returns its bytes. Threat
// structure is locked; the assessor columns are editable and constrained to
// the status vocabulary so the workbook survives the round-trip back into
// OSCAL Assessment Results.
func IRAPXLSX(rows []IRAPRow) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	if err := f.SetSheetName("Sheet1", "IRAP Scaffold"); err != nil {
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

	sheet := "IRAP Scaffold"
	for col, h := range irapXLSXHeaders {
		cell := colName(col) + "1"
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return nil, err
		}
		// The header row is structural: lock the whole row.
		if err := f.SetCellStyle(sheet, cell, cell, locked); err != nil {
			return nil, err
		}
	}

	for ri, r := range rows {
		rowNum := ri + 2 // header occupies row 1
		facts := [irapFactColumns]string{
			r.ControlID, r.Label, r.Title, r.Statement,
			strings.Join(r.Applicability, "; "), strings.Join(r.EssentialEight, "; "),
		}
		for col := 0; col < irapFactColumns; col++ {
			cell := colName(col) + strconv.Itoa(rowNum)
			if err := f.SetCellValue(sheet, cell, facts[col]); err != nil {
				return nil, err
			}
		}
		if err := f.SetCellStyle(sheet, colName(0)+strconv.Itoa(rowNum), colName(irapFactColumns-1)+strconv.Itoa(rowNum), locked); err != nil {
			return nil, err
		}

		// Assessor columns are written only when populated (never fabricated);
		// auditor_notes starts blank for the audit trail.
		if r.Implementation != "" {
			if err := f.SetCellValue(sheet, "G"+strconv.Itoa(rowNum), r.Implementation); err != nil {
				return nil, err
			}
		}
		if r.Evidence != "" {
			if err := f.SetCellValue(sheet, "H"+strconv.Itoa(rowNum), r.Evidence); err != nil {
				return nil, err
			}
		}
		if r.AssessorFinding != "" {
			if err := f.SetCellValue(sheet, "I"+strconv.Itoa(rowNum), r.AssessorFinding); err != nil {
				return nil, err
			}
		}
		if err := f.SetCellStyle(sheet, "G"+strconv.Itoa(rowNum), "J"+strconv.Itoa(rowNum), editable); err != nil {
			return nil, err
		}
	}

	// Constrain the assessor_finding column to the ingest vocabulary.
	if len(rows) > 0 {
		dv := excelize.NewDataValidation(true)
		dv.SetSqref("I2:I" + strconv.Itoa(len(rows)+1))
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

	// Instructions: fully locked, describing the contract with the assessor.
	instr := []string{
		"IRAP control-matrix scaffold",
		"",
		"Cells you may edit: implementation, evidence, assessor_finding and auditor_notes.",
		"All other cells (control_id, label, title, statement, applicability, essential_eight) are locked.",
		"",
		"assessor_finding values (use the drop-down):",
		"Satisfied / Not Satisfied / Partially Satisfied / Not Assessed",
		"",
		"This records the assessor's view; it does not assert implementation or certification.",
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

	// Notes: an editable scratch cell for the auditor's working notes.
	if err := f.SetCellValue("Notes", "A1", "Auditor notes (editable):"); err != nil {
		return nil, err
	}

	// Lock the structural sheets so the auditor cannot break them. (v2.9.1
	// exposes no DeleteSheet field — sheet deletion is workbook-level, not
	// per-sheet.) Without ProtectSheet a Locked style is inert, so the
	// Instructions sheet gets protection too or its contract text is editable.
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

// colName returns the Excel column reference for a 0-indexed column number
// (0 -> A, 1 -> B, ... 25 -> Z, 26 -> AA).
func colName(col int) string {
	s := ""
	for col >= 0 {
		s = string(rune('A'+col%26)) + s
		col = col/26 - 1
	}
	return s
}

// strPtr returns a pointer to a copy of s, for excelize's *string option fields.
func strPtr(s string) *string { return &s }

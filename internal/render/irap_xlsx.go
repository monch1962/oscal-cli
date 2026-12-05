// XLSX rendering of the assessor scaffold workbooks: a protected workbook an
// IRAP assessor (or component-hardening assessor) can fill in without breaking
// the structure. Factual columns are locked; implementation / evidence /
// assessor_finding / auditor_notes are unlocked so the assessor can record
// their view. The assessor_finding column carries a drop-down of the status
// vocabulary so the ingest path stays clean.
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

// irapInstructions states the contract with the IRAP assessor.
var irapInstructions = []string{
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

// IRAPXLSX builds a protected .xlsx scaffold and returns its bytes. Threat
// structure is locked; the assessor columns are editable and constrained to
// the status vocabulary so the workbook survives the round-trip back into
// OSCAL Assessment Results.
func IRAPXLSX(rows []IRAPRow) ([]byte, error) {
	values := make([][]string, len(rows))
	for i, r := range rows {
		values[i] = []string{
			r.ControlID, r.Label, r.Title, r.Statement,
			strings.Join(r.Applicability, "; "), strings.Join(r.EssentialEight, "; "),
			r.Implementation, r.Evidence, r.AssessorFinding, "",
		}
	}
	return writeScaffold("IRAP Scaffold", irapXLSXHeaders, irapFactColumns, values, irapInstructions)
}

// writeScaffold builds a protected assessor workbook shared by the IRAP and
// component-hardening scaffolds. headers names every column; factCols is how
// many leading columns are locked facts; values holds one row per control.
// assessor_finding is the second-to-last header column. Blank assessor cells
// are left absent (never fabricated); the fact cells are written as-is.
func writeScaffold(sheet string, headers []string, factCols int, values [][]string, instructions []string) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()

	if err := f.SetSheetName("Sheet1", sheet); err != nil {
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

	for col, h := range headers {
		cell := colName(col) + "1"
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return nil, err
		}
		// The header row is structural: lock the whole row.
		if err := f.SetCellStyle(sheet, cell, cell, locked); err != nil {
			return nil, err
		}
	}

	for ri, vals := range values {
		rowNum := ri + 2 // header occupies row 1
		for col := 0; col < len(headers); col++ {
			if col >= factCols && vals[col] == "" {
				continue // blank assessor cells stay absent, never fabricated
			}
			cell := colName(col) + strconv.Itoa(rowNum)
			if err := f.SetCellValue(sheet, cell, vals[col]); err != nil {
				return nil, err
			}
		}
		if err := f.SetCellStyle(sheet, colName(0)+strconv.Itoa(rowNum), colName(factCols-1)+strconv.Itoa(rowNum), locked); err != nil {
			return nil, err
		}
		if err := f.SetCellStyle(sheet, colName(factCols)+strconv.Itoa(rowNum), colName(len(headers)-1)+strconv.Itoa(rowNum), editable); err != nil {
			return nil, err
		}
	}

	// Constrain the assessor_finding column (second-to-last) to the ingest
	// vocabulary.
	if len(values) > 0 {
		col := colName(len(headers) - 2)
		dv := excelize.NewDataValidation(true)
		dv.SetSqref(col + "2:" + col + strconv.Itoa(len(values)+1))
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
	for i, line := range instructions {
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

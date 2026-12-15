// Command mkresponse writes the remediation response sheet the demo and CI use.
//
// It exists so the response workbook is generated from code rather than
// committed as a binary blob: the columns are the contract, and a reader can see
// them without opening a spreadsheet.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/xuri/excelize/v2"
)

func main() {
	out := flag.String("out", "", "path to write the response sheet to")
	flag.Parse()
	if *out == "" {
		fmt.Fprintln(os.Stderr, "usage: mkresponse -out responses.xlsx")
		os.Exit(2)
	}

	f, err := os.Create(*out)
	if err != nil {
		fail(err)
	}
	defer f.Close()
	rows := [][]string{
		{"ism-0043", "closed", "2026-03-01", "board-minute-2026-03", "Provider reporting timings documented and agreed."},
		{"ism-1405", "investigating", "", "", "Owner identified; log sources being enumerated."},
	}
	if err := writeResponseSheet(f, rows); err != nil {
		fail(err)
	}
	fmt.Printf("wrote %s (%d rows)\n", *out, len(rows))
}

// writeResponseSheet writes the remediation response workbook to w: one row of
// column headers (the contract the remediate verb reads back) then the given
// data rows. It is the single builder both the command and the tests drive, so
// the columns can never drift between the binary and its coverage.
func writeResponseSheet(w io.Writer, rows [][]string) error {
	f := excelize.NewFile()
	sh := f.GetSheetName(0)
	headers := []string{"control_id", "remediation_status", "completed_on", "evidence", "note"}
	for i, h := range headers {
		if err := f.SetCellValue(sh, cellName(i+1, 1), h); err != nil {
			return err
		}
	}
	for r, row := range rows {
		for c, v := range row {
			if err := f.SetCellValue(sh, cellName(c+1, r+2), v); err != nil {
				return err
			}
		}
	}
	if _, err := f.WriteTo(w); err != nil {
		return err
	}
	return nil
}

// cellName is A1-notation for a 1-indexed (col, row), the same convention the
// reader side (GetCellValue) uses, so a written cell and its read agree.
func cellName(col, row int) string {
	name, _ := excelize.CoordinatesToCellName(col, row)
	return name
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "mkresponse:", err)
	os.Exit(1)
}

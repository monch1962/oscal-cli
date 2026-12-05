// Command mkresponse writes the remediation response sheet the demo and CI use.
//
// It exists so the response workbook is generated from code rather than
// committed as a binary blob: the columns are the contract, and a reader can see
// them without opening a spreadsheet.
package main

import (
	"flag"
	"fmt"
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

	f := excelize.NewFile()
	sh := f.GetSheetName(0)
	headers := []string{"control_id", "remediation_status", "completed_on", "evidence", "note"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		if err := f.SetCellValue(sh, cell, h); err != nil {
			fail(err)
		}
	}
	rows := [][]string{
		{"ism-0043", "closed", "2026-03-01", "board-minute-2026-03", "Provider reporting timings documented and agreed."},
		{"ism-1405", "investigating", "", "", "Owner identified; log sources being enumerated."},
	}
	for r, row := range rows {
		for i, v := range row {
			cell, _ := excelize.CoordinatesToCellName(i+1, r+2)
			if err := f.SetCellValue(sh, cell, v); err != nil {
				fail(err)
			}
		}
	}
	if err := f.SaveAs(*out); err != nil {
		fail(err)
	}
	fmt.Printf("wrote %s (%d rows)\n", *out, len(rows))
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "mkresponse:", err)
	os.Exit(1)
}

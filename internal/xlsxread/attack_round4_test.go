package xlsxread

import (
	"archive/zip"
	"bytes"
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"
)

// xlsxWithCell builds a one-sheet workbook whose A1 cell is an inline string.
// ref is the cell reference (normally "A1"); a hostile workbook controls it.
func xlsxWithCell(ref, payload string) []byte {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("xl/worksheets/sheet1.xml")
	fmt.Fprintf(w, `<?xml version="1.0"?><worksheet><sheetData><row r="1">`+
		`<c r="%s" t="inlineStr"><is><t>%s</t></is></c>`+
		`</row></sheetData></worksheet>`, ref, payload)
	_ = zw.Close()
	return buf.Bytes()
}

// xlsxWithSheets builds a workbook with n worksheet parts, each holding one
// inline string of payload bytes. The payload is one repeated character, so the
// zip is tiny while the inflated size is n*payload bytes.
func xlsxWithSheets(t *testing.T, n, payload int) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	body := strings.Repeat("A", payload)
	for i := 0; i < n; i++ {
		w, err := zw.Create(fmt.Sprintf("xl/worksheets/sheet%d.xml", i+1))
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(w, `<?xml version="1.0"?><worksheet><sheetData><row r="1">`+
			`<c r="A1" t="inlineStr"><is><t>%s</t></is></c>`+
			`</row></sheetData></worksheet>`, body)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// ── R14: a cell reference's column letters size an allocation without bound ───
// worksheetGrid grows the row slice to idx+1 where idx comes from the cell's
// ref attribute (bijective base-26 over however many letters the document has).
// "ZZZZZZZZZZ1" is a column index in the hundreds of billions: the make() panics
// ("len out of range") — a worksheet cell turns into a crash / allocation
// request. Excel's last column is XFD (16384), so anything past it is not a
// cell reference at all.
//
// CAPEC-130: excessive allocation / unchecked input length.
func TestAttack_SheetCellColumnReferenceIsBounded(t *testing.T) {
	for _, ref := range []string{
		"ZZZZZZZZZZ1",                 // ~1.4e14 columns
		"XFE1",                        // one past Excel's last column (XFD)
		strings.Repeat("A", 40) + "1", // overflows a 64-bit int outright
	} {
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("Sheets panicked on cell reference %q: %v", ref, r)
				}
			}()
			data := xlsxWithCell(ref, "x")
			if _, err := Sheets(data); err == nil {
				t.Errorf("cell reference %q was accepted; a column past XFD is not a cell reference", ref)
			}
		}()
	}
	// Mirror: a real reference, including the last Excel column, still reads.
	data := xlsxWithCell("XFD1", "last")
	sheets, err := Sheets(data)
	if err != nil {
		t.Fatalf("XFD1 (Excel's last column) was rejected: %v", err)
	}
	if len(sheets) != 1 || len(sheets[0]) != 1 || len(sheets[0][0]) != 16384 || sheets[0][0][16383] != "last" {
		t.Errorf("XFD1 did not place the cell at the last column: cols=%d", len(sheets[0][0]))
	}
}

// ── R15: the decompression cap is per part, so many parts are unbounded ──────
// maxEntryBytes bounds ONE zip entry. A workbook with many worksheet parts (a
// tiny zip: repeated text compresses to almost nothing) inflates each part to
// its own 64 MB allowance, so total memory is parts x cap. Nothing counts the
// total.
//
// CAPEC-130 / CAPEC-229: decompression bomb split across parts.
func TestAttack_SheetTotalDecompressionIsBounded(t *testing.T) {
	const parts, per = 24, 3 << 20 // 72 MiB declared across 24 parts
	data := xlsxWithSheets(t, parts, per)
	if len(data) > 1<<20 {
		t.Fatalf("test fixture is not small on the wire: %d bytes", len(data))
	}

	var m0, m1 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m0)
	start := time.Now()
	sheets, err := Sheets(data)
	elapsed := time.Since(start)
	runtime.ReadMemStats(&m1)
	alloc := float64(m1.TotalAlloc-m0.TotalAlloc) / (1 << 20)

	if err == nil {
		t.Fatalf("Sheets accepted a %d-byte workbook declaring %d MiB across %d parts "+
			"(expanded %d sheets, %.0f MiB allocated in %v): the per-part cap has no total",
			len(data), parts*per>>20, parts, len(sheets), alloc, elapsed)
	}
	// The rejection must come from the declared sizes, before inflating them.
	if alloc > 16 {
		t.Errorf("rejecting the workbook still allocated %.0f MiB; the total should be checked from the zip directory", alloc)
	}
}

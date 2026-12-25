// Package xlsxread reads the parts of an .xlsx (a ZIP of OOXML XML) that the
// CLI's two workbook consumers need: the shared-string table and every
// worksheet as a cell grid. Cells are placed by their column reference (A, B,
// …, AA, …), so a sparse row (Excel omits empty cells) keeps every value in
// its true column instead of shifting its neighbours left. Header matching is
// shared too: the consumers differ only in which columns they require and how
// they map a row.
//
// It is deliberately a thin reference, not a full OOXML parser: it handles the
// shared-string (t="s") and inline-string (t="inlineStr") cell forms that
// cover common Excel exports.
package xlsxread

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Sheet is one worksheet's cell grid (rows of cells, columns by reference).
type Sheet [][]string

// maxEntryBytes caps how much one zip part may decompress to, so a crafted
// workbook (a small zip that expands to gigabytes) cannot exhaust memory.
// var, not const, so an internal test can lower it.
var maxEntryBytes uint64 = 64 << 20

// maxTotalBytes caps the declared decompressed size of every part one workbook
// may contribute. maxEntryBytes bounds a single part, but a workbook is a zip:
// many parts each under the per-part cap multiply. A 79 KB upload declaring 24
// worksheets of 3 MiB each inflated to 336 MiB of allocated strings before any
// consumer could look at it. The total is read from the zip directory, so an
// over-budget workbook is refused before anything inflates.
var maxTotalBytes uint64 = 64 << 20

// isReadPart reports whether a zip entry is a part Sheets will inflate: the
// shared-string table or a worksheet.
func isReadPart(name string) bool {
	if name == "xl/sharedStrings.xml" {
		return true
	}
	return strings.HasPrefix(name, "xl/worksheets/") && strings.HasSuffix(name, ".xml")
}

// checkTotalSize sums the declared uncompressed sizes of the parts read and
// refuses the workbook when the total is over maxTotalBytes.
func checkTotalSize(zr *zip.Reader) error {
	var total uint64
	for _, f := range zr.File {
		if !isReadPart(f.Name) {
			continue
		}
		total += f.UncompressedSize64
		if total > maxTotalBytes {
			return fmt.Errorf("workbook parts declare %d bytes decompressed (%s and the parts before it), exceeds %d-byte total cap",
				total, f.Name, maxTotalBytes)
		}
	}
	return nil
}

// Sheets returns one sheet per worksheet, in ZIP order. A worksheet is
// included even when empty; finding the one with the required header is the
// caller's job (see LocateHeader).
func Sheets(data []byte) ([]Sheet, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("open .xlsx as zip: %w", err)
	}
	if err := checkTotalSize(zr); err != nil {
		return nil, err
	}
	shared, err := readSharedStrings(zr)
	if err != nil {
		return nil, err
	}
	var out []Sheet
	for _, f := range zr.File {
		if !strings.HasPrefix(f.Name, "xl/worksheets/") || !strings.HasSuffix(f.Name, ".xml") {
			continue
		}
		if f.UncompressedSize64 > maxEntryBytes {
			return nil, fmt.Errorf("worksheet %s decompresses to %d bytes, exceeds %d-byte cap", f.Name, f.UncompressedSize64, maxEntryBytes)
		}
		grid, err := worksheetGrid(f, shared)
		if err != nil {
			return nil, err
		}
		out = append(out, grid)
	}
	return out, nil
}

// AliasFor returns the canonical column key for a header cell value, or ""
// when the header is not recognised.
func AliasFor(h string, aliases map[string][]string) string {
	l := strings.ToLower(strings.TrimSpace(h))
	for key, als := range aliases {
		for _, a := range als {
			if l == a {
				return key
			}
		}
	}
	return ""
}

// LocateHeader finds the first row whose cells name every required column key,
// and returns that row index plus the column index map. It returns -1 when no
// row satisfies the header contract.
func LocateHeader(grid [][]string, aliases map[string][]string, required ...string) (int, map[string]int) {
	for i, cells := range grid {
		colIdx := map[string]int{}
		for ci, h := range cells {
			if k := AliasFor(h, aliases); k != "" {
				if _, dup := colIdx[k]; !dup {
					colIdx[k] = ci
				}
			}
		}
		ok := true
		for _, r := range required {
			if _, found := colIdx[r]; !found {
				ok = false
				break
			}
		}
		if ok {
			return i, colIdx
		}
	}
	return -1, nil
}

// sharedString holds one entry of the shared strings table.
type sharedString struct {
	Inlines []inlineText `xml:"r>t"`
	Text    string       `xml:"t"`
}

type inlineText struct {
	Text string `xml:",chardata"`
}

func readSharedStrings(zr *zip.Reader) ([]string, error) {
	var f *zip.File
	for _, zf := range zr.File {
		if zf.Name == "xl/sharedStrings.xml" {
			f = zf
			break
		}
	}
	if f == nil {
		// A shared string table is optional (inline-only workbooks are valid).
		return nil, nil
	}
	if f.UncompressedSize64 > maxEntryBytes {
		return nil, fmt.Errorf("sharedStrings decompresses to %d bytes, exceeds %d-byte cap", f.UncompressedSize64, maxEntryBytes)
	}
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("open sharedStrings: %w", err)
	}
	defer rc.Close()
	dec := xml.NewDecoder(rc)
	var out []string
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse sharedStrings: %w", err)
		}
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "si" {
			var si sharedString
			if err := dec.DecodeElement(&si, &se); err != nil {
				return nil, fmt.Errorf("decode <si>: %w", err)
			}
			txt := si.Text
			if txt == "" {
				for _, run := range si.Inlines {
					txt += run.Text
				}
			}
			out = append(out, txt)
		}
	}
	return out, nil
}

// cell is a worksheet cell; v may carry a shared-string index (t="s") or an
// inline string (t="inlineStr").
type cell struct {
	Ref       string    `xml:"r,attr"`
	Type      string    `xml:"t,attr"`
	Value     string    `xml:"v"`
	InlineStr *cellText `xml:"is"`
}

type cellText struct {
	Text string `xml:"t"`
}

type row struct {
	Cells []cell `xml:"c"`
}

type worksheet struct {
	SheetData sheetData `xml:"sheetData"`
}

type sheetData struct {
	Rows []row `xml:"row"`
}

// worksheetGrid decodes one worksheet into a cell grid, placing each cell at
// the column given by its Ref's column letters.
func worksheetGrid(f *zip.File, shared []string) ([][]string, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("open worksheet %s: %w", f.Name, err)
	}
	defer rc.Close()
	var ws worksheet
	if err := xml.NewDecoder(rc).Decode(&ws); err != nil {
		return nil, fmt.Errorf("parse worksheet %s: %w", f.Name, err)
	}

	grid := make([][]string, 0, len(ws.SheetData.Rows))
	for _, r := range ws.SheetData.Rows {
		vals := make([]string, len(r.Cells))
		for i, c := range r.Cells {
			idx, ok := cellColIndex(c.Ref)
			if !ok {
				if hasColumnLetters(c.Ref) {
					return nil, fmt.Errorf("worksheet %s: cell reference %q is past Excel's last column (XFD)", f.Name, c.Ref)
				}
				idx = i
			}
			if idx >= len(vals) {
				grown := make([]string, idx+1)
				copy(grown, vals)
				vals = grown
			}
			vals[idx] = cellString(c, shared)
		}
		grid = append(grid, vals)
	}
	return grid, nil
}

// maxCellColumn is Excel's last column: XFD is the 16,384th column (0-based
// index 16,383). A reference past it is not a cell in any sheet, and its
// column index must never size an allocation.
const maxCellColumn = 16383

// hasColumnLetters reports whether a cell reference begins with column letters
// (as opposed to being empty or row-only, which some writers emit). Used to
// tell "no reference to place by" from "a reference past the last column".
func hasColumnLetters(ref string) bool {
	return ref != "" && ref[0] >= 'A' && ref[0] <= 'Z'
}

// cellColIndex resolves a cell reference's leading column letters (e.g. "A1"
// -> 0, "B2" -> 1, "AA3" -> 26, "AB4" -> 27) to a 0-based column index using
// bijective base-26 numbering (A=0, Z=25, AA=26, ...). It returns false when the
// reference carries no column letters (some writers omit a cell's r attribute
// on shared/inline-string cells), leaving the caller to fall back to the slice
// index — and also when the letters name a column Excel does not have, which
// the caller must treat as a malformed workbook (the index would otherwise size
// a make(): "ZZZZZZZZZZ1" is ~1.4e14 columns and panics).
func cellColIndex(ref string) (int, bool) {
	if ref == "" {
		return 0, false
	}
	col := 0
	seen := false
	for i := 0; i < len(ref); i++ {
		ch := ref[i]
		if ch < 'A' || ch > 'Z' {
			break
		}
		col = col*26 + int(ch-'A'+1)
		if col > maxCellColumn+1 {
			return 0, false
		}
		seen = true
	}
	if !seen {
		return 0, false
	}
	return col - 1, true
}

func cellString(c cell, shared []string) string {
	switch {
	case c.Type == "s" && c.Value != "":
		idx, err := strconv.Atoi(c.Value)
		if err == nil && idx >= 0 && idx < len(shared) {
			return shared[idx]
		}
		return "" // out-of-range index is corruption, not an empty claim
	case c.InlineStr != nil:
		return c.InlineStr.Text
	default:
		return c.Value
	}
}

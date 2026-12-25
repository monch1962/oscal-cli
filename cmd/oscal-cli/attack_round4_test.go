package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
)

// xlsxCraft builds a workbook served as base64: n worksheets, each one cell.
// ref is the cell reference (a hostile workbook chooses it); payload is the
// inline-string length per cell.
func xlsxCraft(t *testing.T, n int, ref string, payload int) string {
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
			`<c r="%s" t="inlineStr"><is><t>%s</t></is></c>`+
			`</row></sheetData></worksheet>`, ref, body)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

// ── R14 / R15 over HTTP: the workbook endpoints take the crafted file ────────
// POST /findings (also /remediate, /legacy) decodes a base64 workbook and hands
// it to the xlsx reader. A cell reference naming a column past XFD used to size
// a make() and panic the request ("makeslice: len out of range" — the socket is
// cut and the CLI exits with a stack trace), and a workbook of many parts each
// under the per-part cap inflated to hundreds of MiB. Both are the caller's
// upload, so both must come back as a 400, not a crash or an allocation.
//
// CAPEC-130: excessive allocation / malformed input through a document upload.
func TestAttack_WorkbookUploadRejectsCraftedSheets(t *testing.T) {
	srv := newServer(t)
	post := func(workbook string) (int, string) {
		resp, body := postJSON(t, srv, "/findings", map[string]any{
			"catalog":  catalog(t, "testdata/ism-catalog-irap.json"),
			"system":   "core-banking",
			"workbook": workbook,
		})
		return resp.StatusCode, string(body)
	}

	for _, ref := range []string{"ZZZZZZZZZZ1", "XFE1"} {
		st, body := post(xlsxCraft(t, 1, ref, 1))
		if st != 400 {
			t.Errorf("workbook with cell reference %q = %d, want 400: %s", ref, st, body)
		}
		if !strings.Contains(body, "XFD") {
			t.Errorf("rejection of %q should name the column bound: %s", ref, body)
		}
	}

	// 24 parts x 3 MiB declared: a ~80 KB upload that used to inflate to >300 MiB.
	st, body := post(xlsxCraft(t, 24, "A1", 3<<20))
	if st != 400 {
		t.Errorf("multi-part workbook = %d, want 400: %s", st, body)
	}
	if !strings.Contains(body, "total cap") {
		t.Errorf("rejection should name the total cap: %s", body)
	}
}

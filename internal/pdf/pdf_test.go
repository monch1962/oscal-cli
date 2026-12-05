package pdf

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Chrome stamps /CreationDate and /ModDate with the wall clock; the strings are
// fixed length, so a same-length replacement makes two runs byte-identical
// without moving a single xref offset. Measured: 4 bytes differ between runs
// five seconds apart, and zero after this pass.
func TestNormaliseDatesRemovesTheOnlyDifferenceBetweenRuns(t *testing.T) {
	a := []byte("%PDF-1.7\n1 0 obj <</CreationDate (D:20261205074416+00'00') /ModDate (D:20261205074416+00'00')>> endobj\n")
	b := []byte("%PDF-1.7\n1 0 obj <</CreationDate (D:20261205074422+00'00') /ModDate (D:20261205074422+00'00')>> endobj\n")
	if bytes.Equal(normalise(a), normalise(b)) != true {
		t.Error("normalise left the two runs different")
	}
	if len(normalise(a)) != len(a) {
		t.Errorf("length changed: %d -> %d (offsets would break)", len(a), len(normalise(a)))
	}
	if strings.Contains(string(normalise(a)), "D:2026") {
		t.Error("a real date survived normalisation")
	}
	if !strings.Contains(string(normalise(a)), "D:19700101000000") {
		t.Error("the fixed stamp is missing")
	}
}

func TestSelectEngineRefusesWhenNothingIsInstalled(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	saved := macChromePath
	macChromePath = filepath.Join(t.TempDir(), "no-such-chrome")
	defer func() { macChromePath = saved }()
	_, err := Select("auto")
	if err == nil {
		t.Fatal("Select found an engine with an empty PATH")
	}
	for _, want := range []string{"soffice", "Chromium"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not mention %q: %v", want, err)
		}
	}
	if _, err := Select("pdftex"); err == nil {
		t.Error("Select accepted an unknown engine name")
	}
	if _, err := Select("soffice"); err == nil {
		t.Error("Select accepted soffice when libreoffice is not on PATH")
	}
}

func TestSelectEnginePrefersSoffice(t *testing.T) {
	dir := t.TempDir()
	stub := filepath.Join(dir, "soffice")
	if err := os.WriteFile(stub, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	got, err := Select("auto")
	if err != nil {
		t.Fatal(err)
	}
	if got != "soffice" {
		t.Errorf("auto chose %q, want soffice (best fidelity: it converts the DOCX)", got)
	}
}

// The end-to-end path on a machine with a Chromium browser: Markdown to HTML to
// PDF, two runs one hash.
func TestMarkdownToPDFIsReproducible(t *testing.T) {
	if _, err := ChromePath(); err != nil {
		t.Skip("no Chromium-family browser on this machine")
	}
	if _, err := lookPath("pandoc"); err != nil {
		t.Skip("pandoc is required to build the HTML the browser prints")
	}
	md := []byte("# Security assessment — meridian\n\n| a | b |\n|---|---|\n| 1 | 2 |\n")
	a, err := FromMarkdown(md)
	if err != nil {
		t.Fatal(err)
	}
	b, err := FromMarkdown(md)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(a, []byte("%PDF")) {
		t.Fatalf("output is not a PDF (%d bytes)", len(a))
	}
	if !bytes.Equal(a, b) {
		t.Error("two runs of the same Markdown differ")
	}
}

// The soffice path cannot run here (no LibreOffice), so the conversion command is
// exercised with a stub that writes the PDF LibreOffice would. That proves the
// plumbing and the date normalisation; it does not prove LibreOffice's output.
func TestFromDOCXConvertsThroughSofficeAndNormalisesDates(t *testing.T) {
	dir := t.TempDir()
	stub := filepath.Join(dir, "soffice")
	script := `#!/bin/sh
outdir="$5"
printf '%%PDF-1.4\n1 0 obj <</CreationDate (D:20261205074416+00)>> endobj\n' > "$outdir/report.pdf"
`
	if err := os.WriteFile(stub, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	out, err := FromDOCX([]byte("not really a docx"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(out, []byte("%PDF")) {
		t.Fatalf("not a PDF: %q", out[:12])
	}
	if strings.Contains(string(out), "D:2026") {
		t.Error("the stub's wall-clock date survived")
	}
}

func TestFromDOCXWithoutSofficeNamesIt(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := FromDOCX([]byte("x")); err == nil || !strings.Contains(err.Error(), "soffice") {
		t.Errorf("error = %v, want it to name soffice", err)
	}
}

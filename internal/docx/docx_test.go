package docx

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/monch1962/oscal-cli/internal/report"
)

func model(t *testing.T) report.Model {
	t.Helper()
	m, err := report.Build(report.Options{
		AR:      []byte(arFixture),
		ARName:  "ar.json",
		Client:  "Example Client Pty Ltd",
		Marking: "PROTECTED",
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// standard is the pack that ships in the repo. Templates are files: these tests
// read the same files an assessor's laptop reads.
func standard(t *testing.T) Brand {
	t.Helper()
	b, err := LoadBrand(filepath.Join("..", "..", "report", "brand", "standard", "brand.json"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

const arFixture = `{"assessment-results":{"uuid":"aaaaaaaa-1111-4111-8111-aaaaaaaaaaaa",
"metadata":{"title":"AR","last-modified":"1970-01-01T00:00:00Z","version":"1","oscal-version":"1.2.3",
"props":[{"name":"system-id","ns":"https://github.com/monch1962/oscal-cli/ns/au","value":"meridian"}]},
"results":[{"uuid":"bbbbbbbb-2222-4222-8222-bbbbbbbbbbbb","title":"AR","description":"x",
"reviewed-controls":{"control-selections":[{"include-controls":[
{"control-id":"ism-0001"},{"control-id":"ism-0002"},{"control-id":"ism-0003"}]}]},
"findings":[
{"uuid":"cccccccc-3333-4333-8333-cccccccccccc","title":"ism-0001","description":"Satisfied",
"target":{"type":"objective-id","target-id":"ism-0001","status":{"state":"satisfied"}}},
{"uuid":"dddddddd-4444-4444-8444-dddddddddddd","title":"ism-0002","description":"Not Satisfied",
"props":[{"name":"implementation","ns":"https://github.com/monch1962/oscal-cli/ns/au","value":"Pipe | in text"}],
"target":{"type":"objective-id","target-id":"ism-0002","status":{"state":"not-satisfied"}}}]}]}}`

// The Markdown projection is what the converter sees, so it must carry the model
// faithfully — including a pipe in prose, which would otherwise split a table.
func TestMarkdownCarriesTheModel(t *testing.T) {
	md, err := Markdown(model(t), standard(t))
	if err != nil {
		t.Fatal(err)
	}
	s := string(md)
	for _, want := range []string{
		"# Security assessment — meridian",
		"Example Client Pty Ltd",
		"PROTECTED",
		"| Scope | Satisfied | Not satisfied | Undetermined |",
		"| 3 | 1 | 1 | 1 |",
		"ism-0002",
		`Pipe \| in text`,
		report.Notice,
		"| standard |",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("markdown missing %q:\n%s", want, s)
		}
	}
	if strings.Count(s, "| ism-0001 |") != 1 { // appendix only: a satisfied control is not an exception
		t.Errorf("ism-0001 appears %d times, want 1 (appendix only)", strings.Count(s, "| ism-0001 |"))
	}
	if strings.Count(s, "| ism-0003 |") != 1 {
		t.Errorf("undetermined control appears %d times, want 1 (appendix only)", strings.Count(s, "| ism-0003 |"))
	}
}

// A client pack is three files in its own directory; adding one must not need a
// code change. This builds a second pack at run time and shows its layout wins.
func TestAClientPackReplacesTheLayoutWithoutCode(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ref.docx"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	layout := "# {{.Report.Client}} — {{.Report.Title}}\n\nOnly the exceptions:\n\n{{range .Report.Exceptions}}- {{.ControlID}}\n{{end}}"
	if err := os.WriteFile(filepath.Join(dir, "layout.md.tmpl"), []byte(layout), 0o600); err != nil {
		t.Fatal(err)
	}
	pack := `{"id":"acme","reference-doc":"ref.docx","layout":"layout.md.tmpl"}`
	path := filepath.Join(dir, "brand.json")
	if err := os.WriteFile(path, []byte(pack), 0o600); err != nil {
		t.Fatal(err)
	}
	b, err := LoadBrand(path)
	if err != nil {
		t.Fatal(err)
	}
	if b.ID != "acme" || filepath.Base(b.Layout) != "layout.md.tmpl" || !filepath.IsAbs(b.Layout) {
		t.Errorf("pack = %+v", b)
	}
	md, err := Markdown(model(t), b)
	if err != nil {
		t.Fatal(err)
	}
	s := string(md)
	if !strings.Contains(s, "# Example Client Pty Ltd — Security assessment — meridian") {
		t.Errorf("client layout not used:\n%s", s)
	}
	if strings.Contains(s, "## Appendix") {
		t.Errorf("client layout leaked the standard appendices:\n%s", s)
	}
}

func TestLoadBrandRejectsAnIncompletePack(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "brand.json")
	if err := os.WriteFile(path, []byte(`{"id":"x","reference-doc":"ref.docx"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadBrand(path); err == nil {
		t.Error("LoadBrand accepted a pack with no layout")
	}
	if _, err := LoadBrand(filepath.Join(dir, "missing.json")); err == nil {
		t.Error("LoadBrand accepted a missing pack")
	}
}

func TestRenderWithoutPandocSaysSo(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	_, err := Render(model(t), standard(t))
	if err == nil {
		t.Fatal("Render succeeded without pandoc on PATH")
	}
	if !strings.Contains(err.Error(), "pandoc") {
		t.Errorf("error does not name pandoc: %v", err)
	}
}

// The gate the whole repo is built on: two renders, one hash. Pandoc's package
// timestamps and core properties are the variables, and SOURCE_DATE_EPOCH is
// what fixes them (measured before this test was written).
func TestRenderIsDeterministic(t *testing.T) {
	if _, err := exec.LookPath("pandoc"); err != nil {
		t.Skip("pandoc not installed; the determinism gate needs it")
	}
	b := standard(t)
	a, err := Render(model(t), b)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Render(model(t), b)
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(second) {
		t.Fatal("two renders of the same model differ")
	}
	if len(a) < 2000 || string(a[:2]) != "PK" {
		t.Fatalf("render is not a docx package (%d bytes)", len(a))
	}
}

func TestHTMLIsStandaloneAndTheFragmentIsNot(t *testing.T) {
	if _, err := exec.LookPath("pandoc"); err != nil {
		t.Skip("pandoc not installed")
	}
	b := standard(t)
	h, err := HTML(model(t), b)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(h), "<!DOCTYPE html>") || !strings.Contains(string(h), "<style>") {
		t.Error("standalone HTML is missing its doctype or stylesheet")
	}
	f, err := Fragment(model(t), b)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(f), "<!DOCTYPE") || strings.Contains(string(f), "<html") {
		t.Error("the Confluence fragment is a whole page")
	}
	if !strings.Contains(string(f), "<h1") {
		t.Error("the fragment has no body")
	}
}

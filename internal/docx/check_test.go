package docx

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePack(t *testing.T, layout string, refBytes []byte) Brand {
	t.Helper()
	dir := t.TempDir()
	if refBytes == nil {
		refBytes = minimalDocx(t)
	}
	if err := os.WriteFile(filepath.Join(dir, "reference.docx"), refBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "layout.md.tmpl"), []byte(layout), 0o600); err != nil {
		t.Fatal(err)
	}
	pack := `{"id":"check","reference-doc":"reference.docx","layout":"layout.md.tmpl"}`
	path := filepath.Join(dir, "brand.json")
	if err := os.WriteFile(path, []byte(pack), 0o600); err != nil {
		t.Fatal(err)
	}
	b, err := LoadBrand(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// minimalDocx is the least a Word reference document can be: the content types
// part and the three word/ parts pandoc reads.
func minimalDocx(t *testing.T) []byte {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "ref.docx")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	parts := map[string]string{
		"[Content_Types].xml": `<?xml version="1.0"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"/>`,
		"word/document.xml":   `<?xml version="1.0"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"/>`,
		"word/styles.xml":     `<?xml version="1.0"?><w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"/>`,
	}
	for name, body := range parts {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	f.Close()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestCheckAcceptsTheShippedPack(t *testing.T) {
	b, err := LoadBrand(filepath.Join("..", "..", "report", "brand", "standard", "brand.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, issue := range Check(b) {
		if issue.Level == "error" {
			t.Errorf("the standard pack has an error: %s", issue)
		}
	}
}

func TestCheckRejectsALayoutThatDoesNotParse(t *testing.T) {
	b := writePack(t, "{{range .Report.Exceptions}}no end", nil)
	if !hasError(Check(b)) {
		t.Fatal("a layout with an unclosed range passed")
	}
}

// A typo in a placeholder is invisible until a client opens the document, so the
// check renders the layout against a sample model and fails on the error.
func TestCheckRejectsAnUnknownPlaceholder(t *testing.T) {
	b := writePack(t, "# {{.Report.Title}}\n\n{{.Report.Titel}}\n\n{{.Report.Notice}}\n", nil)
	issues := Check(b)
	if !hasError(issues) {
		t.Fatal("a misspelt field passed")
	}
	if !strings.Contains(strings.Join(messages(issues), "\n"), "Titel") {
		t.Errorf("the issue does not name the field: %v", messages(issues))
	}
}

// A layout may reorder or omit sections; it may not drop the disclaimer.
func TestCheckRejectsALayoutWithoutTheNotice(t *testing.T) {
	b := writePack(t, "# {{.Report.Title}}\n\nbody only\n", nil)
	issues := Check(b)
	if !hasError(issues) {
		t.Fatal("a layout with no notice passed")
	}
	if !strings.Contains(strings.Join(messages(issues), "\n"), "notice") {
		t.Errorf("issue does not mention the notice: %v", messages(issues))
	}
}

func TestCheckRejectsAReferenceDocumentThatIsNotADocx(t *testing.T) {
	b := writePack(t, "# {{.Report.Title}}\n\n{{.Report.Notice}}\n", []byte("this is not a zip"))
	if !hasError(Check(b)) {
		t.Fatal("a non-zip reference document passed")
	}
}

// An image relationship that points at a URL makes the client's document fetch
// from the network when it is opened. That is a leak, not a style choice.
func TestCheckFlagsAnExternalImageRelationship(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "ref.docx")
	f, _ := os.Create(path)
	z := zip.NewWriter(f)
	parts := map[string]string{
		"[Content_Types].xml":          `<?xml version="1.0"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"/>`,
		"word/document.xml":            `<?xml version="1.0"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"/>`,
		"word/styles.xml":              `<?xml version="1.0"?><w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"/>`,
		"word/_rels/document.xml.rels": `<?xml version="1.0"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId9" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="https://example.com/logo.png" TargetMode="External"/></Relationships>`,
	}
	for name, body := range parts {
		w, _ := z.Create(name)
		w.Write([]byte(body))
	}
	z.Close()
	f.Close()
	data, _ := os.ReadFile(path)

	b := writePack(t, "# {{.Report.Title}}\n\n{{.Report.Notice}}\n", data)
	issues := Check(b)
	if !hasError(issues) {
		t.Fatal("an external image relationship passed")
	}
	if !strings.Contains(strings.Join(messages(issues), "\n"), "external") {
		t.Errorf("issue does not say external: %v", messages(issues))
	}
}

func hasError(issues []Issue) bool {
	for _, i := range issues {
		if i.Level == "error" {
			return true
		}
	}
	return false
}

func messages(issues []Issue) []string {
	var out []string
	for _, i := range issues {
		out = append(out, i.Level+": "+i.Message)
	}
	return out
}

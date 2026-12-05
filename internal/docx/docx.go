// Package docx renders the report model as a Word document.
//
// Templates are files in the repository, never compiled in: a brand pack names
// a reference .docx (styles, fonts, colours, headers) and a Markdown layout, and
// a client pack is the same three files in its own directory. Adding a client's
// branding is therefore a commit, not a build.
//
// Rendering invokes pandoc, which is a runtime dependency rather than a linked
// one: the binary is never vendored, and its absence is reported by name.
package docx

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/monch1962/oscal-cli/internal/report"
)

// Brand is a template pack on disk.
type Brand struct {
	ID string `json:"id"`
	// ReferenceDoc is the .docx whose styles, colours and headers pandoc adopts.
	ReferenceDoc string `json:"reference-doc"`
	// Layout is the Markdown structure, rendered from the report model.
	Layout string `json:"layout"`
	Logo   string `json:"logo,omitempty"`
}

// LoadBrand reads a pack and resolves its files relative to the pack.
func LoadBrand(path string) (Brand, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Brand{}, fmt.Errorf("read brand pack: %w", err)
	}
	var b Brand
	if err := json.Unmarshal(data, &b); err != nil {
		return Brand{}, fmt.Errorf("%s: not a brand pack: %w", path, err)
	}
	if b.ID == "" {
		return Brand{}, fmt.Errorf("%s: brand pack has no id", path)
	}
	if b.ReferenceDoc == "" || b.Layout == "" {
		return Brand{}, fmt.Errorf("%s: brand pack needs both reference-doc and layout", path)
	}
	dir := filepath.Dir(path)
	if !filepath.IsAbs(b.ReferenceDoc) {
		b.ReferenceDoc = filepath.Join(dir, b.ReferenceDoc)
	}
	if !filepath.IsAbs(b.Layout) {
		b.Layout = filepath.Join(dir, b.Layout)
	}
	for label, p := range map[string]string{"reference document": b.ReferenceDoc, "layout": b.Layout} {
		if _, err := os.Stat(p); err != nil {
			return Brand{}, fmt.Errorf("%s: %s: %w", path, label, err)
		}
	}
	return b, nil
}

type fact struct{ Key, Value string }

// Markdown is the document's structure, as the converter sees it.
func Markdown(m report.Model, b Brand) ([]byte, error) {
	if b.Layout == "" {
		return nil, fmt.Errorf("brand pack has no layout file")
	}
	data := viewOf(m, b)
	src, err := os.ReadFile(b.Layout)
	if err != nil {
		return nil, fmt.Errorf("read layout: %w", err)
	}
	t, err := parseLayout(string(src))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", b.Layout, err)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("%s: %w", b.Layout, err)
	}
	return buf.Bytes(), nil
}

// cell makes a value safe inside a Markdown table cell: a pipe would split the
// row, and a newline would end it.
func cell(s string) string {
	s = strings.ReplaceAll(s, "|", `\|`)
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.TrimSpace(s)
}

// Render produces the .docx bytes.
func Render(m report.Model, b Brand) ([]byte, error) {
	md, err := Markdown(m, b)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "oscal-report")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	data, err := runPandoc(md, dir, "report.docx", "--from=markdown", "--to=docx", "--reference-doc="+b.ReferenceDoc)
	if err != nil {
		return nil, fmt.Errorf("%w (pandoc is required for --format docx; install it or use --format json)", err)
	}
	return data, nil
}

// Engine names the converter and its version, for the report's provenance.
func Engine() string {
	out, err := exec.Command("pandoc", "--version").Output()
	if err != nil {
		return "pandoc/unknown"
	}
	fields := strings.Fields(string(out))
	if len(fields) >= 2 && fields[0] == "pandoc" {
		return "pandoc/" + fields[1]
	}
	return "pandoc/unknown"
}

// Doctor says what this machine can produce.
func Doctor() string {
	if _, err := exec.LookPath("pandoc"); err != nil {
		return "docx: pandoc not found — install pandoc to render DOCX (json and text work without it)"
	}
	return "docx: " + Engine() + " available"
}

func envWithout(key string) []string {
	var out []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, key+"=") {
			out = append(out, kv)
		}
	}
	return out
}

// HTML renders the report as a standalone page: a review copy, or something to
// email. The stylesheet is embedded so the file stands alone.
func HTML(m report.Model, b Brand) ([]byte, error) {
	md, err := Markdown(m, b)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "oscal-html")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	style := filepath.Join(dir, "style.html")
	// Confluence's editor and a browser disagree about nothing here, but a
	// standalone page needs its own typography.
	if err := os.WriteFile(style, []byte(`<style>
body { font-family: -apple-system, Segoe UI, Helvetica, Arial, sans-serif; max-width: 46rem; margin: 2rem auto; line-height: 1.45; color: #1a1a1a }
table { border-collapse: collapse; width: 100%; margin: 1rem 0 }
th, td { border: 1px solid #bbb; padding: 4px 8px; text-align: left; vertical-align: top }
th { background: #1F3864; color: #fff }
blockquote { border-left: 3px solid #999; margin-left: 0; padding-left: 1rem; color: #444 }
</style>`), 0o600); err != nil {
		return nil, err
	}
	return runPandoc(md, dir, "report.html",
		"--from=markdown", "--to=html5", "--standalone",
		"--metadata=title:"+m.Report.Title, "--include-in-header="+style)
}

// Fragment is the same document as an HTML body, for Confluence's storage
// format: no <html> wrapper, no stylesheet (the page supplies those).
func Fragment(m report.Model, b Brand) ([]byte, error) {
	md, err := Markdown(m, b)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "oscal-frag")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	return runPandoc(md, dir, "report.html", "--from=markdown", "--to=html5")
}

// runPandoc writes md, runs pandoc with the given flags plus an output file,
// and returns the bytes. SOURCE_DATE_EPOCH is set for every conversion: DOCX
// needs it, and carrying one rule is simpler than remembering which formats do.
func runPandoc(md []byte, dir, outName string, args ...string) ([]byte, error) {
	in := filepath.Join(dir, "report.md")
	out := filepath.Join(dir, outName)
	if err := os.WriteFile(in, md, 0o600); err != nil {
		return nil, err
	}
	full := append(append([]string{}, args...), "--output="+out, in)
	cmd := exec.Command("pandoc", full...)
	cmd.Env = append(envWithout("SOURCE_DATE_EPOCH"), "SOURCE_DATE_EPOCH=0")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("pandoc: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return os.ReadFile(out)
}

// parseLayout is the one place the layout's functions are defined, so the
// renderer and the template check cannot disagree about what is available.
func parseLayout(src string) (*template.Template, error) {
	return template.New("layout").Funcs(template.FuncMap{
		"md":   cell,
		"join": func(v []string) string { return cell(strings.Join(v, "; ")) },
	}).Parse(src)
}

// view is what a layout sees. Named so the template check renders the same shape
// the real renderer does: a check that passed a different struct would bless a
// template that fails in production.
type view struct {
	Report report.Body
	Brand  Brand
	Facts  []fact
}

func viewOf(m report.Model, b Brand) view {
	v := view{Report: m.Report, Brand: b}
	for _, f := range []fact{
		{"Client", m.Report.Client},
		{"System", m.Report.System},
		{"Marking", m.Report.Marking},
	} {
		if f.Value != "" {
			v.Facts = append(v.Facts, f)
		}
	}
	return v
}

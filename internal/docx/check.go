// Template checking: a brand pack is data that reaches a client's desk, so it
// is validated before it is used. The failure this prevents is the quiet one —
// a misspelt placeholder that renders an empty sentence, or a logo the document
// fetches from the internet when it is opened.
package docx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/monch1962/oscal-cli/internal/report"
)

// Issue is one finding from Check. Errors stop a delivery; warnings do not.
type Issue struct {
	Level   string // error | warning
	Message string
}

func (i Issue) String() string { return i.Level + ": " + i.Message }

// Check validates a pack: the layout parses and renders, it carries the notice,
// and the reference document is a self-contained .docx.
func Check(b Brand) []Issue {
	var issues []Issue

	src, err := os.ReadFile(b.Layout)
	if err != nil {
		return append(issues, Issue{"error", fmt.Sprintf("layout: %v", err)})
	}
	t, err := parseLayout(string(src))
	if err != nil {
		return append(issues, Issue{"error", fmt.Sprintf("layout does not parse: %v", err)})
	}
	var out bytes.Buffer
	if err := t.Execute(&out, viewOf(sampleModel(), b)); err != nil {
		issues = append(issues, Issue{"error", fmt.Sprintf("layout does not render against a sample report: %v", err)})
	} else if !strings.Contains(out.String(), report.Notice) {
		issues = append(issues, Issue{"error", "the layout does not render the notice; it is the only place the document may express an opinion"})
	}

	issues = append(issues, checkReferenceDoc(b.ReferenceDoc)...)
	return issues
}

func checkReferenceDoc(path string) []Issue {
	var issues []Issue
	zr, err := zip.OpenReader(path)
	if err != nil {
		return []Issue{{"error", fmt.Sprintf("reference document is not a .docx package: %v", err)}}
	}
	defer zr.Close()

	required := map[string]bool{
		"[Content_Types].xml": false,
		"word/document.xml":   false,
		"word/styles.xml":     false,
	}
	var rels []*zip.File
	for _, f := range zr.File {
		if _, ok := required[f.Name]; ok {
			required[f.Name] = true
		}
		if strings.HasSuffix(f.Name, ".rels") {
			rels = append(rels, f)
		}
	}
	for name, found := range required {
		if !found {
			issues = append(issues, Issue{"error", fmt.Sprintf("reference document has no %s", name)})
		}
	}

	for _, f := range rels {
		rc, err := f.Open()
		if err != nil {
			issues = append(issues, Issue{"error", fmt.Sprintf("%s: %v", f.Name, err)})
			continue
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			issues = append(issues, Issue{"error", fmt.Sprintf("%s: %v", f.Name, err)})
			continue
		}
		var rs struct {
			Relationships []struct {
				Type       string `xml:"Type,attr"`
				Target     string `xml:"Target,attr"`
				TargetMode string `xml:"TargetMode,attr"`
			} `xml:"Relationship"`
		}
		if err := xml.Unmarshal(data, &rs); err != nil {
			issues = append(issues, Issue{"warning", fmt.Sprintf("%s is not readable as relationships XML", f.Name)})
			continue
		}
		for _, r := range rs.Relationships {
			if r.TargetMode == "External" && strings.Contains(r.Type, "/image") {
				issues = append(issues, Issue{"error", fmt.Sprintf("%s: image is an external reference (%s); a client opening the document would fetch it", f.Name, r.Target)})
			}
		}
	}
	return issues
}

// sampleModel exercises every block a layout may use, including a repeat over
// exceptions with evidence.
func sampleModel() report.Model {
	return report.Model{SchemaVersion: 1, Report: report.Body{
		Title:   "Template check",
		Client:  "Template check client",
		System:  "template-check",
		Marking: "PROTECTED",
		Summary: report.Summary{Scope: 1, NotSatisfied: 1},
		Exceptions: []report.Control{{
			ControlID: "check-0001", Status: "not-satisfied",
			Text: "Template check text", Evidence: []string{"Template check evidence"},
		}},
		Appendix: []report.Control{{ControlID: "check-0001", Status: "not-satisfied"}},
		Provenance: report.Provenance{
			Generator: "template-check", Renderer: "template-check",
			Inputs: []report.Input{{Label: "template-check", SHA256: strings.Repeat("0", 64)}},
		},
		Notice: report.Notice,
	}}
}

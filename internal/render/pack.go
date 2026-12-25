// Evidence-pack rendering: the reviewer-editable scaffold for an assessed
// control list (e.g. a resolved CIRMP + AESCSF + SOCI composite). Factual
// cells (control_id, source, group, title, statement, citation, crosswalk)
// are locked; implementation / evidence / assessor_finding / auditor_notes
// are blank for the assessor.
//
// It deliberately produces a scaffold, never an assessment: it lists the
// controls in scope and the analyst crosswalk; it does not assert that
// anything is implemented or compliant.
package render

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/monch1962/oscal-cli/internal/oscal"
)

// PackRow is the reviewer-editable evidence-pack row model: factual cells
// (control_id, source, group, title, statement, citation, crosswalk) are
// auto-filled and locked; implementation / evidence / assessor_finding /
// auditor_notes are the assessor's. The pack describes the assessed control
// list; it never asserts implementation.
type PackRow struct {
	ControlID       string   `json:"control_id"`
	Source          string   `json:"source"`
	Group           string   `json:"group,omitempty"`
	Title           string   `json:"title"`
	Statement       string   `json:"statement"`
	Citation        string   `json:"citation,omitempty"`
	Crosswalk       []string `json:"crosswalk,omitempty"`
	Implementation  string   `json:"implementation"`
	Evidence        string   `json:"evidence"`
	AssessorFinding string   `json:"assessor_finding"`
	AuditorNotes    string   `json:"auditor_notes"`
}

// packSourceOf classifies a control by its id prefix. The composite assessed
// lists carry CIRMP- and SOCI- statutory obligations alongside the AESCSF
// overlay; anything else (access-*, architecture-*, risk-*, ...) is the
// AESCSF v2 overlay id.
func packSourceOf(id string) string {
	switch {
	case strings.HasPrefix(id, "CIRMP-"):
		return "CIRMP"
	case strings.HasPrefix(id, "SOCI-"):
		return "SOCI"
	default:
		return "AESCSF"
	}
}

// PackRows turns a flat resolved control list into the evidence-pack row
// model. When the caller holds the catalogue groups (the resolved profile
// emitted named groups), use PackRowsFromGroups to inherit group titles.
func PackRows(controls []oscal.Control) []PackRow {
	rows := make([]PackRow, 0, len(controls))
	for _, c := range controls {
		rows = append(rows, packRowFromControl(c, ""))
	}
	return rows
}

func packRowFromControl(c oscal.Control, group string) PackRow {
	return PackRow{
		ControlID: c.ID,
		Source:    packSourceOf(c.ID),
		Group:     group,
		Title:     strings.TrimSpace(c.Title),
		Statement: statementProse(c),
		Citation:  citationPart(c),
		Crosswalk: splitValues(c, "aescsf-contributes-to"),
	}
}

// PackRowsFromGroups walks the catalogue groups (nested groups included, using
// the nearest enclosing group title) and builds the row model in document
// order, so the assessor sees the same grouping the profile declared.
func PackRowsFromGroups(groups []oscal.Group) []PackRow {
	var rows []PackRow
	for _, g := range groups {
		for _, c := range g.Controls {
			rows = append(rows, packRowFromControl(c, g.Title))
		}
	}
	return rows
}

// citationPart extracts the citation part prose if present.
func citationPart(c oscal.Control) string {
	for _, p := range c.Parts {
		if p.Name == "citation" {
			return strings.TrimSpace(p.Prose)
		}
	}
	return ""
}

func PackJSON(rows []PackRow) ([]byte, error) {
	doc := struct {
		Note string    `json:"note"`
		Rows []PackRow `json:"rows"`
	}{
		Note: "evidence-pack scaffold: factual cells auto-filled; implementation/evidence/assessor_finding/auditor_notes are blank for the assessor; this describes the assessed control list and analyst crosswalk, it does not assert implementation.",
		Rows: rows,
	}
	return json.MarshalIndent(doc, "", "  ")
}

// PackText renders the assessed control list as a compact reviewable outline:
// source + id + title per line, with the crosswalk where one exists. It
// describes the controls in scope; it never asserts implementation.
func PackText(rows []PackRow) string {
	var b strings.Builder
	b.WriteString("Evidence pack — assessed control list (factual; assessor columns blank)\n")
	b.WriteString("==========================================================================\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "%s %s — %s\n", r.Source, r.ControlID, r.Title)
		if r.Group != "" {
			fmt.Fprintf(&b, "  group: %s\n", r.Group)
		}
		if r.Citation != "" {
			fmt.Fprintf(&b, "  citation: %s\n", r.Citation)
		}
		if len(r.Crosswalk) > 0 {
			fmt.Fprintf(&b, "  crosswalk: %s\n", strings.Join(r.Crosswalk, ", "))
		}
	}
	b.WriteString("\nThis scaffold describes the assessed control list; it does not assert implementation or certification.\n")
	return b.String()
}

// PackCSV renders RFC-4180 rows with blank trailing assessor columns, ready
// to paste into a review tracker.
func PackCSV(rows []PackRow) string {
	var b strings.Builder
	b.WriteString("control_id,source,group,title,statement,citation,crosswalk,implementation,evidence,assessor_finding,auditor_notes\n")
	for _, r := range rows {
		cells := []string{
			r.ControlID, r.Source, r.Group, r.Title, r.Statement, r.Citation,
			strings.Join(r.Crosswalk, ";"),
			r.Implementation, r.Evidence, r.AssessorFinding, r.AuditorNotes,
		}
		for i, c := range cells {
			if i > 0 {
				b.WriteString(",")
			}
			b.WriteString(csvCell(c))
		}
		b.WriteString("\n")
	}
	return b.String()
}

func csvCell(s string) string {
	s = CSVText(s)
	if strings.ContainsAny(s, ",\"\n") {
		return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
	}
	return s
}

// CSVText neutralises a spreadsheet formula trigger in one CSV field.
//
// Control titles, statements and document names come from catalogues written by
// other people and land in a cell verbatim. A cell beginning with =, +, - or @
// (or TAB / CR, which Excel skips before parsing) is a formula to Excel and
// LibreOffice: the assessor opens the matrix and the document evaluates
// HYPERLINK, DDE or an external data request. Such a cell is prefixed with an
// apostrophe, the conventional "this is text" marker. Ordinary values are
// returned unchanged.
func CSVText(s string) string {
	if s == "" {
		return s
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	}
	return s
}

// IRAP-matrix rendering: an author-facing scaffold that lists the in-scope
// controls from an ISM baseline with the factual fields filled in and the
// implementation / evidence / assessor-finding cells left blank.
//
// It deliberately produces a scaffold, never an assessment: it describes the
// controls in scope; it does not assert that they are implemented.
package render

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/monch1962/oscal-cli/internal/oscal"
)

// IRAPRow is one IRAP control-matrix row. Factual cells are auto-filled; the
// implementation, evidence and assessor-finding cells start blank for the
// author and the IRAP assessor to complete.
type IRAPRow struct {
	ControlID       string   `json:"control_id"`
	Label           string   `json:"label,omitempty"`
	Title           string   `json:"title"`
	Statement       string   `json:"statement"`
	Applicability   []string `json:"applicability"`
	EssentialEight  []string `json:"essential_eight,omitempty"`
	Implementation  string   `json:"implementation"`
	Evidence        string   `json:"evidence"`
	AssessorFinding string   `json:"assessor_finding"`
}

// IRAPRows builds one row per control from either source shape:
//   - raw ISM resolved baseline: multi-valued `applicability` /
//     `essential-eight-applicability` props, `label` prop, `parts.statement`
//     prose (kept verbatim);
//   - the toolchain's adapted flat array: `au:classification`,
//     `au:essential-eight`, `au:regulator` props mapped into the same columns.
//
// Rows are sorted by control ID for stable, diffable output.
func IRAPRows(controls []oscal.Control) []IRAPRow {
	rows := make([]IRAPRow, 0, len(controls))
	for _, c := range sortedByID(controls) {
		rows = append(rows, IRAPRow{
			ControlID:       c.ID,
			Label:           c.Prop("label"),
			Title:           c.Title,
			Statement:       statementProse(c),
			Applicability:   applicability(c),
			EssentialEight:  essentialEight(c),
			Implementation:  "",
			Evidence:        "",
			AssessorFinding: "",
		})
	}
	return rows
}

// statementProse returns the control's `parts.statement` prose verbatim, or
// "" if absent. Newlines are preserved (the ISM embeds bulleted lists).
func statementProse(c oscal.Control) string {
	for _, p := range c.Parts {
		if p.Name == "statement" {
			return strings.TrimSpace(p.Prose)
		}
	}
	return ""
}

// applicability prefers the raw ISM `applicability` prop values; falls back to
// the adapted `au:classification` value so both source shapes agree.
func applicability(c oscal.Control) []string {
	if v := nonEmpty(c.PropsValues("applicability")); len(v) > 0 {
		return v
	}
	if v := strings.TrimSpace(c.Prop("au:classification")); v != "" {
		return []string{v}
	}
	return nil
}

// essentialEight prefers the raw ISM `essential-eight-applicability` prop
// values; falls back to the adapted `au:essential-eight`.
func essentialEight(c oscal.Control) []string {
	if v := nonEmpty(c.PropsValues("essential-eight-applicability")); len(v) > 0 {
		return v
	}
	if v := strings.TrimSpace(c.Prop("au:essential-eight")); v != "" {
		return []string{v}
	}
	return nil
}

func nonEmpty(v []string) []string {
	out := v[:0:0]
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			out = append(out, strings.TrimSpace(s))
		}
	}
	return out
}

// IRAPText renders the scaffold as a markdown table with an honesty footer.
// Statement prose is ellipsised at a word boundary so the table stays tidy.
func IRAPText(controls []oscal.Control) string {
	var b strings.Builder
	b.WriteString("| Control | Label | Statement | Implementation | Evidence |\n")
	b.WriteString("|---|---|---|---|---|\n")
	if len(controls) == 0 {
		b.WriteString("_No controls in scope._\n")
		return b.String()
	}
	for _, r := range IRAPRows(controls) {
		stmt := strings.Join(strings.Fields(r.Statement), " ") // collapse newlines for a safe markdown cell
		fmt.Fprintf(&b, "| %s | %s | %s | _(to complete)_ | _(to complete)_ |\n",
			r.ControlID, orDash(r.Label), orDash(ellipsisWords(stmt, 90)))
	}
	return b.String()
}

// ellipsisWords truncates s to roughly n characters at a word boundary.
func ellipsisWords(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	cut := string(r[:n]) // rune-based, so a multi-byte character is never split
	if i := strings.LastIndex(cut, " "); i > 0 {
		cut = cut[:i]
	}
	return cut + "…"
}

// IRAPJSON renders the full rows (verbatim statements, blank trailing cells)
// plus the honesty note, for machine consumption.
func IRAPJSON(controls []oscal.Control) ([]byte, error) {
	return json.MarshalIndent(map[string]any{
		"rows": IRAPRows(controls),
		"note": "scaffold: factual cells auto-filled; implementation/evidence/assessor_finding are blank for the author and IRAP assessor; this describes the control set, it does not assert implementation.",
	}, "", "  ")
}

// IRAPCSV renders RFC-4180 rows with blank trailing columns, ready to paste
// into the ASD control-matrix spreadsheet.
func IRAPCSV(controls []oscal.Control) string {
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.Write([]string{"control_id", "label", "title", "statement", "applicability", "essential_eight", "implementation", "evidence", "assessor_finding"})
	for _, r := range IRAPRows(controls) {
		_ = w.Write([]string{
			CSVText(r.ControlID), CSVText(r.Label), CSVText(r.Title), CSVText(r.Statement),
			CSVText(strings.Join(r.Applicability, "; ")), CSVText(strings.Join(r.EssentialEight, "; ")),
			CSVText(r.Implementation), CSVText(r.Evidence), CSVText(r.AssessorFinding),
		})
	}
	w.Flush()
	return b.String()
}

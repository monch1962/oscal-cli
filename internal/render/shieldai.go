// Rich human-readable summary of a framework catalog such as SHIELD-AI: the
// "give me the framework, not a spreadsheet" view. Where the traceability
// matrix is one row per control with AU props as columns, the summary renders
// the full prose — pillars, statements, objectives, assessment questions,
// maturity rubrics and ISM anchors — in document order. It describes the
// controls as shipped; it never asserts they are implemented.
package render

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/monch1962/oscal-cli/internal/oscal"
)

// ShieldAISummary renders controls as a markdown summary grouped by pillar.
// The pillar group is taken from the control's "pillar" and "pillar-name"
// props; groups appear in document order (the framework's own order), never
// sorted. A control whose source carries no ISM anchors is honestly marked
// rather than silently omitted or shown with an empty anchor list.
func ShieldAISummary(controls []oscal.Control) string {
	if len(controls) == 0 {
		return "_No controls._\n"
	}
	pillars := groupByPillar(controls)
	var b strings.Builder
	for _, p := range pillars {
		fmt.Fprintf(&b, "## %s — %s\n", p.ID, p.Name)
		for _, c := range p.Controls {
			fmt.Fprintf(&b, "\n### %s — %s\n", c.ID, c.Title)
			for _, part := range c.Parts {
				switch part.Name {
				case "statement", "objective", "assessment":
					label := map[string]string{
						"statement":   "Statement",
						"objective":   "Objective",
						"assessment":  "Assessment",
					}[part.Name]
					fmt.Fprintf(&b, "\n**%s:** %s\n", label, part.Prose)
				case "maturity-L1", "maturity-L2", "maturity-L3", "maturity-L4":
					lvl := strings.TrimPrefix(part.Name, "maturity-")
					fmt.Fprintf(&b, "\n%s: %s\n", lvl, part.Prose)
				}
			}
			anchors := c.PropsValues("ism")
			sort.Strings(anchors)
			if len(anchors) == 0 {
				fmt.Fprintf(&b, "\n**ISM anchors:** none (no ISM anchors in the source control)\n")
			} else {
				fmt.Fprintf(&b, "\n**ISM anchors:** %s\n", strings.Join(anchors, ", "))
			}
		}
		fmt.Fprintf(&b, "\n")
	}
	return b.String()
}

// pillarGroup is one framework pillar with the controls that belong to it.
type pillarGroup struct {
	ID       string
	Name     string
	Controls []oscal.Control
}

// groupByPillar buckets controls by their "pillar" prop, preserving first
// appearance order for both the groups and the controls within each group.
// Controls without a pillar prop fall into a single "Uncategorised" bucket so
// nothing is dropped from the summary.
func groupByPillar(controls []oscal.Control) []pillarGroup {
	var out []pillarGroup
	idx := map[string]int{}
	for _, c := range controls {
		pid := c.Prop("pillar")
		if pid == "" {
			pid = "Uncategorised"
		}
		i, ok := idx[pid]
		if !ok {
			idx[pid] = len(out)
			out = append(out, pillarGroup{ID: pid, Name: pillarName(c, pid)})
			i = idx[pid]
		}
		out[i].Controls = append(out[i].Controls, c)
	}
	return out
}

// pillarName prefers the control's "pillar-name" prop, falling back to the
// pillar code itself (or the Uncategorised label) when the source omits it.
func pillarName(c oscal.Control, fallback string) string {
	if n := c.Prop("pillar-name"); n != "" {
		return n
	}
	return fallback
}

// summaryJSONRow is one machine-readable summary entry.
type summaryJSONRow struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Pillar     string   `json:"pillar"`
	PillarName string   `json:"pillar_name"`
	ISM        []string `json:"ism"`
}

// ShieldAISummaryJSON renders the same summary as a JSON array of rows, one
// per control, with the pillar attribution and ISM anchors — for dashboards
// and GRC tooling that want the framework view without parsing markdown.
func ShieldAISummaryJSON(controls []oscal.Control) ([]byte, error) {
	rows := make([]summaryJSONRow, 0, len(controls))
	for _, c := range controls {
		anchors := c.PropsValues("ism")
		sort.Strings(anchors)
		rows = append(rows, summaryJSONRow{
			ID:         c.ID,
			Title:      c.Title,
			Pillar:     c.Prop("pillar"),
			PillarName: c.Prop("pillar-name"),
			ISM:        anchors,
		})
	}
	return json.MarshalIndent(rows, "", "  ")
}

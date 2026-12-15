// Package render emits author-facing markdown artefacts — the control
// traceability matrix that shows one ISM control satisfying multiple
// Australian frameworks at once.
package render

import (
	"fmt"
	"sort"
	"strings"

	"github.com/monch1962/oscal-cli/internal/oscal"
)

// ControlListText renders the assessed-control list the resolve verb prints by
// default (and the API mirrors): a header naming the count plus one
// "ID	TITLE" line per control, in resolve order. Both the CLI and the REST
// handler share this so the text form cannot drift between them.
func ControlListText(controls []oscal.Control) string {
	var b strings.Builder
	fmt.Fprintf(&b, "resolved %d controls in the assessed list\n", len(controls))
	for _, c := range controls {
		fmt.Fprintf(&b, "  %s	%s\n", c.ID, c.Title)
	}
	return b.String()
}

// TraceabilityMatrix renders a markdown table of the given (already in-scope)
// controls, one row per control, with the AU props as columns.
func TraceabilityMatrix(controls []oscal.Control) string {
	var b strings.Builder
	b.WriteString("| Control | Title | Classification | Essential Eight | Sector | Regulators |\n")
	b.WriteString("|---|---|---|---|---|---|\n")
	if len(controls) == 0 {
		b.WriteString("_No controls in scope._\n")
		return b.String()
	}
	// Stable order by control id.
	sorted := sortedByID(controls)

	for _, c := range sorted {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s |\n",
			c.ID,
			c.Title,
			orDash(c.Prop("au:classification")),
			orDash(c.Prop("au:essential-eight")),
			orDash(c.Prop("au:sector")),
			orDash(strings.Join(c.PropsValues("au:regulator"), ", ")),
		)
	}
	return b.String()
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

// sortedByID returns a copy of controls ordered by ID (stable, no mutation of
// the caller's slice). Several renderers need this, so it lives here once.
func sortedByID(controls []oscal.Control) []oscal.Control {
	sorted := append([]oscal.Control(nil), controls...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })
	return sorted
}

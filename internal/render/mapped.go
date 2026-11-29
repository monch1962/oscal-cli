package render

import (
	"fmt"
	"strings"

	"github.com/monch1962/oscal-cli/internal/oscal"
)

// MappedTraceabilityMatrix renders the controls that map to at least one
// framework under the Rego overlay policy. Columns carry the AU props plus a
// "Mapped frameworks" column listing the framework tags the policy produced.
func MappedTraceabilityMatrix(controls []oscal.Control, frameworks map[string][]string) string {
	var b strings.Builder
	b.WriteString("| Control | Title | Classification | Regulators | Mapped frameworks |\n")
	b.WriteString("|---|---|---|---|---|\n")

	sorted := sortedByID(controls)

	for _, c := range sorted {
		tags := frameworks[c.ID]
		if len(tags) == 0 {
			continue // omit unmapped controls
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n",
			c.ID,
			c.Title,
			orDash(c.Prop("au:classification")),
			orDash(strings.Join(c.PropsValues("au:regulator"), ", ")),
			strings.Join(tags, ", "),
		)
	}
	return b.String()
}

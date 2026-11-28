// Package resolve selects the controls from an ISM catalog that apply to a
// workload given its target classification and (optionally) Essential Eight
// maturity level, mirroring ASD's pre-resolved profiles.
package resolve

import (
	"github.com/monch1962/oscal-cli/internal/oscal"
)

// Selector identifies the baseline for a workload.
type Selector struct {
	Classification string // e.g. "PROTECTED", "OFFICIAL:Sensitive"
	EssentialEight string // optional; "ML1" | "ML2" | "ML3"
}

// Apply returns the controls in c that match the selector's AU props.
func Apply(c oscal.Catalog, sel Selector) []oscal.Control {
	var out []oscal.Control
	for _, ctl := range c.Catalog.Controls {
		if ctl.Prop("au:classification") != sel.Classification {
			continue
		}
		if sel.EssentialEight != "" && ctl.Prop("au:essential-eight") != sel.EssentialEight {
			continue
		}
		out = append(out, ctl)
	}
	return out
}

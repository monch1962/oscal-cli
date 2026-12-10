// Package resolve composes OSCAL catalogues into a concrete, assessed control
// list. The existing Apply entry mirror ASD's pre-resolved classification
// profiles; this profile-resolution machinery lets a profile IMPORT several
// catalogues (e.g. CIRMP + AESCSF + SOCI), select a slice of each, exclude
// unwanted controls, and merge the results into ONE deterministic flat list.
// It selects and tailors; it never asserts a system is compliant.
package resolve

import (
	"fmt"

	"github.com/monch1962/oscal-cli/internal/oscal"
)

// Profile is a top-level OSCAL profile document (the tailoring layer).
type Profile struct {
	Profile ProfileBody `json:"profile"`
}

// ProfileBody holds the imports that pull controls from source catalogues.
type ProfileBody struct {
	UUID     string   `json:"uuid"`
	Imports  []Import `json:"imports"`
	Metadata Metadata `json:"metadata"`
}

// Metadata is the minimal title/version block used when rendering.
type Metadata struct {
	Title   string `json:"title"`
	Version string `json:"version"`
}

// Import references one source catalogue and the selection to apply to it.
// An import with no Include selects the ENTIRE catalogue; an Exclude removes
// controls from that selection.
type Import struct {
	Href    string  `json:"href"`
	Include *Select `json:"include-controls,omitempty"`
	Exclude *Select `json:"exclude-controls,omitempty"`
}

// Select is an include/exclude selection by control id.
type Select struct {
	WithIDs []string `json:"with-ids,omitempty"`
}

// Loader resolves an import href to a flat control list (the catalogue).
type Loader func(href string) ([]oscal.Control, error)

// MissingImportError is returned when an import href cannot be resolved.
type MissingImportError struct {
	Href string
}

func (e *MissingImportError) Error() string {
	return fmt.Sprintf("cannot resolve import catalogue %q", e.Href)
}

// Resolve composes the profile's imports into one deterministic flat control
// list. Import order, then selection order within each import, is preserved.
// Selection is strict: an unresolvable import is an error (never a silent
// empty contribution) so a wrong href cannot quietly shrink the assessed set.
func Resolve(p Profile, load Loader) ([]oscal.Control, error) {
	var out []oscal.Control
	for _, imp := range p.Profile.Imports {
		controls, err := load(imp.Href)
		if err != nil {
			return nil, err
		}
		selected, err := selected(imp, controls)
		if err != nil {
			return nil, err
		}
		out = append(out, selected...)
	}
	return out, nil
}

// selected applies the import's include/exclude to a catalogue's controls.
func selected(imp Import, controls []oscal.Control) ([]oscal.Control, error) {
	index := make(map[string]oscal.Control, len(controls))
	order := make([]string, 0, len(controls))
	for _, c := range controls {
		index[c.ID] = c
		order = append(order, c.ID)
	}

	want := order // default: entire catalogue
	if imp.Include != nil {
		want = imp.Include.WithIDs
	}
	exclude := map[string]bool{}
	if imp.Exclude != nil {
		for _, id := range imp.Exclude.WithIDs {
			exclude[id] = true
		}
	}

	var out []oscal.Control
	for _, id := range want {
		if exclude[id] {
			continue
		}
		c, ok := index[id]
		if !ok {
			// A selection naming a control the catalogue does not ship is a
			// silent gap — surface it rather than drop it.
			return nil, fmt.Errorf("import %q selects control %q not present in catalogue", imp.Href, id)
		}
		out = append(out, c)
	}
	return out, nil
}

// Package diff computes the control-level change set between two ISM OSCAL
// catalog releases — the "no more PDF re-keying" win of tracking quarterly
// ISM updates.
package diff

import (
	"reflect"

	"github.com/monch1962/oscal-cli/internal/oscal"
)

// Result is a control-level change set.
type Result struct {
	Added   []string
	Removed []string
	Changed []string
}

// Catalog diffs the control sets of two catalogs by ID, and flags controls
// present in both whose content (title + props) differs.
func Catalog(oldC, newC oscal.Catalog) Result {
	byID := func(controls []oscal.Control) map[string]oscal.Control {
		m := make(map[string]oscal.Control, len(controls))
		for _, c := range controls {
			m[c.ID] = c
		}
		return m
	}
	oldM, newM := byID(oldC.Catalog.Controls), byID(newC.Catalog.Controls)

	var res Result
	for id := range newM {
		if _, ok := oldM[id]; !ok {
			res.Added = append(res.Added, id)
		}
	}
	for id := range oldM {
		if _, ok := newM[id]; !ok {
			res.Removed = append(res.Removed, id)
		}
	}
	for id := range oldM {
		nc, ok := newM[id]
		if !ok {
			continue
		}
		if !reflect.DeepEqual(controlContent(oldM[id]), controlContent(nc)) {
			res.Changed = append(res.Changed, id)
		}
	}
	return res
}

// controlContent normalises a control for change detection: id, title, props.
func controlContent(c oscal.Control) oscal.Control {
	return c
}

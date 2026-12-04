// Package diff computes the control-level change set between two ISM OSCAL
// catalog releases — the "no more PDF re-keying" win of tracking quarterly
// ISM updates.
package diff

import (
	"encoding/json"
	"reflect"
	"sort"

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
		if !reflect.DeepEqual(oldM[id], nc) {
			res.Changed = append(res.Changed, id)
		}
	}
	// Map iteration order is random; the lists must be sorted for the diff to
	// be deterministic (same input, same bytes) across runs.
	sort.Strings(res.Added)
	sort.Strings(res.Removed)
	sort.Strings(res.Changed)
	return res
}

// ResultJSON renders a change set as a machine-readable JSON document: the
// added/removed/changed id lists plus counts.
func ResultJSON(res Result) ([]byte, error) {
	return json.MarshalIndent(struct {
		Added        []string `json:"added"`
		Removed      []string `json:"removed"`
		Changed      []string `json:"changed"`
		AddedCount   int      `json:"added_count"`
		RemovedCount int      `json:"removed_count"`
		ChangedCount int      `json:"changed_count"`
		Total        int      `json:"total"`
	}{
		Added:        res.Added,
		Removed:      res.Removed,
		Changed:      res.Changed,
		AddedCount:   len(res.Added),
		RemovedCount: len(res.Removed),
		ChangedCount: len(res.Changed),
		Total:        len(res.Added) + len(res.Removed) + len(res.Changed),
	}, "", "  ")
}

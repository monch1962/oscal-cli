package ingest

import (
	"github.com/monch1962/oscal-cli/internal/oscal"
)

// Group is a nested OSCAL group: it holds a title, optional props, and either
// child groups or controls (the actual ISM uses deep nesting; controls may sit
// at any depth, or directly on the group).
type Group struct {
	Title    string          `json:"title"`
	Props    []oscal.Prop    `json:"props"`
	Groups   []Group         `json:"groups"`
	Controls []oscal.Control `json:"controls"`
}

// flattenGroups recursively walks nested groups and returns every control in
// document order. It is the bridge between the real ISM OSCAL (deeply nested
// groups) and the flat control list the pipeline expects.
func flattenGroups(groups []Group) []oscal.Control {
	var out []oscal.Control
	for _, g := range groups {
		out = append(out, g.Controls...)
		out = append(out, flattenGroups(g.Groups)...)
	}
	return out
}

// nestedEnvelope mirrors the top-level catalog document the real ISM ships as.
type nestedEnvelope struct {
	Catalog struct {
		UUID     string          `json:"uuid"`
		Metadata metadata        `json:"metadata"`
		Groups   []Group         `json:"groups"`
		Controls []oscal.Control `json:"controls"`
	} `json:"catalog"`
}

type metadata struct {
	Title   string `json:"title"`
	Version string `json:"version"`
}

// catalogRepr is the internal representation for a catalog document that may
// use a flat controls array OR nested groups (or both). FlattenControls merges
// and returns one flat list.
type catalogRepr struct {
	Catalog struct {
		UUID     string          `json:"uuid"`
		Metadata metadata        `json:"metadata"`
		Groups   []Group         `json:"groups"`
		Controls []oscal.Control `json:"controls"`
	} `json:"catalog"`
}

// FlattenControls combines flat controls plus every control reachable through
// nested groups into a single slice (flat controls first, then group controls).
func (c catalogRepr) FlattenControls() []oscal.Control {
	out := append([]oscal.Control(nil), c.Catalog.Controls...)
	if c.Catalog.Groups != nil {
		out = append(out, flattenGroups(c.Catalog.Groups)...)
	}
	return out
}

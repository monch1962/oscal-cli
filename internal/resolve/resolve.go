// Package resolve composes OSCAL catalogues into a concrete, assessed control
// list. The existing Apply entry mirror ASD's pre-resolved classification
// profiles; this profile-resolution machinery lets a profile IMPORT several
// catalogues (e.g. CIRMP + AESCSF + SOCI), select a slice of each, exclude
// unwanted controls, and merge the results into ONE deterministic flat list.
// It selects and tailors; it never asserts a system is compliant.
package resolve

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/monch1962/oscal-cli/internal/oscal"
)

// Profile is a top-level OSCAL profile document (the tailoring layer).
type Profile struct {
	Profile ProfileBody `json:"profile"`
}

// ProfileBody holds the imports that pull controls from source catalogues,
// plus the optional merge (structuring) and modify (set-parameters + alters)
// directives the full NIST resolution engine applies.
type ProfileBody struct {
	UUID     string   `json:"uuid"`
	Imports  []Import `json:"imports"`
	Metadata Metadata `json:"metadata"`
	Merge    *Merge   `json:"merge,omitempty"`
	Modify   *Modify  `json:"modify,omitempty"`
}

// Merge carries the NIST merge directive: how controls are structured after
// resolution. The three mutually-exclusive branches mirror the schema anyOf:
// flat (default), as-is (retain each import's provenance as a group), and
// custom (explicit named groups). Combine governs whether a control appearing
// in several imports is deduped (default true) or kept as separate rows.
type Merge struct {
	Combine *bool        `json:"combine,omitempty"`
	Flat    *struct{}    `json:"flat,omitempty"`
	AsIs    bool         `json:"as-is,omitempty"`
	Custom  *MergeCustom `json:"custom,omitempty"`
}

// Modify carries the NIST modify directive: set-parameters and alters applied
// to selected controls at resolution time. Fleshed out in the full-engine
// cycles (set-parameters, adds, removes).
type Modify struct {
	SetParameters []SetParameter `json:"set-parameters,omitempty"`
	Alters        []Alter        `json:"alters,omitempty"`
}

// SetParameter sets a parameter's value at resolution (Cycle C).
type SetParameter struct {
	ParamID string   `json:"param-id"`
	Values  []string `json:"value,omitempty"`
}

// Alter mutates one selected control (Cycle B).
type Alter struct {
	ControlID string     `json:"control-id"`
	Adds      []Addition `json:"adds,omitempty"`
	Removes   []Removal  `json:"removes,omitempty"`
}

// Addition inserts props/parts/params into a control (Cycle B).
type Addition struct {
	Position string       `json:"position,omitempty"`
	ByID     string       `json:"by-id,omitempty"`
	Title    string       `json:"title,omitempty"`
	Props    []oscal.Prop `json:"props,omitempty"`
	Params   []Parameter  `json:"params,omitempty"`
}

// Removal takes items out of a control, matching by the item's assigned name
// (by-name), class (by-class), or id (by-id) — the NIST remove aspects. An
// item matches when the aspect(s) present all match it.
type Removal struct {
	ByName  string `json:"by-name,omitempty"`
	ByClass string `json:"by-class,omitempty"`
	ByID    string `json:"by-id,omitempty"`
}

// Parameter is the OSCAL parameter shape used in adds/props (Cycle C).
type Parameter struct {
	ID     string   `json:"id"`
	Label  string   `json:"label,omitempty"`
	Values []string `json:"value,omitempty"`
}

// MergeCustom names the explicit groups a resolution arranges into.
type MergeCustom struct {
	Groups []*MergeGroup `json:"groups,omitempty"`
}

// MergeGroup is one custom group: a title and the control ids to place in it
// (via an included selection, i.e. include-controls with-ids references).
type MergeGroup struct {
	Title   string   `json:"title"`
	WithIds []string `json:"with-ids,omitempty"`
}

// groupProp is the synthetic prop the engine tags each resolved control with
// so downstream tooling can render grouping.
const groupProp = "x-group"

// Metadata is the minimal title/version block used when rendering.
type Metadata struct {
	Title   string `json:"title"`
	Version string `json:"version"`
}

// Import references one source catalogue and the selection to apply to it.
// An import with no Include selects the ENTIRE catalogue; an Exclude removes
// controls from that selection. include-controls / exclude-controls are each
// an ARRAY of select-by-id objects (the OSCAL profile schema shape), so a
// profile can give several selectors per import.
type Import struct {
	Href    string    `json:"href"`
	Include []*Select `json:"include-controls,omitempty"`
	Exclude []*Select `json:"exclude-controls,omitempty"`
}

// Select is one include/exclude selector by control id (an element of the
// include-controls / exclude-controls array).
type Select struct {
	WithIDs []string `json:"with-ids,omitempty"`
}

// Loader resolves an import href to a flat control list (the catalogue).
type Loader func(href string) ([]oscal.Control, error)

// FileLoader returns a Loader that reads catalogue hrefs relative to the
// base directory (the profile's directory), flattening nested groups into a
// flat control list. It accepts the flat `controls` array and the nested-
// groups shape the regulators ship.
func FileLoader(base string) Loader {
	return func(href string) ([]oscal.Control, error) {
		path := href
		if !filepath.IsAbs(path) {
			path = filepath.Join(base, filepath.FromSlash(href))
		}
		return readCatalogControls(path)
	}
}

// readCatalogControls loads a catalogue document and flattens its controls.
func readCatalogControls(path string) ([]oscal.Control, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, &MissingImportError{Href: path}
	}
	var doc document
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse catalogue %q: %w", path, err)
	}
	if doc.Catalog == nil {
		return nil, fmt.Errorf("catalogue %q has no catalog root", path)
	}
	return doc.Catalog.ControlList(), nil
}

// document is the on-disk OSCAL catalogue shape (root key check first).
type document struct {
	Catalog *catalogDoc `json:"catalog"`
}

type catalogDoc struct {
	Controls []oscal.Control `json:"controls"`
	Groups   []group         `json:"groups"`
}

type group struct {
	Controls []oscal.Control `json:"controls"`
	Groups   []group         `json:"groups"`
}

// ControlList returns flat controls plus controls reachable through nested
// groups, in document order (flat first, then depth-first groups).
func (c *catalogDoc) ControlList() []oscal.Control {
	out := append([]oscal.Control(nil), c.Controls...)
	out = append(out, c.flatten(c.Groups)...)
	return out
}

func (c *catalogDoc) flatten(groups []group) []oscal.Control {
	var out []oscal.Control
	for _, g := range groups {
		out = append(out, g.Controls...)
		out = append(out, c.flatten(g.Groups)...)
	}
	return out
}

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
//
// Resolution then applies the profile's merge directive (NIST semantics):
//   - default / flat: controls deduped by id (first import wins), first-
//     appearance order;
//   - as-is: each control tagged with its source import as a group;
//   - custom: controls placed in the named groups the profile declares;
//   - combine:false: same-id controls from different imports kept as separate
//     rows (the rare opt-out).
//
// The modify directive (set-parameters, alters) is applied afterwards (full
// engine cycles); it is a no-op here until those cycles land.
func Resolve(p Profile, load Loader) ([]oscal.Control, error) {
	imported := make([][]oscal.Control, len(p.Profile.Imports))
	for i, imp := range p.Profile.Imports {
		controls, err := load(imp.Href)
		if err != nil {
			return nil, err
		}
		selected, err := selected(imp, controls)
		if err != nil {
			return nil, err
		}
		imported[i] = selected
	}

	out := applyMerge(p.Profile.Merge, imported)

	if m := p.Profile.Modify; m != nil {
		var err error
		out, err = applyAltars(m.Alters, out)
		if err != nil {
			return nil, err
		}
		out = applySetParameters(m.SetParameters, out)
	}
	return out, nil
}

// applyMerge applies the profile's merge directive to the per-import selected
// control lists.
func applyMerge(m *Merge, imported [][]oscal.Control) []oscal.Control {
	if m != nil && m.Custom != nil {
		return mergeCustom(m.Custom, imported)
	}
	if m != nil && m.AsIs {
		return mergeTaggedByImport(imported)
	}

	combine := true
	if m != nil && m.Combine != nil {
		combine = *m.Combine
	}
	if !combine {
		// keep same-id controls from different imports as separate rows
		var out []oscal.Control
		for _, list := range imported {
			out = append(out, list...)
		}
		return out
	}

	// default: merged flat, deduped by id, first import wins, first-appearance
	// order; combined rows keep the first occurrence's content.
	var out []oscal.Control
	seen := make(map[string]bool)
	for _, list := range imported {
		for _, c := range list {
			if seen[c.ID] {
				continue
			}
			seen[c.ID] = true
			out = append(out, c)
		}
	}
	return out
}

// mergeTaggedByImport tags each selected control with its import index as an
// x-group prop, retaining the as-is provenance of each source catalogue.
func mergeTaggedByImport(imported [][]oscal.Control) []oscal.Control {
	var out []oscal.Control
	for i, list := range imported {
		for _, c := range list {
			c.Props = append(c.Props, oscal.Prop{Name: groupProp, Value: fmt.Sprintf("import-%d", i+1)})
			out = append(out, c)
		}
	}
	return out
}

// mergeCustom places each selected control into its named custom group, tagged
// with the group title. Controls not named by any group retain a default flat
// placement (no tag).
func mergeCustom(custom *MergeCustom, imported [][]oscal.Control) []oscal.Control {
	// build id -> group title from the declared groups
	groupByID := map[string]string{}
	for _, g := range custom.Groups {
		for _, id := range g.WithIds {
			groupByID[id] = g.Title
		}
	}

	var out []oscal.Control
	for _, list := range imported {
		for _, c := range list {
			if t, ok := groupByID[c.ID]; ok {
				c.Props = append(c.Props, oscal.Prop{Name: groupProp, Value: t})
			}
			out = append(out, c)
		}
	}
	return out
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
	if len(imp.Include) > 0 {
		want = flattened(imp.Include)
	}
	exclude := map[string]bool{}
	if len(imp.Exclude) > 0 {
		for _, id := range flattened(imp.Exclude) {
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

// applyAltars applies each alter's adds/removes to its targeted control.
// Adds insert props/params/parts and can change the title; removes drop items
// matched by their assigned name, class, or id. Strict: an alter whose
// control-id no selected control matches is an error (anti-dangling
// reference), so a profile can never silently tailor a control it did not
// pull into scope.
func applyAltars(altars []Alter, controls []oscal.Control) ([]oscal.Control, error) {
	if len(altars) == 0 {
		return controls, nil
	}
	index := make(map[string]int, len(controls))
	for i, c := range controls {
		index[c.ID] = i
	}
	for _, a := range altars {
		at, ok := index[a.ControlID]
		if !ok {
			return nil, fmt.Errorf("alter targets control %q which no import selected", a.ControlID)
		}
		c := &controls[at]

		for _, rem := range a.Removes {
			c.Parts = removeParts(c.Parts, rem)
			c.Props = removeProps(c.Props, rem)
		}
		for _, add := range a.Adds {
			if add.Title != "" {
				c.Title = add.Title
			}
			c.Props = append(c.Props, add.Props...)
			for _, p := range add.Params {
				// params render as a part with name=param and id=param ID, a
				// faithful-enough OSCAL representation for a summary baseline.
				c.Parts = append(c.Parts, oscal.Part{ID: p.ID, Name: "param", Prose: p.Label})
			}
		}
	}
	return controls, nil
}

// removeParts drops parts matching the removal's aspects. A part matches by
// its id (by-id) or its name (by-name / by-class — OSCAL parts declare class
// via name, so by-class is treated as name for parts).
func removeParts(items []oscal.Part, rem Removal) []oscal.Part {
	if !rem.hasCriteria() {
		return items
	}
	out := make([]oscal.Part, 0, len(items))
	for _, it := range items {
		if rem.ByID != "" && it.ID != rem.ByID {
			out = append(out, it)
			continue
		}
		if (rem.ByName != "" && it.Name != rem.ByName) || (rem.ByClass != "" && it.Name != rem.ByClass) {
			out = append(out, it)
			continue
		}
	}
	return out
}

// removeProps drops props matching the removal's aspects. A prop matches by
// its name (by-name) or by the class token before the ':' in its name
// (by-class); props carry no id so by-id matches nothing.
func removeProps(items []oscal.Prop, rem Removal) []oscal.Prop {
	if !rem.hasCriteria() {
		return items
	}
	out := make([]oscal.Prop, 0, len(items))
	for _, it := range items {
		if rem.ByClass != "" {
			cls := it.Name
			if i := strings.LastIndex(it.Name, ":"); i >= 0 {
				cls = it.Name[:i]
			}
			if cls == rem.ByClass {
				continue
			}
		}
		if rem.ByName != "" && it.Name == rem.ByName {
			continue
		}
		out = append(out, it)
	}
	return out
}

// hasCriteria reports whether a removal names at least one aspect to match on
// — a removal with no criteria is meaningless and must not delete everything.
func (r Removal) hasCriteria() bool {
	return r.ByID != "" || r.ByName != "" || r.ByClass != ""
}

// applySetParameters sets parameter values declared by the profile's
// set-parameters directive. A parameter is modelled as a control part with
// name=="param" and id==param-id; setting propagates the configured value(s)
// (comma-joined) to every control that carries that param, across all imports.
// Parameters not named in the directive are left untouched. A param-id that no
// control carries is harmless (set-values are allowed to be unused), matching
// NIST's guidance that a set-parameter may target a parameter that resolution
// does not surface.
func applySetParameters(params []SetParameter, controls []oscal.Control) []oscal.Control {
	if len(params) == 0 {
		return controls
	}
	by := map[string]string{}
	for _, p := range params {
		by[p.ParamID] = strings.Join(p.Values, ", ")
	}
	if len(by) == 0 {
		return controls
	}
	for i := range controls {
		parts := controls[i].Parts
		for pi := range parts {
			if parts[pi].Name == "param" {
				if v, ok := by[parts[pi].ID]; ok {
					parts[pi].Prose = v
				}
			}
		}
		controls[i].Parts = parts
	}
	return controls
}

// flattened concatenates the with-ids across one include/exclude array, in
// array order (the OSCAL profile schema shape).
func flattened(sels []*Select) []string {
	var out []string
	for _, s := range sels {
		out = append(out, s.WithIDs...)
	}
	return out
}

// Package resolve implements the NIST OSCAL profile-resolution engine: it
// composes several source catalogues (or nested profiles) into one concrete,
// assessed control list.
//
// A profile IMPORTS sources (e.g. CIRMP + AESCSF + SOCI), SELECTS a slice of
// each (include-all, by literal id, or by wildcard glob; with-child-controls
// and exclude-controls narrow it), then STRUCTURES and TAILORS the result.
// Resolution applies the full NIST directive surface — merge (flat dedupe,
// as-is, or custom grouping), modify.alters (adds/removes on selected
// controls), and modify.set-parameters — deterministically, so identical
// input always yields byte-identical output.
//
// The separate Apply entry mirrors ASD's pre-resolved classification
// profiles (the ISM selection by au:* prop). This machinery is the generic
// profile resolver; it selects and tailors, and never asserts a system is
// compliant.
package resolve

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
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

// SetParameter sets a parameter's value at resolution. The value field is
// "values" (an ARRAY) per the pinned NIST profile schema — never "value" — so
// a conformant profile's set-parameter unmarshals correctly.
type SetParameter struct {
	ParamID string   `json:"param-id"`
	Values  []string `json:"values,omitempty"`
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

// MergeGroup is one custom group: an id, a title, and the control ids to
// place in it. The id travels through to the emitted catalog group, so a
// profile can reproduce the registry's named groups byte-for-byte.
//
// The selection uses the NIST profile-schema shape —
// group.insert-controls[].include-controls[].with-ids — so a custom-group
// profile validates against the pinned NIST schema. The bare `with-ids` field
// is retained as a legacy fallback (oscal-cli's earlier extension, still used
// by its unit tests) when insert-controls is absent.
type MergeGroup struct {
	ID             string           `json:"id,omitempty"`
	Title          string           `json:"title"`
	WithIds        []string         `json:"with-ids,omitempty"`
	InsertControls []InsertControls `json:"insert-controls,omitempty"`
}

// InsertControls names the controls this context inserts into a custom group
// (the NIST select-control-by-id form). Only the with-ids branch is consumed;
// include-all orders are accepted but not re-ordered here.
type InsertControls struct {
	IncludeControls []struct {
		WithIds []string `json:"with-ids,omitempty"`
	} `json:"include-controls,omitempty"`
}

// SelectedIDs returns the control ids this group places, drawn from the
// NIST insert-controls selection when present, else the legacy with-ids list.
func (g *MergeGroup) SelectedIDs() []string {
	var ids []string
	for _, ic := range g.InsertControls {
		for _, sel := range ic.IncludeControls {
			ids = append(ids, sel.WithIds...)
		}
	}
	if len(ids) > 0 {
		return ids
	}
	return g.WithIds
}

// groupProp is the synthetic prop the engine tags each resolved control with
// so downstream tooling can render grouping.
const groupProp = "x-group"

// Metadata is the profile identity block carried into the resolved catalog so
// an authored profile can stamp its own title, date, and registry props on the
// emitted document (rather than the generic default). LastModified and Props
// are optional; when absent the emitter falls back to its generic defaults.
type Metadata struct {
	Title        string       `json:"title"`
	Version      string       `json:"version"`
	LastModified string       `json:"last-modified,omitempty"`
	OscalVersion string       `json:"oscal-version,omitempty"`
	Published    string       `json:"published,omitempty"`
	Props        []oscal.Prop `json:"props,omitempty"`
}

// Import references one source catalogue (or another profile) and the
// selection to apply to it. The schema is an anyOf between include-all
// (branch A) and include-controls (branch B), each with optional exclude-
// controls. An import with neither IncludeAll nor Include selects the ENTIRE
// source; Exclude removes controls from that selection.
type Import struct {
	Href       string    `json:"href"`
	IncludeAll bool      `json:"include-all,omitempty"`
	Include    []*Select `json:"include-controls,omitempty"`
	Exclude    []*Select `json:"exclude-controls,omitempty"`
}

// Select is one include/exclude selector (an element of the include-controls
// / exclude-controls array). It may name controls by literal id (with-ids),
// by wildcard pattern (matching), and may_ control whether child controls
// follow a selected parent (with-child-controls: yes|no).
type Select struct {
	WithIDs           []string `json:"with-ids,omitempty"`
	Match             []string `json:"matching,omitempty"`
	WithChildControls string   `json:"with-child-controls,omitempty"`
}

// Loader resolves an import href to a flat control list (the catalogue).
type Loader func(href string) ([]oscal.Control, error)

// hrefPath resolves an import href relative to base (the profile's
// directory), the single resolution rule for every loader: an absolute href
// is used as-is; a relative href joins onto base with slash->separator.
func hrefPath(base, href string) string {
	if filepath.IsAbs(href) {
		return href
	}
	return filepath.Join(base, filepath.FromSlash(href))
}

// FileLoader returns a Loader that reads catalogue hrefs relative to the
// base directory (the profile's directory), flattening nested groups into a
// flat control list. It accepts the flat `controls` array and the nested-
// groups shape the regulators ship. For imports that may reference another
// PROFILE, use fileResolver (via ResolveAt) instead — FileLoader is the
// catalogue-only subset.
func FileLoader(base string) Loader {
	return func(href string) ([]oscal.Control, error) {
		return readCatalogControls(hrefPath(base, href))
	}
}

// readCatalogControls loads a catalogue document and flattens its controls.
func readCatalogControls(path string) ([]oscal.Control, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, &MissingImportError{Href: path}
	}
	return catalogControls(data, path)
}

// catalogControls parses catalogue bytes and flattens nested groups.
func catalogControls(data []byte, src string) ([]oscal.Control, error) {
	var doc document
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse catalogue %q: %w", src, err)
	}
	if doc.Catalog == nil {
		return nil, fmt.Errorf("catalogue %q has no catalog root", src)
	}
	return doc.Catalog.ControlList(), nil
}

// fileRoot peeks the top-level key of an OSCAL JSON document ("catalog" vs
// "profile") without a full decode, so an import can tell whether it
// references a catalogue or another profile.
func fileRoot(data []byte) string {
	trimmed := bytes.TrimSpace(data)
	if !bytes.HasPrefix(trimmed, []byte("{")) {
		return ""
	}
	if bytes.Contains(trimmed, []byte("\"profile\"")) {
		return "profile"
	}
	return "catalog"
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

// ResolveAt resolves a (already-parsed) profile, following its import hrefs
// relative to base. The top profile may have come from disk, stdin, or a URL;
// only its IMPORT resolves need a base. A recursion guard makes a self or
// circular importing profile an error instead of a stack overflow (an
// attacker-craftable input).
func ResolveAt(base string, p Profile) ([]oscal.Control, error) {
	return Resolve(p, fileResolver(base, map[string]bool{}))
}

// MapLoader resolves the profile's import hrefs against an in-memory map of
// href -> raw OSCAL document bytes — the API path, where documents travel in
// the request rather than as filesystem paths. It shares the nested-profile
// detection and circular-import guard with fileResolver via importResolver:
// an href whose document has a "profile" root is resolved recursively against
// the same map; a "catalog" root is flattened.
func MapLoader(docs map[string][]byte) Loader {
	fetch := func(href string) ([]byte, string, error) {
		data, ok := docs[href]
		if !ok {
			return nil, "", &MissingImportError{Href: href}
		}
		return data, href, nil
	}
	// A nested profile still resolves from the same map (there is no disk
	// hierarchy), so a rebase returns the unchanged fetch function.
	rebase := func(string) func(href string) ([]byte, string, error) { return fetch }
	return importResolver(fetch, rebase, map[string]bool{})
}

// fileResolver is a Loader that reads each import href from disk and resolves
// it through the shared importResolver: a catalogue is flattened, another
// profile is resolved recursively from its own directory, and the visiting set
// detects circular imports.
func fileResolver(base string, visiting map[string]bool) Loader {
	fetch := func(href string) ([]byte, string, error) {
		abs, err := filepath.Abs(hrefPath(base, href))
		if err != nil {
			return nil, "", &MissingImportError{Href: href}
		}
		data, err := os.ReadFile(abs)
		if err != nil {
			return nil, "", &MissingImportError{Href: abs}
		}
		// The absolute path is both the fetch key and the cycle identity.
		return data, abs, nil
	}
	// A nested profile's imports resolve relative to its own directory, not
	// the top profile's — the directory of the key that fetched it.
	rebase := func(key string) func(string) ([]byte, string, error) {
		child := filepath.Dir(key)
		return func(href string) ([]byte, string, error) {
			abs, err := filepath.Abs(hrefPath(child, href))
			if err != nil {
				return nil, "", &MissingImportError{Href: href}
			}
			data, err := os.ReadFile(abs)
			if err != nil {
				return nil, "", &MissingImportError{Href: abs}
			}
			return data, abs, nil
		}
	}
	return importResolver(fetch, rebase, visiting)
}

// importResolver is the shared recursion behind every loader: fetch an import
// (disk or memory), decide catalogue vs nested profile from its root key, and
// turn it into the controls it contributes. rebase gives a nested profile the
// fetch it should resolve its own imports against (its own directory on disk,
// the same map in memory). visiting tracks fetch keys so a circular import
// errors instead of recursing forever.
func importResolver(fetch func(href string) ([]byte, string, error), rebase func(key string) func(href string) ([]byte, string, error), visiting map[string]bool) Loader {
	return func(href string) ([]oscal.Control, error) {
		data, key, err := fetch(href)
		if err != nil {
			return nil, err
		}
		if visiting[key] {
			return nil, fmt.Errorf("circular profile import %q", key)
		}

		if fileRoot(data) == "profile" {
			var sub Profile
			if err := json.Unmarshal(data, &sub); err != nil {
				return nil, fmt.Errorf("parse profile %q: %w", key, err)
			}
			next := make(map[string]bool, len(visiting)+1)
			for v := range visiting {
				next[v] = true
			}
			next[key] = true
			return Resolve(sub, importResolver(rebase(key), rebase, next))
		}
		return catalogControls(data, key)
	}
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
// The modify directive (set-parameters, alters) is applied afterwards: alters
// mutate selected controls (adds/removes), then set-parameters propagates
// parameter values to every control carrying them.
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
		for _, id := range g.SelectedIDs() {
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

// selected applies the import's include/exclude to a source control set.
// include-all selects the entire source; include-controls names literals
// (with-ids) and/or wildcard patterns (matching); with-child-controls:no
// drops a selected control's children. exclude-controls then removes.
func selected(imp Import, controls []oscal.Control) ([]oscal.Control, error) {
	index := make(map[string]oscal.Control, len(controls))
	order := make([]string, 0, len(controls))
	for _, c := range controls {
		index[c.ID] = c
		order = append(order, c.ID)
	}

	want := order // default: entire catalogue
	if imp.IncludeAll {
		// keep the whole source (branch A); exclude may still narrow it
	} else if len(imp.Include) > 0 {
		selected, err := selectByNameAndPattern(imp.Include, index)
		if err != nil {
			return nil, err
		}
		want = selected
	}

	exclude := map[string]bool{}
	if len(imp.Exclude) > 0 {
		ex, err := selectByNameAndPattern(imp.Exclude, index)
		if err != nil {
			return nil, err
		}
		for _, id := range ex {
			exclude[id] = true
		}
	}

	// with-child-controls:no drops the children of any selected parent. A
	// child is a control whose id has the parent as a dotted prefix
	// ("ac-1" -> "ac-1.1", "ac-1.2").
	dropChildren := false
	for _, s := range imp.Include {
		if s.WithChildControls == "no" {
			dropChildren = true
		}
	}

	var out []oscal.Control
	for _, id := range want {
		if exclude[id] {
			continue
		}
		if dropChildren && isChildOfSelected(id, want) {
			continue
		}
		c, ok := index[id]
		if !ok {
			// A selection naming a control the source does not ship is a
			// silent gap — surface it rather than drop it.
			return nil, fmt.Errorf("import %q selects control %q not present in catalogue", imp.Href, id)
		}
		out = append(out, c)
	}
	return out, nil
}

// selectByNameAndPattern returns the controls selected by literal ids and
// wildcard patterns, in source order (a pattern matches with path.Match;
// '?' and '*' glob characters supported).
func selectByNameAndPattern(sels []*Select, index map[string]oscal.Control) ([]string, error) {
	selecting := map[string]bool{}
	var out []string
	for _, s := range sels {
		for _, id := range s.WithIDs {
			if !selecting[id] {
				selecting[id] = true
				out = append(out, id)
			}
		}
		// matching is a glob over the source's control ids
		for _, pat := range s.Match {
			for _, srcID := range sortedKeys(index) {
				if ok, _ := path.Match(pat, srcID); ok && !selecting[srcID] {
					selecting[srcID] = true
					out = append(out, srcID)
				}
			}
		}
	}
	return out, nil
}

// isChildOfSelected reports whether cid is a child (dotted suffix) of any
// selected control. Child = id has the form "<parent>.<rest>".
func isChildOfSelected(cid string, selected []string) bool {
	prefixes := map[string]bool{}
	for _, sid := range selected {
		prefixes[sid] = true
	}
	for i := len(cid) - 1; i >= 0; i-- {
		if cid[i] == '.' {
			if prefixes[cid[:i]] {
				return true
			}
		}
	}
	return false
}

// sortedKeys returns the source control ids in sorted order (deterministic
// matching: a wildcard selects in a stable order regardless of map order).
func sortedKeys(m map[string]oscal.Control) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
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
	return filterKeep(items, func(p oscal.Part) bool {
		// keep when the part does NOT match the removal's aspect(s); drop only
		// when every present aspect matches (an item matches when all aspects
		// agree with it).
		if rem.ByID != "" && p.ID != rem.ByID {
			return true
		}
		if (rem.ByName != "" && p.Name != rem.ByName) || (rem.ByClass != "" && p.Name != rem.ByClass) {
			return true
		}
		return false
	})
}

// removeProps drops props matching the removal's aspects. A prop matches by
// its name (by-name) or by the class token before the ':' in its name
// (by-class); props carry no id so by-id matches nothing.
func removeProps(items []oscal.Prop, rem Removal) []oscal.Prop {
	return filterKeep(items, func(p oscal.Prop) bool {
		if rem.ByClass != "" {
			cls := p.Name
			if i := strings.LastIndex(p.Name, ":"); i >= 0 {
				cls = p.Name[:i]
			}
			if cls == rem.ByClass {
				return false
			}
		}
		if rem.ByName != "" && p.Name == rem.ByName {
			return false
		}
		return true
	})
}

// filterKeep returns the items for which keep reports true, in order. A
// removal that names no aspect keeps everything (no criterion to match), so
// the two remove helpers share one filter skeleton.
func filterKeep[T any](items []T, keep func(T) bool) []T {
	out := make([]T, 0, len(items))
	for _, it := range items {
		if keep(it) {
			out = append(out, it)
		}
	}
	return out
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

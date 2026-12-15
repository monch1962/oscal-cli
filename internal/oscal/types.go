// Package oscal defines the minimal NIST OSCAL types the CLI consumes and
// emits: catalog (the ISM), profile, resolved-profile, and the AU props.
package oscal

// Catalog is the top-level OSCAL document holding controls.
type Catalog struct {
	Catalog CatalogField `json:"catalog"`
}

// CatalogField carries controls (optionally structured into groups) and
// metadata.
type CatalogField struct {
	UUID     string    `json:"uuid"`
	Metadata Metadata  `json:"metadata"`
	Controls []Control `json:"controls,omitempty"`
	Groups   []Group   `json:"groups,omitempty"`
}

// Group is a named group of controls, preserving the structure a profile's
// merge.custom (or merge.as-is) directive declares. A resolved catalog emits
// groups when the profile names them; a flat catalogue has no groups.
type Group struct {
	ID       string    `json:"id,omitempty"`
	Title    string    `json:"title,omitempty"`
	Controls []Control `json:"controls,omitempty"`
}

// Metadata is the document identity block. It carries the NIST-mandatory
// fields for every OSCAL document: title, version, last-modified (RFC 3339
// with timezone), and oscal-version. Writers that author documents populate
// all four; inbound catalogs may arrive without last-modified/oscal-version
// and are accepted with them empty. Props carries registry/engagement tags.
type Metadata struct {
	Title        string `json:"title"`
	Version      string `json:"version"`
	LastModified string `json:"last-modified,omitempty"`
	OscalVersion string `json:"oscal-version,omitempty"`
	Published    string `json:"published,omitempty"`
	Props        []Prop `json:"props,omitempty"`
}

// Control is a single security control with an id, title, optional class,
// props, parts, and cross-reference links. Parts carry the statement prose
// the ISM ships (the `parts.statement` element beneath each control), which an
// author-facing IRAP matrix needs.
type Control struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Class string `json:"class,omitempty"`
	Props []Prop `json:"props,omitempty"`
	Links []Link `json:"links,omitempty"`
	Parts []Part `json:"parts,omitempty"`
}

// Part is a control sub-section; name == "statement" holds the prose.
// Parts may carry their own class and props (the registry's obligation
// statements tag the statement part with an obligation-statement class and a
// Rules citation), so those are preserved through resolution.
type Part struct {
	ID    string `json:"id,omitempty"`
	Name  string `json:"name"`
	Class string `json:"class,omitempty"`
	Props []Prop `json:"props,omitempty"`
	Prose string `json:"prose,omitempty"`
}

// Link is a cross-reference emitted on a control (e.g. the ISM / crosswalk
// references an AESCSF practice points to). It resolves against the catalog's
// back-matter by the href's #fragment, so it is preserved verbatim.
type Link struct {
	HRef string `json:"href"`
	Rel  string `json:"rel,omitempty"`
	Text string `json:"text,omitempty"`
}

// Prop is a name/value attribute (with optional ns) carrying AU-specific tags.
type Prop struct {
	Name  string `json:"name"`
	NSU   string `json:"ns,omitempty"`
	Value string `json:"value"`
}

// Prop returns the value of the named prop, or "" if absent.
func (c Control) Prop(name string) string {
	for _, p := range c.Props {
		if p.Name == name {
			return p.Value
		}
	}
	return ""
}

// PropsValues returns every value of the named prop (preserving order),
// for multi-valued props such as au:regulator.
func (c Control) PropsValues(name string) []string {
	var out []string
	for _, p := range c.Props {
		if p.Name == name {
			out = append(out, p.Value)
		}
	}
	return out
}

// PropValue returns the value of the first prop with the given name. Props are
// compared by their internal name ("au:classification"), which is what the
// boundary conversion canonicalises both wire forms to.
func PropValue(props []Prop, name string) string {
	for _, p := range props {
		if p.Name == name {
			return p.Value
		}
	}
	return ""
}

// HasProp reports whether a prop with the given name carries a value.
func HasProp(props []Prop, name string) bool {
	return PropValue(props, name) != ""
}

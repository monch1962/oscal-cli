// Package oscal defines the minimal NIST OSCAL types the CLI consumes and
// emits: catalog (the ISM), profile, resolved-profile, and the AU props.
package oscal

// Catalog is the top-level OSCAL document holding controls.
type Catalog struct {
	Catalog CatalogField `json:"catalog"`
}

// CatalogField carries controls and metadata.
type CatalogField struct {
	UUID     string    `json:"uuid"`
	Metadata Metadata  `json:"metadata"`
	Controls []Control `json:"controls"`
}

// Metadata is the document identity block. It carries the NIST-mandatory
// fields for every OSCAL document: title, version, last-modified (RFC 3339
// with timezone), and oscal-version. Writers that author documents populate
// all four; inbound catalogs may arrive without last-modified/oscal-version
// and are accepted with them empty.
type Metadata struct {
	Title        string `json:"title"`
	Version      string `json:"version"`
	LastModified string `json:"last-modified,omitempty"`
	OscalVersion string `json:"oscal-version,omitempty"`
}

// Control is a single security control with an id, title, props, and parts.
// Parts carry the statement prose the ISM ships (the `parts.statement`
// element beneath each control), which an author-facing IRAP matrix needs.
type Control struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Props []Prop `json:"props,omitempty"`
	Parts []Part `json:"parts,omitempty"`
}

// Part is a control sub-section; `name == \"statement\"` holds the prose.
type Part struct {
	ID    string `json:"id,omitempty"`
	Name  string `json:"name"`
	Prose string `json:"prose,omitempty"`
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

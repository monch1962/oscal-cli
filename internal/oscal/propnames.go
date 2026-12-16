package oscal

import (
	"encoding/json"
	"strings"
)

// OSCAL restricts a property name to a token: letters, digits, '.', '-' and '_'.
// A namespaced name like "au:classification" therefore fails schema validation —
// the namespace belongs in the prop's `ns` field, and the name is the local part.
//
// This toolchain's overlay props are owned by us, so they carry a namespace URI
// under the repository's own domain. The internal form stays the prefixed name
// ("au:classification") because that is what every selector and renderer compares
// against; the conversion happens at the JSON boundary, in either direction:
// legacy prefixed names are accepted on input, and the namespaced pair is emitted
// on output.

// NSBase is the namespace URI prefix for the overlay props this toolchain owns.
const NSBase = "https://github.com/monch1962/oscal-cli/ns/"

// ownedPrefixes are the prop prefixes this toolchain defines. A colon in any
// other name is left alone: rewriting a third party's prop would be inventing
// provenance.
var ownedPrefixes = []string{"au", "apra", "aescsf", "cirmp"}

// OwnedPrefixes lists the overlay prefixes this toolchain owns.
func OwnedPrefixes() []string {
	out := make([]string, len(ownedPrefixes))
	copy(out, ownedPrefixes)
	return out
}

// NSFor returns the namespace URI for an owned prefix, or "" when the prefix is
// not ours.
func NSFor(prefix string) string {
	for _, p := range ownedPrefixes {
		if p == prefix {
			return NSBase + prefix
		}
	}
	return ""
}

// PrefixForNS returns the owned prefix a namespace URI belongs to, or "".
func PrefixForNS(ns string) string {
	for _, p := range ownedPrefixes {
		if ns == NSBase+p {
			return p
		}
	}
	return ""
}

// canonicalPropName turns a wire (name, ns) pair into the internal prefixed
// name: a name in one of our namespaces gains its prefix, so "classification"
// with ns ".../ns/au" is stored as "au:classification".
func canonicalPropName(name, ns string) string {
	if prefix := PrefixForNS(ns); prefix != "" && !strings.Contains(name, ":") {
		return prefix + ":" + name
	}
	return name
}

// wirePropName splits the internal prefixed name into the OSCAL wire shape.
// Names that are already tokens, or that carry a foreign prefix, pass through
// unchanged with no namespace.
func wirePropName(name string) (local, ns string) {
	prefix, rest, ok := strings.Cut(name, ":")
	if !ok {
		return name, ""
	}
	if ownedNS := NSFor(prefix); ownedNS != "" {
		return rest, ownedNS
	}
	return name, ""
}

// UnmarshalJSON accepts both wire shapes: the namespaced pair OSCAL requires,
// and the legacy prefixed name this toolchain used to emit (so committed
// catalogues and third-party documents keep loading unchanged).
func (p *Prop) UnmarshalJSON(data []byte) error {
	var w struct {
		Name  string `json:"name"`
		NS    string `json:"ns"`
		Value string `json:"value"`
	}
	if err := json.Unmarshal(data, &w); err != nil {
		return err
	}
	p.Name = canonicalPropName(w.Name, w.NS)
	p.NSU = w.NS
	p.Value = w.Value
	return nil
}

// MarshalJSON emits the OSCAL shape: an owned overlay namespace moves into `ns`
// and the name becomes the local part, which is the only form the schema
// accepts. Props outside our namespaces are passed through verbatim.
func (p Prop) MarshalJSON() ([]byte, error) {
	local, ns := wirePropName(p.Name)
	if ns == "" {
		ns = p.NSU
	}
	type wire struct {
		Name  string `json:"name"`
		NS    string `json:"ns,omitempty"`
		Value string `json:"value"`
	}
	return json.Marshal(wire{Name: local, NS: ns, Value: p.Value})
}

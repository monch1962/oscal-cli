// Package componentdef authors an OSCAL component-definition document.
// BuildTree walks a provider directory tree of per-service files (primary);
// Build accepts a flat manifest array (compatibility fallback). A component
// states which controls it *supports*; nothing here asserts the assembled
// solution satisfies them. Output is deterministic (stable UUIDs) so the file
// can be diffed across revisions.
package componentdef

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/oscalmeta"
	"github.com/monch1962/oscal-cli/internal/ssp"
)

// ManifestControl is one service type the organisation governs. Every field
// except Name is optional; Capability groups a component with others that
// combine to satisfy controls no single one covers.
type ManifestControl struct {
	Name       string   `json:"name"`
	Type       string   `json:"type,omitempty"`
	Capability string   `json:"capability,omitempty"`
	Controls   []string `json:"controls,omitempty"`
	// Source is the URI of the control source (catalog, profile or benchmark)
	// the Controls ids belong to. OSCAL requires it on every
	// control-implementation; a component that lists controls without one is an
	// error rather than a document with an empty href.
	Source string `json:"source,omitempty"`
}

// Manifest is the flat input array of service types.
type Manifest []ManifestControl

// Document is the top-level OSCAL component-definition envelope.
type Document struct {
	ComponentDefinition ComponentDefinition `json:"component-definition"`
}

// ComponentDefinition narrows the OSCAL model to what this tool authors.
type ComponentDefinition struct {
	UUID         string       `json:"uuid"`
	Metadata     Metadata     `json:"metadata"`
	Components   []Component  `json:"components,omitempty"`
	Capabilities []Capability `json:"capabilities,omitempty"`
}

// Metadata is the shared OSCAL metadata block (see oscalmeta.Metadata).
type Metadata = oscalmeta.Metadata

// Component is one service type and the controls it supports.
type Component struct {
	UUID        string                  `json:"uuid"`
	Type        string                  `json:"type"`
	Title       string                  `json:"title"`
	Description string                  `json:"description"`
	Props       []oscal.Prop            `json:"props,omitempty"`
	ControlImps []ControlImplementation `json:"control-implementations,omitempty"`
}

// ControlImplementation transports the OSCAL control-implementation block so
// the assess verb can harvest the implemented-requirements it carries.
type ControlImplementation struct {
	UUID            string                   `json:"uuid"`
	Source          string                   `json:"source"`
	Description     string                   `json:"description"`
	ImplementedReqs []ImplementedRequirement `json:"implemented-requirements,omitempty"`
}

// ImplementedRequirement is one control the component supports, with the
// provenance props the generator stamps on it.
type ImplementedRequirement struct {
	UUID        string       `json:"uuid"`
	ControlID   string       `json:"control-id"`
	Description string       `json:"description"`
	Props       []oscal.Prop `json:"props,omitempty"`
}

// Capability groups components that combine to satisfy controls.
type Capability struct {
	UUID                   string                  `json:"uuid"`
	Name                   string                  `json:"name"`
	Description            string                  `json:"description"`
	IncorporatedComponents []IncorporatedComponent `json:"incorporates-components,omitempty"`
}

// IncorporatedComponent is one member of a capability. OSCAL defines the entry
// as an object carrying a component-uuid reference and a description — both
// required — not as a bare uuid string.
type IncorporatedComponent struct {
	ComponentUUID string `json:"component-uuid"`
	Description   string `json:"description"`
}

// TreeDoc pairs a provider with the component-definition built from its tree.
type TreeDoc struct {
	Provider string
	Document Document
}

// treeDocRecord is the {provider, component-definition} record a tree emission
// carries, used by both the array and the jsonl framing.
func treeDocRecord(td TreeDoc) map[string]any {
	return map[string]any{
		"provider":             td.Provider,
		"component-definition": td.Document.ComponentDefinition,
	}
}

// TreeDocsJSON renders the per-provider records as ONE JSON array, so --format
// json stays a single document. Concatenated objects were not a document:
// json.Unmarshal rejected them with "invalid character '{' after top-level
// value", so no consumer could read a multi-provider emission.
func TreeDocsJSON(docs []TreeDoc) ([]byte, error) {
	recs := make([]map[string]any, 0, len(docs))
	for _, td := range docs {
		recs = append(recs, treeDocRecord(td))
	}
	return json.MarshalIndent(recs, "", "  ")
}

// TreeDocJSONL renders a TreeDoc as one compact JSON object, for the jsonl
// framing (one record per line, a stream rather than a document).
func TreeDocJSONL(td TreeDoc) ([]byte, error) {
	return json.Marshal(treeDocRecord(td))
}

// DocumentJSON renders a component-definition document as indented JSON
// (analogue of components.ResultJSON), for the CLI printer.
func DocumentJSON(doc Document) ([]byte, error) {
	return json.MarshalIndent(map[string]any{
		"component-definition": doc.ComponentDefinition,
	}, "", "  ")
}

// BuildOptions scopes an authored document and supplies its default provenance.
type BuildOptions struct {
	// Provider scopes the document uuid. The tree surface emits one document
	// per provider, so document identity must be provider-scoped: a single
	// constant uuid made every provider's document the same identity, and
	// anything attached to that uuid (a finding, a reference, an assessment)
	// then applied to all of them. Empty means the flat-manifest path, which
	// keeps its historic uuid.
	Provider string
	// Source is the control source URI applied to service files that do not
	// carry their own. A tree of ISM service files shares one source, so the
	// common case is one flag rather than a URI in every file.
	Source string
	// LastModified is the metadata.last-modified stamp. Empty means the
	// deterministic sentinel; the CLI resolves the real value.
	LastModified string
}

// Build authors a component-definition document from a flat manifest. It is
// deterministic: components and capabilities are ordered, controls within a
// component are sorted, and UUIDs derive from the same sha256->v4 scheme the
// SSP uses, so identical input yields identical bytes.
func Build(m Manifest) (Document, error) {
	return BuildWith(m, BuildOptions{})
}

// BuildWith authors a component-definition with an explicit scope and default
// source. It fails when a component lists controls but no source can be
// resolved for them: OSCAL requires control-implementation.source and the tool
// has no basis to invent one.
func BuildWith(m Manifest, opts BuildOptions) (Document, error) {
	sorted := append(Manifest(nil), m...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Name < sorted[j].Name })

	capNames := []string{}
	components := make([]Component, 0, len(sorted))
	for _, mc := range sorted {
		controls := append([]string(nil), mc.Controls...)
		sort.Strings(controls)
		caps := []string{}
		if mc.Capability != "" {
			caps = []string{mc.Capability}
		}
		cimps, err := controlImplementations(mc, controls, opts.Source)
		if err != nil {
			return Document{}, err
		}
		components = append(components, Component{
			UUID:        oscal.DeriveUUID("component", mc.Name, mc.Type, strings.Join(caps, ",")),
			Type:        mc.Type,
			Title:       mc.Name,
			Description: "Component service type.",
			ControlImps: cimps,
		})
		for _, c := range caps {
			capNames = append(capNames, c)
		}
	}
	sort.Strings(capNames)

	capabilities := make([]Capability, 0)
	for _, name := range capNames {
		// incorporate every component that names this capability, sorted
		members := []IncorporatedComponent{}
		for i, c := range components {
			if contains(capNamesOf(sorted[i]), name) {
				members = append(members, IncorporatedComponent{
					ComponentUUID: c.UUID,
					Description:   fmt.Sprintf("%s component.", c.Title),
				})
			}
		}
		sort.Slice(members, func(i, j int) bool { return members[i].ComponentUUID < members[j].ComponentUUID })
		capabilities = append(capabilities, Capability{
			UUID:                   oscal.DeriveUUID("capability", name),
			Name:                   name,
			Description:            fmt.Sprintf("Combined capability %s.", name),
			IncorporatedComponents: members,
		})
	}

	return Document{
		ComponentDefinition: ComponentDefinition{
			UUID:         documentUUID(opts.Provider),
			Metadata:     oscalmeta.NewMetadata("Cloud Services Component Definition", "0.1.0", opts.LastModified),
			Components:   components,
			Capabilities: capabilities,
		},
	}, nil
}

// controlImplementations renders one component's supported controls as the OSCAL
// block assess harvests. Each implemented-requirement states that this component
// supports the control — nothing here asserts the assembled solution satisfies
// it. The description is deliberately mechanical: the manifest carries ids, not
// implementation prose, and inventing prose would be a claim nobody reviewed.
func controlImplementations(mc ManifestControl, controls []string, fallbackSource string) ([]ControlImplementation, error) {
	if len(controls) == 0 {
		return nil, nil
	}
	src := mc.Source
	if src == "" {
		src = fallbackSource
	}
	if src == "" {
		return nil, fmt.Errorf(
			"componentdef: %s lists controls but has no source; set \"source\" on the service file or pass one source for the whole tree",
			mc.Name)
	}
	reqs := make([]ImplementedRequirement, 0, len(controls))
	for _, id := range controls {
		reqs = append(reqs, ImplementedRequirement{
			UUID:        oscal.DeriveUUID("implemented-requirement", mc.Name, id, src),
			ControlID:   id,
			Description: fmt.Sprintf("Supports %s.", id),
		})
	}
	return []ControlImplementation{{
		UUID:            oscal.DeriveUUID("control-implementation", mc.Name, src),
		Source:          src,
		Description:     fmt.Sprintf("Controls %s supports.", mc.Name),
		ImplementedReqs: reqs,
	}}, nil
}

// documentUUID seeds the document identity from its scope. Do not add the
// metadata version to this seed: a version bump would mint a new document uuid
// for unchanged content, breaking every reference already attached to it. The
// empty scope is the manifest path, which predates provider scoping, so it
// keeps its historic uuid and committed output does not shift.
func documentUUID(provider string) string {
	if provider == "" {
		return oscal.DeriveUUID("cloud-services-component-definition", "0.1.0")
	}
	return oscal.DeriveUUID("cloud-services-component-definition", provider)
}

// capNamesOf returns the capabilities a manifest control declares.
func capNamesOf(mc ManifestControl) []string {
	if mc.Capability == "" {
		return nil
	}
	return []string{mc.Capability}
}

func contains(xs []string, v string) bool {
	// sort.SearchStrings returns the INSERTION POINT when v is absent (0 when
	// v sorts before xs[0]), so "index < len" alone falsely reports a match for
	// a value that belongs in the gap. Verify the element at that index equals v.
	i := sort.SearchStrings(xs, v)
	return i < len(xs) && xs[i] == v
}

// uuidFrom derives a stable, deterministic v4-format UUID from its parts, so
// identical inputs get identical identifiers across runs (same derivation as
// internal/ssp.uuidFrom).

// Prop returns the value of the named prop, or "".
func Prop(ps []oscal.Prop, name string) string {
	for _, p := range ps {
		if p.Name == name {
			return p.Value
		}
	}
	return ""
}

// ControlReq is one hardening control harvested from a component-definition's
// implemented-requirements, flattened for an assessor workbook.
type ControlReq struct {
	Domain      string // the component (security domain) title
	ControlID   string // OSCAL control-id (cis-1.1.1)
	SourceID    string // original source id (1.1.1) from the source-id prop
	Source      string // provenance (CIS Kubernetes Benchmark v2.0)
	Description string
}

// FlattenForAssessment parses a component-definition document and produces one
// ControlReq per implemented-requirement, grouping by component title. It is
// the harvest surface for the assess verb: it surfaces every control the
// component-definition records as supported, with its provenance, so an
// assessor workbook can be built from it.
func FlattenForAssessment(data []byte) ([]ControlReq, error) {
	docs, err := DecodeDocuments(data)
	if err != nil {
		return nil, err
	}
	out := []ControlReq{}
	for _, d := range docs {
		out = append(out, flattenDoc(d)...)
	}
	return out, nil
}

// flattenDoc harvests one document's implemented-requirements.
func flattenDoc(d Document) []ControlReq {
	out := []ControlReq{}
	for _, c := range d.ComponentDefinition.Components {
		for _, ci := range c.ControlImps {
			for _, r := range ci.ImplementedReqs {
				out = append(out, ControlReq{
					Domain:      c.Title,
					ControlID:   r.ControlID,
					SourceID:    Prop(r.Props, "source-id"),
					Source:      Prop(r.Props, "source"),
					Description: r.Description,
				})
			}
		}
	}
	return out
}

// decodeDocument parses exactly one component-definition document, failing
// closed on any other root.
func decodeDocument(data []byte) (Document, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return Document{}, err
	}
	if _, ok := raw["component-definition"]; !ok {
		return Document{}, fmt.Errorf("component-definition: document root is not %q", "component-definition")
	}
	d := Document{}
	if err := json.Unmarshal(data, &d); err != nil {
		return Document{}, err
	}
	return d, nil
}

// DecodeDocuments accepts one component-definition document or an array of
// them. The array is the framing component-def --dir emits for a multi-provider
// tree, so every consumer of --component-def has to read either shape or the
// tool cannot consume its own output.
func DecodeDocuments(data []byte) ([]Document, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '[' {
		var raws []json.RawMessage
		if err := json.Unmarshal(trimmed, &raws); err != nil {
			return nil, err
		}
		docs := make([]Document, 0, len(raws))
		for i, r := range raws {
			d, err := decodeDocument(r)
			if err != nil {
				return nil, fmt.Errorf("document %d: %w", i, err)
			}
			docs = append(docs, d)
		}
		return docs, nil
	}
	d, err := decodeDocument(trimmed)
	if err != nil {
		return nil, err
	}
	return []Document{d}, nil
}

// CapabilityComponents returns the uuids of the components that belong to the
// named capability (via the incorporates-components references), so ssp can
// filter a definition's components to one capability when composing a plan.
func CapabilityComponents(doc Document, name string) []string {
	for _, cap := range doc.ComponentDefinition.Capabilities {
		if cap.Name == name {
			ids := make([]string, 0, len(cap.IncorporatedComponents))
			for _, member := range cap.IncorporatedComponents {
				ids = append(ids, member.ComponentUUID)
			}
			return ids
		}
	}
	return nil
}

// ParseComponentsForCapability flattens a component-definition into
// []ssp.Component. When capability is empty, all components are returned;
// otherwise only the members of that capability. It rejects a non
// component-definition root.
// ControlCoverage maps each control id the definitions record to the provider
// components that claim it, honouring the same capability filter the plan's
// component list uses. It is what lets an SSP say a control is implemented by a
// provider rather than by the system itself.
func ControlCoverage(data []byte, capability string) (map[string][]ssp.Binding, error) {
	docs, err := DecodeDocuments(data)
	if err != nil {
		return nil, err
	}
	out := map[string][]ssp.Binding{}
	found := capability == ""
	for _, d := range docs {
		comps := d.ComponentDefinition.Components
		if capability != "" {
			member := CapabilityComponents(d, capability)
			if member == nil {
				continue
			}
			found = true
			allowed := map[string]bool{}
			for _, id := range member {
				allowed[id] = true
			}
			filtered := comps[:0:0]
			for _, c := range comps {
				if allowed[c.UUID] {
					filtered = append(filtered, c)
				}
			}
			comps = filtered
		}
		// Which capabilities each component belongs to, for the binding's note.
		capsByComponent := map[string][]string{}
		for _, cap := range d.ComponentDefinition.Capabilities {
			for _, m := range cap.IncorporatedComponents {
				capsByComponent[m.ComponentUUID] = append(capsByComponent[m.ComponentUUID], cap.Name)
			}
		}
		for _, c := range comps {
			caps := append([]string(nil), capsByComponent[c.UUID]...)
			sort.Strings(caps)
			binding := ssp.Binding{
				ComponentUUID:  c.UUID,
				ComponentTitle: c.Title,
				Capability:     strings.Join(caps, ","),
			}
			for _, ci := range c.ControlImps {
				for _, ir := range ci.ImplementedReqs {
					if ir.ControlID == "" {
						continue
					}
					out[ir.ControlID] = append(out[ir.ControlID], binding)
				}
			}
		}
	}
	if !found {
		return nil, fmt.Errorf("component-definition: capability %q not found", capability)
	}
	return out, nil
}

func ParseComponentsForCapability(data []byte, capability string) ([]ssp.Component, error) {
	docs, err := DecodeDocuments(data)
	if err != nil {
		return nil, err
	}
	found := capability == ""
	out := []ssp.Component{}
	seen := map[string]bool{}
	for _, d := range docs {
		comps := parseComponentsDoc(d)
		if capability != "" {
			member := CapabilityComponents(d, capability)
			if member == nil {
				continue // another document in the array may define it
			}
			found = true
			comps = filterComponents(comps, member)
		}
		for _, c := range comps {
			if seen[c.UUID] {
				continue // the same component in two providers is one component
			}
			seen[c.UUID] = true
			out = append(out, c)
		}
	}
	if !found {
		return nil, fmt.Errorf("component-definition: capability %q not found", capability)
	}
	return out, nil
}

// filterComponents keeps the components whose uuid is in member, preserving the
// input order.
func filterComponents(comps []ssp.Component, member []string) []ssp.Component {
	keep := map[string]bool{}
	for _, id := range member {
		keep[id] = true
	}
	out := make([]ssp.Component, 0, len(member))
	for _, c := range comps {
		if keep[c.UUID] {
			out = append(out, c)
		}
	}
	return out
}

// parseComponentsDoc is the document-level half of ParseComponentsForCapability.
func parseComponentsDoc(d Document) []ssp.Component {
	out := make([]ssp.Component, 0, len(d.ComponentDefinition.Components))
	// Capability membership is expressed once, at the document level, so the
	// per-component prop is derived from it rather than from a field OSCAL does
	// not define on a component.
	capsByComponent := map[string][]string{}
	for _, cap := range d.ComponentDefinition.Capabilities {
		for _, member := range cap.IncorporatedComponents {
			capsByComponent[member.ComponentUUID] = append(capsByComponent[member.ComponentUUID], cap.Name)
		}
	}
	for _, c := range d.ComponentDefinition.Components {
		props := append([]oscal.Prop(nil), c.Props...)
		if names := capsByComponent[c.UUID]; len(names) > 0 {
			sort.Strings(names)
			// Namespaced: component props are constrained to a fixed set, and a bare
			// 'capability' is not in it.
			props = append(props, oscal.Prop{Name: "au:capability", Value: strings.Join(names, ",")})
		}
		out = append(out, ssp.Component{
			UUID:        c.UUID,
			Type:        c.Type,
			Title:       c.Title,
			Description: c.Description,
			Props:       props,
		})
	}
	return out
}

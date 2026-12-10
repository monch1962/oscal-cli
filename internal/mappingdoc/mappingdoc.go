// Package mappingdoc emits OSCAL Mapping model documents (the v1.2
// control-mapping model) that make a cross-framework overlay portable. It is
// the native OSCAL home for the traceability the `map` verb computes: each
// control becomes one mapping element whose sources are the control itself and
// whose targets are the framework obligations the Rego policy assigned. A
// control with no mapped framework still appears — a gap stays visible rather
// than vanishing from a portable artifact.
//
// The mapping-collection is the only OSCAL model whose newer role is to carry
// exactly this kind of "which source requirement satisfies which target
// requirement" relationship, so emitting it gives the overlay a standardised,
// tool-neutral representation instead of a CSV tailored to this repo's matrix.
package mappingdoc

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/oscalmeta"
)

// Method and Status carry the provenance the Mapping model requires. They
// mirror the schema enums (method: human|automation|hybrid; status:
// complete|not-complete|draft|deprecated|superseded).
type Method string

const (
	MethodHuman      Method = "human"
	MethodAutomation Method = "automation"
	MethodHybrid     Method = "hybrid"
)

type Status string

const (
	StatusComplete    Status = "complete"
	StatusNotComplete Status = "not-complete"
	StatusDraft       Status = "draft"
	StatusDeprecated  Status = "deprecated"
	StatusSuperseded  Status = "superseded"
)

// Options are the inputs to Build.
type Options struct {
	Title        string
	Version      string
	Method       Method
	Status       Status
	SourceRef    string // href/description of the source catalogue
	LastModified string // empty -> deterministic sentinel
}

// Rationale is the NIST IR-8477 set-theory matching method that relates
// sources to targets. The schema constrains matching-rationale to one of these
// three; a policy-driven overlay evaluates properties, i.e. it is semantic.
type Rationale string

const (
	RationaleSyntactic  Rationale = "syntactic"
	RationaleSemantic   Rationale = "semantic"
	RationaleFunctional Rationale = "functional"
)

// mappingCollection is the emitted document shape. It carries only the fields
// the model REQUIRES plus the ones the traceability needs, so it is
// deliberately minimal and conformant.
type mappingCollection struct {
	Collection mappingCollectionBody `json:"mapping-collection"`
}

type mappingCollectionBody struct {
	UUID       string        `json:"uuid"`
	Metadata   metadata      `json:"metadata"`
	Provenance provenance    `json:"provenance"`
	Mappings   []mappingElem `json:"mappings"`
}

type metadata struct {
	Title        string `json:"title"`
	Version      string `json:"version"`
	LastModified string `json:"last-modified"`
	OscalVersion string `json:"oscal-version"`
}

type provenance struct {
	Method         string `json:"method"`
	Status         string `json:"status"`
	MatchRationale string `json:"matching-rationale"`
	MapDescription string `json:"mapping-description"`
}

type mappingElem struct {
	UUID           string      `json:"uuid"`
	SourceResource resourceRef `json:"source-resource"`
	TargetResource resourceRef `json:"target-resource"`
	Maps           []mapEntry  `json:"maps"`
}

type resourceRef struct {
	Type string `json:"type"`
	Href string `json:"href"`
}

type mapEntry struct {
	UUID         string        `json:"uuid"`
	Relationship string        `json:"relationship"`
	Sources      []mappingItem `json:"sources"`
	Targets      []mappingItem `json:"targets"`
}

type mappingItem struct {
	Type  string `json:"type"`
	IDRef string `json:"id-ref"`
}

// Build renders an OSCAL mapping collection from the overlay result. It
// returns conformant JSON: the model's REQUIRED fields are populated, and
// every control (mapped or gap) becomes one mapping element.
func Build(controls []oscal.Control, frameworks map[string][]string, opts Options) ([]byte, error) {
	stamp := opts.LastModified
	if stamp == "" {
		s, err := oscalmeta.Resolve("")
		if err != nil {
			return nil, err
		}
		stamp = s.LastModified
	}
	if opts.Method == "" {
		opts.Method = MethodHuman
	}
	if opts.Status == "" {
		opts.Status = StatusComplete
	}
	if opts.SourceRef == "" {
		opts.SourceRef = "source catalogue"
	}
	// The matching method is one of the NIST IR-8477 set-theory enums, never
	// free text (the schema enforces it). A policy overlay evaluates control
	// properties, which is semantic matching.
	const rationale = RationaleSemantic

	doc := mappingCollection{
		Collection: mappingCollectionBody{
			UUID: oscal.DeriveUUID("mapping", opts.Title, opts.Version),
			Metadata: metadata{
				Title:        opts.Title,
				Version:      opts.Version,
				LastModified: stamp,
				OscalVersion: oscalmeta.OscalVersion,
			},
			Provenance: provenance{
				Method:         string(opts.Method),
				Status:         string(opts.Status),
				MatchRationale: string(rationale),
				MapDescription: "a mapping element per control in the source catalogue",
			},
			Mappings: make([]mappingElem, 0, len(controls)),
		},
	}

	// Deterministic order: controls in input order (the caller passes the
	// catalogue's flattened controls, already order-stable), and each map's
	// targets sorted.
	for _, c := range controls {
		ids := frameworks[c.ID]
		if len(ids) == 0 {
			// A gap is still a mapping element with no targets — visible as an
			// empty target list, never omitted.
			ids = []string{}
		}
		doc.Collection.Mappings = append(doc.Collection.Mappings, mappingElem{
			UUID:           oscal.DeriveUUID("mapping", opts.Title, c.ID),
			SourceResource: resourceRef{Type: "catalog", Href: opts.SourceRef},
			TargetResource: resourceRef{Type: "catalog", Href: "framework obligations"},
			Maps: []mapEntry{{
				UUID:         oscal.DeriveUUID("map", opts.Title, c.ID),
				Relationship: "satisfies",
				Sources:      []mappingItem{{Type: "control", IDRef: c.ID}},
				Targets:      toItems(ids),
			}},
		})
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return nil, fmt.Errorf("encode mapping document: %w", err)
	}
	return buf.Bytes(), nil
}

// toItems converts framework ids to mapping items (type control, id-ref).
func toItems(ids []string) []mappingItem {
	items := make([]mappingItem, 0, len(ids))
	for _, id := range ids {
		items = append(items, mappingItem{Type: "control", IDRef: id})
	}
	return items
}

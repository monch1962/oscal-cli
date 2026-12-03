// Package ssp emits an OSCAL System Security Plan from a control inventory,
// closing the catalog -> profile -> SSP spine that oscal-cli documents. It
// deliberately produces a description, not a certification: every control
// becomes an implemented-requirement, and nothing here asserts satisfaction.
package ssp

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/oscalmeta"
)

// Document is the top-level OSCAL SSP envelope.
type Document struct {
	SystemSecurityPlan SSP `json:"system-security-plan"`
}

// SSP narrows the OSCAL model to the fields a generated plan needs. OSCAL
// requires all six sections, including system-characteristics.
type SSP struct {
	UUID                  string                `json:"uuid"`
	Metadata              Metadata              `json:"metadata"`
	ImportProfile         ImportProfile         `json:"import-profile"`
	SystemCharacteristics SystemCharacteristics `json:"system-characteristics"`
	SystemImplementation  SystemImplementation  `json:"system-implementation"`
	ControlImplementation ControlImplementation `json:"control-implementation"`
}

// SystemCharacteristics is the required system description. Everything here is
// derived from the plan's own identity; the toolchain knows the system id, not
// its sensitivity, impact levels or information taxonomy, so those are left for
// a human to record rather than guessed.
type SystemCharacteristics struct {
	SystemIDs             []SystemID            `json:"system-ids"`
	SystemName            string                `json:"system-name"`
	Description           string                `json:"description"`
	SystemInformation     SystemInformation     `json:"system-information"`
	Status                ComponentStatus       `json:"status"`
	AuthorizationBoundary AuthorizationBoundary `json:"authorization-boundary"`
}

// SystemID is one identifier for the system.
type SystemID struct {
	ID string `json:"id"`
}

// SystemInformation carries the information types the system handles.
type SystemInformation struct {
	InformationTypes []InformationType `json:"information-types"`
}

// InformationType is one information type. OSCAL requires at least one, and
// requires only a title and description on it. This toolchain does not collect
// an information taxonomy, so the emitted type says so explicitly (and carries a
// machine-readable prop) instead of inventing categories or impact levels.
type InformationType struct {
	UUID        string       `json:"uuid"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Props       []oscal.Prop `json:"props,omitempty"`
}

// AuthorizationBoundary is the required prose boundary of the system.
type AuthorizationBoundary struct {
	Description string `json:"description"`
}

// Metadata is the SSP title/version block.
type Metadata struct {
	Title        string `json:"title"`
	LastModified string `json:"last-modified"`
	Version      string `json:"version"`
	OscalVersion string `json:"oscal-version"`
}

// ImportProfile points at the resolved baseline this plan responds to.
type ImportProfile struct {
	Href string `json:"href"`
}

// SystemImplementation describes the boundary. OSCAL defines no uuid and no
// description here: the plan's own prose belongs in remarks, and at least one
// component is required.
type SystemImplementation struct {
	Remarks    string      `json:"remarks,omitempty"`
	Components []Component `json:"components"`
}

// ComponentStatus is the implementation state OSCAL requires on every
// component. "planned" is the honest value for a generated plan: it describes
// what belongs in the boundary, and never asserts the component is running.
type ComponentStatus struct {
	State string `json:"state"`
}

// Component is a named IT asset in the system, so auditor findings can bind
// to a stable, nameable component rather than the plan as a whole. Props
// carry raw IaC provenance (e.g. a terraform-address) as OSCAL props, the
// sanctioned extension surface; omitempty keeps output unchanged when none.
type Component struct {
	UUID        string          `json:"uuid"`
	Type        string          `json:"type"`
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Status      ComponentStatus `json:"status"`
	Props       []oscal.Prop    `json:"props,omitempty"`
}

// ControlImplementation lists the in-scope controls and their statements.
type ControlImplementation struct {
	Description             string                   `json:"description"`
	ImplementedRequirements []ImplementedRequirement `json:"implemented-requirements"`
}

// ImplementedRequirement ties a control ID to a response. OSCAL defines no
// description here — the control's own text belongs in remarks, and the
// response itself in by-components, which the model requires at least one of.
type ImplementedRequirement struct {
	UUID         string        `json:"uuid"`
	ControlID    string        `json:"control-id"`
	Remarks      string        `json:"remarks,omitempty"`
	Props        []oscal.Prop  `json:"props,omitempty"`
	ByComponents []ByComponent `json:"by-components"`
}

// ByComponent records which component the requirement is implemented by. This
// plan binds every requirement to the system itself: the toolchain knows the
// control list, not which asset carries which control, and guessing would be an
// unsupported claim. Per-asset binding is a deliberate next step.
type ByComponent struct {
	ComponentUUID        string               `json:"component-uuid"`
	UUID                 string               `json:"uuid"`
	Description          string               `json:"description"`
	ImplementationStatus ImplementationStatus `json:"implementation-status"`
}

// ImplementationStatus is the model's per-component status block.
type ImplementationStatus struct {
	State string `json:"state"`
}

// Options are the caller-supplied identity fields for the plan.
type Options struct {
	SystemID string
	// LastModified is the metadata.last-modified stamp. Empty means the
	// deterministic sentinel; the CLI resolves the real value.
	LastModified string
	Title        string
	Version      string
	Profile      string
	Description  string
	Components   []Component
}

// Build renders an OSCAL System Security Plan for the given controls. It is
// deterministic: identical inputs always produce identical bytes, so the
// output is safe to checksum and to diff across runs.
func Build(controls []oscal.Control, o Options) ([]byte, error) {
	if o.SystemID == "" {
		return nil, fmt.Errorf("ssp: SystemID (system-id) is required")
	}
	if o.Profile == "" {
		// OSCAL requires import-profile.href: a plan with no baseline import is
		// not a plan. Refusing is honest; guessing a baseline is not.
		return nil, fmt.Errorf("ssp: import-profile href is required (pass --profile, e.g. #ISM_PROTECTED)")
	}
	title := o.Title
	if title == "" {
		title = o.SystemID
	}
	version := o.Version
	if version == "" {
		version = "1.0"
	}
	desc := o.Description
	if desc == "" {
		desc = fmt.Sprintf("System security plan for %s.", o.SystemID)
	}

	sorted := make([]oscal.Control, len(controls))
	copy(sorted, controls)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].ID < sorted[j].ID })

	reqs := make([]ImplementedRequirement, 0, len(sorted))
	for _, c := range sorted {
		props := make([]oscal.Prop, len(c.Props))
		copy(props, c.Props)
		reqs = append(reqs, ImplementedRequirement{
			UUID:      uuidFrom("implemented-requirement", o.SystemID, c.ID),
			ControlID: c.ID,
			Remarks:   c.Title,
			Props:     props,
			ByComponents: []ByComponent{{
				ComponentUUID: uuidFrom("component", "this-system", o.SystemID),
				UUID:          uuidFrom("by-component", o.SystemID, c.ID),
				// Required by the model. It states what this document does, not
				// what the system does: the toolchain has no implementation prose.
				Description:          "Recorded against the system; this plan does not characterise how the control is implemented.",
				ImplementationStatus: ImplementationStatus{State: "planned"},
			}},
		})
	}

	// The system is always a component: OSCAL requires at least one, and every
	// implemented-requirement has to name the component that implements it. The
	// toolchain knows the control list, not which asset carries which control, so
	// the honest binding is the system itself.
	systemComponent := Component{
		UUID:        uuidFrom("component", "this-system", o.SystemID),
		Type:        "this-system",
		Title:       o.SystemID,
		Description: desc,
		Status:      ComponentStatus{State: "under-development"},
	}
	comps := []Component{systemComponent}
	for _, c := range o.Components {
		if c.UUID == systemComponent.UUID {
			continue
		}
		comps = append(comps, c)
	}
	for i := range comps {
		if comps[i].Type == "" {
			comps[i].Type = "service"
		}
		if comps[i].Title == "" {
			comps[i].Title = comps[i].UUID
		}
		if comps[i].Description == "" {
			comps[i].Description = fmt.Sprintf("%s component.", comps[i].Title)
		}
		if comps[i].Status.State == "" {
			comps[i].Status = ComponentStatus{State: "under-development"}
		}
	}

	doc := Document{
		SystemSecurityPlan: SSP{
			UUID: uuidFrom(o.SystemID, o.Profile, version),
			Metadata: Metadata{
				Title:        title,
				LastModified: oscalmeta.StampOrSentinel(o.LastModified),
				Version:      version,
				OscalVersion: oscalmeta.OscalVersion,
			},
			ImportProfile: ImportProfile{Href: o.Profile},
			SystemCharacteristics: SystemCharacteristics{
				SystemIDs:   []SystemID{{ID: o.SystemID}},
				SystemName:  title,
				Description: desc,
				SystemInformation: SystemInformation{
					InformationTypes: []InformationType{{
						UUID:        uuidFrom("information-type", o.SystemID),
						Title:       fmt.Sprintf("%s information", o.SystemID),
						Description: fmt.Sprintf("Information processed by %s. This toolchain does not characterise information types; record them here.", o.SystemID),
					}},
				},
				Status:                ComponentStatus{State: "under-development"},
				AuthorizationBoundary: AuthorizationBoundary{Description: fmt.Sprintf("System boundary for %s; components are listed under system-implementation.", o.SystemID)},
			},
			SystemImplementation: SystemImplementation{
				Remarks:    desc,
				Components: comps,
			},
			ControlImplementation: ControlImplementation{
				Description:             fmt.Sprintf("Implemented control requirements for %s.", o.SystemID),
				ImplementedRequirements: reqs,
			},
		},
	}
	return json.MarshalIndent(doc, "", "  ")
}

// uuidFrom derives a stable, deterministic v4-format UUID from its parts, so
// identical plans get identical identifiers across runs.
func uuidFrom(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "|")))
	b := sum[:16]
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // RFC 4122 variant
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// Text renders a readable markdown summary of a generated plan JSON document.
func Text(data []byte) (string, error) {
	var d Document
	if err := json.Unmarshal(data, &d); err != nil {
		return "", err
	}
	s := d.SystemSecurityPlan
	var b strings.Builder
	fmt.Fprintf(&b, "# System security plan: %s\n\n", s.Metadata.Title)
	fmt.Fprintf(&b, "Version: %s  \n", s.Metadata.Version)
	fmt.Fprintf(&b, "Import profile: %s  \n", s.ImportProfile.Href)
	fmt.Fprintf(&b, "System: %s\n\n", s.SystemImplementation.Remarks)
	b.WriteString("| Control | Requirement |\n|---|---|\n")
	for _, r := range s.ControlImplementation.ImplementedRequirements {
		fmt.Fprintf(&b, "| %s | %s |\n", r.ControlID, r.Remarks)
	}
	return b.String(), nil
}

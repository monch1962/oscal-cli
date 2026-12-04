// Package ssp emits an OSCAL System Security Plan from a control inventory,
// closing the catalog -> profile -> SSP spine that oscal-cli documents. It
// deliberately produces a description, not a certification: every control
// becomes an implemented-requirement, and nothing here asserts satisfaction.
package ssp

import (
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
	Status                Status                `json:"status"`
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

// Metadata is the shared OSCAL metadata block (see oscalmeta.Metadata).
type Metadata = oscalmeta.Metadata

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

// Status is the {state} block OSCAL uses on a system and on a component. The
// allowed values differ slightly between the two (a system may also be
// "under-major-modification"), so emitters use the constants below rather than
// spelling a state inline. Under-development is the honest default for a
// generated plan: it describes intent, not a running system.
type Status struct {
	State string `json:"state"`
}

// StateUnderDevelopment is the state every generated status carries.
const StateUnderDevelopment = "under-development"

// Component is a named IT asset in the system, so auditor findings can bind
// to a stable, nameable component rather than the plan as a whole. Props
// carry raw IaC provenance (e.g. a terraform-address) as OSCAL props, the
// sanctioned extension surface; omitempty keeps output unchanged when none.
type Component struct {
	UUID        string       `json:"uuid"`
	Type        string       `json:"type"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	Status      Status       `json:"status"`
	Props       []oscal.Prop `json:"props,omitempty"`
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

// Binding names a provider component that implements a control, with the
// capability the provider records it under.
type Binding struct {
	ComponentUUID  string
	ComponentTitle string
	Capability     string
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
	Props                []oscal.Prop         `json:"props,omitempty"`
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
	// BaselineVersion is the ISM mirror tag this plan was built against. Empty
	// means the plan records none, and nothing can later detect staleness.
	BaselineVersion string
	// Coverage maps a control id to the provider components whose
	// component-definitions record implementing it. A covered control binds to
	// those components; an uncovered one keeps binding to the system itself.
	Coverage map[string][]Binding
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
		// A control a supplied component-definition records is implemented by
		// that component; the plan must not claim the system does everything
		// itself. Everything else keeps the honest self-binding.
		var byComponents []ByComponent
		if bindings := o.Coverage[c.ID]; len(bindings) > 0 {
			sortedBindings := append([]Binding(nil), bindings...)
			sort.Slice(sortedBindings, func(i, j int) bool {
				return sortedBindings[i].ComponentUUID < sortedBindings[j].ComponentUUID
			})
			for _, b := range sortedBindings {
				// The component-definition records the control as supported; this
				// plan records that claim and does not verify it, so the state is
				// the same non-assertive one every requirement carries.
				desc := "Supported by " + b.ComponentTitle
				if b.Capability != "" {
					desc += " (" + b.Capability + ")"
				}
				desc += " per its component-definition, which lists " + c.ID + "; this plan records the catalogue's claim and does not verify implementation."
				byComponents = append(byComponents, ByComponent{
					ComponentUUID:        b.ComponentUUID,
					UUID:                 oscal.DeriveUUID("by-component", o.SystemID, c.ID, b.ComponentUUID),
					Description:          desc,
					ImplementationStatus: ImplementationStatus{State: "planned"},
					// Namespaced: an un-namespaced prop name is constrained by the
					// model, as the finding props taught us.
					Props: []oscal.Prop{{Name: "au:inheritance", Value: "inherited"}},
				})
			}
		} else {
			byComponents = []ByComponent{{
				ComponentUUID: oscal.DeriveUUID("component", "this-system", o.SystemID),
				UUID:          oscal.DeriveUUID("by-component", o.SystemID, c.ID),
				// Required by the model. It states what this document does, not
				// what the system does: the toolchain has no implementation prose.
				Description:          "Recorded against the system; this plan does not characterise how the control is implemented.",
				ImplementationStatus: ImplementationStatus{State: "planned"},
			}}
		}
		reqs = append(reqs, ImplementedRequirement{
			UUID:         oscal.DeriveUUID("implemented-requirement", o.SystemID, c.ID),
			ControlID:    c.ID,
			Remarks:      c.Title,
			Props:        props,
			ByComponents: byComponents,
		})
	}

	// The system is always a component: OSCAL requires at least one, and every
	// implemented-requirement has to name the component that implements it. The
	// toolchain knows the control list, not which asset carries which control, so
	// the honest binding is the system itself.
	systemComponent := Component{
		UUID:        oscal.DeriveUUID("component", "this-system", o.SystemID),
		Type:        "this-system",
		Title:       o.SystemID,
		Description: desc,
		Status:      Status{State: StateUnderDevelopment},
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
			comps[i].Status = Status{State: StateUnderDevelopment}
		}
	}

	md := oscalmeta.NewMetadata(title, version, o.LastModified)
	if o.BaselineVersion != "" {
		// Namespaced, so a consumer can tell our stamp from someone else's prop
		// with the same local name.
		md.Props = append(md.Props, oscal.Prop{
			Name:  "au:baseline-version",
			Value: o.BaselineVersion,
		})
	}

	doc := Document{
		SystemSecurityPlan: SSP{
			UUID:          oscal.DeriveUUID(o.SystemID, o.Profile, version),
			Metadata:      md,
			ImportProfile: ImportProfile{Href: o.Profile},
			SystemCharacteristics: SystemCharacteristics{
				SystemIDs:   []SystemID{{ID: o.SystemID}},
				SystemName:  title,
				Description: desc,
				SystemInformation: SystemInformation{
					InformationTypes: []InformationType{{
						UUID:        oscal.DeriveUUID("information-type", o.SystemID),
						Title:       fmt.Sprintf("%s information", o.SystemID),
						Description: fmt.Sprintf("Information processed by %s. This toolchain does not characterise information types; record them here.", o.SystemID),
					}},
				},
				Status:                Status{State: StateUnderDevelopment},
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

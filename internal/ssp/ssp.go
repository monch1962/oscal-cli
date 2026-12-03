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

// SSP narrows the OSCAL model to the fields a generated plan needs.
type SSP struct {
	UUID                  string                `json:"uuid"`
	Metadata              Metadata              `json:"metadata"`
	ImportProfile         ImportProfile         `json:"import-profile"`
	SystemImplementation  SystemImplementation  `json:"system-implementation"`
	ControlImplementation ControlImplementation `json:"control-implementation"`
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

// SystemImplementation names the system being described.
type SystemImplementation struct {
	UUID        string      `json:"uuid"`
	Description string      `json:"description"`
	Components  []Component `json:"system-components,omitempty"`
}

// Component is a named IT asset in the system, so auditor findings can bind
// to a stable, nameable component rather than the plan as a whole. Props
// carry raw IaC provenance (e.g. a terraform-address) as OSCAL props, the
// sanctioned extension surface; omitempty keeps output unchanged when none.
type Component struct {
	UUID  string       `json:"uuid"`
	Name  string       `json:"name"`
	Props []oscal.Prop `json:"props,omitempty"`
}

// ControlImplementation lists the in-scope controls and their statements.
type ControlImplementation struct {
	Description             string                   `json:"description"`
	ImplementedRequirements []ImplementedRequirement `json:"implemented-requirements"`
}

// ImplementedRequirement ties a control ID to a plain-English response.
type ImplementedRequirement struct {
	ControlID   string       `json:"control-id"`
	Description string       `json:"description"`
	Props       []oscal.Prop `json:"props"`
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
			ControlID:   c.ID,
			Description: c.Title,
			Props:       props,
		})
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
			SystemImplementation: SystemImplementation{
				UUID:        uuidFrom("impl", o.SystemID),
				Description: desc,
				Components:  o.Components,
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
	fmt.Fprintf(&b, "System: %s\n\n", s.SystemImplementation.Description)
	b.WriteString("| Control | Requirement |\n|---|---|\n")
	for _, r := range s.ControlImplementation.ImplementedRequirements {
		fmt.Fprintf(&b, "| %s | %s |\n", r.ControlID, r.Description)
	}
	return b.String(), nil
}

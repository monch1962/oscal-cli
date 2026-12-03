// Package ar emits an OSCAL Assessment Results document from an auditor's
// evidence workbook. It records what the assessor recorded; it never asserts a
// control is implemented.
package ar

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/monch1962/oscal-cli/internal/oscalmeta"
	"strings"
)

// Options are the caller-supplied identity fields for the assessment results
// document.
type Options struct {
	SystemUUID string
	// LastModified is the metadata.last-modified stamp. Empty means the
	// deterministic sentinel; the CLI resolves the real value.
	LastModified string
	ControlUUIDs map[string]string // control id -> catalog control uuid
	Title        string
	Version      string
	Findings     []Finding
}

// Finding captures what the assessor recorded about one control.
type Finding struct {
	UUID            string `json:"uuid,omitempty"`
	ControlID       string `json:"control-id"`
	ComponentID     string `json:"component-id,omitempty"` // "" = the system itself
	Implementation  string `json:"implementation,omitempty"`
	Evidence        string `json:"evidence,omitempty"`
	AssessorStatus  string `json:"assessor-status,omitempty"`
	AssessorFinding string `json:"assessor-finding,omitempty"`
}

// Document is the top-level OSCAL assessment-results envelope.
type Document struct {
	AssessmentResults AssessmentResults `json:"assessment-results"`
}

// honestyNote restates the boundary so the record can never be read as a
// certification: it is the assessor's recorded view, not an implementation
// claim. It travels inside the emitted document, not just in comments.
const honestyNote = "Records the assessor's recorded view of each control; it does not assert implementation or certification."

// AssessmentResults narrows the OSCAL model to the fields a generated report
// needs. Note carries the honesty statement so the document is self-describing.
type AssessmentResults struct {
	UUID     string   `json:"uuid"`
	Metadata Metadata `json:"metadata"`
	Note     string   `json:"note,omitempty"`
	Results  []Result `json:"results"`
}

// Metadata is the assessment-results title/version block.
type Metadata struct {
	Title        string `json:"title"`
	LastModified string `json:"last-modified"`
	Version      string `json:"version"`
	OscalVersion string `json:"oscal-version"`
}

// Result groups the findings recorded for one assessment.
type Result struct {
	UUID     string    `json:"uuid"`
	Title    string    `json:"title"`
	Findings []Finding `json:"findings"`
}

// Assemble renders an OSCAL Assessment Results document. It is deterministic:
// identical inputs always produce identical bytes.
func Assemble(o Options) ([]byte, error) {
	title := o.Title
	if title == "" {
		title = "Assessment results"
	}
	version := o.Version
	if version == "" {
		version = "1"
	}

	findings := make([]Finding, len(o.Findings))
	copy(findings, o.Findings)
	for i := range findings {
		f := &findings[i]
		if _, ok := o.ControlUUIDs[f.ControlID]; !ok {
			return nil, fmt.Errorf("ar: finding references unknown control %q", f.ControlID)
		}
		f.UUID = FindingUUID(o.SystemUUID, f.ControlID, f.ComponentID)
	}

	doc := Document{
		AssessmentResults: AssessmentResults{
			UUID: uuidFrom("AR", o.SystemUUID, title, version),
			Metadata: Metadata{
				Title:        title,
				LastModified: oscalmeta.StampOrSentinel(o.LastModified),
				Version:      version,
				OscalVersion: oscalmeta.OscalVersion,
			},
			Note: honestyNote,
			Results: []Result{
				{
					UUID:     uuidFrom("AR", "result", o.SystemUUID),
					Title:    title,
					Findings: findings,
				},
			},
		},
	}
	return json.MarshalIndent(doc, "", "  ")
}

// uuidFrom derives a stable, deterministic v4-format UUID from its parts, so
// identical inputs get identical identifiers across runs.
func uuidFrom(parts ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(parts, "|")))
	b := sum[:16]
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // RFC 4122 variant
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// FindingUUID derives a stable, deterministic v4-format UUID for a finding.
// Its identity is 'AR|system|control', or 'AR|system|control|component' when a
// component is named; the 'AR|' prefix keeps it from ever colliding with an SSP
// uuid.
func FindingUUID(system, control, component string) string {
	parts := []string{"AR", system, control}
	if component != "" {
		parts = append(parts, component)
	}
	return uuidFrom(parts...)
}

// Package ar emits an OSCAL Assessment Results document from an auditor's
// evidence workbook. It records what the assessor recorded; it never asserts a
// control is implemented.
package ar

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/oscalmeta"
)

// Options are the caller-supplied identity fields for the assessment results
// document.
type Options struct {
	SystemUUID string
	// LastModified is the metadata.last-modified stamp. Empty means the
	// deterministic sentinel; the CLI resolves the real value.
	LastModified string
	// Start is the result's start stamp. Empty falls back to LastModified: the
	// toolchain does not record when an assessment began, so the document stamp
	// is the honest proxy.
	Start string
	// ImportAP is the URI of the assessment plan the results respond to. OSCAL
	// requires one; the toolchain does not author assessment plans, so the CLI
	// points it at the assessment instrument the findings were recorded from.
	ImportAP     string
	ControlUUIDs map[string]string // control id -> catalog control uuid
	// ControlIDs is the assessment scope, used for reviewed-controls. Empty
	// falls back to the keys of ControlUUIDs.
	ControlIDs []string
	// Inputs are the documents this assessment was recorded from, by digest.
	// Paths are deliberately absent: an AR travels, and a path only describes one
	// machine.
	Inputs []InputDigest
	// EvidenceHashes maps an assessor's evidence text to the digest of an
	// artefact the caller supplied. Absent entries stay unverified references:
	// the toolchain will not invent a hash for a string.
	EvidenceHashes map[string]EvidenceHash
	Title          string
	Version        string
	Findings       []Finding
}

// Finding captures what the assessor recorded about one control.
type Finding struct {
	UUID            string `json:"-"`
	ControlID       string `json:"-"`
	ComponentID     string `json:"-"`
	Implementation  string `json:"-"`
	Evidence        string `json:"-"`
	AssessorStatus  string `json:"-"`
	AssessorFinding string `json:"-"`

	// Self-assessment fields: the AESCSF vocabulary for a practice the
	// organisation scored itself (as opposed to the auditor-path fields above).
	// Empty SelfStatus means this is the auditor path and none of the aescsf
	// props are emitted. SelfStatus ∈ {attained, partial,
	// not-attained}; SelfMil ∈ {mil-1, mil-2, mil-3}; SelfConfidence ∈
	// {low, medium, high}. SelfReviewerOverride is an optional independent
	// reviewer's status superseding the self score. PriorityPractice marks the
	// ACSC's sequenced-first practices.
	SelfStatus           string `json:"-"`
	SelfMil              string `json:"-"`
	SelfDomain           string `json:"-"`
	SelfConfidence       string `json:"-"`
	SelfReviewerOverride string `json:"-"`
	PriorityPractice     bool   `json:"-"`

	// Remediation and risk, optional in the workbook. Emitted as props on the
	// finding so the assessment-results document is the client's register:
	// whoever opens it can see who owns the fix, by when, and how bad it is.
	Owner      string `json:"-"`
	Due        string `json:"-"`
	Severity   string `json:"-"`
	Likelihood string `json:"-"`
	Impact     string `json:"-"`
}

// Document is the top-level OSCAL assessment-results envelope.
type Document struct {
	AssessmentResults AssessmentResults `json:"assessment-results"`
}

// InputDigest is one input document and its sha256, recorded so a reader can
// tell exactly what the assessment was computed from.
type InputDigest struct {
	Label  string // e.g. "workbook", "catalogue", "plan"
	SHA256 string
}

// EvidenceHash is proof the caller holds the artefact an evidence string names.
type EvidenceHash struct {
	SHA256     string
	RecordedAt string // RFC 3339; the artefact's own date, not the run's
}

// BackMatter carries the evidence the findings reference. The assessor recorded
// an evidence string, not an artefact, so a resource is a *reference* unless the
// caller supplied bytes to hash.
type BackMatter struct {
	Resources []EvidenceResource `json:"resources"`
}

// EvidenceResource is one distinct piece of evidence, with an identity a finding
// can point at and, when available, the digest of the artefact it refers to.
type EvidenceResource struct {
	UUID  string       `json:"uuid"`
	Title string       `json:"title"`
	Props []oscal.Prop `json:"props,omitempty"`
}

// Link is an OSCAL link; an internal reference is "#<uuid>".
type Link struct {
	Href string `json:"href"`
	Rel  string `json:"rel,omitempty"`
}

// DefaultImportAP is the assessment-plan reference used when the caller has
// none: a stable URN, because inventing a resolvable href would be worse.
const DefaultImportAP = "urn:oscal-cli:assessment-instrument"

// honestyNote restates the boundary so the record can never be read as a
// certification: it is the assessor's recorded view, not an implementation
// claim. It travels inside the emitted document, not just in comments.
const honestyNote = "Records the assessor's recorded view of each control; it does not assert implementation or certification."

// AssessmentResults narrows the OSCAL model to the fields a generated report
// needs. The honesty note lives in remarks — the model has no `note` field.
type AssessmentResults struct {
	UUID       string      `json:"uuid"`
	Metadata   Metadata    `json:"metadata"`
	ImportAP   ImportAP    `json:"import-ap"`
	Results    []Result    `json:"results"`
	Remarks    string      `json:"remarks,omitempty"`
	BackMatter *BackMatter `json:"back-matter,omitempty"`
}

// ImportAP references the assessment plan the results respond to.
type ImportAP struct {
	Href    string `json:"href"`
	Remarks string `json:"remarks,omitempty"`
}

// Metadata is the shared OSCAL metadata block (see oscalmeta.Metadata).
type Metadata = oscalmeta.Metadata

// Result groups the findings recorded for one assessment.
type Result struct {
	UUID             string            `json:"uuid"`
	Title            string            `json:"title"`
	Description      string            `json:"description"`
	Start            string            `json:"start"`
	ReviewedControls ReviewedControls  `json:"reviewed-controls"`
	Findings         []DocumentFinding `json:"findings,omitempty"`
	Remarks          string            `json:"remarks,omitempty"`
}

// ReviewedControls records what the assessment looked at.
type ReviewedControls struct {
	ControlSelections []ControlSelection `json:"control-selections"`
}

// ControlSelection names a set of controls in scope.
type ControlSelection struct {
	Description     string              `json:"description,omitempty"`
	IncludeControls []SelectControlByID `json:"include-controls"`
}

// SelectControlByID is one control in a selection.
type SelectControlByID struct {
	ControlID string `json:"control-id"`
}

// DocumentFinding is one finding as OSCAL defines it: a determination about a target,
// with the assessor's raw prose preserved as props.
type DocumentFinding struct {
	UUID        string        `json:"uuid"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Props       []oscal.Prop  `json:"props,omitempty"`
	Links       []Link        `json:"links,omitempty"`
	Target      FindingTarget `json:"target"`
}

// FindingTarget names what was assessed and the objective status recorded.
type FindingTarget struct {
	Type     string          `json:"type"`
	TargetID string          `json:"target-id"`
	Status   ObjectiveStatus `json:"status"`
}

// ObjectiveStatus is the satisfied / not-satisfied determination. OSCAL allows
// only those two states, so a partially-satisfied control is recorded as
// not-satisfied with the assessor's own words in remarks, and a control the
// assessor did not assess produces no finding at all (it stays visible in
// reviewed-controls and in the result remarks).
type ObjectiveStatus struct {
	State   string `json:"state"`
	Remarks string `json:"remarks,omitempty"`
}

// Assemble renders an OSCAL Assessment Results document. It is deterministic:
// identical inputs always produce identical bytes.
// UUID is the identity Assemble gives the assessment-results document for these
// options. A caller that needs to refer to the document (the plan of action
// does) uses this rather than re-implementing the title/version defaults.
func UUID(o Options) string {
	title, version := o.Title, o.Version
	if title == "" {
		title = "Assessment results"
	}
	if version == "" {
		version = "1"
	}
	return oscal.DeriveUUID("AR", o.SystemUUID, title, version)
}

func Assemble(o Options) ([]byte, error) {
	title := o.Title
	if title == "" {
		title = "Assessment results"
	}
	version := o.Version
	if version == "" {
		version = "1"
	}
	importAP := o.ImportAP
	if importAP == "" {
		// OSCAL requires an assessment-plan reference and this toolchain does
		// not author assessment plans. A stable URN identifies the instrument
		// class without pretending to point at a document, and without making
		// the output depend on which transport the workbook arrived over.
		importAP = DefaultImportAP
	}

	stamp := oscalmeta.StampOrSentinel(o.LastModified)
	start := o.Start
	if start == "" {
		start = stamp
	}

	// One resource per distinct evidence string, sorted so the document is
	// deterministic. A resource is a reference unless the caller supplied a
	// digest; the status prop says which.
	evidenceUUID := map[string]string{}
	var evidenceKeys []string
	for _, f := range o.Findings {
		if f.Evidence == "" {
			continue
		}
		if _, seen := evidenceUUID[f.Evidence]; !seen {
			evidenceUUID[f.Evidence] = oscal.DeriveUUID("evidence", o.SystemUUID, f.Evidence)
			evidenceKeys = append(evidenceKeys, f.Evidence)
		}
	}
	sort.Strings(evidenceKeys)
	resources := make([]EvidenceResource, 0, len(evidenceKeys))
	for _, text := range evidenceKeys {
		props := []oscal.Prop{}
		if h, ok := o.EvidenceHashes[text]; ok && h.SHA256 != "" {
			props = append(props,
				oscal.Prop{Name: "au:evidence-status", Value: "verified-artefact"},
				oscal.Prop{Name: "au:sha256", Value: h.SHA256},
			)
			if h.RecordedAt != "" {
				props = append(props, oscal.Prop{Name: "au:recorded-at", Value: h.RecordedAt})
			}
		} else {
			props = append(props, oscal.Prop{Name: "au:evidence-status", Value: "assessor-recorded"})
		}
		resources = append(resources, EvidenceResource{
			UUID:  evidenceUUID[text],
			Title: text,
			Props: props,
		})
	}

	findings := make([]DocumentFinding, 0, len(o.Findings))
	notAssessed := 0
	for _, f := range o.Findings {
		if _, ok := o.ControlUUIDs[f.ControlID]; !ok {
			return nil, fmt.Errorf("ar: finding references unknown control %q", f.ControlID)
		}
		state, note, ok := objectiveState(f.AssessorStatus)
		if f.SelfStatus != "" {
			// Self-assessment path: every in-scope practice is a determination
			// (attained/partial/not-attained all map onto OSCAL states), so there
			// is no "not assessed" skip here.
			state, note = selfState(f.SelfStatus)
			ok = true
		}
		if !ok {
			// No determination was recorded: OSCAL has no "not assessed" state,
			// so the control is counted and disclosed rather than turned into a
			// finding the assessor never made.
			notAssessed++
			continue
		}
		props := []oscal.Prop{}
		// Namespaced: a finding's props are constrained to 'marking' unless they
		// carry a namespace, and these are ours.
		for _, p := range []struct{ name, value string }{
			{"au:implementation", f.Implementation},
			{"au:evidence", f.Evidence},
			{"au:assessor-status", f.AssessorStatus},
			{"au:assessor-finding", f.AssessorFinding},
			{"au:owner", f.Owner},
			{"au:due", f.Due},
			{"au:severity", f.Severity},
			{"au:likelihood", f.Likelihood},
			{"au:impact", f.Impact},
		} {
			if p.value != "" {
				props = append(props, oscal.Prop{Name: p.name, Value: p.value})
			}
		}
		// Self-assessment vocabulary. If an independent reviewer superseded a
		// self score, the recorded state and the reviewer prop both reflect that,
		// so the claim and the override travel together.
		if f.SelfStatus != "" {
			recorded := f.SelfStatus
			if f.SelfReviewerOverride != "" {
				state, note = selfState(f.SelfReviewerOverride)
				recorded = f.SelfReviewerOverride
			}
			for _, p := range []struct{ name, value string }{
				{"aescsf:status", recorded},
				{"aescsf:mil", f.SelfMil},
				{"aescsf:domain", f.SelfDomain},
				{"aescsf:evidence-confidence", f.SelfConfidence},
				{"aescsf:reviewer-override", f.SelfReviewerOverride},
			} {
				if p.value != "" {
					props = append(props, oscal.Prop{Name: p.name, Value: p.value})
				}
			}
			if f.PriorityPractice {
				props = append(props, oscal.Prop{Name: "aescsf:priority-practice", Value: "true"})
			}
		}
		var links []Link
		if f.Evidence != "" {
			links = []Link{{Href: "#" + evidenceUUID[f.Evidence], Rel: "evidence"}}
		}
		findings = append(findings, DocumentFinding{
			UUID:        FindingUUID(o.SystemUUID, f.ControlID, f.ComponentID),
			Title:       fmt.Sprintf("Finding for %s", f.ControlID),
			Description: findingDescription(f),
			Props:       props,
			Links:       links,
			Target: FindingTarget{
				Type:     "objective-id",
				TargetID: f.ControlID,
				Status:   ObjectiveStatus{State: state, Remarks: note},
			},
		})
	}

	scope := append([]string(nil), o.ControlIDs...)
	if len(scope) == 0 {
		for id := range o.ControlUUIDs {
			scope = append(scope, id)
		}
	}
	sort.Strings(scope)
	includes := make([]SelectControlByID, 0, len(scope))
	for _, id := range scope {
		includes = append(includes, SelectControlByID{ControlID: id})
	}

	remarks := honestyNote
	if notAssessed > 0 {
		remarks = fmt.Sprintf("%s %d control(s) in scope carried no assessor determination and therefore no finding.", honestyNote, notAssessed)
	}

	metadata := oscalmeta.NewMetadata(title, version, stamp)
	// The system as a key, not just as prose in the result description: a
	// portfolio view needs ten documents it can tell apart.
	if o.SystemUUID != "" {
		metadata.Props = append(metadata.Props, oscal.Prop{
			Name:  "au:system-id",
			Value: o.SystemUUID,
		})
	}
	for _, in := range o.Inputs {
		if in.Label == "" || in.SHA256 == "" {
			continue
		}
		metadata.Props = append(metadata.Props, oscal.Prop{
			Name:  "au:input-" + in.Label,
			Value: in.SHA256,
		})
	}

	doc := Document{
		AssessmentResults: AssessmentResults{
			BackMatter: &BackMatter{Resources: resources},
			UUID:       UUID(o),
			Metadata:   metadata,
			ImportAP: ImportAP{
				Href:    importAP,
				Remarks: "The assessment instrument the findings were recorded from; this toolchain does not author OSCAL assessment plans.",
			},
			Results: []Result{
				{
					UUID:             oscal.DeriveUUID("AR", "result", o.SystemUUID),
					Title:            title,
					Description:      fmt.Sprintf("Assessment results recorded for %s.", o.SystemUUID),
					Start:            start,
					ReviewedControls: ReviewedControls{ControlSelections: []ControlSelection{{Description: "Controls in scope for this assessment.", IncludeControls: includes}}},
					Findings:         findings,
					Remarks:          remarks,
				},
			},
		},
	}
	return json.MarshalIndent(doc, "", "  ")
}

// objectiveState maps the workbook's four-value vocabulary onto OSCAL's two
// objective states. The second return carries the assessor's own wording when
// the mapping loses nuance; ok is false when no determination was recorded.
func objectiveState(status string) (string, string, bool) {
	switch status {
	case "Satisfied":
		return "satisfied", "", true
	case "Not Satisfied":
		return "not-satisfied", "", true
	case "Partially Satisfied":
		return "not-satisfied", "Assessor recorded Partially Satisfied.", true
	default:
		return "", "", false
	}
}

// selfState maps the self-assessment vocabulary onto OSCAL's two objective
// states. Unlike objectiveState (auditor path) it always returns a determination:
// a partial or not-attained practice is still a finding, with a remark carrying
// the self-assessed word so the nuance is never lost. The caller uses
// f.SelfReviewerOverride as the recorded status when present.
func selfState(status string) (string, string) {
	switch status {
	case "attained":
		return "satisfied", ""
	case "partial":
		return "not-satisfied", "Self-assessed as partially attained."
	case "not-attained":
		return "not-satisfied", "Self-assessed as not attained."
	default:
		return "satisfied", "" // reachable only if CLI bounds the vocabulary
	}
}

// findingDescription is the finding's required prose: the assessor's own words
// when they wrote any, otherwise a statement of what they recorded.
func findingDescription(f Finding) string {
	switch {
	case f.AssessorFinding != "":
		return f.AssessorFinding
	case f.Implementation != "":
		return f.Implementation
	case f.Evidence != "":
		return f.Evidence
	default:
		return fmt.Sprintf("Assessor recorded %s.", f.AssessorStatus)
	}
}

// uuidFrom derives a stable, deterministic v4-format UUID from its parts, so
// identical inputs get identical identifiers across runs.

// FindingUUID derives a stable, deterministic v4-format UUID for a finding.
// Its identity is 'AR|system|control', or 'AR|system|control|component' when a
// component is named; the 'AR|' prefix keeps it from ever colliding with an SSP
// uuid.
func FindingUUID(system, control, component string) string {
	parts := []string{"AR", system, control}
	if component != "" {
		parts = append(parts, component)
	}
	return oscal.DeriveUUID(parts...)
}

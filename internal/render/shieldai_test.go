package render_test

import (
	"strings"
	"testing"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/render"
)

// TestShieldAISummaryRendersPillarsAndProse pins the rich human-readable
// summary of a framework catalog such as SHIELD-AI: controls grouped by their
// pillar prop (in document order, which is the framework's own order), each
// with its statement, objective, assessment questions, maturity rubrics and
// ISM anchor props. It is the "give me the framework, not a spreadsheet" view.
func TestShieldAISummaryRendersPillarsAndProse(t *testing.T) {
	controls := []oscal.Control{
		{
			ID:    "shield-ai-ms-01",
			Title: "Model Weight Protection",
			Props: []oscal.Prop{
				{Name: "pillar", Value: "MS"},
				{Name: "pillar-name", Value: "Model Security"},
				{Name: "ism", Value: "ism-principle-pro-08"},
				{Name: "ism", Value: "ism-1059"},
			},
			Parts: []oscal.Part{
				{Name: "statement", Prose: "Protect model weights from exfiltration."},
				{Name: "objective", Prose: "Weights remain confidential at rest and in use."},
				{Name: "assessment", Prose: "- Is training data protected?\n- Is inference protected?"},
				{Name: "maturity-L1", Prose: "Baseline controls in place."},
				{Name: "maturity-L4", Prose: "Continuous attestation."},
			},
		},
		{
			ID:    "shield-ai-grm-01",
			Title: "AI Governance Body",
			Props: []oscal.Prop{
				{Name: "pillar", Value: "GRM"},
				{Name: "pillar-name", Value: "Governance and Risk Management"},
			},
			Parts: []oscal.Part{
				{Name: "statement", Prose: "A named governance body oversees AI risk."},
			},
		},
	}
	md := render.ShieldAISummary(controls)

	for _, want := range []string{
		"## MS — Model Security",          // pillar group, document order first
		"### shield-ai-ms-01 — Model Weight Protection",
		"Protect model weights from exfiltration.",  // statement prose
		"Weights remain confidential",               // objective prose
		"Is training data protected?",               // assessment question
		"L1: Baseline controls in place.",           // maturity rubric
		"L4: Continuous attestation.",
		"ism-principle-pro-08", "ism-1059",          // ISM anchors
		"## GRM — Governance and Risk Management",   // second pillar
		"### shield-ai-grm-01 — AI Governance Body",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("summary missing %q\n%s", want, md)
		}
	}
	// The no-anchor control must be honestly marked, not silently omitted or
	// shown with an empty anchor list.
	if !strings.Contains(md, "no ISM anchors") {
		t.Errorf("no-anchor control lacks the honest marker:\n%s", md)
	}
}

// TestShieldAISummaryGroupsInDocumentOrder pins that pillar order follows the
// control list order (the framework's own), never an alphabetical sort — the
// alphabetical order of pillar codes (MS before IAM) is not the framework's.
func TestShieldAISummaryGroupsInDocumentOrder(t *testing.T) {
	controls := []oscal.Control{
		{ID: "shield-ai-iam-01", Title: "Identity", Props: []oscal.Prop{
			{Name: "pillar", Value: "IAM"}, {Name: "pillar-name", Value: "Identity and Access"},
		}},
		{ID: "shield-ai-ms-01", Title: "Model Security Control", Props: []oscal.Prop{
			{Name: "pillar", Value: "MS"}, {Name: "pillar-name", Value: "Model Security"},
		}},
	}
	md := render.ShieldAISummary(controls)
	iam := strings.Index(md, "## IAM — Identity and Access")
	ms := strings.Index(md, "## MS — Model Security")
	if iam == -1 || ms == -1 {
		t.Fatalf("both pillars must render:\n%s", md)
	}
	if iam > ms {
		t.Errorf("pillar order is not document order (IAM after MS); alphabetical sort leaked in:\n%s", md)
	}
}

// TestShieldAISummaryEmpty: an empty control set renders a useful message
// rather than an empty string that looks like a silent failure.
func TestShieldAISummaryEmpty(t *testing.T) {
	md := render.ShieldAISummary(nil)
	if strings.TrimSpace(md) == "" {
		t.Fatal("empty summary for no controls")
	}
	if !strings.Contains(strings.ToLower(md), "no controls") {
		t.Errorf("empty summary lacks the no-controls message:\n%s", md)
	}
}

// TestShieldAISummaryJSON: the machine-readable form carries pillar, control
// id/title and anchors, so the summary can feed a dashboard as well as a human.
func TestShieldAISummaryJSON(t *testing.T) {
	controls := []oscal.Control{
		{ID: "shield-ai-ds-01", Title: "Data Classification and Labelling", Props: []oscal.Prop{
			{Name: "pillar", Value: "DS"}, {Name: "pillar-name", Value: "Data Security"},
			{Name: "ism", Value: "ism-0009"},
		}},
	}
	data, err := render.ShieldAISummaryJSON(controls)
	if err != nil {
		t.Fatalf("json render: %v", err)
	}
	for _, want := range []string{`"pillar": "DS"`, `"pillar_name": "Data Security"`,
		`"id": "shield-ai-ds-01"`, `"ism": [`, `"ism-0009"`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("json summary missing %s\n%s", want, data)
		}
	}
}

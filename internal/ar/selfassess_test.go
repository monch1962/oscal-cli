package ar

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestSelfAssessmentFindingProps pins that a self-assessment finding carries the
// new aescsf vocabulary (status/mil/confidence/reviewer-override/priority) as
// props, and maps attained/partial/not-attained onto OSCAL's two objective states.
func TestSelfAssessmentFindingProps(t *testing.T) {
	out, err := Assemble(Options{
		SystemUUID: "meridian",
		Findings: []Finding{
			{
				ControlID:            "aescsf-risk-0f3a1b2c",
				SelfStatus:           "attained",
				SelfMil:              "mil-1",
				SelfConfidence:       "high",
				SelfReviewerOverride: "",
				PriorityPractice:     true,
			},
			{
				ControlID:            "aescsf-risk-4f6b2c7d",
				SelfStatus:           "partial",
				SelfMil:              "mil-2",
				SelfConfidence:       "medium",
				SelfReviewerOverride: "not-attained",
			},
		},
		ControlUUIDs: map[string]string{
			"aescsf-risk-0f3a1b2c": "2a3b4c5d-6e7f-4a8b-9c0d-1e2f3a4b5c6d",
			"aescsf-risk-4f6b2c7d": "3a4b5c6d-7e8f-4a9b-8c0d-1e2f3a4b5c6d",
		},
		ControlIDs: []string{"aescsf-risk-0f3a1b2c", "aescsf-risk-4f6b2c7d"},
	})
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}
	var doc Document
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	fs := doc.AssessmentResults.Results[0].Findings
	if len(fs) != 2 {
		t.Fatalf("want 2 findings, got %d", len(fs))
	}

	// First finding: attained -> satisfied, props present.
	f0 := fs[0]
	if f0.Target.Status.State != "satisfied" {
		t.Errorf("attained: want state=satisfied, got %q", f0.Target.Status.State)
	}
	got := map[string]string{}
	for _, p := range f0.Props {
		got[p.Name] = p.Value
	}
	for k, want := range map[string]string{
		"aescsf:status":              "attained",
		"aescsf:mil":                 "mil-1",
		"aescsf:evidence-confidence": "high",
		"aescsf:priority-practice":   "true",
	} {
		if got[k] != want {
			t.Errorf("finding 0: prop %s = %q, want %q", k, got[k], want)
		}
	}

	// Second finding: partial -> not-satisfied (with remark), reviewer override present.
	f1 := fs[1]
	if f1.Target.Status.State != "not-satisfied" {
		t.Errorf("partial: want state=not-satisfied, got %q", f1.Target.Status.State)
	}
	got1 := map[string]string{}
	for _, p := range f1.Props {
		got1[p.Name] = p.Value
	}
	if got1["aescsf:reviewer-override"] != "not-attained" {
		t.Errorf("finding 1: reviewer-override = %q, want not-attained", got1["aescsf:reviewer-override"])
	}
}

// TestSelfAssessmentStatusAlwaysProducesFinding pins that a self-assessment practice in
// scope always yields a finding (attained/partial/not-attained are all
// determinations), unlike the auditor path where a blank status is "not assessed".
func TestSelfAssessmentStatusAlwaysProducesFinding(t *testing.T) {
	out, err := Assemble(Options{
		SystemUUID: "meridian",
		Findings: []Finding{
			{ControlID: "aescsf-access-1a2b3c4d", SelfStatus: "not-attained"},
		},
		ControlUUIDs: map[string]string{"aescsf-access-1a2b3c4d": "6a7b8c9d-0e1f-4a2b-8c3d-4e5f6a7b8c9d"},
		ControlIDs:   []string{"aescsf-access-1a2b3c4d"},
	})
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}
	var doc Document
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	fs := doc.AssessmentResults.Results[0].Findings
	if len(fs) != 1 {
		t.Fatalf("want 1 finding for not-attained, got %d (self-assessment must always emit a finding)", len(fs))
	}
	if fs[0].Target.Status.State != "not-satisfied" {
		t.Errorf("not-attained: want state=not-satisfied, got %q", fs[0].Target.Status.State)
	}
}

// TestSelfAssessmentPropRoundTrip guards against the props being dropped: they
// must round-trip into the emitted JSON verbatim.
func TestSelfAssessmentPropRoundTrip(t *testing.T) {
	out, err := Assemble(Options{
		SystemUUID: "meridian",
		Findings: []Finding{
			{ControlID: "aescsf-risk-0f3a1b2c", SelfStatus: "attained", SelfMil: "mil-3", SelfConfidence: "low"},
		},
		ControlUUIDs: map[string]string{"aescsf-risk-0f3a1b2c": "2a3b4c5d-6e7f-4a8b-9c0d-1e2f3a4b5c6d"},
		ControlIDs:   []string{"aescsf-risk-0f3a1b2c"},
	})
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}
	if len(out) == 0 {
		t.Fatal("empty output")
	}
	for _, want := range []string{"mil-3", "low"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("output missing %q", want)
		}
	}
}

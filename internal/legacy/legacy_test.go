// Test-first for the oscal-cli legacy extraction normalizer: turn adapter
// output (PDF/Word/Excel/Confluence) into a uniform intermediate record with
// per-row confidence, split accepted vs review-queue by a threshold, and hand
// accepted rows to the ssp verb. This is the deterministic core of the
// auto-extraction plan; the format-specific adapters stay a per-client step.
package legacy

import (
	"strings"
	"testing"
)

func TestNormalizeAcceptHighConfidence(t *testing.T) {
	src := []RawRow{
		{Source: "excel:asset-register.xlsx", System: "core-banking", ControlID: "ism-1405",
			Status: "Implemented", Owner: "app-team", Classification: "PROTECTED", Confidence: 0.95},
	}
	out, err := Normalize(src, Options{Threshold: 0.8})
	if err != nil {
		t.Fatalf("Normalize error: %v", err)
	}
	if len(out.Accepted) != 1 {
		t.Fatalf("accepted len = %d, want 1", len(out.Accepted))
	}
	if out.Accepted[0].ControlID != "ism-1405" {
		t.Errorf("accepted control = %q, want ism-1405", out.Accepted[0].ControlID)
	}
	if len(out.ReviewQueue) != 0 {
		t.Errorf("review queue len = %d, want 0", len(out.ReviewQueue))
	}
}

func TestLowConfidenceGoesToReviewQueue(t *testing.T) {
	src := []RawRow{
		{Source: "pdf:posture-2025.pdf", System: "core-banking", ControlID: "ism-1405",
			Status: "Implemented", Owner: "app-team", Classification: "PROTECTED", Confidence: 0.55},
		{Source: "pdf:posture-2025.pdf", System: "payments", ControlID: "ism-1508",
			Status: "Pending", Owner: "", Classification: "", Confidence: 0.42},
	}
	out, err := Normalize(src, Options{Threshold: 0.8})
	if err != nil {
		t.Fatalf("Normalize error: %v", err)
	}
	if len(out.Accepted) != 0 {
		t.Errorf("accepted len = %d, want 0", len(out.Accepted))
	}
	if len(out.ReviewQueue) != 2 {
		t.Errorf("review queue len = %d, want 2", len(out.ReviewQueue))
	}
}

func TestMissingControlIDFails(t *testing.T) {
	src := []RawRow{
		{Source: "x", System: "core-banking", ControlID: "", Confidence: 0.9},
	}
	if _, err := Normalize(src, Options{Threshold: 0.8}); err == nil {
		t.Error("expected error for missing control-id")
	}
}

func TestThresholdZeroAcceptsEverything(t *testing.T) {
	// Threshold 0 is a legal value ("accept every row"), not a sentinel for
	// "use the default". The 0.8 default belongs to the CLI flag.
	src := []RawRow{
		{Source: "s", System: "core-banking", ControlID: "ism-0001", Confidence: 0.1},
		{Source: "s", System: "core-banking", ControlID: "ism-0002", Confidence: 0.9},
	}
	out, err := Normalize(src, Options{Threshold: 0})
	if err != nil {
		t.Fatalf("Normalize error: %v", err)
	}
	if len(out.Accepted) != 2 {
		t.Errorf("accepted = %d, want 2 (threshold 0 accepts every row, not the 0.8 default)", len(out.Accepted))
	}
	if len(out.ReviewQueue) != 0 {
		t.Errorf("review queue = %d, want 0", len(out.ReviewQueue))
	}
}

func TestDuplicateControlPerSystemIsFlaggedNotDropped(t *testing.T) {
	// The same control for the same system from two sources is a reconciliation
	// event, not a silent merge. It must surface in the review queue with the
	// conflict marked, so an owner decides.
	src := []RawRow{
		{Source: "excel:rr.xlsx", System: "core-banking", ControlID: "ism-1405", Status: "Implemented", Confidence: 0.9},
		{Source: "confluence:pages/ops", System: "core-banking", ControlID: "ism-1405", Status: "Pending", Confidence: 0.85},
	}
	out, err := Normalize(src, Options{Threshold: 0.8})
	if err != nil {
		t.Fatalf("Normalize error: %v", err)
	}
	if len(out.Accepted) != 1 {
		t.Fatalf("accepted len = %d, want 1 (highest confidence wins)", len(out.Accepted))
	}
	if len(out.ReviewQueue) != 1 {
		t.Fatalf("review queue len = %d, want 1 (the loser is flagged for owner review)", len(out.ReviewQueue))
	}
	if !out.ReviewQueue[0].Conflict {
		t.Error("expected the displaced row to be marked as a conflict")
	}
}

func TestDeterministicOutput(t *testing.T) {
	src := []RawRow{
		{Source: "a", System: "z-sys", ControlID: "ism-2000", Status: "Implemented", Confidence: 0.9},
		{Source: "b", System: "a-sys", ControlID: "ism-1405", Status: "Implemented", Confidence: 0.9},
	}
	a, _ := Normalize(src, Options{Threshold: 0.8})
	b, _ := Normalize(src, Options{Threshold: 0.8})
	if a.JSON() != b.JSON() {
		t.Error("output is not deterministic for identical inputs")
	}
}

func TestToControlsFeedsSSP(t *testing.T) {
	src := []RawRow{
		{Source: "excel:rr.xlsx", System: "core-banking", ControlID: "ism-1405",
			Status: "Implemented", Owner: "app-team", Classification: "PROTECTED", Confidence: 0.9},
	}
	out, err := Normalize(src, Options{Threshold: 0.8})
	if err != nil {
		t.Fatal(err)
	}
	controls, err := out.ToControls()
	if err != nil {
		t.Fatalf("ToControls error: %v", err)
	}
	if len(controls) != 1 || controls[0].ID != "ism-1405" {
		t.Fatalf("ToControls produced %v, want [ism-1405]", controls)
	}
	// The classification must ride along as a prop so the ssp verb carries it.
	found := false
	for _, p := range controls[0].Props {
		if p.Name == "au:classification" && p.Value == "PROTECTED" {
			found = true
		}
	}
	if !found {
		t.Error("expected au:classification prop to be carried into the control")
	}
}

func TestJSONRoundTrips(t *testing.T) {
	// The intermediate JSON emitted by adapters must parse back cleanly so a
	// review queue can be edited then re-ingested.
	src := []RawRow{
		{Source: "cmp:cmdb.json", System: "core-banking", ControlID: "ism-1405", Confidence: 0.9},
	}
	out, err := Normalize(src, Options{Threshold: 0.8})
	if err != nil {
		t.Fatal(err)
	}
	var rt Normalized
	if err := rt.FromJSON(out.JSON()); err != nil {
		t.Fatalf("FromJSON error: %v", err)
	}
	if rt.Accepted[0].ControlID != "ism-1405" {
		t.Errorf("round-trip control = %q, want ism-1405", rt.Accepted[0].ControlID)
	}
}

func TestFromJSONRoundTripsBadInput(t *testing.T) {
	var n Normalized
	// Invalid JSON is an error, not silent truncation.
	if err := n.FromJSON("not json"); err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestFromJSONRoundTripsEmpty(t *testing.T) {
	var n Normalized
	if err := n.FromJSON(`{}`); err != nil {
		t.Fatalf("FromJSON({}) error: %v", err)
	}
	if n.Accepted != nil || n.ReviewQueue != nil {
		t.Errorf("expected nil slices for empty object, got %+v", n)
	}
}

func TestRenderReviewQueue(t *testing.T) {
	src := []RawRow{
		{Source: "pdf:posture.pdf", System: "core-banking", ControlID: "ism-1405", Status: "Implemented", Owner: "app-team", Classification: "PROTECTED", Confidence: 0.4},
	}
	out, err := Normalize(src, Options{Threshold: 0.8})
	if err != nil {
		t.Fatal(err)
	}
	text := out.ReviewText()
	if !strings.Contains(text, "ism-1405") {
		t.Errorf("review text missing control id: %s", text)
	}
	if !strings.Contains(text, "0.40") {
		t.Errorf("review text missing confidence: %s", text)
	}
}

func TestOrDashEmptyStatus(t *testing.T) {
	// orDash renders an empty status as "-" so review output never shows a
	// blank column.
	if got := orDash(""); got != "-" {
		t.Errorf("orDash(\"\") = %q, want \"-\"", got)
	}
}

func TestOrDashKeepsValue(t *testing.T) {
	if got := orDash("Implemented"); got != "Implemented" {
		t.Errorf("orDash(Implemented) = %q", got)
	}
}

func TestTitleForNonISMControl(t *testing.T) {
	// titleFor falls back to the raw control id when it is not an ISM control
	// (so a custom/overlay control stays addressable without inventing a title).
	if got := titleFor(Record{ControlID: "custom-001"}); got != "custom-001" {
		t.Errorf("titleFor(custom-001) = %q", got)
	}
}

func TestTitleForISMControl(t *testing.T) {
	// ISM controls get the "Control: <id>" title, matching the resolved-profile
	// shape the pipeline expects.
	if got := titleFor(Record{ControlID: "ism-1405"}); got != "Control: ism-1405" {
		t.Errorf("titleFor(ism-1405) = %q", got)
	}
}

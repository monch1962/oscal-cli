package main_test

// The summarise verb renders a framework catalog as a human-readable summary:
// controls grouped by pillar with their full prose and ISM anchors. It is the
// "give me the framework, not a spreadsheet" view — where matrix is one row
// per control, summarise is the whole framework on a page.

import (
	"encoding/json"
	"strings"
	"testing"
)

// summariseFixture is a small grouped catalog in the SHIELD-AI shape: two
// pillars, controls carrying pillar props and ISM anchors, parts carrying
// statement/objective/maturity prose.
const summariseFixture = `{
  "catalog": {
    "uuid": "11111111-2222-4333-8444-555555555555",
    "metadata": {
      "title": "SHIELD-AI test fixture",
      "version": "1.0",
      "last-modified": "2026-12-14T00:00:00Z",
      "oscal-version": "1.2.3"
    },
    "groups": [
      {
        "id": "ms",
        "title": "MS (Model Security) — 1",
        "controls": [
          {
            "id": "shield-ai-ms-01",
            "title": "Model Weight Protection",
            "props": [
              {"name": "pillar", "value": "MS"},
              {"name": "pillar-name", "value": "Model Security"},
              {"name": "ism", "value": "ism-principle-pro-08"},
              {"name": "ism", "value": "ism-1059"}
            ],
            "parts": [
              {"name": "statement", "prose": "Protect model weights from exfiltration."},
              {"name": "objective", "prose": "Weights remain confidential."},
              {"name": "maturity-L1", "prose": "Baseline controls in place."}
            ]
          }
        ]
      },
      {
        "id": "grm",
        "title": "GRM (Governance and Risk Management) — 1",
        "controls": [
          {
            "id": "shield-ai-grm-01",
            "title": "AI Governance Body",
            "props": [
              {"name": "pillar", "value": "GRM"},
              {"name": "pillar-name", "value": "Governance and Risk Management"}
            ],
            "parts": [
              {"name": "statement", "prose": "A governance body oversees AI risk."}
            ]
          }
        ]
      }
    ]
  }
}`

func TestSummariseCatalogText(t *testing.T) {
	so, se, code := run(t, []string{"summarise", "--catalog", "-"}, summariseFixture)
	if code != 0 {
		t.Fatalf("exit = %d, want 0: %s", code, se)
	}
	for _, want := range []string{
		"## MS — Model Security",
		"### shield-ai-ms-01 — Model Weight Protection",
		"Protect model weights from exfiltration.",
		"Weights remain confidential.",
		"L1: Baseline controls in place.",
		"ism-1059, ism-principle-pro-08",
		"## GRM — Governance and Risk Management",
		"### shield-ai-grm-01 — AI Governance Body",
		"no ISM anchors",
	} {
		if !strings.Contains(so, want) {
			t.Errorf("summarise output missing %q\n%s", want, so)
		}
	}
}

func TestSummariseCatalogJSON(t *testing.T) {
	so, se, code := run(t, []string{"summarise", "--catalog", "-", "--format", "json"}, summariseFixture)
	if code != 0 {
		t.Fatalf("exit = %d, want 0: %s", code, se)
	}
	var rows []struct {
		ID     string   `json:"id"`
		Pillar string   `json:"pillar"`
		ISM    []string `json:"ism"`
	}
	if err := json.Unmarshal([]byte(so), &rows); err != nil {
		t.Fatalf("json output not parseable: %v\n%s", err, so)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2\n%s", len(rows), so)
	}
	if rows[0].ID != "shield-ai-ms-01" || rows[0].Pillar != "MS" || len(rows[0].ISM) != 2 {
		t.Errorf("row[0] = %+v, want the MS control with 2 anchors", rows[0])
	}
	if rows[1].ID != "shield-ai-grm-01" || rows[1].Pillar != "GRM" || len(rows[1].ISM) != 0 {
		t.Errorf("row[1] = %+v, want the GRM control with no anchors", rows[1])
	}
}

func TestSummariseControlsArray(t *testing.T) {
	// --controls takes a flat control array (the matrix/ssp input shape).
	flat := `[
	  {"id":"shield-ai-ds-01","title":"Data Classification and Labelling",
	   "props":[{"name":"pillar","value":"DS"},{"name":"pillar-name","value":"Data Security"},
	            {"name":"ism","value":"ism-0009"}]}
	]`
	so, se, code := run(t, []string{"summarise", "--controls", "-"}, flat)
	if code != 0 {
		t.Fatalf("exit = %d, want 0: %s", code, se)
	}
	if !strings.Contains(so, "## DS — Data Security") {
		t.Errorf("summarise --controls missing pillar group:\n%s", so)
	}
	if !strings.Contains(so, "shield-ai-ds-01") {
		t.Errorf("summarise --controls missing control:\n%s", so)
	}
}

func TestSummariseRequiresASource(t *testing.T) {
	_, _, code := run(t, []string{"summarise"}, "")
	if code == 0 {
		t.Fatal("expected non-zero exit when no catalog/controls source is given")
	}
	// Both sources together must be rejected, matching findings/plan.
	_, _, code = run(t, []string{"summarise", "--catalog", "-", "--controls", "-"}, "")
	if code == 0 {
		t.Fatal("expected non-zero exit when both --catalog and --controls are given")
	}
}

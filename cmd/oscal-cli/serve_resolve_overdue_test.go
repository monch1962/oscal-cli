package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// TestServeResolveExposesNestedEngine: /resolve runs the full NIST resolution
// engine over a profile + catalogues map in the body (documents in, documents
// out — the serve convention), including a nested profile import.
func TestServeResolveNestedEngine(t *testing.T) {
	srv := newServer(t)
	req := map[string]any{
		"profile": json.RawMessage(`{"profile":{"uuid":"t1","metadata":{"title":"top","version":"1"},
		  "imports":[{"href":"sub.profile.json","include-controls":[
		     {"with-ids":["ac-1"]},{"with-ids":["ac-3"]}]}]}}`),
		"catalogues": map[string]json.RawMessage{
			"sub.profile.json": json.RawMessage(`{"profile":{"uuid":"s1","metadata":{"title":"sub","version":"1"},
			  "imports":[{"href":"cat.json","include-controls":[{"with-ids":["ac-1","ac-3"]}]}],
			  "modify":{"set-parameters":[{"param-id":"p1","values":["Y"]}],
			            "alters":[{"control-id":"ac-3","adds":[{"title":"Respond (team)"}]}]}}}`),
			"cat.json": json.RawMessage(`{"catalog":{"uuid":"m1","metadata":{"title":"c","version":"1"},"controls":[
			  {"id":"ac-1","title":"Plan","parts":[{"id":"p1","name":"param","prose":"X"}]},
			  {"id":"ac-1.1","title":"Plan child"},
			  {"id":"ac-3","title":"Respond"}]}}`),
		},
		"format": "json",
	}
	resp, body := postJSON(t, srv, "/resolve", req)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", resp.StatusCode, body)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Errorf("content-type = %q, want json", ct)
	}
	var doc struct {
		Catalog struct {
			Controls []struct {
				ID    string `json:"id"`
				Title string `json:"title"`
				Parts []struct {
					ID    string `json:"id"`
					Prose string `json:"prose"`
				} `json:"parts"`
			} `json:"controls"`
		} `json:"catalog"`
	}
	if err := json.Unmarshal(body, &doc); err != nil {
		t.Fatalf("response is not an OSCAL catalog document: %v", err)
	}
	ids := map[string]bool{}
	var p1set bool
	for _, c := range doc.Catalog.Controls {
		ids[c.ID] = true
		if c.ID == "ac-1" {
			for _, p := range c.Parts {
				if p.ID == "p1" && p.Prose == "Y" {
					p1set = true
				}
			}
		}
		if c.ID == "ac-3" && c.Title != "Respond (team)" {
			t.Errorf("ac-3 title = %q, want the alter's 'Respond (team)'", c.Title)
		}
	}
	for _, want := range []string{"ac-1", "ac-3"} {
		if !ids[want] {
			t.Errorf("resolved controls missing %s (got %v)", want, ids)
		}
	}
	if ids["ac-1.1"] {
		t.Error("ac-1.1 (child, with-child-controls not set) should not be selected")
	}
	if !p1set {
		t.Error("set-parameter p1=Y not applied through the API")
	}

	// Determinism contract: the same profile document yields byte-identical
	// output, so a client can cache and diff repeated resolutions.
	_, body2 := postJSON(t, srv, "/resolve", req)
	if string(body) != string(body2) {
		t.Error("identical /resolve requests returned different bytes (violates the engine's determinism contract)")
	}
}

// TestServeResolveMissingCatalogue: an href with no catalogue in the map is a
// 400 with the missing-import meaning preserved, never a silent empty list.
func TestServeResolveMissingCatalogue(t *testing.T) {
	srv := newServer(t)
	req := map[string]any{
		"profile": json.RawMessage(`{"profile":{"uuid":"p","metadata":{"title":"p","version":"1"},
		  "imports":[{"href":"nope.json"}]}}`),
		"catalogues": map[string]json.RawMessage{},
		"format":     "json",
	}
	resp, _ := postJSON(t, srv, "/resolve", req)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}

// TestServeOverdue: /overdue reads a POA&M in the body and answers with the
// risks past their deadline, mirroring `oscal-cli overdue` (an empty late list
// travels as count 0 — there is no exit code to set over HTTP).
func TestServeOverdue(t *testing.T) {
	srv := newServer(t)
	req := map[string]any{
		"poam": json.RawMessage(`{"plan-of-action-and-milestones":{"metadata":{"title":"p","version":"1"},"risks":[
		  {"title":"late one","status":"open","deadline":"2020-01-01","props":[
		     {"name":"au:control-id","value":"CONTROL-1"}]},
		  {"title":"open one","status":"open","deadline":"2999-01-01","props":[
		     {"name":"au:control-id","value":"CONTROL-2"}]}]}}`),
		"as_of":  "2026-01-01",
		"format": "json",
	}
	resp, body := postJSON(t, srv, "/overdue", req)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", resp.StatusCode, body)
	}
	var out struct {
		Count   int `json:"count"`
		Overdue []struct {
			Control string `json:"control"`
		} `json:"overdue"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
	if out.Count != 1 || len(out.Overdue) != 1 || out.Overdue[0].Control != "CONTROL-1" {
		t.Errorf("overdue = %+v, want the single late item CONTROL-1", out)
	}
}

// TestServeOverdueRequiresPoam: a missing poam is a 400.
func TestServeOverdueRequiresPoam(t *testing.T) {
	srv := newServer(t)
	resp, _ := postJSON(t, srv, "/overdue", map[string]any{"format": "json"})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}

package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// ── R8: an over-long publish title is accepted until the record write fails ───
// The title becomes a filename component (sanitizeID + ".json"), so a title
// longer than NAME_MAX makes os.ReadFile/os.WriteFile fail — the confirm
// answers 502 with an opaque message after accepting a dry-run plan that can
// never be published. (Title can arrive in the body or as the report title
// derived from the AR document.)
//
// CAPEC-130: excessive allocation / input-length validation failure.
func TestAttack_PublishRejectsOversizedTitleBeforeAnyCall(t *testing.T) {
	var hits int32
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			fmt.Fprint(w, `{"results":[]}`)
			return
		}
		fmt.Fprint(w, `{"id":"77","_links":{"webui":"/wiki/spaces/SEC/pages/77"}}`)
	}))
	defer stub.Close()

	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("CONFLUENCE_BASE", stub.URL)
	t.Setenv("CONFLUENCE_TOKEN", "tok")
	t.Setenv("CONFLUENCE_EMAIL", "operator@example.com")

	ar := catalog(t, "demo/docs/meridian.assessment-results.oscal.json")
	srv := newServer(t)
	long := strings.Repeat("A", 300)
	body := func(dryRun bool) map[string]any {
		return map[string]any{
			"dry_run": dryRun, "format": "json",
			"ar": json.RawMessage(ar), "brand": "standard", "space": "SEC",
			"base": stub.URL, "title": long,
		}
	}

	if resp, b := postJSON(t, srv, "/publish", body(true)); resp.StatusCode != http.StatusBadRequest {
		t.Errorf("dry-run with a %d-char title = %d, want 400: %s", len(long), resp.StatusCode, b)
	}
	resp, b := postJSON(t, srv, "/publish", body(false))
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("confirm with a %d-char title = %d, want 400: %s", len(long), resp.StatusCode, b)
	}
	if n := atomic.LoadInt32(&hits); n != 0 {
		t.Errorf("a publish that cannot be recorded made %d network call(s): the title bound must be checked before any call", n)
	}

	// Mirror: a title at the documented maximum still publishes. The bound is
	// a bound, not a ban.
	okTitle := strings.Repeat("B", 200)
	body2 := map[string]any{
		"dry_run": true, "format": "json",
		"ar": json.RawMessage(ar), "brand": "standard", "space": "SEC",
		"base": stub.URL, "title": okTitle,
	}
	resp, b = postJSON(t, srv, "/publish", body2)
	if resp.StatusCode != 200 {
		t.Fatalf("dry-run with a 200-char title = %d, want 200: %s", resp.StatusCode, b)
	}
	body2["dry_run"] = false
	if resp, b := postJSON(t, srv, "/publish", body2); resp.StatusCode != 200 {
		t.Errorf("confirm with a 200-char title = %d, want 200: %s", resp.StatusCode, b)
	}
}

// ── R9: the publish record key is a lossy function of the title ──────────────
// sanitizeID maps every non-alphanumeric character to "_", so distinct titles
// ("Report: Q3" and "Report  Q3") share one record file. Publishing the second
// then reads the first one's record: with the same content it answers
// "unchanged" for a page that was never created, and the third-party
// title-collision check never runs for it.
//
// CAPEC-22 / CAPEC-75: record-key collision hijacks another operation's state.
func TestAttack_PublishRecordKeyDoesNotCollideAcrossTitles(t *testing.T) {
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			// no title collision on the Confluence side
			fmt.Fprint(w, `{"results":[]}`)
			return
		}
		fmt.Fprint(w, `{"id":"100","_links":{"webui":"/wiki/spaces/SEC/pages/100"}}`)
	}))
	defer stub.Close()

	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("CONFLUENCE_BASE", stub.URL)
	t.Setenv("CONFLUENCE_TOKEN", "tok")
	t.Setenv("CONFLUENCE_EMAIL", "operator@example.com")

	ar := catalog(t, "demo/docs/meridian.assessment-results.oscal.json")
	srv := newServer(t)
	publish := func(title string) string {
		body := map[string]any{
			"dry_run": true, "format": "json",
			"ar": json.RawMessage(ar), "brand": "standard", "space": "SEC",
			"base": stub.URL, "title": title,
		}
		if resp, b := postJSON(t, srv, "/publish", body); resp.StatusCode != 200 {
			t.Fatalf("dry-run %q = %d: %s", title, resp.StatusCode, b)
		}
		body["dry_run"] = false
		resp, b := postJSON(t, srv, "/publish", body)
		if resp.StatusCode != 200 {
			t.Fatalf("confirm %q = %d: %s", title, resp.StatusCode, b)
		}
		var out struct {
			Action string `json:"action"`
		}
		if err := json.Unmarshal(b, &out); err != nil {
			t.Fatal(err)
		}
		return out.Action
	}

	if a := publish("Report: Q3"); a != "created" {
		t.Fatalf("first publish action = %q, want created", a)
	}
	// A different title must be its own page, not a silent "unchanged" or an
	// update of the first title's record.
	if a := publish("Report  Q3"); a != "created" {
		t.Fatalf("second title (sanitises identically) returned %q, want created: the record key collides across distinct titles", a)
	}

	// Mirror: a record written before the key included the title must still be
	// found, or every page published by the previous release becomes
	// un-updatable.
	dir := filepath.Join(cache, "oscal-cli", "serve", "publish")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	renamed := false
	for _, e := range entries {
		data, rerr := os.ReadFile(filepath.Join(dir, e.Name()))
		if rerr != nil {
			t.Fatal(rerr)
		}
		var rec struct {
			Title string `json:"title"`
		}
		if json.Unmarshal(data, &rec) != nil || rec.Title != "Report: Q3" {
			continue
		}
		if err := os.Rename(filepath.Join(dir, e.Name()), filepath.Join(dir, "Report__Q3.json")); err != nil {
			t.Fatal(err)
		}
		renamed = true
	}
	if !renamed {
		t.Fatalf("no record for %q found under %s", "Report: Q3", dir)
	}
	if a := publish("Report: Q3"); a != "unchanged" {
		t.Errorf("after its record was renamed to the legacy name, re-publishing the same title returned %q, want unchanged (the legacy record was orphaned)", a)
	}
}

package resolve_test

// MapLoader: the server's in-memory import resolution — a profile whose imports
// are documents in a map (href -> raw JSON bytes), where an import may be
// another profile (resolved recursively) or a catalogue (flattened). The
// disk-based fileResolver gets the same cycle-guard and nested-profile logic,
// so the two live behind one shared importResolver core.

import (
	"encoding/json"
	"testing"

	"github.com/monch1962/oscal-cli/internal/resolve"
)

// mapDoc renders a catalog document from raw control JSON (the shape a real
// catalogue file carries).
func mapCatalog(controls string) []byte {
	return []byte(`{"catalog":{"uuid":"m1","metadata":{"title":"c","version":"1"},"controls":` + controls + `}}`)
}

// TestMapLoaderResolvesNestedProfile: an import href may point at another
// profile (whose imports resolve from the same map) — the top profile imports
// a sub-profile which imports the catalogue.
func TestMapLoaderResolvesNestedProfile(t *testing.T) {
	docs := map[string][]byte{
		// top: merge flat, select ac-1 & ac-3 (ac-3 as a second selector)
		"top.profile.json": []byte(`{"profile":{"uuid":"t1","metadata":{"title":"top","version":"1"},
		  "imports":[{"href":"sub.profile.json","include-controls":[
		     {"with-ids":["ac-1"]},{"with-ids":["ac-3"]}]}]}}`),
		// sub: imports the catalogue, selects ac-1 + ac-3, set-param + alter
		"sub.profile.json": []byte(`{"profile":{"uuid":"s1","metadata":{"title":"sub","version":"1"},
		  "imports":[{"href":"cat.json","include-controls":[{"with-ids":["ac-1","ac-3"]}]}],
		  "modify":{"set-parameters":[{"param-id":"p1","values":["Y"]}],
		            "alters":[{"control-id":"ac-3","adds":[{"title":"Respond (team)"}]}]}}}`),
		"cat.json": mapCatalog(`[
		  {"id":"ac-1","title":"Plan","parts":[{"id":"p1","name":"param","prose":"X"}]},
		  {"id":"ac-1.1","title":"Plan child"},
		  {"id":"ac-3","title":"Respond"}]`),
	}

	var prof resolve.Profile
	if err := json.Unmarshal(docs["top.profile.json"], &prof); err != nil {
		t.Fatal(err)
	}
	controls, err := resolve.Resolve(prof, resolve.MapLoader(docs))
	noErr(t, err)

	if len(controls) != 2 {
		t.Fatalf("expected 2 nested-resolved controls, got %d", len(controls))
	}
	// ac-1 came through the sub-profile's set-param: p1 prose is now Y.
	var p1set bool
	for _, c := range controls {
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
	if !p1set {
		t.Error("ac-1 p1 prose not set to Y by the nested profile's set-parameters")
	}
}

// TestMapLoaderCycleError: a map where a profile imports itself must error,
// never recurse into an unbounded stack.
func TestMapLoaderCycleError(t *testing.T) {
	docs := map[string][]byte{
		"a.profile.json": []byte(`{"profile":{"uuid":"a","metadata":{"title":"a","version":"1"},
		  "imports":[{"href":"b.profile.json"}]}}`),
		"b.profile.json": []byte(`{"profile":{"uuid":"b","metadata":{"title":"b","version":"1"},
		  "imports":[{"href":"a.profile.json"}]}}`),
	}
	var prof resolve.Profile
	if err := json.Unmarshal(docs["a.profile.json"], &prof); err != nil {
		t.Fatal(err)
	}
	if _, err := resolve.Resolve(prof, resolve.MapLoader(docs)); err == nil {
		t.Fatal("expected a circular-import error, got nil")
	}
}

// TestMapLoaderMissingHref: an href absent from the map is a missing-import
// error, not a silent empty contribution.
func TestMapLoaderMissingHref(t *testing.T) {
	docs := map[string][]byte{
		"p.profile.json": []byte(`{"profile":{"uuid":"p","metadata":{"title":"p","version":"1"},
		  "imports":[{"href":"nope.json"}]}}`),
	}
	var prof resolve.Profile
	if err := json.Unmarshal(docs["p.profile.json"], &prof); err != nil {
		t.Fatal(err)
	}
	if _, err := resolve.Resolve(prof, resolve.MapLoader(docs)); err == nil {
		t.Fatal("expected MissingImportError for an href not in the map, got nil")
	}
}

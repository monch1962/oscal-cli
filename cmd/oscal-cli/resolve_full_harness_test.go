package main_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestResolveFullEngineThroughCLI drives the whole NIST engine through the real
// binary: a top profile importing a NESTED profile (which imports a catalogue),
// with set-parameters, an alter, and merge.custom — all at once. This is the
// integration proof that the full engine is actually wired into the verb, not
// just unit-tested in the package.
func TestResolveFullEngineThroughCLI(t *testing.T) {
	dir := t.TempDir()

	wf := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	wf("cat.json", `{"catalog":{"uuid":"c","metadata":{"title":"c","version":"1"},
		"controls":[
			{"id":"ac-1","title":"plan","parts":[{"id":"p1","name":"param","prose":"X"}]},
			{"id":"ac-1.1","title":"plan child"},
			{"id":"ac-3","title":"respond"}]}}`)

	wf("sub.profile.json", `{"profile":{"uuid":"s","metadata":{"title":"sub","version":"1"},
		"imports":[{"href":"cat.json","include-controls":[{"with-ids":["ac-1","ac-3"]}]}],
		"modify":{"set-parameters":[{"param-id":"p1","values":["Y"]}],
		           "alters":[{"control-id":"ac-3","adds":[{"title":"respond (team)"}]}]}}}`)

	wf("top.profile.json", `{"profile":{"uuid":"t","metadata":{"title":"top","version":"1"},"imports":[{"href":"sub.profile.json","include-controls":[{"with-child-controls":"no","with-ids":["ac-1"]},{"with-ids":["ac-3"]}]}],"merge":{"custom":{"groups":[{"title":"Plans","with-ids":["ac-1"]},{"title":"Responses","with-ids":["ac-3"]}]}}}}`)

	so, se, code := run(t, []string{"resolve", "--profile", dir + "/top.profile.json", "--format", "json"}, "")
	if code != 0 {
		t.Fatalf("resolve full-engine exit=%d, stderr: %s", code, se)
	}

	var doc struct {
		Catalog struct {
			Metadata struct {
				Title string `json:"title"`
			} `json:"metadata"`
			Controls []struct {
				ID    string `json:"id"`
				Title string `json:"title"`
				Props []struct {
					Name  string `json:"name"`
					Value string `json:"value"`
				} `json:"props"`
				Parts []struct {
					ID    string `json:"id"`
					Name  string `json:"name"`
					Prose string `json:"prose"`
				} `json:"parts"`
			} `json:"controls"`
		} `json:"catalog"`
	}
	if err := json.Unmarshal([]byte(so), &doc); err != nil {
		t.Fatalf("output not valid JSON: %v\n%s", err, so)
	}

	// the nested profile imported ac-1 and ac-3; with-child-controls:no drops
	// the child ac-1.1; so the assessed list is exactly ac-1 and ac-3.
	if n := len(doc.Catalog.Controls); n != 2 {
		t.Fatalf("expected 2 assessed controls (ac-1, ac-3), got %d: %s", n, so)
	}

	// mutate resolution must have carried through: set-parameters on ac-1
	// (p1 -> Y), the nested alter on ac-3's title, and merge.custom grouping.
	byID := map[string]int{}
	for i, c := range doc.Catalog.Controls {
		byID[c.ID] = i
	}
	ac1 := doc.Catalog.Controls[byID["ac-1"]]
	ac3 := doc.Catalog.Controls[byID["ac-3"]]

	if got := paramProse(ac1, "p1"); got != "Y" {
		t.Errorf("set-parameters did not propagate through nested import: p1=%q, want Y", got)
	}
	if ac3.Title != "respond (team)" {
		t.Errorf("nested alter title did not carry: %q", ac3.Title)
	}
	for _, p := range ac1.Props {
		if p.Name == "x-group" && p.Value != "Plans" {
			t.Errorf("merge.custom group for ac-1 = %q, want Plans", p.Value)
		}
	}
	for _, p := range ac3.Props {
		if p.Name == "x-group" && p.Value != "Responses" {
			t.Errorf("merge.custom group for ac-3 = %q, want Responses", p.Value)
		}
	}
	// the child must not appear
	if _, ok := byID["ac-1.1"]; ok {
		t.Errorf("with-child-controls:no did not drop ac-1.1")
	}

	// deterministic: same profile twice -> identical bytes
	so2, _, code2 := run(t, []string{"resolve", "--profile", dir + "/top.profile.json", "--format", "json"}, "")
	if code2 != 0 {
		t.Fatalf("second run exit=%d", code2)
	}
	if !strings.Contains(so, "ac-1") || so != so2 {
		t.Errorf("output not deterministic across twin runs")
	}
}

func paramProse(c struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Props []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"props"`
	Parts []struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Prose string `json:"prose"`
	} `json:"parts"`
}, id string) string {
	for _, pt := range c.Parts {
		if pt.ID == id {
			return pt.Prose
		}
	}
	return ""
}

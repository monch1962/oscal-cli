package mirror_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/monch1962/oscal-cli/internal/mirror"
)

// Fetch with a Version should hit the version-tagged raw path, not main.
func TestFetchWithVersionUsesTaggedPath(t *testing.T) {
	body := `{"catalog":{"metadata":{"title":"v2026.06.18"}}}`
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	art := mirror.Artifact{Name: "PROTECTED", File: "ISM_PROTECTED-baseline-resolved-profile_catalog.json"}
	sel := mirror.Selector{Version: "v2026.06.18"}
	art.Version = sel.Version
	path, err := mirror.Fetch(srv.URL, art, t.TempDir())
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if gotPath == "" {
		t.Fatal("server not hit")
	}
	if gotPath != "/v2026.06.18/ISM_PROTECTED-baseline-resolved-profile_catalog.json" {
		t.Errorf("tagged fetch path = %q, want version-tagged path", gotPath)
	}
	_ = path
}

func TestResolveWithVersion(t *testing.T) {
	sel := mirror.Selector{Classification: "PROTECTED", Version: "v2026.09.4"}
	art, err := mirror.Resolve(sel)
	if err != nil {
		t.Fatal(err)
	}
	if art.File != "ISM_PROTECTED-baseline-resolved-profile_catalog.json" {
		t.Errorf("resolved file = %q", art.File)
	}
	if art.Version != "v2026.09.4" {
		t.Errorf("version = %q", art.Version)
	}
}

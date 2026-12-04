package mirror

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A version tag becomes part of the request path and of the cache path, so a
// value carrying separators or parent references can write outside the cache
// directory. Fetch must reject it before it downloads anything.
func TestFetchRejectsVersionThatEscapesTheCacheDir(t *testing.T) {
	var requests int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		_, _ = w.Write([]byte(`{"catalog":{"uuid":"x","metadata":{"title":"t"},"controls":[]}}`))
	}))
	defer srv.Close()

	cache := filepath.Join(t.TempDir(), "cache")
	art := Artifact{
		Name:    "PROTECTED",
		File:    "ISM_PROTECTED-baseline-resolved-profile_catalog.json",
		Version: "../../escape/deep",
	}

	if _, err := Fetch(srv.URL, art, cache); err == nil {
		t.Fatal("Fetch accepted a version that escapes the cache directory")
	}
	if requests != 0 {
		t.Errorf("Fetch made %d request(s) before rejecting the version, want 0", requests)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(cache), "escape", "deep", art.File)); err == nil {
		t.Fatal("Fetch wrote a file outside the cache directory")
	}
}

// Resolve is the entry point a selector takes (serve passes a query parameter
// straight into it), so an unsafe version has to be refused there too — before
// any caller builds a URL or a path from it.
func TestResolveRejectsUnsafeVersion(t *testing.T) {
	for _, v := range []string{"../x", "a/b", "v1/../../etc", "..", ".hidden"} {
		if _, err := Resolve(Selector{Classification: "PROTECTED", Version: v}); err == nil {
			t.Errorf("Resolve accepted version %q", v)
		}
	}
	// A real tag still resolves, and so does "latest" (an empty version).
	for _, v := range []string{"v2026.09.4", ""} {
		if _, err := Resolve(Selector{Classification: "PROTECTED", Version: v}); err != nil {
			t.Errorf("Resolve rejected the valid version %q: %v", v, err)
		}
	}
}

// A mirror response is parsed as a catalogue, so an unbounded read is the
// "unbounded resource use on malformed input" failure SECURITY.md calls a
// vulnerability. Both framings must be capped: a declared Content-Length and a
// chunked body that declares nothing.
func TestFetchRejectsOversizeBody(t *testing.T) {
	old := maxArtifactBytes
	maxArtifactBytes = 1 << 10 // 1 KB, so the test stays small
	defer func() { maxArtifactBytes = old }()

	// Valid JSON, so only a size cap can reject it: 8 KB of title padding is
	// four times the 1 KB cap, and a non-JSON body would fail the wrong check.
	big := []byte(`{"catalog":{"uuid":"x","metadata":{"title":"` + strings.Repeat("a", 8<<10) + `"},"controls":[]}}`)
	for _, tc := range []struct {
		name    string
		chunked bool
	}{
		{"declared-length", false},
		{"chunked", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.chunked {
					w.(http.Flusher).Flush() // commit headers with no Content-Length
				}
				_, _ = w.Write(big)
			}))
			defer srv.Close()

			cache := filepath.Join(t.TempDir(), "cache")
			art := Artifact{Name: "PROTECTED", File: "ISM_PROTECTED-baseline-resolved-profile_catalog.json"}

			if _, err := Fetch(srv.URL, art, cache); err == nil {
				t.Fatal("Fetch accepted a body larger than the cap")
			}
			if _, err := os.Stat(filepath.Join(cache, art.File)); err == nil {
				t.Fatal("Fetch wrote an oversize body to the cache")
			}
		})
	}
}

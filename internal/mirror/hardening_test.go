package mirror

import (
	"crypto/sha256"
	"encoding/hex"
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

// A cached baseline is reused on the strength of a file existing. Writing a
// digest beside it turns that into a check: the cache is integrity-protected at
// rest, so corruption (or a file quietly swapped after the download) is caught
// instead of being served as the ISM.
func TestFetchWritesADigestSidecar(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"catalog":{"uuid":"x","metadata":{"title":"t"},"controls":[]}}`))
	}))
	defer srv.Close()

	cache := filepath.Join(t.TempDir(), "cache")
	art := Artifact{Name: "PROTECTED", File: "ISM_PROTECTED-baseline-resolved-profile_catalog.json", Version: "v1"}
	path, err := Fetch(srv.URL, art, cache)
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}

	sidecar := path + ".sha256"
	want, err := os.ReadFile(sidecar)
	if err != nil {
		t.Fatalf("no digest sidecar beside the cached artifact: %v", err)
	}
	sum, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.TrimSpace(string(want))
	if got != sha256Hex(sum) {
		t.Errorf("sidecar digest = %q, want %q", got, sha256Hex(sum))
	}
}

// A cached file that no longer matches its digest must not be served: a mutated
// baseline is exactly the failure the sidecar exists to catch.
func TestFetchRejectsATamperedCachedFile(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"catalog":{"uuid":"x","metadata":{"title":"t"},"controls":[]}}`))
	}))
	defer srv.Close()

	cache := filepath.Join(t.TempDir(), "cache")
	art := Artifact{Name: "PROTECTED", File: "ISM_PROTECTED-baseline-resolved-profile_catalog.json", Version: "v1"}
	path, err := Fetch(srv.URL, art, cache)
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if err := os.WriteFile(path, []byte(`{"catalog":{"uuid":"evil","metadata":{"title":"t"},"controls":[]}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := Fetch(srv.URL, art, cache); err == nil {
		t.Fatal("Fetch served a cached artifact that no longer matches its digest")
	}
}

// No sidecar means the cached file cannot be trusted — and cannot be checked —
// so fetch it again rather than returning something unverified.
func TestFetchRefetchesWhenTheDigestSidecarIsMissing(t *testing.T) {
	var requests int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		_, _ = w.Write([]byte(`{"catalog":{"uuid":"x","metadata":{"title":"t"},"controls":[]}}`))
	}))
	defer srv.Close()

	cache := filepath.Join(t.TempDir(), "cache")
	art := Artifact{Name: "PROTECTED", File: "ISM_PROTECTED-baseline-resolved-profile_catalog.json", Version: "v1"}
	path, err := Fetch(srv.URL, art, cache)
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if err := os.Remove(path + ".sha256"); err != nil {
		t.Fatal(err)
	}
	if _, err := Fetch(srv.URL, art, cache); err != nil {
		t.Fatalf("fetch after sidecar removal: %v", err)
	}
	if requests != 2 {
		t.Errorf("requests = %d, want 2 (the second fetch must not trust a file with no digest)", requests)
	}
}

// sha256Hex is the digest form the sidecar carries.
func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

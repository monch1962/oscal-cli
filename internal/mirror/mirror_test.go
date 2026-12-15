package mirror

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestResolveFilenames(t *testing.T) {
	cases := []struct {
		name       string
		class      string
		ee         string
		wantFile   string
		wantLegacy string
		wantErr    bool
	}{
		{"protected", "PROTECTED", "", "ISM_PROTECTED-baseline-resolved-profile_catalog.json", "ISM_PROTECTED", false},
		{"official-sensitive", "OFFICIAL:Sensitive", "", "ISM_OFFICIAL_SENSITIVE-baseline-resolved-profile_catalog.json", "ISM_OFFICIAL_SENSITIVE", false},
		{"top-secret", "TOP_SECRET", "", "ISM_TOP_SECRET-baseline-resolved-profile_catalog.json", "ISM_TOP_SECRET", false},
		{"non-classified", "NON_CLASSIFIED", "", "ISM_NON_CLASSIFIED-baseline-resolved-profile_catalog.json", "ISM_NON_CLASSIFIED", false},
		{"ee-ml2", "", "ML2", "ISM_E8_ML2-baseline-resolved-profile_catalog.json", "ISM_E8_ML2", false},
		{"unknown", "BOGUS", "", "", "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			art, err := Resolve(Selector{Classification: c.class, EssentialEight: c.ee})
			if c.wantErr {
				if err == nil {
					t.Fatal("want error for unknown selector")
				}
				return
			}
			if err != nil {
				t.Fatalf("resolve: %v", err)
			}
			if got := art.File; got != c.wantFile {
				t.Errorf("file = %q, want %q", got, c.wantFile)
			}
			if !HasFile(art.File) {
				t.Errorf("artifact not in manifest: %s", art.File)
			}
		})
	}
}

// Fetch should download the artifact raw JSON and cache a tagged version.
func TestFetchDownloadsAndCaches(t *testing.T) {
	body := `{"catalog":{"uuid":"live","metadata":{"title":"live"},"controls":[{"id":"ism-0001","title":"x"}]}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/ISM_PROTECTED-baseline-resolved-profile_catalog.json" {
			t.Errorf("unexpected path %q", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	defer srv.Close()

	out := t.TempDir()
	art, err := Resolve(Selector{Classification: "PROTECTED", Version: "v1"})
	if err != nil {
		t.Fatal(err)
	}
	path, err := Fetch(srv.URL, art, out)
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != body {
		t.Errorf("cached content mismatch: got %d bytes", len(data))
	}
	// Second fetch of the tagged artifact should hit the cache, not the server.
	srv.Close()
	if _, err := Fetch(srv.URL, art, out); err != nil {
		t.Fatalf("cached re-fetch failed even after server close (should be served from cache): %v", err)
	}
}

// TestFetchLatestIsNotCached pins that the untagged "latest" artifact is
// re-downloaded every run: caching it under a fixed name would freeze the
// baseline at the first fetch, silently missing the quarterly ISM releases.
func TestFetchLatestIsNotCached(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		_, _ = w.Write([]byte(`{"catalog":{}}`))
	}))
	defer srv.Close()

	out := t.TempDir()
	art, err := Resolve(Selector{Classification: "PROTECTED"}) // no version = latest
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if _, err := Fetch(srv.URL, art, out); err != nil {
			t.Fatalf("fetch %d: %v", i, err)
		}
	}
	if hits != 2 {
		t.Errorf("latest fetched %d times, want 2 (untagged 'latest' must refresh, not reuse the cache)", hits)
	}
}

// TestFetchTimesOut pins the bound on mirror downloads: a hung mirror must
// error instead of stalling the CLI forever.
func TestFetchTimesOut(t *testing.T) {
	old := client
	client = &http.Client{Timeout: 50 * time.Millisecond}
	defer func() { client = old }()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
	}))
	defer srv.Close()

	out := t.TempDir()
	art, err := Resolve(Selector{Classification: "PROTECTED", Version: "v1"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Fetch(srv.URL, art, out); err == nil {
		t.Fatal("want timeout error for a hung mirror")
	}
}

func TestFetchValidatesNonJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("not json"))
	}))
	defer srv.Close()
	out := t.TempDir()
	art, _ := Resolve(Selector{Classification: "PROTECTED"})
	if _, err := Fetch(srv.URL, art, out); err == nil {
		t.Fatal("want error for invalid JSON body")
	}
}

func TestWriteCacheRoundtrip(t *testing.T) {
	out := t.TempDir()
	p := filepath.Join(out, "artifact.json")
	content := "{}"
	if _, err := EnsureDownloaded([]byte(content), p); err != nil {
		t.Fatalf("ensureDownloaded: %v", err)
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("cached file not written: %v", err)
	}
}

func TestHasFileMiss(t *testing.T) {
	if HasFile("ISM_NOT_A_REAL_ARTIFACT.json") {
		t.Error("HasFile should be false for an unknown artifact filename")
	}
	if HasFile("") {
		t.Error("HasFile should be false for empty filename")
	}
}

func TestEnsureDownloadedMkdirFailure(t *testing.T) {
	out := t.TempDir()
	// A regular file where a directory is expected makes MkdirAll fail, so the
	// error path of EnsureDownloaded is exercised.
	blocker := filepath.Join(out, "blocker")
	if err := os.WriteFile(blocker, []byte("file"), 0o644); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(blocker, "sub", "artifact.json")
	if _, err := EnsureDownloaded([]byte("{}"), dst); err == nil {
		t.Fatal("expected MkdirAll error when a parent path is a regular file")
	}
}

func TestWriteCacheWriteFailure(t *testing.T) {
	// A directory as the destination file path makes WriteFile fail.
	out := t.TempDir()
	dst := filepath.Join(out, "artifact.json")
	if err := os.Mkdir(dst, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := EnsureDownloaded([]byte("{}"), dst); err == nil {
		t.Fatal("expected error writing to a directory path")
	}
}

func TestFetchHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()
	out := t.TempDir()
	art, _ := Resolve(Selector{Classification: "PROTECTED"})
	if _, err := Fetch(srv.URL, art, out); err == nil {
		t.Fatal("want error for HTTP 500")
	}
}

// TestNormalizeClassification: --classification must accept the Australian
// bands case-insensitively (turning OFFICIAL:SENSITIVE into the canonical
// OFFICIAL:Sensitive) and reject a typo with a message that names the bands +
// the value, so a novice learns why instead of silently getting an empty list.
func TestNormalizeClassification(t *testing.T) {
	cases := []struct {
		in   string
		want string
		err  bool
	}{
		{"PROTECTED", "PROTECTED", false},
		{"protected", "PROTECTED", false},
		{"ProtectEd", "PROTECTED", false},
		{"OFFICIAL:Sensitive", "OFFICIAL:Sensitive", false},
		{"OFFICIAL:SENSITIVE", "OFFICIAL:Sensitive", false},
		{"official:sensitive", "OFFICIAL:Sensitive", false},
		{"TOP_SECRET", "TOP_SECRET", false},
		{"NON_CLASSIFIED", "NON_CLASSIFIED", false},
		{"POTECTED", "", true},   // typo
		{"", "", false},          // empty = unset, accepted
	}
	for _, c := range cases {
		got, err := NormalizeClassification(c.in)
		if c.err {
			if err == nil {
				t.Errorf("NormalizeClassification(%q) = %q, want error", c.in, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("NormalizeClassification(%q): %v", c.in, err)
			continue
		}
		if got != c.want {
			t.Errorf("NormalizeClassification(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestNormalizeClassificationErrorNamesBands: the rejection message must teach
// the taxonomy, not just fail — it carries the bands and the offending value.
func TestNormalizeClassificationErrorNamesBands(t *testing.T) {
	_, err := NormalizeClassification("PROTECTD")
	if err == nil {
		t.Fatal("expected error for typo")
	}
	msg := err.Error()
	for _, want := range []string{"PROTECTED", "OFFICIAL:Sensitive", "PROTECTD"} {
		if !strings.Contains(msg, want) {
			t.Errorf("error %q missing %q", msg, want)
		}
	}
}

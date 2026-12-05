package aescsf

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"github.com/monch1962/oscal-cli/internal/validate"
)

// fixtureXLSX builds a workbook with the AESCSF sheet layout: a heading, a
// numbered question, perDomain "<Please Select>" practices, and a
// "None of the above" control row.
func fixtureXLSX(t *testing.T, perDomain int) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()
	for _, d := range Domains {
		if _, err := f.NewSheet(d.Name); err != nil {
			t.Fatalf("new sheet %s: %v", d.Name, err)
		}
		_ = f.SetCellValue(d.Name, "B3", "A published heading ("+d.Name+")")
		_ = f.SetCellValue(d.Name, "B5", "1. Does your organisation?")
		for i := 1; i <= perDomain; i++ {
			r := 6 + (i-1)*2
			_ = f.SetCellValue(d.Name, fmt.Sprintf("B%d", r), "<Please Select>")
			_ = f.SetCellValue(d.Name, fmt.Sprintf("D%d", r), fmt.Sprintf("Practice %d for %s", i, d.Name))
		}
		_ = f.SetCellValue(d.Name, fmt.Sprintf("B%d", 6+perDomain*2), "<Pending Above>")
		_ = f.SetCellValue(d.Name, fmt.Sprintf("D%d", 6+perDomain*2), "None of the above")
	}
	if err := f.DeleteSheet("Sheet1"); err != nil {
		t.Fatalf("delete default sheet: %v", err)
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatalf("write workbook: %v", err)
	}
	return buf.Bytes()
}

func TestPracticesFromRowsSelection(t *testing.T) {
	rows := [][]string{
		{"Home", "Context Page"},
		{"", "Heading (RISK)"},
		{"", "1. Are cyber security risks:"},
		{"", "<Please Select>", "", "Identified"},
		{"", "<Please Select>", "", "Treated"},
		{"", "<Pending Above>", "", "None of the above"},
		{"", "2. Does your organisation:"},
		{"", "<Please Select>", "", "Select Yes or No from the dropdown"},
		{"", "<Please Select>", "", "Have a documented methodology"},
	}
	got := practicesFromRows(rows)
	if len(got) != 3 {
		t.Fatalf("got %d practices, want 3: %+v", len(got), got)
	}
	if got[0].Question != "1. Are cyber security risks:" || got[0].Practice != "Identified" {
		t.Errorf("practice 0 = %+v", got[0])
	}
	if got[1].Practice != "Treated" {
		t.Errorf("practice 1 = %+v", got[1])
	}
	// The UI instruction must be skipped and the second question carried.
	if got[2].Question != "2. Does your organisation:" || got[2].Practice != "Have a documented methodology" {
		t.Errorf("practice 2 = %+v", got[2])
	}
}

func TestPracticeIDStableAndUnique(t *testing.T) {
	a := practiceID("access", "Set up identities")
	b := practiceID("access", "Set  up   identities") // whitespace normalised
	if a != b {
		t.Errorf("id not whitespace-stable: %q vs %q", a, b)
	}
	if a == practiceID("asset", "Set up identities") {
		t.Error("ids collide across domains")
	}
	if practiceID("access", "A") == practiceID("access", "B") {
		t.Error("different practices share an id")
	}
}

func TestExtractDerivesConformantCatalog(t *testing.T) {
	const perDomain = 10 // 110 practices, inside the sanity band
	cat, err := Extract(fixtureXLSX(t, perDomain), "deadbeef")
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if cat.Domains() != len(Domains) {
		t.Errorf("domains = %d, want %d", cat.Domains(), len(Domains))
	}
	if cat.Practices() != perDomain*len(Domains) {
		t.Errorf("practices = %d, want %d", cat.Practices(), perDomain*len(Domains))
	}
	b, err := cat.JSON()
	if err != nil {
		t.Fatalf("JSON: %v", err)
	}
	if res := validate.Validate(b); !res.OK {
		t.Fatalf("derived catalog fails validation: %v", res.Problems)
	}
	// Determinism: same input, same bytes.
	b2, _ := cat.JSON()
	if !bytes.Equal(b, b2) {
		t.Error("catalog JSON is not deterministic")
	}
	if !bytes.Contains(b, []byte(`"version": "2.0-lite-2023"`)) {
		t.Error("catalog missing version")
	}
	if !bytes.Contains(b, []byte("deadbeef")) {
		t.Error("catalog missing source digest provenance")
	}
}

func TestExtractFailsClosedOnMissingDomain(t *testing.T) {
	f := excelize.NewFile()
	defer f.Close()
	// One domain only: the extractor must refuse, not emit a partial catalog.
	if _, err := f.NewSheet("RISK"); err != nil {
		t.Fatal(err)
	}
	_ = f.SetCellValue("RISK", "B5", "1. Question")
	_ = f.SetCellValue("RISK", "B6", "<Please Select>")
	_ = f.SetCellValue("RISK", "D6", "A practice")
	buf, err := f.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Extract(buf.Bytes(), ""); err == nil {
		t.Fatal("want error for a workbook missing AESCSF domains")
	}
}

func TestNewCatalogRejectsOutOfBandCount(t *testing.T) {
	doms := make([]domainItems, 0, len(Domains))
	for _, d := range Domains {
		doms = append(doms, domainItems{Domain: d, Title: d.Name, Items: []Item{{Question: "q", Practice: "p"}}})
	}
	if _, err := newCatalog(doms, ""); err == nil {
		t.Fatal("want error when practice count is below the sanity band")
	}
}

func TestRunFetchesDerivesAndLocks(t *testing.T) {
	xlsx := fixtureXLSX(t, 10)
	var sawIfNoneMatch string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawIfNoneMatch = r.Header.Get("If-None-Match")
		w.Header().Set("ETag", `"etag-1"`)
		w.Header().Set("Last-Modified", "Wed, 20 Dec 2023 23:21:12 GMT")
		_, _ = w.Write(xlsx)
	}))
	defer srv.Close()

	dir := t.TempDir()
	lockPath := filepath.Join(dir, "source.lock")
	res, err := Run(Options{
		URL: srv.URL, CacheDir: filepath.Join(dir, "cache"), LockPath: lockPath,
		Now: func() time.Time { return time.Unix(0, 0).UTC() },
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Domains != 11 || res.Practices != 110 {
		t.Errorf("result = %+v", res)
	}
	if !res.Updated {
		t.Error("lock should have been written on first fetch")
	}
	if sawIfNoneMatch != "" {
		t.Errorf("first fetch sent If-None-Match %q", sawIfNoneMatch)
	}
	if _, err := os.Stat(res.Path); err != nil {
		t.Errorf("current catalog missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(res.CachePath), "source.xlsx")); err != nil {
		t.Errorf("cached source missing: %v", err)
	}

	lock, err := LoadLock(lockPath)
	if err != nil {
		t.Fatalf("LoadLock: %v", err)
	}
	if lock.SHA256 != res.Digest || lock.DomainCount != 11 || lock.PracticeCount != 110 {
		t.Errorf("lock = %+v", lock)
	}
	if lock.ETag != `"etag-1"` || lock.ExtractorVersion != ExtractorVersion {
		t.Errorf("lock provenance = %+v", lock)
	}
}

func TestRunUsesConditionalGet(t *testing.T) {
	xlsx := fixtureXLSX(t, 10)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("If-None-Match") == `"etag-1"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"etag-1"`)
		_, _ = w.Write(xlsx)
	}))
	defer srv.Close()

	dir := t.TempDir()
	opts := Options{URL: srv.URL, CacheDir: filepath.Join(dir, "cache"), LockPath: filepath.Join(dir, "source.lock")}
	if _, err := Run(opts); err != nil {
		t.Fatalf("first Run: %v", err)
	}
	res, err := Run(opts)
	if err != nil {
		t.Fatalf("second Run: %v", err)
	}
	if !res.Cached {
		t.Error("second fetch should have been served from cache after 304")
	}
	if res.Practices != 110 {
		t.Errorf("cached result = %+v", res)
	}
}

func TestRunRejectsChangedDigestUntilUpdate(t *testing.T) {
	first := fixtureXLSX(t, 10)
	second := fixtureXLSX(t, 11) // different bytes, still a valid workbook
	body := first
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"etag-x"`)
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	dir := t.TempDir()
	opts := Options{URL: srv.URL, CacheDir: filepath.Join(dir, "cache"), LockPath: filepath.Join(dir, "source.lock")}
	if _, err := Run(opts); err != nil {
		t.Fatalf("first Run: %v", err)
	}

	body = second
	if _, err := Run(opts); err == nil {
		t.Fatal("want an error when the upstream digest changes without --update")
	} else if !strings.Contains(err.Error(), "--update") {
		t.Errorf("error should tell the operator to use --update, got: %v", err)
	}

	opts.Update = true
	res, err := Run(opts)
	if err != nil {
		t.Fatalf("Run --update: %v", err)
	}
	if res.Practices != 121 {
		t.Errorf("updated practices = %d, want 121", res.Practices)
	}
	lock, _ := LoadLock(opts.LockPath)
	if lock.PracticeCount != 121 {
		t.Errorf("lock not updated: %+v", lock)
	}
}

func TestRunFromLocalFileDoesNotWriteLock(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "aescsf.xlsx")
	if err := os.WriteFile(src, fixtureXLSX(t, 10), 0o644); err != nil {
		t.Fatal(err)
	}
	lockPath := filepath.Join(dir, "source.lock")
	res, err := Run(Options{FromPath: src, CacheDir: filepath.Join(dir, "cache"), LockPath: lockPath})
	if err != nil {
		t.Fatalf("Run --from: %v", err)
	}
	if res.Practices != 110 {
		t.Errorf("practices = %d", res.Practices)
	}
	if _, err := os.Stat(lockPath); !os.IsNotExist(err) {
		t.Error("--from must not rewrite the committed lock")
	}
}

func TestLockRoundTrip(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "source.lock")
	in := Lock{URL: "u", ETag: "e", LastModified: "lm", SHA256: "s", DomainCount: 11,
		PracticeCount: 148, ExtractorVersion: "1", FetchedAt: "2026-12-05T00:00:00Z"}
	if err := in.Save(p); err != nil {
		t.Fatalf("Save: %v", err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var parsed Lock
	if err := json.Unmarshal(b, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed != in {
		t.Errorf("round trip = %+v, want %+v", parsed, in)
	}
}

// TestLiveWorkbook extracts a real AEMO workbook when AESCSF_XLSX points at
// one. Skipped by default so `go test ./...` never needs the network or a
// binary fixture. Run it after an upstream layout change:
//
//	AESCSF_XLSX=~/aescsf.xlsx go test ./internal/aescsf -run Live -v
func TestLiveWorkbook(t *testing.T) {
	p := os.Getenv("AESCSF_XLSX")
	if p == "" {
		t.Skip("set AESCSF_XLSX to a local AESCSF workbook")
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read %s: %v", p, err)
	}
	cat, err := Extract(b, "local")
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if cat.Practices() < MinPractices || cat.Practices() > MaxPractices {
		t.Errorf("practices = %d, outside the sanity band", cat.Practices())
	}
	js, err := cat.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if res := validate.Validate(js); !res.OK {
		t.Fatalf("real workbook catalog fails validation: %v", res.Problems)
	}
	t.Logf("domains=%d practices=%d bytes=%d", cat.Domains(), cat.Practices(), len(js))
}

// TestFixtureCatalogValidates keeps the committed 5-practice fixture honest:
// it must remain a conformant OSCAL catalog so docs and tests can rely on it
// when there is no network.
func TestFixtureCatalogValidates(t *testing.T) {
	b, err := os.ReadFile("../../testdata/aescsf-fixture.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	res := validate.Validate(b)
	if !res.OK {
		t.Fatalf("fixture fails validation: %v", res.Problems)
	}
	if res.Kind != "catalog" {
		t.Errorf("fixture kind = %q", res.Kind)
	}
}

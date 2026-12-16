package aescsf

// This file is the extractor for AEMO's full AESCSF V2 Framework Core
// workbook, in addition to the Lite extractor in aescsf.go. The two are
// different publications with different sheet layouts:
//
//   - Lite: one sheet per domain, question/option rows, 148 practices, no
//     per-practice Security Profile or MIL.
//   - Full Core: one flat sheet (A1:J355), one row per practice, 354 practices,
//     with Maturity Indicator Level and Security Profile as explicit columns.
//
// The full Core is self-describing: MIL and the Security Profile membership are
// framework data carried by AEMO, so this extractor attaches them per practice
// (Option A in the self-assessment plan). `aescsf:security-profile` stays
// "not-applied" — that prop is *your* criticality selection, never derived from
// the practice list. Like the Lite path, the derived catalogue is not committed;
// see data/aescsf/README.md.

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"

	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/oscalmeta"
)

const (
	// CoreSourceURL is AEMO's published AESCSF V2 Framework Core workbook (2023).
	CoreSourceURL = "https://www.aemo.com.au/-/media/files/initiatives/cyber-security/aescsf/2023/the-aescsf-v2-core.xlsx?rev=4375ddea4d394bee8b5c9bb7eb7fcbde&sc_lang=en"
	// CoreExtractorVersion is bumped when row-selection OR emission logic
	// changes (v2: group/control keyed by id not uuid; deterministic metadata;
	// reference props collapsed to single-spaced prose).
	CoreExtractorVersion = "2"
	// CoreCatalogVersion is the AESCSF publication this extractor targets.
	CoreCatalogVersion = "2.0-2023"
	// CoreCatalogFilename is the stable basename under build/aescsf-core/current/.
	CoreCatalogFilename = "aescsf-v2-core-catalog.oscal.json"
	// CoreMinPractices / CoreMaxPractices: the full Core publishes exactly 354
	// practices (SP-3 = 354). A count outside this band means the layout changed
	// and the extractor must be revised — fail closed, don't emit a partial list.
	CoreMinPractices = 350
	CoreMaxPractices = 360
)

// Core column indexes in the published single-sheet layout. Pinned so a
// workbook that loses a column fails the shape check instead of quietly
// mis-assigning values.
const (
	coreColDomain     = 0 // Domain
	coreColObjID      = 1 // Objective ID
	coreColObjective  = 2 // Objective
	coreColPracticeID = 3 // Practice ID (e.g. ACCESS-1a)
	coreColPractice   = 4 // Practice
	coreColContext    = 5 // Context and Guidance
	coreColMil        = 6 // Maturity Indicator Level
	coreColSP         = 7 // Security Profile
	coreColAusRefs    = 8 // Australian References
	coreColIntlRefs   = 9 // International References (Summarized)
)

// ExtractCore parses the V2 Framework Core workbook bytes into an OSCAL catalog.
// digest is carried into the catalog metadata as provenance.
func ExtractCore(data []byte, digest string) (*Catalog, error) {
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("open AESCSF V2 Core workbook: %w", err)
	}
	defer f.Close()
	if len(f.GetSheetList()) != 1 {
		return nil, fmt.Errorf("AESCSF V2 Core shape: want exactly 1 sheet, got %d", len(f.GetSheetList()))
	}
	sheet := f.GetSheetList()[0]
	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, fmt.Errorf("AESCSF V2 Core sheet %q: %w", sheet, err)
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("AESCSF V2 Core shape: no data rows (workbook layout changed?)")
	}
	// The first row is the header; parse the data rows as practices.
	body := rows[1:]
	return newCoreCatalog(body, digest)
}

// corePractice is one extracted row.
type corePractice struct {
	Domain      string
	ObjectiveID string
	Objective   string
	PracticeID  string // AEMO's own id (ACCESS-1a)
	Practice    string
	Context     string
	Mil         string // MIL-1|MIL-2|MIL-3
	SP          string // SP-1|SP-2|SP-3
	AusRefs     string
	IntlRefs    string
}

// extractCoreRow reads one data row, guarding short rows (sparse cells are
// allowed — the international references column is empty for many practices).
func extractCoreRow(r []string) (corePractice, bool) {
	if len(r) <= coreColPractice {
		return corePractice{}, false
	}
	p := corePractice{
		Domain:      cellAt(r, coreColDomain),
		ObjectiveID: cellAt(r, coreColObjID),
		Objective:   cellAt(r, coreColObjective),
		PracticeID:  cellAt(r, coreColPracticeID),
		Practice:    cellAt(r, coreColPractice),
		Context:     cellAt(r, coreColContext),
		Mil:         cellAt(r, coreColMil),
		SP:          cellAt(r, coreColSP),
		AusRefs:     cellAt(r, coreColAusRefs),
		IntlRefs:    cellAt(r, coreColIntlRefs),
	}
	if strings.TrimSpace(p.Practice) == "" || strings.TrimSpace(p.PracticeID) == "" {
		return corePractice{}, false
	}
	if strings.TrimSpace(p.Mil) == "" && strings.TrimSpace(p.SP) == "" {
		return corePractice{}, false
	}
	return p, true
}

// normaliseTier maps the workbook's uppercase tier token to our lowercase prop
// vocabulary (MIL-1 -> mil-1, SP-2 -> sp-2). An unknown token is a hard error:
// the extractor must not invent a tier the workbook did not publish.
func normaliseTier(tok, kind string) (string, error) {
	tok = strings.TrimSpace(strings.ToLower(tok))
	switch tok {
	case "mil-1", "mil-2", "mil-3", "sp-1", "sp-2", "sp-3", "":
		return tok, nil
	}
	return "", fmt.Errorf("AESCSF V2 Core shape: unknown %s value %q (workbook layout changed?)", kind, tok)
}

// newCoreCatalog builds the OSCAL document and enforces the shape contract
// (domain groups, per-practice mil + sp-membership, nothing falls back to a
// derived selection, count inside the published band).
func newCoreCatalog(body [][]string, digest string) (*Catalog, error) {
	groups := map[string]*group{}
	var order []string
	var total int

	for _, r := range body {
		p, ok := extractCoreRow(r)
		if !ok {
			continue
		}
		dom := strings.TrimSpace(p.Domain)
		if dom == "" {
			return nil, fmt.Errorf("AESCSF V2 Core shape: practice %s has no domain", p.PracticeID)
		}
		mil, err := normaliseTier(p.Mil, "Maturity Indicator Level")
		if err != nil {
			return nil, err
		}
		sp, err := normaliseTier(p.SP, "Security Profile")
		if err != nil {
			return nil, err
		}
		if mil == "" || sp == "" {
			return nil, fmt.Errorf("AESCSF V2 Core shape: practice %s missing MIL or Security Profile", p.PracticeID)
		}

		if _, ok := groups[dom]; !ok {
			order = append(order, dom)
			slug := domainSlug(dom)
			groups[dom] = &group{
				ID:    slug,
				Title: domTitle(p),
				Props: []oscal.Prop{{Name: "aescsf:domain", Value: dom}},
			}
		}

		id := corePracticeID(p.Domain, p.PracticeID)
		props := []oscal.Prop{
			{Name: "aescsf:domain", Value: dom},
			{Name: "aescsf:objective-id", Value: p.ObjectiveID},
			{Name: "aescsf:objective", Value: p.Objective},
			{Name: "aescsf:practice", Value: p.Practice},
			{Name: "aescsf:mil", Value: mil},
			{Name: "aescsf:sp-membership", Value: sp},
			{Name: "aescsf:security-profile", Value: "not-applied"},
			{Name: "aescsf:source", Value: "AEMO AESCSF V2 Framework Core (2023)"},
			{Name: "au:sector", Value: "energy"},
		}
		// Reference cells are multiline evidence text; the OSCAL catalog schema
		// forbids whitespace-only or embedded-newline pattern breaks in a prop
		// value (*S(.*S)?$), so collapse to single-spaced prose like the rest of
		// the extractor. Content is preserved; layout is normalised.
		if refs := collapse(p.IntlRefs); refs != "" {
			props = append(props, oscal.Prop{Name: "aescsf:international-references", Value: refs})
		}
		if refs := collapse(p.AusRefs); refs != "" {
			props = append(props, oscal.Prop{Name: "aescsf:australian-references", Value: refs})
		}
		groups[dom].Controls = append(groups[dom].Controls, control{
			ID:    id,
			Title: truncateTitle(p.Practice),
			Props: props,
			Parts: partsFor(p),
		})
		total++
	}

	if total < CoreMinPractices || total > CoreMaxPractices {
		return nil, fmt.Errorf("AESCSF V2 Core shape: %d practices, want %d–%d (workbook layout changed?)", total, CoreMinPractices, CoreMaxPractices)
	}

	groupsOut := make([]group, 0, len(order))
	for _, dom := range order {
		groupsOut = append(groupsOut, *groups[dom])
	}

	metaProps := []oscal.Prop{
		{Name: "aescsf:source-url", Value: CoreSourceURL},
		{Name: "aescsf:extractor-version", Value: CoreExtractorVersion},
		{Name: "aescsf:security-profile", Value: "not-applied"},
	}
	if digest != "" {
		metaProps = append(metaProps, oscal.Prop{Name: "aescsf:source-sha256", Value: digest})
	}

	return &Catalog{doc: catalogDoc{Catalog: catalogBody{
		UUID: uuid.NewSHA1(uuidNamespace, []byte("catalog-core")).String(),
		Metadata: metadata{
			Title:        "AESCSF V2 Framework Core — Australian Energy Sector Cyber Security Framework (AEMO)",
			LastModified: oscalmeta.SentinelLastModified,
			Version:      CoreCatalogVersion,
			OscalVersion: oscalmeta.OscalVersion,
			Props:        metaProps,
		},
		Groups: groupsOut,
	}}}, nil
}

// corePracticeID builds a stable, human-readable id from AEMO's own Practice ID
// (ACCESS-1a -> aescsf-access-1a). Keeping AEMO's id means cross-framework
// references stay readable and an insertion upstream does not renumber others.
func corePracticeID(_ string, practiceID string) string {
	// AEMO's own Practice ID already carries the domain prefix (ACCESS-1a), so
	// the derived id is just the prefixed local name, lowercased for consistency
	// with the rest of the catalogue's ids.
	return "aescsf-" + strings.ToLower(strings.TrimSpace(practiceID))
}

// domainSlug lowercases and de-pluralises the workbook's domain token into the
// id fragment used elsewhere (RISK -> risk, THIRD-PARTIES -> third-parties).
func domainSlug(domain string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(domain), "-", "-"))
}

// domTitle produces a group title from the first practice's context or the
// domain token (the workbook has no per-domain title column, only the tokens).
func domTitle(p corePractice) string {
	return p.Domain
}

// truncateTitle caps a practice title to OSCAL-friendly length without cutting
// a word, mirroring the Lite extractor.
func truncateTitle(s string) string {
	if len(s) <= 110 {
		return s
	}
	t := strings.TrimSpace(s[:107])
	if i := strings.LastIndex(t, " "); i > 0 {
		t = t[:i]
	}
	return t + "…"
}

// partsFor emits the statement part (the practice + context) plus, when AEMO
// published international references, an evidence part carrying the IEC 62443
// and cross-framework artefact ids the self-assessment evidence chain uses.
func partsFor(p corePractice) []oscal.Part {
	statement := strings.TrimSpace(p.Practice)
	if p.Context != "" {
		statement = statement + " " + strings.TrimSpace(p.Context)
	}
	parts := []oscal.Part{{Name: "statement", Prose: statement}}
	if strings.TrimSpace(p.IntlRefs) != "" {
		parts = append(parts, oscal.Part{Name: "evidence-standards", Prose: strings.TrimSpace(p.IntlRefs)})
	}
	return parts
}

// RunCore fetches (or reads) the full V2 Framework Core workbook, verifies it
// against its own committed lock, derives the OSCAL catalog and caches it by
// digest — the exact lifecycle aescsf.go's Run performs for the Lite catalogue,
// pointing at build/aescsf-core/current/<CoreCatalogFilename>.
func RunCore(o Options) (Result, error) {
	if o.URL == "" {
		o.URL = CoreSourceURL
	}
	if o.CacheDir == "" {
		o.CacheDir = filepath.Join("build", "aescsf-core")
	}
	if o.LockPath == "" {
		o.LockPath = filepath.Join("data", "aescsf", "core.lock")
	}
	if o.Client == nil {
		o.Client = &http.Client{Timeout: 90 * time.Second}
	}
	if o.Now == nil {
		o.Now = time.Now
	}

	lock, lockErr := LoadLock(o.LockPath)
	if lockErr != nil && !os.IsNotExist(lockErr) {
		return Result{}, lockErr
	}
	lockExists := lockErr == nil

	currentPath := filepath.Join(o.CacheDir, "current", CoreCatalogFilename)

	var data []byte
	var etag, lastMod string
	if o.FromPath != "" {
		b, err := os.ReadFile(o.FromPath)
		if err != nil {
			return Result{}, fmt.Errorf("read %s: %w", o.FromPath, err)
		}
		data = b
	} else {
		ifNoneMatch := ""
		if lockExists && !o.Update {
			ifNoneMatch = lock.ETag
		}
		body, status, hdr, err := httpGet(o.Client, o.URL, ifNoneMatch)
		if err != nil {
			return Result{}, err
		}
		if status == http.StatusNotModified {
			if b, err := os.ReadFile(catalogPathCore(o.CacheDir, lock.SHA256)); err == nil {
				_ = writeFile(currentPath, b)
				return Result{
					Path: currentPath, CachePath: catalogPathCore(o.CacheDir, lock.SHA256),
					Digest: lock.SHA256, Domains: lock.DomainCount,
					Practices: lock.PracticeCount, Cached: true,
				}, nil
			}
			body, status, hdr, err = httpGet(o.Client, o.URL, "")
			if err != nil {
				return Result{}, err
			}
		}
		if status != http.StatusOK {
			return Result{}, fmt.Errorf("fetch AESCSF V2 Core: HTTP %d from %s", status, o.URL)
		}
		data = body
		etag = hdr.Get("ETag")
		lastMod = hdr.Get("Last-Modified")
	}

	digest := sha256Hex(data)
	if lockExists && lock.SHA256 != "" && digest != lock.SHA256 && !o.Update {
		return Result{}, fmt.Errorf(
			"AESCSF V2 Core source changed: locked sha256 %s, upstream sha256 %s. Review, then re-run with --update",
			short(lock.SHA256), short(digest))
	}

	cachePath := catalogPathCore(o.CacheDir, digest)

	// Fast path: same source, same extractor, already cached.
	if lockExists && lock.SHA256 == digest && lock.ExtractorVersion == CoreExtractorVersion {
		if b, err := os.ReadFile(cachePath); err == nil {
			_ = writeFile(currentPath, b)
			return Result{
				Path: currentPath, CachePath: cachePath, Digest: digest,
				Domains: lock.DomainCount, Practices: lock.PracticeCount, Cached: true,
			}, nil
		}
	}

	cat, err := ExtractCore(data, digest)
	if err != nil {
		return Result{}, err
	}
	catBytes, err := cat.JSON()
	if err != nil {
		return Result{}, err
	}

	if err := writeFile(filepath.Join(filepath.Dir(cachePath), "source.xlsx"), data); err != nil {
		return Result{}, err
	}
	if err := writeFile(cachePath, catBytes); err != nil {
		return Result{}, err
	}
	if err := writeFile(currentPath, catBytes); err != nil {
		return Result{}, err
	}

	res := Result{
		Path: currentPath, CachePath: cachePath, Digest: digest,
		Domains: cat.Domains(), Practices: cat.Practices(),
	}

	needsLock := !lockExists || o.Update || lock.SHA256 != digest ||
		lock.DomainCount != res.Domains || lock.PracticeCount != res.Practices ||
		lock.ExtractorVersion != CoreExtractorVersion
	if needsLock && o.FromPath == "" {
		newLock := Lock{
			URL: o.URL, ETag: etag, LastModified: lastMod, SHA256: digest,
			DomainCount: res.Domains, PracticeCount: res.Practices,
			ExtractorVersion: CoreExtractorVersion,
			FetchedAt:        o.Now().UTC().Format(time.RFC3339),
		}
		if err := newLock.Save(o.LockPath); err != nil {
			return Result{}, err
		}
		res.Updated = true
	}
	return res, nil
}

func catalogPathCore(cacheDir, digest string) string {
	if digest == "" {
		digest = "unknown"
	}
	return filepath.Join(cacheDir, short(digest), CoreCatalogFilename)
}

package aescsf

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Lock is the committed record of which upstream file the catalogue was derived
// from. The catalogue itself is not committed; this file is. It answers "where
// did this come from, and has it changed?" without redistributing the source.
type Lock struct {
	URL              string `json:"url"`
	ETag             string `json:"etag"`
	LastModified     string `json:"last_modified"`
	SHA256           string `json:"sha256"`
	DomainCount      int    `json:"domain_count"`
	PracticeCount    int    `json:"practice_count"`
	ExtractorVersion string `json:"extractor_version"`
	FetchedAt        string `json:"fetched_at"`
}

// LoadLock reads the source lock. A missing file returns the os error so the
// caller can distinguish "no lock yet" from "corrupt lock".
func LoadLock(path string) (Lock, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Lock{}, err
	}
	var l Lock
	if err := json.Unmarshal(b, &l); err != nil {
		return Lock{}, fmt.Errorf("parse %s: %w", path, err)
	}
	return l, nil
}

// Save writes the lock deterministically (two-space indent, trailing newline).
func (l Lock) Save(path string) error {
	b, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

// Options configures a fetch.
type Options struct {
	URL      string       // source XLSX; defaults to SourceURL
	CacheDir string       // digest-keyed cache; defaults to build/aescsf
	LockPath string       // defaults to data/aescsf/source.lock
	Update   bool         // accept a changed upstream digest and rewrite the lock
	FromPath string       // extract from a local XLSX instead of downloading
	Client   *http.Client // defaults to a 90s-timeout client
	Now      func() time.Time
}

// Result reports where the derived catalogue landed.
type Result struct {
	Path      string // stable convenience path (…/current/…)
	CachePath string // digest-keyed path
	Digest    string // sha256 of the source XLSX
	Domains   int
	Practices int
	Cached    bool // no download/extraction was needed
	Updated   bool // the lock was rewritten
}

// runConfig names the per-catalogue knobs that differ between the Lite and
// full-Core fetch paths. Both workbooks are validated, digest-pinned, extracted
// and cached through the identical lifecycle in runCatalog.
type runConfig struct {
	sourceURL    string
	lockPath     string
	cacheDir     string
	catalogFile  string
	extractorVer string
	label        string // e.g. "AESCSF" / "AESCSF V2 Core", for messages
	extract      func(data []byte, digest string) (*Catalog, error)
}

// Run fetches (or reads) the AESCSF v2 Lite workbook, verifies it against the
// lock, derives the OSCAL catalog and caches it by digest.
func Run(o Options) (Result, error) {
	return runCatalog(o, runConfig{
		sourceURL:    SourceURL,
		lockPath:     filepath.Join("data", "aescsf", "source.lock"),
		cacheDir:     filepath.Join("build", "aescsf"),
		catalogFile:  "aescsf-v2-lite-catalog.oscal.json",
		extractorVer: ExtractorVersion,
		label:        "AESCSF",
		extract:      Extract,
	})
}

// runCatalog implements the shared fetch lifecycle: default the knob defaults,
// GET (or read) the workbook, verify digest + extractor version against the
// lock, extract, cache by digest under a stable current/ path, and rewrite the
// lock only when the source, counts or recipe changed.
func runCatalog(o Options, cfg runConfig) (Result, error) {
	if o.URL == "" {
		o.URL = cfg.sourceURL
	}
	if o.CacheDir == "" {
		o.CacheDir = cfg.cacheDir
	}
	if o.LockPath == "" {
		o.LockPath = cfg.lockPath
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

	currentPath := filepath.Join(o.CacheDir, "current", cfg.catalogFile)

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
			// Upstream says nothing changed. Use the digest-keyed cache if it is
			// present; otherwise fall back to an unconditional GET.
			if b, err := os.ReadFile(catalogPath(o.CacheDir, lock.SHA256, cfg.catalogFile)); err == nil {
				_ = writeFile(currentPath, b)
				return Result{
					Path: currentPath, CachePath: catalogPath(o.CacheDir, lock.SHA256, cfg.catalogFile),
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
			return Result{}, fmt.Errorf("fetch %s: HTTP %d from %s", cfg.label, status, o.URL)
		}
		data = body
		etag = hdr.Get("ETag")
		lastMod = hdr.Get("Last-Modified")
	}

	digest := sha256Hex(data)
	if lockExists && lock.SHA256 != "" && digest != lock.SHA256 && !o.Update {
		return Result{}, fmt.Errorf(
			"%s source changed: locked sha256 %s, upstream sha256 %s. Review the change, then re-run with --update to accept it",
			cfg.label, short(lock.SHA256), short(digest))
	}

	cachePath := catalogPath(o.CacheDir, digest, cfg.catalogFile)

	// Fast path: same source, same extractor, catalogue already cached.
	if lockExists && lock.SHA256 == digest && lock.ExtractorVersion == cfg.extractorVer {
		if b, err := os.ReadFile(cachePath); err == nil {
			_ = writeFile(currentPath, b)
			return Result{
				Path: currentPath, CachePath: cachePath, Digest: digest,
				Domains: lock.DomainCount, Practices: lock.PracticeCount, Cached: true,
			}, nil
		}
	}

	cat, err := cfg.extract(data, digest)
	if err != nil {
		return Result{}, err
	}
	catBytes, err := cat.JSON()
	if err != nil {
		return Result{}, err
	}

	// Keep the source next to the derived artefact (cache only; gitignored) so a
	// re-extraction does not need the network, and so the digest is auditable.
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

	// Rewrite the lock only when the source, the counts or the recipe changed.
	// A repeat fetch of an unchanged source leaves the committed file alone.
	needsLock := !lockExists || o.Update || lock.SHA256 != digest ||
		lock.DomainCount != res.Domains || lock.PracticeCount != res.Practices ||
		lock.ExtractorVersion != cfg.extractorVer
	if needsLock && o.FromPath == "" {
		newLock := Lock{
			URL: o.URL, ETag: etag, LastModified: lastMod, SHA256: digest,
			DomainCount: res.Domains, PracticeCount: res.Practices,
			ExtractorVersion: cfg.extractorVer,
			FetchedAt:        o.Now().UTC().Format(time.RFC3339),
		}
		if err := newLock.Save(o.LockPath); err != nil {
			return Result{}, err
		}
		res.Updated = true
	}
	return res, nil
}

// httpGet performs a GET, optionally conditional, returning the body, status
// and response headers.
func httpGet(c *http.Client, url, ifNoneMatch string) ([]byte, int, http.Header, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("User-Agent", "oscal-cli-aescsf/"+ExtractorVersion)
	if ifNoneMatch != "" {
		req.Header.Set("If-None-Match", ifNoneMatch)
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, 0, nil, fmt.Errorf("fetch AESCSF: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, resp.Header, fmt.Errorf("read AESCSF response: %w", err)
	}
	return body, resp.StatusCode, resp.Header, nil
}

func catalogPath(cacheDir, digest, file string) string {
	return filepath.Join(cacheDir, short(digest), file)
}

func writeFile(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func short(digest string) string {
	if len(digest) > 12 {
		return digest[:12]
	}
	return digest
}

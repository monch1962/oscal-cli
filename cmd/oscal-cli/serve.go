// The REST API front end: `oscal-cli serve` exposes every verb over HTTP.
//
// The CLI verbs are thin wiring over the internal/* packages (pure functions
// taking data, returning bytes), so this is a second thin front end over the
// same library. It binds to the loopback interface by default and has no auth
// — it is a demo-grade API, matching the repo's "not a network service"
// posture. Inputs are documents, not paths: catalogs, control arrays, policies
// and workbooks travel as JSON in the request body (workbooks as base64).
package main

import (
	"context"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/monch1962/oscal-cli/internal/ap"
	"github.com/monch1962/oscal-cli/internal/componentdef"
	"github.com/monch1962/oscal-cli/internal/components"
	"github.com/monch1962/oscal-cli/internal/confluence"
	"github.com/monch1962/oscal-cli/internal/diff"
	"github.com/monch1962/oscal-cli/internal/digest"
	"github.com/monch1962/oscal-cli/internal/docx"
	"github.com/monch1962/oscal-cli/internal/ingest"
	"github.com/monch1962/oscal-cli/internal/legacy"
	"github.com/monch1962/oscal-cli/internal/mapping"
	"github.com/monch1962/oscal-cli/internal/mappingdoc"
	"github.com/monch1962/oscal-cli/internal/mirror"
	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/oscalmeta"
	"github.com/monch1962/oscal-cli/internal/pdf"
	"github.com/monch1962/oscal-cli/internal/poam"
	"github.com/monch1962/oscal-cli/internal/remediate"
	"github.com/monch1962/oscal-cli/internal/render"
	"github.com/monch1962/oscal-cli/internal/report"
	"github.com/monch1962/oscal-cli/internal/resolve"
	"github.com/monch1962/oscal-cli/internal/rollup"
	"github.com/monch1962/oscal-cli/internal/ssp"
	"github.com/monch1962/oscal-cli/internal/trend"
	"github.com/monch1962/oscal-cli/internal/validate"
)

//go:embed webui/index.html
var webUI embed.FS

// maxBodyBytes bounds one request body (catalogs are a few MB; workbooks are
// base64 xlsx), matching the 64MB decompression cap on the readers.
const maxBodyBytes = 64 << 20

// cmdServe runs the HTTP API. -addr defaults to loopback; there is no auth.
func cmdServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", "127.0.0.1:8080", "listen address (loopback by default; a token is required beyond it)")
	token := fs.String("token", "", "bearer token required on every request; mandatory when binding beyond loopback")
	fs.Parse(args)

	// Beyond loopback the token is the only access control there is, so a
	// missing one is a configuration error, not a warning to scroll past.
	if *token == "" && !loopbackAddr(*addr) {
		fmt.Fprintln(os.Stderr, "error: serve: binding beyond loopback requires --token (no user accounts; the token is the only access control)")
		os.Exit(2)
	}
	fmt.Fprintf(os.Stderr, "oscal-cli serve: listening on %s\n", *addr)
	srv := newServeServer(*addr, *token)
	if err := srv.ListenAndServe(); err != nil {
		fatal(err)
	}
}

// serveReadHeaderTimeout bounds how long a client may take to send headers. It
// is a var so the socket-level test can shrink it instead of waiting five
// seconds.
var serveReadHeaderTimeout = 5 * time.Second

// serveReadTimeout bounds the whole request read (headers and body), so a
// client that promises a body and never sends it cannot pin a handler.
var serveReadTimeout = 30 * time.Second

// serveIdleTimeout closes a keep-alive connection that goes quiet, so idle
// clients cannot hold file descriptors open indefinitely.
var serveIdleTimeout = 60 * time.Second

// serveWriteTimeout bounds how long a response may take to drain. Without it a
// client that sends a request and never reads the answer holds one of the
// serveMaxConcurrent slots for as long as it likes: ReadTimeout covers only
// reading the request.
var serveWriteTimeout = 120 * time.Second

// newServeServer builds the HTTP server for addr: the mux behind the request
// gate, with the header timeout that keeps a silent client from holding a
// connection.
func newServeServer(addr, token string) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           serveGate(loopbackAddr(addr), token, limitConcurrent(serveMaxConcurrent, serveMux())),
		ReadHeaderTimeout: serveReadHeaderTimeout,
		ReadTimeout:       serveReadTimeout,
		WriteTimeout:      serveWriteTimeout,
		IdleTimeout:       serveIdleTimeout,
	}
}

// loopbackAddr reports whether addr (host:port) binds a loopback interface. An
// empty host binds every interface, so it is not loopback.
func loopbackAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil || host == "" {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// serveMaxConcurrent bounds in-flight requests: each may hold the 64 MB body
// budget, so an unbounded number is an unbounded allocation.
var serveMaxConcurrent = 8

// limitConcurrent admits at most n requests at once and answers the rest with
// 503 immediately. Queueing would just move the memory problem.
func limitConcurrent(n int, next http.Handler) http.Handler {
	sem := make(chan struct{}, n)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case sem <- struct{}{}:
			defer func() { <-sem }()
			next.ServeHTTP(w, r)
		default:
			w.Header().Set("Retry-After", "1")
			apiError(w, http.StatusServiceUnavailable, errors.New("server busy: too many concurrent requests"))
		}
	})
}

// serveGate closes the ways a loopback API is reached from outside the
// machine. A browser page from a FOREIGN origin (a hostile site the operator
// happens to visit, or a DNS-rebinding attacker) is refused outright; a page
// this server itself served comes from a LOOPBACK origin and is the web UI, so
// it is admitted. While bound to loopback, a foreign Host header is also
// refused (DNS rebinding). Binding beyond loopback is the operator's documented
// decision, so the Host rule applies only in loopback mode.
func serveGate(boundLoopback bool, token string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" && !loopbackOrigin(origin) {
			apiError(w, http.StatusForbidden, errors.New("cross-origin request refused: the web UI must be served by this server (a loopback origin)"))
			return
		}
		if boundLoopback && !loopbackHost(r.Host) {
			apiError(w, http.StatusForbidden, fmt.Errorf("host %q is not loopback and the API is bound to loopback", r.Host))
			return
		}
		if token != "" {
			got, ok := bearerToken(r.Header.Get("Authorization"))
			// Constant time: a comparison that leaks its position to timing is
			// a comparison worth attacking.
			if !ok || subtle.ConstantTimeCompare([]byte(got), []byte(token)) != 1 {
				w.Header().Set("WWW-Authenticate", `Bearer realm="oscal-cli"`)
				apiError(w, http.StatusUnauthorized, errors.New("missing or invalid bearer token"))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// loopbackOrigin reports whether a browser Origin header names a loopback
// host — i.e. the page came from this machine, not from a site the operator
// visited. A missing port or a "localhost" name are both accepted.
func loopbackOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	if u.Host == "" {
		return false
	}
	host := u.Host
	if h, _, err := net.SplitHostPort(u.Host); err == nil {
		host = h
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// bearerToken pulls the credential out of an Authorization header, accepting
// the scheme case-insensitively as RFC 7235 requires.
func bearerToken(h string) (string, bool) {
	const scheme = "bearer "
	if len(h) <= len(scheme) || !strings.EqualFold(h[:len(scheme)], scheme) {
		return "", false
	}
	return strings.TrimSpace(h[len(scheme):]), true
}

// loopbackHost reports whether a request Host names a loopback interface.
func loopbackHost(hostport string) bool {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// serveMux routes every verb. Method patterns (Go 1.22+) make a wrong method a
// 405 and an unknown path a 404.
func serveMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /apply", handleApply)
	mux.HandleFunc("POST /diff", handleDiff)
	mux.HandleFunc("POST /matrix", handleMatrix)
	mux.HandleFunc("POST /matrix/irap", handleIRAP)
	mux.HandleFunc("POST /map", handleMap)
	mux.HandleFunc("POST /profile", handleProfile)
	mux.HandleFunc("POST /catalog", handleCatalog)
	mux.HandleFunc("POST /ssp", handleSSP)
	mux.HandleFunc("POST /findings", handleFindings)
	mux.HandleFunc("POST /report", handleReport)
	mux.HandleFunc("POST /publish", handlePublish)
	mux.HandleFunc("POST /trend", handleTrend)
	mux.HandleFunc("POST /remediate", handleRemediate)
	mux.HandleFunc("POST /components", handleComponents)
	mux.HandleFunc("POST /component-def", handleComponentDef)
	mux.HandleFunc("POST /assess", handleAssess)
	mux.HandleFunc("POST /legacy", handleLegacy)
	mux.HandleFunc("POST /validate", handleValidate)
	mux.HandleFunc("POST /resolve", handleResolve)
	mux.HandleFunc("POST /overdue", handleOverdue)
	mux.HandleFunc("POST /plan", handlePlan)
	mux.HandleFunc("POST /rollup", handleRollup)
	mux.HandleFunc("POST /stale", handleStale)
	mux.HandleFunc("POST /summarise", handleSummarise)
	mux.HandleFunc("POST /demo", handleDemo)
	mux.HandleFunc("GET /version", handleVersion)
	mux.HandleFunc("GET /fetch", handleFetch)
	mux.HandleFunc("GET /{$}", handleIndex)
	return mux
}

// ---- shared helpers ----

// decodeJSON reads exactly one JSON value from the body, bounded so a huge
// body cannot exhaust memory and a double-document body is rejected rather
// than silently truncated to the first value.
func decodeJSON(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(v); err != nil {
		return err
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return errors.New("request body must be a single JSON value")
	}
	return nil
}

// reqFormat normalises a request's format field, defaulting to json. It writes
// a 400 and returns ok=false for an unrecognised value.
func reqFormat(w http.ResponseWriter, got string, allowed ...string) (string, bool) {
	v := strings.ToLower(strings.TrimSpace(got))
	if v == "" {
		v = "json"
	}
	for _, a := range allowed {
		if v == a {
			return v, true
		}
	}
	apiError(w, http.StatusBadRequest, fmt.Errorf("invalid format %q (allowed: %s)", got, strings.Join(allowed, ", ")))
	return "", false
}

// apiError writes a JSON {"error": "..."} body with the given status.
//
// A 4xx is the caller's mistake, so the message is theirs to read. A 5xx is this
// server's or an upstream's failure, and its text can name cache paths and
// hosts the caller has no business seeing: the detail goes to our own stderr and
// the body carries a stable message.
func apiError(w http.ResponseWriter, code int, err error) {
	msg := err.Error()
	if code >= 500 {
		fmt.Fprintf(os.Stderr, "serve: %d: %v\n", code, err)
		msg = publicMessage(code)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	fmt.Fprintf(w, `{"error": %q}`, msg)
}

// publicMessage is what a client is told when the failure is ours.
func publicMessage(code int) string {
	switch code {
	case http.StatusBadGateway:
		return "upstream fetch failed"
	case http.StatusServiceUnavailable:
		return "server busy: too many concurrent requests"
	default:
		return "internal error"
	}
}

// writeResult writes data with the content type for the requested format.
func writeResult(w http.ResponseWriter, format string, data []byte) {
	switch format {
	case "text":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	case "csv":
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	case "jsonl":
		w.Header().Set("Content-Type", "application/x-ndjson")
	case "xlsx":
		w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	default:
		w.Header().Set("Content-Type", "application/json")
	}
	w.Write(data)
}

// serveStamp resolves the metadata.last-modified precedence (flag,
// SOURCE_DATE_EPOCH, then the deterministic sentinel) without the CLI's
// stderr note.
func serveStamp(explicit string) (string, error) {
	stamp, err := oscalmeta.Resolve(explicit)
	if err != nil {
		return "", err
	}
	return stamp.LastModified, nil
}

// controlDoc decodes a raw controls array.
func controlDoc(raw json.RawMessage) ([]oscal.Control, error) {
	var controls []oscal.Control
	if err := json.Unmarshal(raw, &controls); err != nil {
		return nil, fmt.Errorf("controls: %w", err)
	}
	return controls, nil
}

// catalogDoc decodes a raw OSCAL catalog document (the serve-side analogue of
// the CLI's readCatalog, which goes through ingest.CatalogFromBytes).
func catalogDoc(raw json.RawMessage) (oscal.Catalog, error) {
	if len(raw) == 0 {
		return oscal.Catalog{}, errors.New("catalog document is empty")
	}
	return ingest.CatalogFromBytes(raw)
}

// fetchArtifact downloads a resolved mirror artifact and returns its bytes,
// reusing the CLI's resolve + cache logic with a throwaway server cache dir.
// The caller resolves the selector first: an unknown selector is a client
// error (400), a failed download is an upstream error (502).
// serveCacheDir returns the API's download cache: under the user's cache
// directory, created 0700 so another account on the machine cannot read or seed
// the baselines the API serves.
func serveCacheDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("locate user cache dir: %w", err)
	}
	dir := filepath.Join(base, "oscal-cli", "serve")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	// MkdirAll leaves an existing directory's mode alone, and an earlier
	// version of this tool created it world-readable.
	if err := os.Chmod(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}

func fetchArtifact(art mirror.Artifact) ([]byte, error) {
	cache, err := serveCacheDir()
	if err != nil {
		return nil, err
	}
	path, err := mirror.Fetch(defaultRawBase, art, cache)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

// ---- handlers ----

// handleIndex serves the web UI — a static single-page front end over this
// same loopback API. The page itself lists every endpoint (the old index's
// job) and every persona, so opening http://127.0.0.1:<port>/ is the whole
// tool, not a route list.
func handleIndex(w http.ResponseWriter, r *http.Request) {
	data, err := webUI.ReadFile("webui/index.html")
	if err != nil {
		apiError(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(data)
}

type applyReq struct {
	Catalog        json.RawMessage  `json:"catalog"`
	Mirror         *mirror.Selector `json:"mirror"`
	Classification string           `json:"classification"`
	EssentialEight string           `json:"essential_eight"`
	Format         string           `json:"format"`
}

func handleApply(w http.ResponseWriter, r *http.Request) {
	var req applyReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "json", "text")
	if !ok {
		return
	}

	var cat oscal.Catalog
	mirrorResolved := false
	switch {
	case len(req.Catalog) > 0:
		var err error
		cat, err = ingest.CatalogFromBytes(req.Catalog)
		if err != nil {
			apiError(w, http.StatusBadRequest, err)
			return
		}
	case req.Mirror != nil:
		art, err := mirror.Resolve(*req.Mirror)
		if err != nil {
			apiError(w, http.StatusBadRequest, err)
			return
		}
		data, err := fetchArtifact(art)
		if err != nil {
			apiError(w, http.StatusBadGateway, err)
			return
		}
		cat, err = ingest.CatalogFromBytes(data)
		if err != nil {
			apiError(w, http.StatusBadGateway, err)
			return
		}
		// A resolved-profile catalog already IS the selected baseline.
		mirrorResolved = true
	default:
		apiError(w, http.StatusBadRequest, errors.New("need catalog or mirror"))
		return
	}

	var controls []oscal.Control
	if mirrorResolved {
		controls = cat.Catalog.Controls
	} else {
		controls = resolve.Apply(cat, resolve.Selector{Classification: req.Classification, EssentialEight: req.EssentialEight})
	}
	if format == "json" {
		data, err := render.ControlsJSON(controls)
		if err != nil {
			apiError(w, http.StatusInternalServerError, err)
			return
		}
		writeResult(w, format, data)
		return
	}
	var b strings.Builder
	writeApplyText(&b, controls)
	writeResult(w, format, []byte(b.String()))
}

type diffReq struct {
	Old    json.RawMessage `json:"old"`
	New    json.RawMessage `json:"new"`
	Format string          `json:"format"`
}

func handleDiff(w http.ResponseWriter, r *http.Request) {
	var req diffReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "json", "text")
	if !ok {
		return
	}
	oldC, err := ingest.CatalogFromBytes(req.Old)
	if err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("old: %w", err))
		return
	}
	newC, err := ingest.CatalogFromBytes(req.New)
	if err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("new: %w", err))
		return
	}
	res := diff.Catalog(oldC, newC)
	if format == "json" {
		data, err := diff.ResultJSON(res)
		if err != nil {
			apiError(w, http.StatusInternalServerError, err)
			return
		}
		writeResult(w, format, data)
		return
	}
	var b strings.Builder
	writeDiffText(&b, res)
	writeResult(w, format, []byte(b.String()))
}

type controlsReq struct {
	Controls json.RawMessage `json:"controls"`
	Format   string          `json:"format"`
}

func handleMatrix(w http.ResponseWriter, r *http.Request) {
	var req controlsReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "json", "csv", "text")
	if !ok {
		return
	}
	controls, err := controlDoc(req.Controls)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	switch format {
	case "json":
		data, err := render.MatrixJSON(controls, nil)
		if err != nil {
			apiError(w, http.StatusInternalServerError, err)
			return
		}
		writeResult(w, format, data)
	case "csv":
		writeResult(w, format, []byte(render.MatrixCSV(controls, nil)))
	default:
		writeResult(w, format, []byte(render.TraceabilityMatrix(controls)))
	}
}

type irapReq struct {
	Catalog  json.RawMessage `json:"catalog"`
	Controls json.RawMessage `json:"controls"`
	Format   string          `json:"format"`
}

func handleIRAP(w http.ResponseWriter, r *http.Request) {
	var req irapReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "json", "csv", "xlsx", "text")
	if !ok {
		return
	}
	var controls []oscal.Control
	switch {
	case len(req.Catalog) > 0:
		cat, err := ingest.CatalogFromBytes(req.Catalog)
		if err != nil {
			apiError(w, http.StatusBadRequest, err)
			return
		}
		controls = cat.Catalog.Controls
	case len(req.Controls) > 0:
		var err error
		controls, err = controlDoc(req.Controls)
		if err != nil {
			apiError(w, http.StatusBadRequest, err)
			return
		}
	default:
		apiError(w, http.StatusBadRequest, errors.New("need catalog or controls"))
		return
	}
	switch format {
	case "xlsx":
		data, err := render.IRAPXLSX(render.IRAPRows(controls))
		if err != nil {
			apiError(w, http.StatusInternalServerError, err)
			return
		}
		writeResult(w, format, data)
	case "json":
		data, err := render.IRAPJSON(controls)
		if err != nil {
			apiError(w, http.StatusInternalServerError, err)
			return
		}
		writeResult(w, format, data)
	case "csv":
		writeResult(w, format, []byte(render.IRAPCSV(controls)))
	default:
		writeResult(w, format, []byte(render.IRAPText(controls)))
	}
}

type mapReq struct {
	Controls json.RawMessage `json:"controls"`
	Policy   string          `json:"policy"`
	Format   string          `json:"format"`
}

func handleMap(w http.ResponseWriter, r *http.Request) {
	var req mapReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "json", "csv", "text", "oscal")
	if !ok {
		return
	}
	controls, err := controlDoc(req.Controls)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	if strings.TrimSpace(req.Policy) == "" {
		apiError(w, http.StatusBadRequest, errors.New("policy is required"))
		return
	}
	m, err := mapping.New(req.Policy)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	frameworks, err := m.All(controls)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	if format == "oscal" {
		// The OSCAL Mapping model: the portable, tool-neutral form of the
		// overlay this verb computes — the same document the CLI's
		// --format oscal emits, so a served cross-walk is interchangeable
		// with one authored at the shell.
		out, err := mappingdoc.Build(controls, frameworks, mappingdoc.Options{
			Title:     "ISM cross-framework overlay",
			Version:   "2026-12",
			Method:    mappingdoc.MethodAutomation,
			Status:    mappingdoc.StatusComplete,
			SourceRef: "ISM controls",
		})
		if err != nil {
			apiError(w, http.StatusInternalServerError, err)
			return
		}
		writeResult(w, format, out)
		return
	}
	switch format {
	case "json":
		data, err := render.MatrixJSON(controls, frameworks)
		if err != nil {
			apiError(w, http.StatusInternalServerError, err)
			return
		}
		writeResult(w, format, data)
	case "csv":
		writeResult(w, format, []byte(render.MatrixCSV(controls, frameworks)))
	default:
		writeResult(w, format, []byte(render.MappedTraceabilityMatrix(controls, frameworks)))
	}
}

type sspReq struct {
	Controls     json.RawMessage `json:"controls"`
	System       string          `json:"system"`
	Title        string          `json:"title"`
	Version      string          `json:"version"`
	Profile      string          `json:"profile"`
	Components   []ssp.Component `json:"components"`
	LastModified string          `json:"last_modified"`
	Format       string          `json:"format"`
}

func handleSSP(w http.ResponseWriter, r *http.Request) {
	var req sspReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "json", "text")
	if !ok {
		return
	}
	controls, err := controlDoc(req.Controls)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	stamp, err := serveStamp(req.LastModified)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	data, err := ssp.Build(controls, ssp.Options{
		SystemID:     req.System,
		Title:        req.Title,
		Version:      req.Version,
		Profile:      req.Profile,
		Components:   req.Components,
		LastModified: stamp,
	})
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	if format == "text" {
		text, err := ssp.Text(data)
		if err != nil {
			apiError(w, http.StatusInternalServerError, err)
			return
		}
		writeResult(w, format, []byte(text))
		return
	}
	writeResult(w, format, data)
}

type findingsReq struct {
	Catalog      json.RawMessage `json:"catalog"`
	Controls     json.RawMessage `json:"controls"`
	System       string          `json:"system"`
	Workbook     string          `json:"workbook"` // base64 .xlsx
	Title        string          `json:"title"`
	Version      string          `json:"version"`
	LastModified string          `json:"last_modified"`
	Poam         bool            `json:"poam"` // emit a plan of action and milestones
	// The assessment plan the workbook answers. Given, it constrains the rows
	// exactly as the CLI's --plan does; plan_href additionally records import-ap.
	Plan             json.RawMessage `json:"plan"`
	PlanHref         string          `json:"plan_href"`
	SSP              json.RawMessage `json:"ssp"`
	ExcludeInherited bool            `json:"exclude_inherited"`
	Format           string          `json:"format"`
}

func handleFindings(w http.ResponseWriter, r *http.Request) {
	var req findingsReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "json", "text")
	if !ok {
		return
	}
	wb, err := base64.StdEncoding.DecodeString(req.Workbook)
	if err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("workbook is not base64: %w", err))
		return
	}
	stamp, err := serveStamp(req.LastModified)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}

	// One pipeline, shared with the CLI: the API enforces the same plan scope
	// and inheritance rules, because a document is not more trustworthy for
	// having arrived over HTTP.
	res, err := runFindings(findingsInput{
		Catalog:          req.Catalog,
		Controls:         req.Controls,
		Workbook:         wb,
		WorkbookName:     "api",
		System:           req.System,
		Title:            req.Title,
		Version:          req.Version,
		Stamp:            stamp,
		Plan:             req.Plan,
		PlanHref:         req.PlanHref,
		SSP:              req.SSP,
		ExcludeInherited: req.ExcludeInherited,
		POAM:             req.Poam,
	})
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	for _, note := range res.Notes {
		w.Header().Add("X-Oscal-Note", note)
	}
	if req.Poam || format == "json" {
		writeResult(w, "json", res.Document)
		return
	}
	writeResult(w, format, []byte(res.Text))
}

type componentsReq struct {
	Register []components.RegisterComponent `json:"register"`
	State    []components.IacComponent      `json:"state"`
	Format   string                         `json:"format"`
}

func handleComponents(w http.ResponseWriter, r *http.Request) {
	var req componentsReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "json", "text")
	if !ok {
		return
	}
	res := components.Diff(req.Register, req.State)
	if format == "json" {
		data, err := components.ResultJSON(res)
		if err != nil {
			apiError(w, http.StatusInternalServerError, err)
			return
		}
		writeResult(w, format, data)
		return
	}
	var b strings.Builder
	writeComponentsText(&b, res)
	writeResult(w, format, []byte(b.String()))
}

type componentDefReq struct {
	Manifest     []componentdef.ManifestControl `json:"manifest"`
	Source       string                         `json:"source"`
	LastModified string                         `json:"last_modified"`
	Format       string                         `json:"format"`
}

func handleComponentDef(w http.ResponseWriter, r *http.Request) {
	var req componentDefReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "json", "jsonl", "text")
	if !ok {
		return
	}
	stamp, err := serveStamp(req.LastModified)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	doc, err := componentdef.BuildWith(req.Manifest, componentdef.BuildOptions{Source: req.Source, LastModified: stamp})
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	switch format {
	case "json":
		data, err := componentdef.DocumentJSON(doc)
		if err != nil {
			apiError(w, http.StatusInternalServerError, err)
			return
		}
		writeResult(w, format, data)
	case "jsonl":
		data, err := json.Marshal(doc)
		if err != nil {
			apiError(w, http.StatusInternalServerError, err)
			return
		}
		writeResult(w, format, data)
	default:
		var b strings.Builder
		writeComponentDefText(&b, doc)
		writeResult(w, format, []byte(b.String()))
	}
}

type assessReq struct {
	ComponentDefinition json.RawMessage `json:"component_definition"`
	Format              string          `json:"format"`
}

func handleAssess(w http.ResponseWriter, r *http.Request) {
	var req assessReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "xlsx", "json", "text")
	if !ok {
		return
	}
	reqs, err := componentdef.FlattenForAssessment(req.ComponentDefinition)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	switch format {
	case "xlsx":
		data, err := render.AssessorXLSX(reqs)
		if err != nil {
			apiError(w, http.StatusInternalServerError, err)
			return
		}
		writeResult(w, format, data)
	case "json":
		type row struct {
			Domain      string
			ControlID   string
			SourceID    string
			Source      string
			Description string
		}
		rows := []row{}
		for _, r := range reqs {
			rows = append(rows, row{r.Domain, r.ControlID, r.SourceID, r.Source, r.Description})
		}
		data, err := json.MarshalIndent(map[string]any{"rows": rows}, "", "  ")
		if err != nil {
			apiError(w, http.StatusInternalServerError, err)
			return
		}
		writeResult(w, format, data)
	default:
		var b strings.Builder
		writeAssessText(&b, reqs)
		writeResult(w, format, []byte(b.String()))
	}
}

type legacyReq struct {
	Rows      []legacy.RawRow `json:"rows"`
	Threshold *float64        `json:"threshold"` // nil = the CLI default 0.8
	Format    string          `json:"format"`
}

func handleLegacy(w http.ResponseWriter, r *http.Request) {
	var req legacyReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "text", "json", "controls")
	if !ok {
		return
	}
	threshold := 0.8
	if req.Threshold != nil {
		threshold = *req.Threshold
	}
	out, err := legacy.Normalize(req.Rows, legacy.Options{Threshold: threshold})
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	switch format {
	case "json":
		writeResult(w, format, []byte(out.JSON()))
	case "controls":
		controls, err := out.ToControls()
		if err != nil {
			apiError(w, http.StatusInternalServerError, err)
			return
		}
		data, err := json.MarshalIndent(controls, "", "  ")
		if err != nil {
			apiError(w, http.StatusInternalServerError, err)
			return
		}
		writeResult(w, format, data)
	default:
		var b strings.Builder
		writeLegacyText(&b, out, threshold)
		writeResult(w, format, []byte(b.String()))
	}
}

func handleValidate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Document json.RawMessage `json:"document"`
		Full     bool            `json:"full"`
		Format   string          `json:"format"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "json", "text")
	if !ok {
		return
	}
	res := validate.Validate(req.Document)
	if req.Full {
		strict := validate.FullValidate(req.Document)
		if strict.OK {
			res = strict
		} else {
			res.Problems = append(res.Problems, strict.Problems...)
			res.OK = false
			if res.Kind == "unknown" {
				res.Kind = strict.Kind
			}
		}
	}
	if format == "text" {
		text, err := validate.ProblemsText(res)
		if err != nil {
			apiError(w, http.StatusInternalServerError, err)
			return
		}
		writeResult(w, format, []byte(text))
		return
	}
	data, err := validate.ProblemsJSON(res)
	if err != nil {
		apiError(w, http.StatusInternalServerError, err)
		return
	}
	// The verdict travels in the body; there is no exit code to set.
	writeResult(w, format, data)
}

// handlePlan issues an assessment plan: the scope an assessor is asked to work
// to, importing the named system security plan.
type planReq struct {
	Catalog      json.RawMessage `json:"catalog"`
	Controls     json.RawMessage `json:"controls"`
	System       string          `json:"system"`
	SSP          string          `json:"ssp"`
	Title        string          `json:"title"`
	Version      string          `json:"version"`
	LastModified string          `json:"last_modified"`
	Format       string          `json:"format"`
}

func handlePlan(w http.ResponseWriter, r *http.Request) {
	var req planReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "json", "text")
	if !ok {
		return
	}
	var ids []string
	switch {
	case len(req.Catalog) > 0:
		cat, err := ingest.CatalogFromBytes(req.Catalog)
		if err != nil {
			apiError(w, http.StatusBadRequest, err)
			return
		}
		for _, c := range cat.Catalog.Controls {
			ids = append(ids, c.ID)
		}
	case len(req.Controls) > 0:
		controls, err := controlDoc(req.Controls)
		if err != nil {
			apiError(w, http.StatusBadRequest, err)
			return
		}
		for _, c := range controls {
			ids = append(ids, c.ID)
		}
	default:
		apiError(w, http.StatusBadRequest, errors.New("need catalog or controls"))
		return
	}
	stamp, err := serveStamp(req.LastModified)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	data, err := ap.Build(ap.Options{
		SystemID:     req.System,
		SSPHref:      req.SSP,
		ControlIDs:   ids,
		Title:        req.Title,
		Version:      req.Version,
		LastModified: stamp,
	})
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	if format == "text" {
		var b strings.Builder
		fmt.Fprintf(&b, "assessment plan for %s: %d control(s) in scope, importing %s\n", req.System, len(ids), req.SSP)
		writeResult(w, format, []byte(b.String()))
		return
	}
	writeResult(w, format, data)
}

// handleRollup summarises several assessment-results documents into one row per
// system.
type rollupReq struct {
	Ars []struct {
		Name string          `json:"name"`
		Data json.RawMessage `json:"data"`
	} `json:"ars"`
	Format string `json:"format"`
}

func handleRollup(w http.ResponseWriter, r *http.Request) {
	var req rollupReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "json", "csv", "text")
	if !ok {
		return
	}
	docs := make([]rollup.Document, 0, len(req.Ars))
	for _, a := range req.Ars {
		docs = append(docs, rollup.Document{Name: a.Name, Data: a.Data})
	}
	rows, err := rollup.Summarize(docs)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	var b strings.Builder
	if err := writeRollup(&b, rows, format); err != nil {
		apiError(w, http.StatusInternalServerError, err)
		return
	}
	writeResult(w, format, []byte(b.String()))
}

// handleStale compares the baseline version a plan recorded with the one now
// current. The verdict travels in the body (there is no exit code to set).
type staleReq struct {
	SSP    json.RawMessage `json:"ssp"`
	Latest string          `json:"latest"`
	Format string          `json:"format"`
}

func handleStale(w http.ResponseWriter, r *http.Request) {
	var req staleReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "json", "text")
	if !ok {
		return
	}
	recorded, err := sspBaselineVersion(req.SSP)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	behind := recorded == "" || recorded != req.Latest
	if format == "json" {
		out, err := json.MarshalIndent(struct {
			System   string `json:"system"`
			Recorded string `json:"recorded-baseline"`
			Latest   string `json:"latest-baseline"`
			Stale    bool   `json:"stale"`
		}{System: sspSystemID(req.SSP), Recorded: recorded, Latest: req.Latest, Stale: behind}, "", "  ")
		if err != nil {
			apiError(w, http.StatusInternalServerError, err)
			return
		}
		writeResult(w, format, out)
		return
	}
	var b strings.Builder
	writeStaleText(&b, recorded, req.Latest)
	writeResult(w, format, []byte(b.String()))
}

// summariseReq is the request body for POST /summarise. It mirrors the CLI's
// summarise verb: exactly one of catalog | controls, plus the output format.
type summariseReq struct {
	Catalog  json.RawMessage `json:"catalog"`
	Controls json.RawMessage `json:"controls"`
	Format   string          `json:"format"`
}

// handleSummarise renders a grouped catalogue (or a flat control array) as a
// human-readable framework summary — the wizard's "view the catalogue as a
// page" step. Same engine as the CLI summarise verb (render.ShieldAISummary),
// served over HTTP so the first artefact of the workflow is reachable.
func handleSummarise(w http.ResponseWriter, r *http.Request) {
	var req summariseReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "text", "json")
	if !ok {
		return
	}
	if len(req.Catalog) > 0 && len(req.Controls) > 0 {
		apiError(w, http.StatusBadRequest, errors.New("provide catalog or controls, not both"))
		return
	}
	if len(req.Catalog) == 0 && len(req.Controls) == 0 {
		apiError(w, http.StatusBadRequest, errors.New("summarise: catalog or controls required"))
		return
	}
	var ctrls []oscal.Control
	if len(req.Catalog) > 0 {
		sig, err := catalogDoc(req.Catalog)
		if err != nil {
			apiError(w, http.StatusBadRequest, err)
			return
		}
		ctrls = sig.Catalog.Controls
	} else {
		var err error
		ctrls, err = controlDoc(req.Controls)
		if err != nil {
			apiError(w, http.StatusBadRequest, err)
			return
		}
	}
	if format == "json" {
		out, err := render.ShieldAISummaryJSON(ctrls)
		if err != nil {
			apiError(w, http.StatusInternalServerError, err)
			return
		}
		writeResult(w, format, out)
		return
	}
	writeResult(w, format, []byte(render.ShieldAISummary(ctrls)))
}

// handleDemo runs the guided Meridian tour (demo/scripts/run-demo.sh) and
// streams its transcript — the six-hats "one-click guided demo" as a route,
// so a browser user can see the whole chain without a shell. The script is
// offline by default (it skips the network fetch verb) and resolves relative
// to the server's working directory (the repo root). It must be bounded: a
// missing script or a long-running/hung run degrades to a clean 4xx/500 text,
// never a wedged connection or silently truncated output.
func handleDemo(w http.ResponseWriter, r *http.Request) {
	script := "demo/scripts/run-demo.sh"
	if _, err := os.Stat(script); err != nil {
		apiError(w, http.StatusNotFound, fmt.Errorf("demo script not resolvable (run the server from the repo root): %v", err))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "bash", script)
	cmd.Dir = "." // repo root; the script computes its own REPO_ROOT
	// The script's output is streamed back to the caller, so the child must not
	// inherit the server's credentials: cmd.Env nil would pass CONFLUENCE_TOKEN
	// (and every other secret the server was started with) to `bash`.
	cmd.Env = demoEnv(os.Environ())
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		apiError(w, http.StatusGatewayTimeout, errors.New("demo timed out (90s bound); the run was aborted"))
		return
	}
	if err != nil {
		// The script builds the binary on the fly; if it is not present the
		// script prints a helpful "build first" line and exits non-zero.
		writeResult(w, "text", append(out, []byte("\n[demo exited: "+err.Error()+"]\n")...))
		return
	}
	writeResult(w, "text", out)
}

// handleVersion names the build, mirroring `oscal-cli version`.
func handleVersion(w http.ResponseWriter, r *http.Request) {
	writeResult(w, "text", []byte(fmt.Sprintf("oscal-cli %s (oscal %s, %s)\n",
		oscalmeta.ToolVersion, oscalmeta.OscalVersion, runtime.Version())))
}

// demoEnv filters the server's environment down to what the demo script needs.
// handleDemo runs a shell script and returns its output to the caller, so the
// child is given an environment with the server's credentials removed:
// inheriting CONFLUENCE_TOKEN would hand the publish credential to anything the
// script (or a stray debug line in it) prints.
func demoEnv(environ []string) []string {
	out := make([]string, 0, len(environ))
	for _, kv := range environ {
		name, _, _ := strings.Cut(kv, "=")
		if secretLike(name) {
			continue
		}
		out = append(out, kv)
	}
	return out
}

// secretLike reports whether an environment variable name is one a demo script
// has no business seeing. The match is on the NAME, not the value: a demo needs
// PATH and HOME, and never a credential.
func secretLike(name string) bool {
	u := strings.ToUpper(name)
	for _, s := range []string{"TOKEN", "SECRET", "PASSWORD", "PASSWD", "CREDENTIAL", "API_KEY", "APIKEY", "PRIVATE_KEY", "SSH_AUTH_SOCK"} {
		if strings.Contains(u, s) {
			return true
		}
	}
	return false
}

func handleFetch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	sel := mirror.Selector{
		Classification: q.Get("classification"),
		EssentialEight: q.Get("essential_eight"),
		Version:        q.Get("version"),
	}
	art, err := mirror.Resolve(sel)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	data, err := fetchArtifact(art)
	if err != nil {
		apiError(w, http.StatusBadGateway, err)
		return
	}
	writeResult(w, "json", data)
}

// reportReq is the report model's inputs. The rendered forms (md/html/docx/pdf)
// need a brand pack. Publish lives on /publish (a separate gated route), not on
// /report, so building a report and sending it to a system the firm does not
// own are never the same click.
type reportReq struct {
	AR      json.RawMessage `json:"ar"`
	Client  string          `json:"client"`
	Marking string          `json:"marking"`
	Title   string          `json:"title"`
	Brand   string          `json:"brand"`
	Format  string          `json:"format"`
}

func handleReport(w http.ResponseWriter, r *http.Request) {
	var req reportReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "json", "md", "html", "docx", "pdf")
	if !ok {
		return
	}
	if len(req.AR) == 0 {
		apiError(w, http.StatusBadRequest, errors.New("need ar: the assessment-results document"))
		return
	}
	m, err := report.Build(report.Options{
		AR: req.AR, ARName: "api",
		Client: req.Client, Marking: req.Marking, Title: req.Title,
	})
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	if format == "json" {
		out, err := json.Marshal(m)
		if err != nil {
			apiError(w, http.StatusInternalServerError, err)
			return
		}
		writeResult(w, format, out)
		return
	}
	// A rendered document needs a brand pack, resolved by name. The renderer
	// and the content type both come from the same helper the CLI uses, so a
	// served report is byte-for-byte what --format md would print.
	data, ct, err := serveRender(m, format, req.Brand)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	w.Header().Set("Content-Type", ct)
	w.Write(data)
}

// serveRender renders the report model into markdown/html/docx/pdf via a brand
// pack resolved by name. It returns the bytes and the content type.
func serveRender(m report.Model, format, brand string) ([]byte, string, error) {
	path, err := serveBrandPack(brand)
	if err != nil {
		return nil, "", err
	}
	b, err := docx.LoadBrand(path)
	if err != nil {
		return nil, "", err
	}
	m.Report.Provenance.Renderer = docx.Engine()
	m.Report.Provenance.Template = &report.Template{ID: b.ID, SHA256: refDigest(b.ReferenceDoc)}
	switch format {
	case "md":
		data, err := docx.Markdown(m, b)
		return data, "text/markdown", err
	case "html":
		data, err := docx.HTML(m, b)
		return data, "text/html", err
	case "docx":
		data, err := docx.Render(m, b)
		return data, "application/vnd.openxmlformats-officedocument.wordprocessingml.document", err
	case "pdf":
		engine, err := pdf.Select(pdf.Auto)
		if err != nil {
			return nil, "", err
		}
		m.Report.Provenance.Renderer += "+pdf/" + engine
		var data []byte
		if engine == pdf.Soffice {
			var d []byte
			if d, err = docx.Render(m, b); err == nil {
				data, err = pdf.FromDOCX(d)
			}
		} else {
			var md []byte
			if md, err = docx.Markdown(m, b); err == nil {
				data, err = pdf.FromMarkdown(md)
			}
		}
		return data, "application/pdf", err
	}
	return nil, "", fmt.Errorf("unhandled rendered format %q", format)
}

// brandNamePattern is what a brand pack name may look like over HTTP. The CLI
// (findBrandPack) also accepts a literal path, because an operator at a shell
// pointing at a custom pack is choosing a file on their own machine. An HTTP
// caller choosing a path is not: it makes the server open and parse any JSON it
// can read, and the parse error reports the server's working directory. So the
// API takes a NAME under report/brand/ and nothing else.
var brandNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

// serveBrandPack resolves a brand pack NAME (report/brand/<name>/brand.json,
// walking up towards the repo root). No path separators, no dots, no absolute
// paths: see brandNamePattern.
func serveBrandPack(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("a rendered report needs a brand pack (report/brand/<name>)")
	}
	if !brandNamePattern.MatchString(name) {
		return "", fmt.Errorf("invalid brand pack name %q: expected a name under report/brand/ (letters, digits, dash, underscore)", name)
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", errors.New("cannot resolve a brand pack: the server's working directory is unreadable")
	}
	for i := 0; i < 4; i++ {
		cand := filepath.Join(dir, "report", "brand", name, "brand.json")
		if st, serr := os.Stat(cand); serr == nil && !st.IsDir() {
			return cand, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("brand pack %q not found under report/brand/", name)
}

// findBrandPack resolves a brand pack name to its brand.json, searching
// report/brand/<name> relative to the server's working directory and walkings
// up towards the repo root. A value with a slash is taken as a literal path so
// a caller can point at a custom pack outside the repo.
func findBrandPack(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("a rendered report needs a brand pack (--brand/report/brand/<name>)")
	}
	if strings.Contains(name, "/") || strings.HasSuffix(name, ".json") {
		// a literal path: resolved against the working directory so a caller
		// can point at a custom pack outside the repo.
		if filepath.IsAbs(name) {
			return name, nil
		}
		wd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		return filepath.Join(wd, name), nil
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for i := 0; i < 4; i++ {
		cand := filepath.Join(dir, "report", "brand", name, "brand.json")
		if st, serr := os.Stat(cand); serr == nil && !st.IsDir() {
			return cand, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("brand pack %q not found under report/brand/ (looking from %s)", name, pwdOrEmpty())
}

// pwdOrEmpty is the working directory for an error message, or "" if it cannot
// be read (the resolution loop already handled the failure path).
func pwdOrEmpty() string {
	dir, err := os.Getwd()
	if err != nil {
		return "<unknown>"
	}
	return dir
}

type trendReq struct {
	Old    json.RawMessage `json:"old"`
	New    json.RawMessage `json:"new"`
	Format string          `json:"format"`
}

func handleTrend(w http.ResponseWriter, r *http.Request) {
	var req trendReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "json", "text")
	if !ok {
		return
	}
	if len(req.Old) == 0 || len(req.New) == 0 {
		apiError(w, http.StatusBadRequest, errors.New("need old and new: two assessment-results documents"))
		return
	}
	res, err := trend.Compare(req.Old, req.New)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	if format == "text" {
		var b strings.Builder
		writeTrendText(&b, res)
		writeResult(w, format, []byte(b.String()))
		return
	}
	out, err := json.Marshal(res)
	if err != nil {
		apiError(w, http.StatusInternalServerError, err)
		return
	}
	writeResult(w, "json", out)
}

type remediateReq struct {
	Poam         json.RawMessage `json:"poam"`
	Workbook     string          `json:"workbook"` // base64 .xlsx response sheet
	By           string          `json:"by"`
	LastModified string          `json:"last_modified"`
	Format       string          `json:"format"`
}

func handleRemediate(w http.ResponseWriter, r *http.Request) {
	var req remediateReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	if _, ok := reqFormat(w, req.Format, "json"); !ok {
		return
	}
	if len(req.Poam) == 0 || req.Workbook == "" {
		apiError(w, http.StatusBadRequest, errors.New("need poam and workbook"))
		return
	}
	wb, err := base64.StdEncoding.DecodeString(req.Workbook)
	if err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("workbook is not base64: %w", err))
		return
	}
	rows, err := remediate.ReadResponses(wb, "api")
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	stamp, err := serveStamp(req.LastModified)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	doc, res, err := remediate.Merge(remediate.Options{POAM: req.Poam, Stamp: stamp, By: req.By, Rows: rows})
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	out, err := json.Marshal(map[string]any{"document": json.RawMessage(doc), "summary": res})
	if err != nil {
		apiError(w, http.StatusInternalServerError, err)
		return
	}
	writeResult(w, "json", out)
}

// resolveReq is /resolve's body: a profile plus the documents (catalogues or
// nested profiles) it imports, keyed by href. Documents travel in the request,
// matching the serve convention, and resolve.MapLoader turns the map into the
// same nested-profile-aware, cycle-guarded import resolution the CLI gets from
// disk.
type resolveReq struct {
	Profile    json.RawMessage            `json:"profile"`
	Catalogues map[string]json.RawMessage `json:"catalogues"`
	Format     string                     `json:"format"`
}

func handleResolve(w http.ResponseWriter, r *http.Request) {
	var req resolveReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "json", "text")
	if !ok {
		return
	}
	if len(req.Profile) == 0 {
		apiError(w, http.StatusBadRequest, errors.New("need profile: the OSCAL profile to resolve"))
		return
	}
	var profile resolve.Profile
	if err := json.Unmarshal(req.Profile, &profile); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("parse profile: %w", err))
		return
	}
	if len(profile.Profile.Imports) == 0 {
		apiError(w, http.StatusBadRequest, errors.New("profile has no imports to resolve"))
		return
	}
	// Every import href the profile names must be present, including any it
	// reaches through a nested profile; MapLoader errors on a missing href
	// (never a silent empty contribution).
	docs := make(map[string][]byte, len(req.Catalogues))
	for href, c := range req.Catalogues {
		docs[href] = c
	}

	// A deterministic catalog identity: the same profile document always
	// yields the same resolved catalog uuid (byte-identical output), the
	// engine's identity scheme.
	controls, err := resolve.Resolve(profile, resolve.MapLoader(docs))
	if err != nil {
		// Missing import, circular profile, or a strict engine rule — all the
		// caller's data problems, so 400 with the message to read.
		apiError(w, http.StatusBadRequest, err)
		return
	}

	if format == "text" {
		writeResult(w, format, []byte(render.ControlListText(controls)))
		return
	}
	out, err := resolvedCatalogJSON(string(req.Profile), profile.Profile.Metadata, profile.Profile.Merge, controls)
	if err != nil {
		apiError(w, http.StatusInternalServerError, err)
		return
	}
	writeResult(w, format, out)
}

// overdueReq is /overdue's body: the POA&M document, an optional as-of date,
// and the output format. There is no exit code over HTTP, so the verdict
// travels as a JSON (or text) body.
type overdueReq struct {
	Poam   json.RawMessage `json:"poam"`
	AsOf   string          `json:"as_of"`
	Format string          `json:"format"`
}

func handleOverdue(w http.ResponseWriter, r *http.Request) {
	var req overdueReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "json", "text")
	if !ok {
		return
	}
	if len(req.Poam) == 0 {
		apiError(w, http.StatusBadRequest, errors.New("need poam: the plan of action and milestones to read"))
		return
	}
	day, err := overdueDay(req.AsOf)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	late, err := poam.Overdue(req.Poam, day)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}

	if format == "text" {
		var b strings.Builder
		if len(late) == 0 {
			fmt.Fprintf(&b, "no risk is past its deadline as of %s\n", day.Format("2006-01-02"))
		} else {
			fmt.Fprintf(&b, "%d risk(s) past their deadline as of %s\n", len(late), day.Format("2006-01-02"))
			for _, risk := range late {
				fmt.Fprintf(&b, "  %s	%s	%s	%s	%s	%d\n",
					risk.ControlID, dashIfEmpty(risk.Owner), risk.Status,
					dashIfEmpty(risk.Severity), risk.Deadline, risk.DaysLate)
			}
		}
		writeResult(w, format, []byte(b.String()))
		return
	}
	out, err := json.MarshalIndent(map[string]any{
		"as_of":   day.Format("2006-01-02"),
		"overdue": late,
		"count":   len(late),
	}, "", "  ")
	if err != nil {
		apiError(w, http.StatusInternalServerError, err)
		return
	}
	writeResult(w, format, out)
}

// profileReq is /profile's body: the source catalogue document, the workspace
// catalogue id the profile's import will reference, the profile identity, and
// the control pick list.
type profileReq struct {
	Catalog    json.RawMessage `json:"catalog"`
	CatalogID  string          `json:"catalog_id"`
	Title      string          `json:"title"`
	Version    string          `json:"version"`
	ControlIDs []string        `json:"control_ids"`
	Format     string          `json:"format"`

	// Multi-catalogue pick-set: when Catalogues is non-empty the single
	// catalog/control_ids fields are ignored and each entry becomes one import
	// (the wizard's "pick several catalogues" flow). Bespoke carries an
	// optional companion catalogue whose controls are all selected — the legal
	// home for "additional bespoke controls".
	Catalogues []profileCatalogueReq `json:"catalogues,omitempty"`
	Bespoke    *profileBespokeReq    `json:"bespoke,omitempty"`
}

type profileCatalogueReq struct {
	Catalog    json.RawMessage `json:"catalog"`
	CatalogID  string          `json:"catalog_id"`
	ControlIDs []string        `json:"control_ids"`
}

type profileBespokeReq struct {
	Catalog   json.RawMessage `json:"catalog"`
	CatalogID string          `json:"catalog_id"`

	// Title is the companion catalogue's metadata.title when built from typed
	// controls (optional; defaults to "Bespoke controls").
	Title string `json:"title,omitempty"`

	// Controls is the typed-bespoke path: a list of organisation-specific
	// {id,title,prose} controls the server turns into a real companion
	// catalogue (instead of pasting one). The webui preference; the CLI's
	// --bespoke-controls is its shell twin, sharing catalogFromControls. Prose becomes
	// each control's statement part.
	Controls []struct {
		ID    string `json:"id"`
		Title string `json:"title"`
		Prose string `json:"prose,omitempty"`
	} `json:"controls,omitempty"`
}

// handleProfile authors an OSCAL profile from a catalogue document in the body
// and a control pick list — the author half of the author/resolve symmetry over
// HTTP. The anti-dangling gate applies exactly as on the CLI: a picked control
// the catalogue does not carry is a 400, never a silently-broken profile. The
// import href is the caller's workspace catalogue id, so the profile points at
// the workspace document rather than a disk sibling.
func handleProfile(w http.ResponseWriter, r *http.Request) {
	var req profileReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "json")
	if !ok {
		return
	}
	if req.Title == "" || req.Version == "" {
		apiError(w, http.StatusBadRequest, errors.New("need title and version"))
		return
	}

	// Multi-catalogue pick-set: each entry becomes one import (in order) with
	// its own control pick, plus an optional bespoke companion catalogue whose
	// controls are all selected.
	if len(req.Catalogues) > 0 {
		picks := ProfilePicks{Title: req.Title, Version: req.Version}
		for _, c := range req.Catalogues {
			if string(c.Catalog) == "" || c.CatalogID == "" {
				apiError(w, http.StatusBadRequest, errors.New("catalogues: each pick needs catalog and catalog_id"))
				return
			}
			picks.Catalogues = append(picks.Catalogues, CataloguePick{
				Href:       c.CatalogID,
				Data:       c.Catalog,
				ControlIDs: c.ControlIDs, // empty = the whole baseline
			})
		}
		if req.Bespoke != nil {
			if req.Bespoke.CatalogID == "" {
				apiError(w, http.StatusBadRequest, errors.New("bespoke: needs catalog_id"))
				return
			}
			picks.Bespoke = &BespokePick{Href: req.Bespoke.CatalogID}
			switch {
			case len(req.Bespoke.Controls) > 0:
				// Typed-bespoke path (the webui/CLI --bespoke-controls twin): the
				// server builds the companion catalogue from the typed controls.
				controls := make([]bespokeControl, 0, len(req.Bespoke.Controls))
				for _, c := range req.Bespoke.Controls {
					controls = append(controls, bespokeControl{ID: c.ID, Title: c.Title, Prose: c.Prose})
				}
				doc, err := catalogFromControls(req.Bespoke.CatalogID, req.Bespoke.Title, controls)
				if err != nil {
					apiError(w, http.StatusBadRequest, err)
					return
				}
				picks.Bespoke.Data = doc
			case string(req.Bespoke.Catalog) != "":
				picks.Bespoke.Data = req.Bespoke.Catalog
			default:
				apiError(w, http.StatusBadRequest, errors.New("bespoke: needs catalog or controls"))
				return
			}
		}
		data, err := profileAuthorMultiFromBytes(picks)
		if err != nil {
			apiError(w, http.StatusBadRequest, err)
			return
		}
		writeResult(w, format, data)
		return
	}

	// Single-catalogue mode (legacy): one catalog + control_ids.
	if len(req.Catalog) == 0 {
		apiError(w, http.StatusBadRequest, errors.New("need catalog: the source catalogue document"))
		return
	}
	if req.CatalogID == "" {
		apiError(w, http.StatusBadRequest, errors.New("need catalog_id: the workspace id this catalogue is known by"))
		return
	}
	if len(req.ControlIDs) == 0 {
		apiError(w, http.StatusBadRequest, errors.New("at least one control_id is required"))
		return
	}
	data, err := profileAuthorFromBytes(req.Catalog, ProfileOptions{
		Catalog:    req.CatalogID,
		CatalogID:  req.CatalogID,
		Title:      req.Title,
		Version:    req.Version,
		ControlIDs: req.ControlIDs,
	})
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	writeResult(w, format, data)
}

// catalogReq is /catalog's body: the from-scratch authoring request. The
// wizard's "Build a catalogue" mode (and the CLI's `oscal-cli catalog` verb)
// both turn a typed control list into a schema-valid catalog via the shared
// catalogFromControls builder, so prose lands in statement parts identically.
type catalogReq struct {
	Title    string `json:"title"`
	Seed     string `json:"seed,omitempty"`
	Controls []struct {
		ID    string `json:"id"`
		Title string `json:"title"`
		Prose string `json:"prose,omitempty"`
	} `json:"controls"`
}

func handleCatalog(w http.ResponseWriter, r *http.Request) {
	var req catalogReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	if req.Title == "" {
		apiError(w, http.StatusBadRequest, errors.New("need title: the catalog's metadata.title"))
		return
	}
	if len(req.Controls) == 0 {
		apiError(w, http.StatusBadRequest, errors.New("need controls: at least one {id,title,prose} control"))
		return
	}
	controls := make([]bespokeControl, 0, len(req.Controls))
	for _, c := range req.Controls {
		if c.ID == "" {
			apiError(w, http.StatusBadRequest, errors.New("each control needs an id"))
			return
		}
		controls = append(controls, bespokeControl{ID: c.ID, Title: c.Title, Prose: c.Prose})
	}
	data, err := catalogFromControls(req.Seed, req.Title, controls)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	writeResult(w, "json", data)
}

// publishReq is /publish's body. The API token is deliberately NOT a field:
// it comes from the CONFLUENCE_TOKEN environment variable on the server, so a
// credential never passes through a browser body, history or autocomplete.
//
// Two more things are server configuration rather than request fields, because
// each one aimed a server-held secret at a caller-chosen place:
//   - the Confluence base URL is CONFLUENCE_BASE in the server's environment. A
//     body-supplied base was the target of the network call, and every call
//     carries the token in a Basic-auth header — so the body could post the
//     server's credential to any host it liked.
//   - the publish record path is derived under the server's cache directory. A
//     body-supplied "state" was written to (and read back from) whatever path
//     the caller named.
type publishReq struct {
	AR     json.RawMessage `json:"ar"`
	Brand  string          `json:"brand"`
	Space  string          `json:"space"`
	Base   string          `json:"base"`  // optional; must match CONFLUENCE_BASE if given
	Email  string          `json:"email"` // optional; CONFLUENCE_EMAIL env is preferred
	Title  string          `json:"title"`
	DryRun bool            `json:"dry_run"`
	Format string          `json:"format"`
}

// publishArmed holds the content-shas a dry-run has shown the operator, so a
// confirm cannot claim "I saw the plan" for content it never saw. This is the
// HTTP-gate analogue of the CLI's --dry-run: stateless HTTP cannot prove a
// prior step, but an in-memory arming record makes the confirm require an
// explicit dry-run of the exact content first, while the serve process lives.
//
// The table is bounded and expiring: every dry-run inserts an entry and only a
// successful confirm removes one, so without a cap any loopback caller grows it
// without limit, and without a TTL a rehearsal nobody confirmed lives forever.
var publishArmed = struct {
	sync.Mutex
	content map[string]time.Time
}{content: make(map[string]time.Time)}

const (
	// publishArmMax is the most dry-runs that may be armed at once. When the
	// table is full a new dry-run is refused (429) rather than evicting an
	// entry the operator may still be about to confirm.
	publishArmMax = 256
	// publishArmTTL is how long a dry-run stays armed. A rehearsal the
	// operator walked away from should not remain confirmable indefinitely.
	publishArmTTL = 15 * time.Minute
	// maxPublishTitle is the longest title a publish may carry. Confluence
	// caps page titles at 255 characters and the record filename adds a
	// digest suffix, so anything longer is refused before a plan is built.
	maxPublishTitle = 250
)

// armPublish records content as seen (ok=true), or reports that the table is
// full (ok=false). Expired entries are dropped on the way in.
func armPublish(sum string) bool {
	now := time.Now()
	publishArmed.Lock()
	defer publishArmed.Unlock()
	for k, t := range publishArmed.content {
		if now.Sub(t) > publishArmTTL {
			delete(publishArmed.content, k)
		}
	}
	if _, ok := publishArmed.content[sum]; !ok && len(publishArmed.content) >= publishArmMax {
		return false
	}
	publishArmed.content[sum] = now
	return true
}

// isArmed reports whether content was dry-run recently.
func isArmed(sum string) bool {
	publishArmed.Lock()
	defer publishArmed.Unlock()
	t, ok := publishArmed.content[sum]
	if !ok {
		return false
	}
	return time.Since(t) <= publishArmTTL
}

// handlePublish is the gated publish. A dry_run builds the page body and arms
// its content sha (no token, nothing written). A confirm requires (a) a prior
// dry-run of that exact content (the arming gate) and (b) a server-side
// CONFLUENCE_TOKEN; both are enforced before any network call.
func handlePublish(w http.ResponseWriter, r *http.Request) {
	var req publishReq
	if err := decodeJSON(w, r, &req); err != nil {
		apiError(w, http.StatusBadRequest, fmt.Errorf("decode: %w", err))
		return
	}
	format, ok := reqFormat(w, req.Format, "json")
	if !ok {
		return
	}
	if len(req.AR) == 0 {
		apiError(w, http.StatusBadRequest, errors.New("need ar: the assessment-results document"))
		return
	}
	if req.Space == "" {
		apiError(w, http.StatusBadRequest, errors.New("need space (Confluence space key)"))
		return
	}
	// The publish target is the operator's CONFLUENCE_BASE, never the request's
	// base: the body's value is at most a claim to be checked. A caller echoing
	// the configured base is fine; any other host is refused before a dry-run
	// plan can name it as the destination.
	configuredBase, baseErr := publishBase()
	if req.Base != "" && baseErr == nil && !sameBase(req.Base, configuredBase) {
		apiError(w, http.StatusForbidden, errors.New("base does not match the server's configured CONFLUENCE_BASE: the publish target is server configuration, not a request field"))
		return
	}
	m, err := report.Build(report.Options{AR: req.AR, ARName: "api"})
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	path, err := serveBrandPack(req.Brand)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	b, err := docx.LoadBrand(path)
	if err != nil {
		apiError(w, http.StatusBadRequest, err)
		return
	}
	body, err := docx.Fragment(m, b)
	if err != nil {
		apiError(w, http.StatusInternalServerError, err)
		return
	}
	title := req.Title
	if title == "" {
		title = m.Report.Title
	}
	sum := digest.Bytes(body)
	// The title is a Confluence page title and a component of the record's
	// filename; an over-long one used to be accepted here and then fail at the
	// record write (ENAMETOOLONG, reported as an opaque 502) — or be rejected
	// by Confluence after the dry-run said the publish was fine. Refuse it in
	// the body check instead.
	if len(title) > maxPublishTitle {
		apiError(w, http.StatusBadRequest, fmt.Errorf("title is %d characters; the limit is %d", len(title), maxPublishTitle))
		return
	}
	target := "(not configured: set CONFLUENCE_BASE in the serve environment)"
	if baseErr == nil {
		target = configuredBase
	}
	plan := map[string]any{
		"would_publish":    title,
		"space":            req.Space,
		"base":             target,
		"body_bytes":       len(body),
		"content_sha256":   sum,
		"confirm_required": "a prior dry-run of this exact content, plus CONFLUENCE_TOKEN and CONFLUENCE_BASE set in the server's environment",
	}

	if req.DryRun {
		// Armed now: only this exact content can be confirmed, and only while
		// the bounded table has room for it.
		if !armPublish(sum) {
			w.Header().Set("Retry-After", "60")
			apiError(w, http.StatusTooManyRequests, errors.New("too many armed dry-runs: confirm the content you mean to publish before rehearsing more"))
			return
		}
		out, err := json.MarshalIndent(plan, "", "  ")
		if err != nil {
			apiError(w, http.StatusInternalServerError, err)
			return
		}
		writeResult(w, format, out)
		return
	}

	// Confirm. The gates are all before any network call.
	if !isArmed(sum) {
		apiError(w, http.StatusForbidden, errors.New("content was not dry-run first: run a dry_run of this exact content before confirming"))
		return
	}
	token := os.Getenv("CONFLUENCE_TOKEN")
	if token == "" {
		apiError(w, http.StatusForbidden, errors.New("no CONFLUENCE_TOKEN in the serve environment: the publish credential comes from the server env, never the request body"))
		return
	}
	email := req.Email
	if email == "" {
		email = os.Getenv("CONFLUENCE_EMAIL")
	}
	if email == "" {
		apiError(w, http.StatusForbidden, errors.New("no account email: pass email in the body or set CONFLUENCE_EMAIL in the serve environment"))
		return
	}
	if baseErr != nil {
		apiError(w, http.StatusForbidden, baseErr)
		return
	}

	state, err := publishRecordPath(title)
	if err != nil {
		apiError(w, http.StatusInternalServerError, err)
		return
	}
	outcome, err := confluence.Publish(confluence.Client{Base: configuredBase, Email: email, Token: token}, confluence.Request{
		Space: req.Space, Title: title, Body: string(body), State: state,
	})
	if err != nil {
		apiError(w, http.StatusBadGateway, err)
		return
	}
	// The confirm consumed the arming record: the next publish needs a fresh
	// dry-run, which after any content change is the safe behaviour anyway.
	publishArmed.Lock()
	delete(publishArmed.content, sum)
	publishArmed.Unlock()
	out, err := json.MarshalIndent(map[string]any{
		"action": outcome.Action, "page_id": outcome.PageID, "url": outcome.URL,
	}, "", "  ")
	if err != nil {
		apiError(w, http.StatusInternalServerError, err)
		return
	}
	writeResult(w, format, out)
}

// sanitizeID makes a title safe to use as a filename component for the
// publish-record cache path.
func sanitizeID(s string) string {
	var b strings.Builder
	for _, c := range s {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' {
			b.WriteRune(c)
		} else {
			b.WriteRune('_')
		}
	}
	out := strings.Trim(b.String(), "_")
	if out == "" || out == "." || out == ".." {
		return "untitled"
	}
	return out
}

// publishBase returns the Confluence site the server publishes to.
//
// It is ALWAYS the operator's CONFLUENCE_BASE and never a request field: every
// call carries the server's token in a Basic-auth header, so a caller-supplied
// base turns one request body into "post the publish credential to my host".
// A base without https would put that credential on the wire in clear text, so
// only https (or plain http to this machine, for a local stand-in) is accepted.
func publishBase() (string, error) {
	base := strings.TrimSpace(os.Getenv("CONFLUENCE_BASE"))
	if base == "" {
		return "", errors.New("publish target not configured: set CONFLUENCE_BASE in the serve environment (a base in the request body is never the target)")
	}
	u, err := url.Parse(base)
	if err != nil || u.Host == "" {
		return "", errors.New("CONFLUENCE_BASE is not an absolute URL")
	}
	if u.Scheme == "https" {
		return strings.TrimRight(base, "/"), nil
	}
	if u.Scheme == "http" && loopbackHost(u.Host) {
		return strings.TrimRight(base, "/"), nil
	}
	return "", fmt.Errorf("CONFLUENCE_BASE must be https, got scheme %q: the API token is sent with every request", u.Scheme)
}

// sameBase reports whether two base URLs name the same site (scheme, host and
// path, trailing slash ignored). It lets a caller echo the configured base back
// while refusing every other host, including one spelled with userinfo or a
// different case.
func sameBase(a, b string) bool {
	ua, erra := url.Parse(strings.TrimSpace(a))
	ub, errb := url.Parse(strings.TrimSpace(b))
	if erra != nil || errb != nil || ua.Host == "" || ub.Host == "" {
		return false
	}
	return strings.EqualFold(ua.Scheme, ub.Scheme) &&
		strings.EqualFold(ua.Host, ub.Host) &&
		strings.TrimRight(ua.Path, "/") == strings.TrimRight(ub.Path, "/")
}

// publishRecordPath is where the publish record for a title lives. It is always
// inside the server's own cache directory: the path used to be a request field
// ("state"), which made the server write attacker-influenced JSON to any path
// the caller named and read that same path back as a publish record.
//
// The name is the sanitised title PLUS a digest of the exact title. sanitizeID
// is lossy (every punctuation character becomes "_"), so "Report: Q3" and
// "Report  Q3" sanitise identically; keyed on the lossy form alone the second
// publish read the first title's record and answered "unchanged" for a page it
// never created, skipping the third-party title-collision check on the way.
func publishRecordPath(title string) (string, error) {
	dir, err := serveCacheDir()
	if err != nil {
		return "", err
	}
	dir = filepath.Join(dir, "publish")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	base := sanitizeID(title)
	if len(base) > 200 {
		base = base[:200]
	}
	path := filepath.Join(dir, base+"-"+digest.Bytes([]byte(title))[:12]+".json")
	if _, err := os.Stat(path); err == nil {
		return path, nil
	}
	// A record written before the digest suffix existed: adopt it when it names
	// this exact title, so pages published by an earlier release stay
	// updatable instead of becoming untouchable ("a page ... exists ... no
	// publish record").
	legacy := filepath.Join(dir, sanitizeID(title)+".json")
	if rec, ok := recordTitle(legacy); ok && rec == title {
		return legacy, nil
	}
	return path, nil
}

// recordTitle reads the title an existing publish record names.
func recordTitle(path string) (string, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	var rec struct {
		Title string `json:"title"`
	}
	if err := json.Unmarshal(data, &rec); err != nil {
		return "", false
	}
	return rec.Title, true
}

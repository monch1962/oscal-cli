// Command oscal-cli is a thin, demo-grade OSCAL toolchain for the
// OSCAL-for-Australia approach: it ingests an ISM OSCAL catalog, applies a
// classification / Essential Eight baseline, computes a quarterly ISM delta,
// and renders an author-facing traceability matrix.
//
// Verbs:
//
//	apply   --catalog FILE --classification C [--essential-eight ML] [--format text|json]
//	apply   --mirror --classification C [--version TAG] [--out DIR] [--base URL]
//	                                                                      fetch + list from the live ISM mirror
//	diff    --old FILE --new FILE [--format text|json]                  control-level ISM delta
//	matrix  --controls FILE [--format text|json|csv]                    render traceability matrix
//	matrix  --irap --catalog FILE | --controls FILE [--format text|json|csv|xlsx] [--out PATH]
//	                                                                     emit an IRAP control-matrix scaffold (xlsx is a protected workbook; --out required)
//	pack    --catalog FILE [--format text|json|csv|xlsx] [--out PATH]    emit a reviewer-editable evidence-pack scaffold from a resolved composite catalog (xlsx --out required)
//	map     --controls FILE --policy FILE [--format text|json|csv|oscal]  evaluate Rego overlay policy (oscal: emit an OSCAL Mapping document)
//	ssp     --controls FILE --system NAME [--title T] [--version V] [--profile HREF] [--components name=uuid,...]
//	                                                                     emit an OSCAL System Security Plan from a control inventory
//	ssp     --controls FILE --system NAME --component-def FILE [--capability NAME] [--format json|text]
//	                                                                     compose the plan's system-components from an authored component-definition
//	findings --controls FILE | --catalog FILE --system NAME --input wb.xlsx [--title T] [--version V] [--format json|text]
//	                                                                     ingest a populated IRAP scaffold workbook -> OSCAL assessment-results
//	components --register FILE --state FILE [--format text|json]         diff a governed component register against an IaC snapshot
//	component-def --dir TREE [--provider NAME] [--source URI] [--format json|jsonl|text]
//	                                                                     author a component-definition per provider from a service-type tree
//	component-def --manifest FILE [--source URI] [--format json|jsonl|text]
//	                                                                     (compatibility) author from a flat manifest array
//	fetch   --classification C [--essential-eight ML] [--version TAG] [--out DIR] [--base URL]
//	                                                                     download a resolved ISM catalog
//	validate --file FILE [--format text|json] [--full]                               structural conformance check (--full: against the pinned NIST schema)
//	                                                                    (catalog, SSP, component-definition, assessment-results)
//	resolve --profile FILE [--format text|json]                         combine several catalogues into one assessed control list
//	catalog --file FILE --title T [--out PATH]   build a catalogue from your typed/pasted controls
//	profile --catalog FILE --controls id1,id2 --title T --version V [--out PATH]
//	                                                                     author an OSCAL profile (author half of the author/resolve symmetry)
//	self-assess --catalog FILE --target sp-1|sp-2|sp-3 --system NAME [--statuses FILE] [--plan PATH --ssp HREF | --rollup | --out PATH]
//	                                                                     score your own controls against an AESCSF Security Profile
//	assess   --component-def FILE [--format xlsx|json|text] [--out PATH]  harvest a component-definition's hardening controls into an assessor scaffold workbook (xlsx requires --out)
//	legacy   --input FILE [--threshold F] [--format text|json|controls] normalize adapter rows
//	legacy   --connector xlsx|pdf --input FILE [--threshold F]          extract rows from a workbook/PDF, then normalize
//
// It is intentionally demo-grade: it proves the spine, not a GRC platform.
package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/monch1962/oscal-cli/internal/digest"
	"github.com/monch1962/oscal-cli/internal/remediate"
	"github.com/monch1962/oscal-cli/internal/trend"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/monch1962/oscal-cli/internal/aescsf"
	"github.com/monch1962/oscal-cli/internal/ap"
	"github.com/monch1962/oscal-cli/internal/ar"
	"github.com/monch1962/oscal-cli/internal/componentdef"
	"github.com/monch1962/oscal-cli/internal/components"
	"github.com/monch1962/oscal-cli/internal/diff"
	"github.com/monch1962/oscal-cli/internal/findingsxlsx"
	"github.com/monch1962/oscal-cli/internal/ingest"
	"github.com/monch1962/oscal-cli/internal/legacy"
	"github.com/monch1962/oscal-cli/internal/legacypdf"
	"github.com/monch1962/oscal-cli/internal/legacyxlsx"
	"github.com/monch1962/oscal-cli/internal/mapping"
	"github.com/monch1962/oscal-cli/internal/mappingdoc"
	"github.com/monch1962/oscal-cli/internal/mirror"
	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/oscalmeta"
	"github.com/monch1962/oscal-cli/internal/poam"
	"github.com/monch1962/oscal-cli/internal/render"
	"github.com/monch1962/oscal-cli/internal/resolve"
	"github.com/monch1962/oscal-cli/internal/rollup"
	"github.com/monch1962/oscal-cli/internal/ssp"
	"github.com/monch1962/oscal-cli/internal/validate"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "apply":
		cmdApply(os.Args[2:])
	case "resolve":
		cmdResolve(os.Args[2:])
	case "diff":
		cmdDiff(os.Args[2:])
	case "matrix":
		cmdMatrix(os.Args[2:])
	case "pack":
		cmdPack(os.Args[2:])
	case "summarise":
		cmdSummarise(os.Args[2:])
	case "ssp":
		cmdSSP(os.Args[2:])
	case "findings":
		cmdFindings(os.Args[2:])
	case "components":
		cmdComponents(os.Args[2:])
	case "component-def":
		cmdComponentDef(os.Args[2:])
	case "map":
		cmdMap(os.Args[2:])
	case "validate":
		cmdValidate(os.Args[2:])
	case "self-assess":
		cmdSelfAssess(os.Args[2:])
	case "assess":
		cmdAssess(os.Args[2:])
	case "legacy":
		cmdLegacy(os.Args[2:])
	case "fetch":
		cmdFetch(os.Args[2:])
	case "serve":
		cmdServe(os.Args[2:])
	case "version":
		cmdVersion()
	case "stale":
		cmdStale(os.Args[2:])
	case "plan":
		cmdPlan(os.Args[2:])
	case "rollup":
		cmdRollup(os.Args[2:])
	case "trend":
		cmdTrend(os.Args[2:])
	case "remediate":
		cmdRemediate(os.Args[2:])
	case "overdue":
		cmdOverdue(os.Args[2:])
	case "report":
		cmdReport(os.Args[2:])
	case "publish":
		cmdPublish(os.Args[2:])
	case "profile":
		cmdProfile(os.Args[2:])
	case "catalog":
		cmdCatalog(os.Args[2:])
	case "help", "-h", "--help":
		usageFor(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "unknown verb %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

const usageText = `oscal-cli — OSCAL-for-Australia demo toolchain

First, the one thing to know:
  OSCAL is a NIST data format for exchanging compliance documents. This tool
  reads, writes and validates those documents for you. You do not need to know
  the format to read the outputs — every verb prints plain text by default.
  Think of the pieces as:
    catalog           = your control library
    profile           = your chosen baseline
    system security plan (SSP) = your security story
    assessment-results        = your audit trail
    plan of action & milestones (POA&M) = your remediation list

What do you want to do?
    get a fillable audit workbook for an assessor   -> assess --format xlsx
    see which baselines your controls map to        -> map
    produce a human page from a control list        -> summarise
    know whether a document is well-formed          -> validate
    turn a filled workbook into your audit trail    -> findings
    build the client report from the results        -> report

Classification: --classification selects a baseline, it is not semantically
    validated. The classification bands this tool knows:
    OFFICIAL, OFFICIAL:Sensitive, PROTECTED, SECRET, TOP_SECRET (case-insensitive).

Usage: any FILE/URL arg is a local path, an http(s) URL, or "-" for stdin.
  oscal-cli apply  --catalog FILE --classification C [--essential-eight ML] [--format text|json]
  oscal-cli apply  --mirror --classification C [--essential-eight ML] [--version TAG]
                      [--out DIR] [--base URL]
  oscal-cli diff   --old FILE --new FILE [--format text|json]
  oscal-cli matrix --controls FILE [--format text|json|csv]
  oscal-cli matrix --irap --catalog FILE [--format text|json|csv|xlsx] [--out PATH]
  oscal-cli matrix --irap --controls FILE [--format text|json|csv|xlsx] [--out PATH]
  oscal-cli pack    --catalog FILE [--format text|json|csv|xlsx] [--out PATH]
                       emit a reviewer-editable evidence-pack scaffold from a
                       resolved composite catalog (e.g. CIRMP+AESCSF+SOCI);
                       xlsx --out required, factual columns locked
  oscal-cli summarise --catalog FILE | --controls FILE [--format text|json]
                       render a framework catalog as a human-readable summary:
                       controls grouped by pillar with statements, objectives,
                       maturity rubrics and ISM anchors
  oscal-cli map      --controls FILE --policy FILE [--format text|json|csv|oscal]
  oscal-cli ssp      --controls FILE --system NAME --profile HREF [--title T] [--version V]
                       [--components name=uuid,...] [--format text|json]
                       [--component-def FILE [--capability NAME]] [--last-modified TS]
                       [--baseline-version V]
                       emit an OSCAL System Security Plan; --component-def composes system-components from an authored component-definition
  oscal-cli findings --controls FILE | --catalog FILE --system NAME --input wb.xlsx
                       [--title T] [--version V] [--last-modified TS] [--format json|text] [--poam]
                       [--evidence-dir DIR] [--plan FILE] [--ssp FILE --exclude-inherited]
                       ingest a populated IRAP scaffold workbook -> OSCAL assessment-results
                       (--poam instead emits the plan of action and milestones for what failed)
  oscal-cli components --register FILE --state FILE [--format text|json]
                       diff a governed component register against an IaC snapshot
  oscal-cli component-def --dir TREE [--provider NAME] [--source URI] [--last-modified TS]
                       [--format json|jsonl|text]
                       author a component-definition per provider from a service-type tree
                       (json is one array document; jsonl is one record per line)
                       --source is the control source URI for services that omit their own
  oscal-cli component-def --manifest FILE [--source URI] [--last-modified TS]
                       [--format json|jsonl|text]
                       (compatibility) author from a flat manifest array
  oscal-cli fetch   --classification C [--essential-eight ML] [--version TAG]
                      [--out DIR] [--base URL]
  oscal-cli fetch   --aescsf [--out DIR] [--update] [--from XLSX]
  oscal-cli fetch   --aescsf-core [--out DIR] [--update] [--from XLSX]
                      derive the two AESCSF catalogues from AEMO's published workbooks:
                      --aescsf (v2 Lite toolkit, 148 practices) or --aescsf-core
                      (full V2 Framework Core, 354 practices, MIL + SP per practice)
  oscal-cli rollup   --ar FILE [--ar FILE ...] [--format text|csv|json]
                      one row per system: scope, satisfied, not-satisfied, undetermined
  oscal-cli report   --ar FILE [--poam FILE] [--client NAME] [--marking M]
                      [--title T] [--format json|text|md|docx|pdf|html] [--brand PACK]
                      [--out FILE] [--pdf-engine auto|soffice|chromium|none] [--doctor]
                      [--check-template]
                      build the report model (exceptions, summary, appendix) that
                      every rendered format is a view of. md/docx/pdf render it
                      through a brand pack in report/brand/<pack>/; PDF converts the
                      DOCX with libreoffice or prints the HTML with a browser;
                      --doctor says whether this machine can render; --check-template
                      validates a brand pack (layout renders, notice present, reference
                      .docx self-contained) before it reaches a client
  oscal-cli publish  --ar FILE --brand PACK --space KEY --base URL [--title T]
                      [--state FILE] [--email E] [--token-env VAR] [--dry-run]
                      publish the report as a Confluence Cloud page. Only pages this
                      tool created are updated; the record beside the report says which
  oscal-cli plan     --controls FILE | --catalog FILE --system NAME --ssp HREF
                      [--title T] [--version V] [--last-modified TS] [--format json|text]
                      issue the assessment scope (an OSCAL assessment-plan) before the workbook goes out
  oscal-cli stale    --ssp FILE --latest VERSION [--format text|json]
                      report whether the plan's recorded baseline version is still current
                      (exits 1 when the plan is behind, or records no version at all)
  oscal-cli overdue  --poam FILE [--as-of YYYY-MM-DD] [--format text|json]
                      the risks past their deadline, most late first; exits 1 when any is late
  oscal-cli trend    --old FILE --new FILE [--format text|json]
                      compare two assessment-results snapshots: what closed, what
                      reopened, what is new, and what left the scope
  oscal-cli remediate --poam FILE --input RESPONSES.xlsx [--out FILE] [--by NAME]
                      [--last-modified TS] [--format text|json]
                      merge a client's remediation response into the POA&M: append-only
                      risk-log entries, forward transitions, closing needs evidence
  oscal-cli validate --file FILE [--format text|json] [--full]
  oscal-cli resolve  --profile FILE [--format text|json]
                       combine several catalogues into one flat assessed control list, following a
                       profile's imports (the OSCAL tailoring step)
  oscal-cli catalog  --file FILE [--title T] [--seed NAME] [--out PATH]
                       build a catalogue from your typed/pasted controls
                       (--file - reads the controls TSV from stdin)
  oscal-cli profile  --catalog FILE --controls id1,id2 --title T --version V [--out PATH]
                       author an OSCAL profile from a catalogue + a control pick list (the
                       author half of the author/resolve symmetry; fails if a picked control
                       is not in the catalogue)
  oscal-cli self-assess --catalog FILE --target sp-1|sp-2|sp-3 --system NAME
                       [--statuses FILE] [--title T] [--version V] [--format json|text]
                       [--plan PATH --ssp HREF | --rollup | --out PATH]
                       score your own controls against an AESCSF Security Profile;
                       --plan issues the scope, --out writes an assessment-results
                       document, --rollup prints the weak-link MIL + SP attainment
  oscal-cli assess   --component-def FILE [--format xlsx|json|text] [--out PATH]
                       harvest a component-definition's hardening controls into an assessor scaffold workbook (xlsx requires --out)
  oscal-cli legacy   --input FILE [--threshold F] [--format text|json|controls]
  oscal-cli legacy   --connector xlsx|pdf --input FILE [--threshold F]
  oscal-cli serve    [-addr HOST:PORT] [-token TOKEN]
                      serve every verb over HTTP (loopback by default; a token is required beyond loopback)
  oscal-cli version  print the build version and the OSCAL model version
  oscal-cli help

Verbs:
  apply          list the ISM controls in a catalog (or the live mirror) in scope for a baseline
  assess         harvest a component-definition's hardening controls into an assessor scaffold workbook
  catalog        build a catalogue from your typed/pasted controls (id, title, statement per control)
  component-def  author an OSCAL component-definition per provider from a service-type tree
  components     diff a governed component register against an IaC state snapshot (change signal only)
  diff           control-level change set between two ISM catalog releases
  fetch          download a resolved ISM catalog from the ASD GitHub mirror,
                 or derive the AESCSF catalog from AEMO's published workbook (--aescsf),
                 or the full V2 Framework Core (354 practices, per-practice MIL and
                 Security Profile) with --aescsf-core
  findings       ingest a populated IRAP scaffold workbook and emit an OSCAL assessment-results document
  help           print this reference, or one verb's flags (help VERB)
  legacy         normalize adapter rows -> accepted/review-queue by confidence;
                 with --connector xlsx|pdf, extract rows from the file first
                 (the connector parses the file's structure; a file laid out
                 differently needs the connector's parsing adjusted)
  map            evaluate a Rego overlay policy and render the matrix with mapped frameworks
  matrix         render a markdown traceability matrix for in-scope controls,
                 or an IRAP control-matrix scaffold with --irap
  pack           emit a reviewer-editable evidence-pack scaffold from a resolved
                 composite catalog (factual cells locked; assessor columns blank)
  summarise      render a framework catalog (e.g. SHIELD-AI) as a human-readable
                 summary: controls grouped by pillar, with their statements,
                 objectives, maturity rubrics and ISM anchors
  plan           issue an assessment plan: the scope and the system security plan it assesses
  profile        author an OSCAL profile from a catalogue + a control pick list (author half of the author/resolve symmetry)
  overdue        the risks past their deadline, most late first (exits 1 when any is late)
  publish        publish the report as a Confluence page; only pages this tool created are updated
  remediate      merge a client's remediation response into the POA&M, append-only
  report         build the report model (exceptions, summary, appendix) that every rendered
                 format is a view of: json, text, md, docx, pdf, html
  resolve        combine several catalogues into one flat assessed control list, following a
                 profile's imports (the OSCAL tailoring step)
  rollup         summarise several assessment-results documents, one row per system
  self-assess    score your own controls against an AESCSF Security Profile (sp-1/2/3) and
                 emit assessment-results or an assessment-plan; --rollup prints the weak-link MIL
  serve          expose every verb over HTTP (loopback by default; a token is required beyond loopback)
  ssp            emit an OSCAL System Security Plan from a control inventory
  stale          compare a plan's recorded baseline with the version now current
  trend          compare two assessment-results snapshots: what closed, reopened, still open, new, dropped
  validate       structural conformance check on an OSCAL catalog, SSP, component-definition or
                 assessment-results document
  version        print the build version and the OSCAL model version it authors to

Formats:
  text     human-readable (the default for most verbs)
  json     machine-readable; pipe into GRC tooling, CI and dashboards
  csv      RFC-4180 rows (matrix, map and pack)
  jsonl    one JSON record per line (component-def --dir without --provider)
  xlsx     protected scaffold workbook (matrix --irap and pack; requires --out)
`

// usage prints the full reference. It goes to stderr by this toolchain's
// convention: usage text is diagnostics, so an accidental `oscal-cli` never
// pollutes a stdout pipeline.
func usage() { fmt.Fprint(os.Stderr, usageText) }

var (
	reUsageVerb = regexp.MustCompile(`oscal-cli\s+([a-z][a-z-]*)\b`)
	reVerbRow   = regexp.MustCompile(`^  ([a-z][a-z-]*)\s+(.*)$`)
	reVerbCont  = regexp.MustCompile(`^\s{2,}(.*)$`)
)

// helpBlock returns the usage lines for one verb. A verb may have several
// blocks — `fetch` has the ISM and the --aescsf forms — so every block is
// collected in document order.
func helpBlock(verb string) []string {
	var out []string
	in := false
	for _, line := range strings.Split(usageText, "\n") {
		if m := reUsageVerb.FindStringSubmatch(line); m != nil {
			in = m[1] == verb
			if in {
				out = append(out, line)
			}
			continue
		}
		if !in {
			continue
		}
		// Continuation lines are indented; a blank line or a new section ends
		// the block.
		if strings.TrimSpace(line) == "" || !strings.HasPrefix(line, " ") {
			in = false
			continue
		}
		out = append(out, line)
	}
	return out
}

// verbSummary returns the Verbs-table description for a verb, joining its
// continuation lines onto one line.
func verbSummary(verb string) string {
	lines := strings.Split(usageText, "\n")
	inVerbs := false
	for i, line := range lines {
		if strings.HasPrefix(line, "Verbs:") {
			inVerbs = true
			continue
		}
		if !inVerbs {
			continue
		}
		m := reVerbRow.FindStringSubmatch(line)
		if m == nil || m[1] != verb {
			continue
		}
		desc := m[2]
		for _, next := range lines[i+1:] {
			cm := reVerbCont.FindStringSubmatch(next)
			if cm == nil || reVerbRow.MatchString(next) {
				break
			}
			desc += " " + strings.TrimSpace(cm[1])
		}
		return strings.Join(strings.Fields(desc), " ")
	}
	return ""
}

// usageFor prints the full reference with no argument, or one verb's block.
// An unknown verb is an error, not a silent fallback to the full reference.
func usageFor(args []string) {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		usage()
		return
	}
	verb := args[0]
	block := helpBlock(verb)
	if len(block) == 0 {
		fmt.Fprintf(os.Stderr, "error: unknown verb %q\n\n", verb)
		usage()
		os.Exit(2)
	}
	head := "oscal-cli " + verb
	if s := verbSummary(verb); s != "" {
		head += " — " + s
	}
	fmt.Fprintln(os.Stderr, head)
	fmt.Fprintln(os.Stderr)
	fmt.Fprintln(os.Stderr, "Usage:")
	for _, line := range block {
		fmt.Fprintln(os.Stderr, strings.TrimRight(line, " "))
	}
	fmt.Fprintln(os.Stderr)
	fmt.Fprintln(os.Stderr, `Any FILE/URL arg is a local path, an http(s) URL, or "-" for stdin.`)
	fmt.Fprintln(os.Stderr, "Run `oscal-cli help` for every verb.")
}

// cmdVersion prints what a pipeline needs before it trusts an emitted document:
// the build, the OSCAL model version it authors to, and the Go runtime it ran on.
func cmdVersion() {
	fmt.Printf("oscal-cli %s (oscal %s, %s)\n", oscalmeta.ToolVersion, oscalmeta.OscalVersion, runtime.Version())
}

// defaultRawBase is how mirror.Fetch is called when --base is not supplied.
var defaultRawBase = "https://raw.githubusercontent.com/AustralianCyberSecurityCentre/ism-oscal"

// cmdResolve composes several source catalogues into one flat assessed control
// list, following a profile's imports. It is the OSCAL tailoring step: the
// profile SELECTS a slice of each catalogue (include/exclude by id) and
// resolution merges them deterministically; it never asserts compliance.
func cmdResolve(args []string) {
	fs := flag.NewFlagSet("resolve", flag.ExitOnError)
	profilePath := fs.String("profile", "", "path to the OSCAL profile JSON that imports the catalogues to combine")
	format := fs.String("format", "text", "output format: text | json")
	fs.Parse(args)

	*format = formatAllowed("resolve", *format, "text", "json")

	require(*profilePath != "", fs)

	data, err := resolveInput(*profilePath)
	if err != nil {
		fatal(err)
	}
	var profile resolve.Profile
	if err := json.Unmarshal(data, &profile); err != nil {
		fatal(fmt.Errorf("parse profile %s: %w", *profilePath, err))
	}
	if len(profile.Profile.Imports) == 0 {
		fatal(fmt.Errorf("profile %s has no imports to resolve", *profilePath))
	}

	// Base import resolution on the profile's directory (local file) so a
	// sibling catalogue resolves relative to the profile, matching the
	// profiles generated in oscal-cirmp-soci. A profile read from stdin or a
	// URL falls back to the working directory for its imports. ResolveAt
	// follows nested PROFILE imports too (a catalogue-vs-profile peek on each
	// import href), plus the full merge/alter/set-parameter engine.
	controls, err := resolve.ResolveAt(localProfileDir(*profilePath), profile)
	if err != nil {
		fatal(err)
	}

	if *format == "json" {
		// Deterministic identity: the same inputs always give the same catalog
		// uuid and metadata, so emitting the same assessed list twice is
		// byte-identical; the metadata carries the NIST-mandatory fields.
		// The profile's metadata + merge directive shape the emitted catalog
		// (groups + forwarded identity/props where the profile declares them).
		out, err := resolvedCatalogJSON(*profilePath, profile.Profile.Metadata, profile.Profile.Merge, controls)
		printJSON(out, err)
		return
	}

	fmt.Print(render.ControlListText(controls))
}

// localProfileDir returns the directory a profile lives in when it is a real
// local file, or the current directory when read from stdin or a URL (where
// relative import hrefs resolve against the working directory).
func localProfileDir(path string) string {
	if path == "-" || strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		wd, err := os.Getwd()
		if err != nil {
			return "."
		}
		return wd
	}
	return filepath.Dir(path)
}

func cmdApply(args []string) {
	fs := flag.NewFlagSet("apply", flag.ExitOnError)
	catalog := fs.String("catalog", "", "path to ISM OSCAL catalog JSON")
	fromMirror := fs.Bool("mirror", false, "fetch the live ISM baseline from the ASD GitHub mirror first")
	base := fs.String("base", defaultRawBase, "raw mirror base URL (for --mirror / fetch)")
	version := fs.String("version", "", "ISM git tag to fetch (e.g. v2026.09.4); empty = latest")
	out := fs.String("out", filepath.Join("build", "ism"), "cache dir for --mirror downloads")
	class := fs.String("classification", "", "target classification (e.g. PROTECTED)")
	ee := fs.String("essential-eight", "", "target Essential Eight level (e.g. ML2)")
	format := fs.String("format", "text", "output format: text | json")
	fs.Parse(args)

	*format = formatAllowed("apply", *format, "text", "json")
	*version = versionAllowed("apply", *version)
	if *class != "" {
		norm, normErr := mirror.NormalizeClassification(*class)
		if normErr != nil {
			fatal(normErr)
		}
		*class = norm
	}

	require(*class != "" || *ee != "", fs)
	var cat oscal.Catalog
	var err error
	mirrorResolved := false
	switch {
	case *catalog != "":
		cat, err = readCatalog(*catalog)
	case *fromMirror:
		if err = cmdFetchImpl(*base, *out, *class, *ee, *version); err != nil {
			fatal(err)
		}
		cat, err = ingest.Catalog(filepath.Join(*out, *version, resolveArtifact(*class, *ee, *version).File))
		// A resolved-profile catalog is already filtered to the selected
		// baseline and uses `applicability` props, not `au:classification`.
		mirrorResolved = true
	default:
		require(false, fs)
	}
	if err != nil {
		fatal(err)
	}
	var controls []oscal.Control
	if mirrorResolved {
		// The fetched artifact already IS the baseline; list all its controls.
		controls = cat.Catalog.Controls
	} else {
		sel := resolve.Selector{Classification: *class, EssentialEight: *ee}
		controls = resolve.Apply(cat, sel)
	}
	emitControlList(controls, *format)
}

// emitControlList prints in-scope controls as tab-separated text or JSON.
func emitControlList(controls []oscal.Control, format string) {
	if format == "json" {
		printJSON(render.ControlsJSON(controls))
		return
	}
	writeApplyText(os.Stdout, controls)
}

// emitTraceabilityMatrix prints rows as markdown text, JSON, or CSV.
func emitTraceabilityMatrix(controls []oscal.Control, frameworks map[string][]string, format string) {
	switch format {
	case "json":
		printJSON(render.MatrixJSON(controls, frameworks))
	case "csv":
		fmt.Print(render.MatrixCSV(controls, frameworks))
	default:
		if frameworks == nil {
			fmt.Print(render.TraceabilityMatrix(controls))
		} else {
			fmt.Print(render.MappedTraceabilityMatrix(controls, frameworks))
		}
	}
}

func cmdMap(args []string) {
	fs := flag.NewFlagSet("map", flag.ExitOnError)
	in := fs.String("controls", "", "path to controls JSON (a control array)")
	policy := fs.String("policy", "", "path to Rego mapping policy")
	format := fs.String("format", "text", "output format: text | json | csv | oscal")
	fs.Parse(args)

	*format = formatAllowed("map", *format, "text", "json", "csv", "oscal")

	require(*in != "" && *policy != "", fs)
	controls, err := readControls(*in)
	if err != nil {
		fatal(err)
	}
	pol, err := resolveInput(*policy)
	if err != nil {
		fatal(err)
	}
	m, err := mapping.New(string(pol))
	if err != nil {
		fatal(err)
	}
	frameworks, err := m.All(controls)
	if err != nil {
		fatal(err)
	}
	if *format == "oscal" {
		// The OSCAL Mapping model: the portable, tool-neutral form of the
		// overlay this verb computes. provenance records how it was made.
		out, err := mappingdoc.Build(controls, frameworks, mappingdoc.Options{
			Title:     "ISM cross-framework overlay",
			Version:   "2026-12",
			Method:    mappingdoc.MethodAutomation,
			Status:    mappingdoc.StatusComplete,
			SourceRef: "ISM controls",
		})
		printJSON(out, err)
		return
	}
	emitTraceabilityMatrix(controls, frameworks, *format)
}

func cmdFetch(args []string) {
	fs := flag.NewFlagSet("fetch", flag.ExitOnError)
	base := fs.String("base", defaultRawBase, "raw mirror base URL")
	out := fs.String("out", "", "cache dir (default: build/ism for ISM fetches, build/aescsf for --aescsf)")
	version := fs.String("version", "", "ISM git tag to fetch (e.g. v2026.09.4); empty = latest")
	class := fs.String("classification", "", "target classification (e.g. PROTECTED)")
	ee := fs.String("essential-eight", "", "target Essential Eight level (e.g. ML2)")
	aes := fs.Bool("aescsf", false, "derive the AESCSF v2 Lite catalog from AEMO's published workbook")
	aesCore := fs.Bool("aescsf-core", false, "derive the full AESCSF V2 Framework Core catalog (354 practices, MIL + Security Profile per practice) from AEMO's workbook")
	update := fs.Bool("update", false, "accept a changed AESCSF upstream digest and rewrite the lock")
	from := fs.String("from", "", "with --aescsf/--aescsf-core: extract from a local XLSX instead of downloading")
	fs.Parse(args)

	if !*aes && !*aesCore && *from != "" {
		fatal(fmt.Errorf("--from is only valid with --aescsf/--aescsf-core"))
	}

	if !*aes && *class != "" {
		norm, normErr := mirror.NormalizeClassification(*class)
		if normErr != nil {
			fatal(normErr)
		}
		*class = norm
	}

	if *aes || *aesCore {
		if *class != "" || *ee != "" || *version != "" {
			fatal(fmt.Errorf("--aescsf/--aescsf-core take no --classification/--essential-eight/--version"))
		}
		if *aes && *aesCore {
			fatal(fmt.Errorf("--aescsf and --aescsf-core are mutually exclusive"))
		}
		cache := *out
		kind, runCore := "AESCSF", false
		if cache == "" {
			cache = filepath.Join("build", "aescsf")
			if *aesCore {
				cache = filepath.Join("build", "aescsf-core")
				kind, runCore = "AESCSF Core", true
			}
		}
		opts := aescsf.Options{CacheDir: cache, Update: *update, FromPath: *from}
		var res aescsf.Result
		var err error
		if runCore {
			res, err = aescsf.RunCore(opts)
		} else {
			res, err = aescsf.Run(opts)
		}
		if err != nil {
			fatal(err)
		}
		state := "derived"
		if res.Cached {
			state = "cached"
		}
		fmt.Printf("%s %s: %d domains, %d practices, sha256 %s -> %s\n",
			kind, state, res.Domains, res.Practices, shortDigest(res.Digest), res.Path)
		if res.Updated {
			fmt.Println("updated data/aescsf/" + lockName(runCore))
		}
		return
	}

	*version = versionAllowed("fetch", *version)
	require(*class != "" || *ee != "", fs)
	if *out == "" {
		*out = filepath.Join("build", "ism")
	}
	if err := cmdFetchImpl(*base, *out, *class, *ee, *version); err != nil {
		fatal(err)
	}
}

// lockName returns the committed lock filename for the Lite or full-Core path.
func lockName(core bool) string {
	if core {
		return "core.lock"
	}
	return "source.lock"
}

// shortDigest abbreviates a hex digest for human-facing output.
func shortDigest(d string) string {
	if len(d) > 12 {
		return d[:12]
	}
	return d
}

func cmdFetchImpl(base, out, class, ee, version string) error {
	art, err := mirror.Resolve(mirror.Selector{Classification: class, EssentialEight: ee, Version: version})
	if err != nil {
		return err
	}
	path, err := mirror.Fetch(base, art, out)
	if err != nil {
		return err
	}
	fmt.Printf("fetched %s (%s) -> %s\n", art.Name, versionOrLatest(version), path)
	return nil
}

// resolveArtifact returns the mirror artifact for a selector (used to compute
// the local cache filename after a fetch).
func resolveArtifact(class, ee, version string) mirror.Artifact {
	art, err := mirror.Resolve(mirror.Selector{Classification: class, EssentialEight: ee, Version: version})
	if err != nil {
		fatal(err)
	}
	return art
}

func versionOrLatest(v string) string {
	if v == "" {
		return "latest"
	}
	return v
}

func cmdDiff(args []string) {
	fs := flag.NewFlagSet("diff", flag.ExitOnError)
	oldP := fs.String("old", "", "old ISM catalog JSON")
	newP := fs.String("new", "", "new ISM catalog JSON")
	format := fs.String("format", "text", "output format: text | json")
	fs.Parse(args)

	*format = formatAllowed("diff", *format, "text", "json")

	require(*oldP != "" && *newP != "", fs)
	oldC, err := readCatalog(*oldP)
	if err != nil {
		fatal(err)
	}
	newC, err := readCatalog(*newP)
	if err != nil {
		fatal(err)
	}
	res := diff.Catalog(oldC, newC)
	if *format == "json" {
		printJSON(diff.ResultJSON(res))
		return
	}
	writeDiffText(os.Stdout, res)
}

func cmdMatrix(args []string) {
	fs := flag.NewFlagSet("matrix", flag.ExitOnError)
	irap := fs.Bool("irap", false, "emit an IRAP control-matrix scaffold")
	in := fs.String("controls", "", "path to controls JSON (a control array)")
	catalog := fs.String("catalog", "", "path to an ISM resolved-profile baseline catalog (raw OSCAL JSON with groups)")
	format := fs.String("format", "text", "output format: text | json | csv | xlsx")
	out := fs.String("out", "", "output file path (required for --format xlsx)")
	fs.Parse(args)

	allowed := []string{"text", "json", "csv"}
	if *irap {
		allowed = append(allowed, "xlsx")
	}
	if !*irap && strings.EqualFold(strings.TrimSpace(*format), "xlsx") {
		fmt.Fprintln(os.Stderr, "error: matrix: --format xlsx requires --irap (the workbook is the IRAP scaffold)")
		os.Exit(2)
	}
	*format = formatAllowed("matrix", *format, allowed...)

	require(*in != "" || *catalog != "", fs)
	if *irap {
		emitIRAPMatrix(*catalog, *in, *format, *out)
		return
	}
	// matrix without --irap keeps its historical controls input only.
	require(*catalog == "", fs)
	controls, err := readControls(*in)
	if err != nil {
		fatal(err)
	}
	emitTraceabilityMatrix(controls, nil, *format)
}

// cmdSummarise renders a framework catalog (e.g. SHIELD-AI) as a human-
// readable summary: controls grouped by pillar with statements, objectives,
// maturity rubrics and ISM anchors. It accepts either a grouped OSCAL catalog
// (--catalog) or a flat control array (--controls), mirroring findings/plan.
// It describes the controls as shipped; it never asserts they are implemented.
func cmdSummarise(args []string) {
	fs := flag.NewFlagSet("summarise", flag.ExitOnError)
	catalog := fs.String("catalog", "", "path to a grouped OSCAL catalog JSON (e.g. SHIELD-AI)")
	controls := fs.String("controls", "", "path to controls JSON (a control array); mutually exclusive with --catalog")
	format := fs.String("format", "text", "output format: text | json")
	fs.Parse(args)

	*format = formatAllowed("summarise", *format, "text", "json")

	both := *catalog != "" && *controls != ""
	require((*catalog != "" || *controls != "") && !both, fs)

	var ctrls []oscal.Control
	if *catalog != "" {
		cat, err := readCatalog(*catalog)
		if err != nil {
			fatal(err)
		}
		ctrls = cat.Catalog.Controls
	} else {
		var err error
		ctrls, err = readControls(*controls)
		if err != nil {
			fatal(err)
		}
	}
	if *format == "json" {
		printJSON(render.ShieldAISummaryJSON(ctrls))
		return
	}
	fmt.Print(render.ShieldAISummary(ctrls))
}

// emitIRAPMatrix renders the author-facing IRAP control-matrix scaffold from
// either a raw ISM resolved-profile catalog (--catalog) or a flat control
// array (--controls). It fills the factual cells and leaves the
// implementation/evidence/assessor-finding cells blank — it describes the
// controls in scope, it does not assert they are implemented.
func emitIRAPMatrix(catalog, controlsPath, format, out string) {
	var controls []oscal.Control
	if catalog != "" {
		cat, err := readCatalog(catalog)
		if err != nil {
			fatal(err)
		}
		controls = cat.Catalog.Controls
	} else {
		var err error
		controls, err = readControls(controlsPath)
		if err != nil {
			fatal(err)
		}
	}
	switch format {
	case "json":
		data, err := render.IRAPJSON(controls)
		if err != nil {
			fatal(err)
		}
		fmt.Println(string(data))
	case "csv":
		fmt.Print(render.IRAPCSV(controls))
	case "xlsx":
		// A .xlsx is a binary ZIP with structural sheets; it cannot go to a
		// pipe, so --out is mandatory.
		if out == "" {
			fatal(fmt.Errorf("--format xlsx requires --out PATH for the workbook"))
		}
		data, err := render.IRAPXLSX(render.IRAPRows(controls))
		if err != nil {
			fatal(fmt.Errorf("render xlsx: %w", err))
		}
		if err := os.WriteFile(out, data, 0o644); err != nil {
			fatal(fmt.Errorf("write %s: %w", out, err))
		}
		fmt.Fprintf(os.Stderr, "wrote IRAP scaffold workbook to %s\n", out)
	default:
		fmt.Print(render.IRAPText(controls))
	}
}

// cmdPack emits the reviewer-editable evidence-pack scaffold from a resolved
// composite catalog (raw OSCAL JSON with groups, e.g. the CIRMP+AESCSF+SOCI
// energy-supplier composites). Factual cells are locked; the assessor records
// implementation / evidence / finding / notes. It describes the assessed
// control list; it never asserts implementation.
func cmdPack(args []string) {
	fs := flag.NewFlagSet("pack", flag.ExitOnError)
	catalog := fs.String("catalog", "", "path to a resolved-profile catalog (raw OSCAL JSON with groups)")
	out := fs.String("out", "", "output file path (required for --format xlsx)")
	format := fs.String("format", "text", "output format: text | json | csv | xlsx")
	fs.Parse(args)

	*format = formatAllowed("pack", *format, "text", "json", "csv", "xlsx")

	require(*catalog != "", fs)
	cat, err := readCatalog(*catalog)
	if err != nil {
		fatal(err)
	}

	// Prefer the group structure so the assessor sees the profile's grouping;
	// fall back to the flat control list when the catalog has no groups.
	var rows []render.PackRow
	if len(cat.Catalog.Groups) > 0 {
		rows = render.PackRowsFromGroups(cat.Catalog.Groups)
	} else {
		rows = render.PackRows(cat.Catalog.Controls)
	}
	emitPack(rows, *format, *out)
}

func emitPack(rows []render.PackRow, format, out string) {
	switch format {
	case "json":
		data, err := render.PackJSON(rows)
		if err != nil {
			fatal(err)
		}
		fmt.Println(string(data))
	case "csv":
		fmt.Print(render.PackCSV(rows))
	case "xlsx":
		if out == "" {
			fatal(fmt.Errorf("--format xlsx requires --out PATH for the workbook"))
		}
		data, err := render.PackXLSX(rows)
		if err != nil {
			fatal(fmt.Errorf("render xlsx: %w", err))
		}
		if err := os.WriteFile(out, data, 0o644); err != nil {
			fatal(fmt.Errorf("write %s: %w", out, err))
		}
		fmt.Fprintf(os.Stderr, "wrote evidence-pack workbook to %s\n", out)
	default:
		fmt.Print(render.PackText(rows))
	}
}

func cmdComponentDef(args []string) {
	fs := flag.NewFlagSet("component-def", flag.ExitOnError)
	dirP := fs.String("dir", "", "service-type JSON tree (one file per service, grouped by provider dir)")
	providerP := fs.String("provider", "", "emit only this provider's component-definition (single doc)")
	manifestP := fs.String("manifest", "", "flat per-service-type manifest JSON array (compatibility fallback)")
	sourceP := fs.String("source", "", "default control source URI for services that do not set their own")
	lastModified := fs.String("last-modified", "", "metadata.last-modified stamp (RFC 3339); default SOURCE_DATE_EPOCH, else a fixed sentinel")
	format := fs.String("format", "json", "output format: json | jsonl | text")
	fs.Parse(args)

	*format = formatAllowed("component-def", *format, "json", "jsonl", "text")

	require((*dirP != "") != (*manifestP != ""), fs) // exactly one of --dir / --manifest

	if *manifestP != "" {
		data, err := resolveInput(*manifestP)
		if err != nil {
			fatal(err)
		}
		var m componentdef.Manifest
		if err := json.Unmarshal(data, &m); err != nil {
			fatal(fmt.Errorf("parse manifest %s: %w", *manifestP, err))
		}
		doc, err := componentdef.BuildWith(m, componentdef.BuildOptions{Source: *sourceP, LastModified: resolveStamp(*lastModified, *format != "text")})
		if err != nil {
			fatal(err)
		}
		emitComponentDef(doc, *format)
		return
	}

	tree, err := componentdef.BuildTreeWith(*dirP, componentdef.BuildOptions{Source: *sourceP, LastModified: resolveStamp(*lastModified, *format != "text")})
	if err != nil {
		fatal(err)
	}
	if *providerP != "" {
		for _, td := range tree {
			if td.Provider == *providerP {
				emitComponentDef(td.Document, *format)
				return
			}
		}
		fatal(fmt.Errorf("component-def: provider %q not found under %s", *providerP, *dirP))
	}
	// --dir without --provider emits one record per provider. The framing is
	// explicit: json is ONE document (an array), jsonl is one record per line,
	// text is text. It used to print concatenated JSON whatever --format said,
	// which no consumer could unmarshal.
	switch *format {
	case "jsonl":
		for _, td := range tree {
			printJSON(componentdef.TreeDocJSONL(td))
		}
	case "text":
		for _, td := range tree {
			fmt.Printf("provider %s\n", td.Provider)
			emitComponentDef(td.Document, "text")
		}
	default:
		printJSON(componentdef.TreeDocsJSON(tree))
	}
}

// emitComponentDef renders a component-definition in json or text and exits on
// error, mirroring the other verbs' emit tails.
func emitComponentDef(doc componentdef.Document, format string) {
	if format == "text" {
		writeComponentDefText(os.Stdout, doc)
		return
	}
	if format == "jsonl" {
		printJSON(json.Marshal(doc))
		return
	}
	printJSON(componentdef.DocumentJSON(doc))
}

func cmdSSP(args []string) {
	fs := flag.NewFlagSet("ssp", flag.ExitOnError)
	in := fs.String("controls", "", "path to controls JSON (a control array)")
	system := fs.String("system", "", "system identifier for the plan (required)")
	title := fs.String("title", "", "plan title (defaults to the system id)")
	version := fs.String("version", "", "plan version (default 1.0)")
	profile := fs.String("profile", "", "href of the resolved baseline profile (required: OSCAL needs import-profile)")
	components := fs.String("components", "", "comma-separated named IT assets as name=uuid (e.g. db-01=uuid)")
	componentDef := fs.String("component-def", "", "path to a component-definition to compose system-components from")
	capability := fs.String("capability", "", "restrict --component-def components to this capability (optional)")
	lastModified := fs.String("last-modified", "", "metadata.last-modified stamp (RFC 3339); default SOURCE_DATE_EPOCH, else a fixed sentinel")
	baselineVersion := fs.String("baseline-version", "", "ISM mirror tag this plan is built against (e.g. v2026.09.4), so 'stale' can check it later")
	format := fs.String("format", "json", "output format: json | text")
	fs.Parse(args)

	*format = formatAllowed("ssp", *format, "json", "text")

	require(*in != "" && *system != "", fs)
	controls, err := readControls(*in)
	if err != nil {
		fatal(err)
	}
	comps, err := parseComponents(*components)
	if err != nil {
		fatal(err)
	}
	// Filled from --component-def: which provider component implements which
	// control, so the plan stops binding everything to the system itself.
	var coverage map[string][]ssp.Binding
	// --component-def composes the plan's components from an authored
	// component-definition (mutually exclusive with --components). --capability
	// filters that definition's components to one capability's members.
	if *componentDef != "" {
		require(*components == "", fs) // --components and --component-def are mutually exclusive
		data, err := resolveInput(*componentDef)
		if err != nil {
			fatal(err)
		}
		comps, err = componentdef.ParseComponentsForCapability(data, *capability)
		if err != nil {
			fatal(err)
		}
		// The same definition says which controls those components implement, so
		// the plan can bind them instead of claiming the system does everything.
		coverage, err = componentdef.ControlCoverage(data, *capability)
		if err != nil {
			fatal(err)
		}
	}
	data, err := ssp.Build(controls, ssp.Options{
		SystemID:        *system,
		Title:           *title,
		Version:         *version,
		Profile:         *profile,
		Components:      comps,
		LastModified:    resolveStamp(*lastModified, *format == "json"),
		BaselineVersion: *baselineVersion,
		Coverage:        coverage,
	})
	if *format == "json" {
		printJSON(data, err)
		return
	}
	if err != nil {
		fatal(err)
	}
	out, err := ssp.Text(data)
	if err != nil {
		fatal(err)
	}
	fmt.Print(out)
}

// cmdFindings ingests a populated IRAP scaffold workbook and emits an OSCAL
// assessment-results document. It records what the assessor recorded; it never
// asserts a control is implemented — the AR document carries the assessor's
// own statuses and verbatim evidence, and this verb only echoes them back.
func cmdFindings(args []string) {
	fs := flag.NewFlagSet("findings", flag.ExitOnError)
	controls := fs.String("controls", "", "path to controls JSON (a control array)")
	catalog := fs.String("catalog", "", "path to an ISM resolved-profile baseline catalog (raw OSCAL JSON); mutually exclusive with --controls")
	system := fs.String("system", "", "system being assessed (required; the stable identity key)")
	input := fs.String("input", "", "path/URL to the populated IRAP scaffold workbook (.xlsx), or - for stdin (required)")
	format := fs.String("format", "json", "output format: json | text")
	title := fs.String("title", "", "assessment-results title (defaults to 'Assessment results')")
	version := fs.String("version", "", "assessment-results version (default 1)")
	lastModified := fs.String("last-modified", "", "metadata.last-modified stamp (RFC 3339); default SOURCE_DATE_EPOCH, else a fixed sentinel")
	poamOut := fs.Bool("poam", false, "emit an OSCAL plan of action and milestones (who fixes what, by when) instead of assessment-results")
	evidenceDir := fs.String("evidence-dir", "", "directory of evidence artefacts; a file whose name matches an evidence label is hashed and recorded as a verified reference")
	planPath := fs.String("plan", "", "assessment plan this workbook answers; sets import-ap and rejects rows outside its scope")
	sspPath := fs.String("ssp", "", "system security plan recording which controls are inherited (used with --exclude-inherited)")
	excludeInherited := fs.Bool("exclude-inherited", false, "leave out rows for controls the SSP records as inherited; requires --ssp")
	fs.Parse(args)

	*format = formatAllowed("findings", *format, "json", "text")

	both := *controls != "" && *catalog != ""
	require((*controls != "" || *catalog != "") && !both && *system != "" && *input != "", fs)
	if *excludeInherited && *sspPath == "" {
		require(false, fs) // needs the document that records inheritance
	}

	// Resolve every input first: the pipeline works on bytes, so both surfaces
	// (CLI and HTTP) hand it the same shape.
	var catalogBytes, controlsBytes []byte
	var err error
	if *catalog != "" {
		catalogBytes, err = resolveInput(*catalog)
	} else {
		controlsBytes, err = resolveInput(*controls)
	}
	if err != nil {
		fatal(err)
	}
	workbook, err := resolveInput(*input)
	if err != nil {
		fatal(fmt.Errorf("read workbook: %w", err))
	}
	var planBytes, sspBytes []byte
	if *planPath != "" {
		if planBytes, err = resolveInput(*planPath); err != nil {
			fatal(fmt.Errorf("read plan: %w", err))
		}
	}
	if *sspPath != "" {
		if sspBytes, err = resolveInput(*sspPath); err != nil {
			fatal(fmt.Errorf("read ssp: %w", err))
		}
	}
	source := catalogBytes
	if *catalog == "" {
		source = controlsBytes
	}
	inputs, err := inputDigests(workbook, source, *catalog != "", *planPath)
	if err != nil {
		fatal(err)
	}

	res, err := runFindings(findingsInput{
		Catalog:          catalogBytes,
		Controls:         controlsBytes,
		Workbook:         workbook,
		WorkbookName:     *input,
		System:           *system,
		Title:            *title,
		Version:          *version,
		Stamp:            resolveStamp(*lastModified, *format == "json"),
		Plan:             planBytes,
		PlanHref:         *planPath,
		SSP:              sspBytes,
		ExcludeInherited: *excludeInherited,
		EvidenceDir:      *evidenceDir,
		Inputs:           inputs,
		POAM:             *poamOut,
	})
	if err != nil {
		fatal(err)
	}
	for _, note := range res.Notes {
		fmt.Fprintf(os.Stderr, "note: %s\n", note)
	}
	if *format == "json" || *poamOut {
		fmt.Println(string(res.Document))
		return
	}
	fmt.Print(res.Text)
}

// selfTarget is the Security Profile a self-assessment is scored against. The
// cumulative semantics mirror AEMO: SP-2 = SP-1 + SP-2 practices, SP-3 = all.
func selfTargetMembership(target string) map[string]bool {
	all := map[string]bool{"sp-1": true, "sp-2": true, "sp-3": true}
	switch target {
	case "sp-1":
		return map[string]bool{"sp-1": true}
	case "sp-2":
		return map[string]bool{"sp-1": true, "sp-2": true}
	default: // sp-3
		return all
	}
}

// selfStatuses parses the --statuses value: a JSON object mapping practice id
// to one of the self-assessment statuses. An empty value means no assertions
// (everything stays not-attained). A status outside the vocabulary is an error,
// so the tool never records a score it cannot defend. The result is nil when
// absent, so callers can test for presence independently of a loaded file.
func selfStatuses(raw string) (map[string]string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return map[string]string{}, nil
	}
	data, err := resolveInput(raw)
	if err != nil {
		return nil, err
	}
	var m map[string]string
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("statuses: want a JSON object of practice id -> status (attained|partial|not-attained): %w", err)
	}
	for id, status := range m {
		switch status {
		case "attained", "partial", "not-attained":
		default:
			return nil, fmt.Errorf("statuses: practice %q has invalid status %q (want attained|partial|not-attained)", id, status)
		}
	}
	return m, nil
}

// cmdSelfAssess runs a Security Profile-scoped AESCSF self-assessment: it
// selects the practices in a target profile from an AESCSF V2 Framework Core
// catalogue, and either issues the scope as an assessment-plan (the assessor
// onboarding artefact) or emits an OSCAL assessment-results document carrying
// the self-scored vocabulary. It never derives the Security Profile itself —
// --target is the input, determined by the distributor's criticality.
func cmdSelfAssess(args []string) {
	fs := flag.NewFlagSet("self-assess", flag.ExitOnError)
	catalog := fs.String("catalog", "", "path to an AESCSF V2 Framework Core OSCAL catalog (required)")
	target := fs.String("target", "", "Security Profile to assess against: sp-1 | sp-2 | sp-3 (required)")
	system := fs.String("system", "", "system being assessed (required; the stable identity key)")
	ssp := fs.String("ssp", "", "path or URI of the system security plan (required for --plan)")
	title := fs.String("title", "", "assessment-results / assessment-plan title (default: per document)")
	version := fs.String("version", "", "document version (default 1)")
	format := fs.String("format", "json", "output format: json | text")
	planPath := fs.String("plan", "", "emit an assessment-plan scoped to the target profile instead of assessment-results; requires --ssp")
	out := fs.String("out", "", "write the assessment-results document to this path (default stdout)")
	statuses := fs.String("statuses", "", "JSON map of practice id -> status (attained|partial|not-attained); unmentioned practices are recorded not-attained")
	rollupOut := fs.Bool("rollup", false, "read the emitted assessment-results and print the weak-link rollup (per-domain and overall MIL + SP attained)")
	fs.Parse(args)

	*format = formatAllowed("self-assess", *format, "json", "text")
	require(*catalog != "" && *system != "", fs)
	switch *target {
	case "sp-1", "sp-2", "sp-3":
	default:
		fmt.Fprintf(os.Stderr, "--target must be sp-1, sp-2 or sp-3 (got %q); your criticality sets the target, the tool does not.\n", *target)
		os.Exit(2)
	}
	if *planPath != "" && *ssp == "" {
		require(false, fs) // a plan needs the SSP it assesses
	}

	cat, err := readCatalog(*catalog)
	if err != nil {
		fatal(err)
	}
	membership := selfTargetMembership(*target)
	ids := make([]string, 0)
	byID := map[string]oscal.Control{}
	for _, g := range cat.Catalog.Groups {
		for _, c := range g.Controls {
			if !membership[c.Prop("aescsf:sp-membership")] {
				continue
			}
			ids = append(ids, c.ID)
			byID[c.ID] = c
		}
	}
	for _, c := range cat.Catalog.Controls {
		if !membership[c.Prop("aescsf:sp-membership")] {
			continue
		}
		if _, seen := byID[c.ID]; seen {
			continue
		}
		ids = append(ids, c.ID)
		byID[c.ID] = c
	}
	sort.Strings(ids)

	if *planPath != "" {
		stamp := resolveStamp("", *format == "json")
		data, err := ap.Build(ap.Options{
			SystemID:     *system,
			SSPHref:      *ssp,
			ControlIDs:   ids,
			Title:        *title,
			Version:      *version,
			LastModified: stamp,
		})
		if err != nil {
			fatal(err)
		}
		writeProfileOut(*planPath, data)
		fmt.Printf("assessment plan for %s: %d practice(s) in scope for %s, importing %s\n", *system, len(ids), *target, *ssp)
		return
	}

	// Self-scored statuses: a JSON map of practice id -> status, asserted by the
	// distributor. A status outside the vocabulary, or for a practice not in the
	// target scope, is a hard error — the tool never records a score the user did
	// not assert, and never lets a status for an out-of-scope practice slip in.
	statusOf, err := selfStatuses(*statuses)
	if err != nil {
		fatal(err)
	}
	for id := range statusOf {
		if _, inScope := byID[id]; !inScope {
			fatal(fmt.Errorf("statuses: practice %q is not in the %s target scope", id, *target))
		}
	}

	// Self-assessment findings: every practice in scope is a determination. The
	// self-scored vocabulary is asserted as props by the AR layer; the recorded
	// status defaults to not-attained unless asserted. The catalogue's own props
	// (mil, priority-practice) are carried onto the finding so the evidence chain
	// stays attached to the framework's published tags.
	findings := make([]ar.Finding, 0, len(ids))
	controlUUIDs := map[string]string{}
	for _, id := range ids {
		c := byID[id]
		controlUUIDs[id] = oscal.DeriveUUID("control", c.ID)
		// The practice's own statement is the evidence a self-assessment claim
		// points at: the framework text the organisation scored itself against.
		// It also satisfies OSCAL's back-matter requirement (≥1 resource) as a
		// truthful reference, not an invented artefact hash. The full-Core
		// statement joins practice + context, which can be multi-line; collapse
		// to single-spaced prose because the back-matter resource title the
		// schema constrains forbids embedded newlines.
		evidence := ""
		for _, part := range c.Parts {
			if part.Name == "statement" {
				evidence = strings.Join(strings.Fields(part.Prose), " ")
				break
			}
		}
		status := "not-attained" // no assertion means no claim
		if s, ok := statusOf[id]; ok {
			status = s
		}
		findings = append(findings, ar.Finding{
			ControlID:        id,
			SelfStatus:       status,
			SelfMil:          c.Prop("aescsf:mil"),
			SelfDomain:       c.Prop("aescsf:domain"),
			PriorityPractice: c.Prop("aescsf:priority-practice") == "true",
			Evidence:         evidence,
		})
	}

	stamp := resolveStamp("", *format == "json")
	data, err := ar.Assemble(ar.Options{
		SystemUUID:   *system,
		Title:        *title,
		Version:      *version,
		LastModified: stamp,
		ImportAP:     "urn:oscal-cli:assessment-plan:" + *target,
		ControlUUIDs: controlUUIDs,
		ControlIDs:   ids,
		Findings:     findings,
	})
	if err != nil {
		fatal(err)
	}
	if v := validate.FullValidate(data); !v.OK {
		for _, p := range v.Problems {
			fmt.Fprintf(os.Stderr, "%s\n", p)
		}
		fatal(fmt.Errorf("self-assess: emitted assessment-results is not conformant OSCAL"))
	}
	if *out != "" {
		writeProfileOut(*out, data) // the AR document
	}
	// --rollup reads the emitted document back and prints the weak-link verdict.
	if *rollupOut {
		r, err := aescsf.ReadRollup(data)
		if err != nil {
			fatal(err)
		}
		if *format == "json" {
			b, err := json.MarshalIndent(r, "", "  ")
			if err != nil {
				fatal(err)
			}
			fmt.Println(string(b))
			return
		}
		fmt.Printf("self-assessment for %s against %s: %d practice(s) in scope\n", *system, *target, len(ids))
		for _, row := range rollupText(r) {
			fmt.Println(row)
		}
		return
	}
	// Default: stream the JSON document when no file was requested, or print the
	// human summary together with a written file.
	if *out == "" {
		if *format == "json" {
			fmt.Println(string(data))
		} else {
			fmt.Println(string(printedSummary(*system, *target, len(ids))))
		}
	}
	if *out != "" && *format != "json" {
		fmt.Println(string(printedSummary(*system, *target, len(ids))))
	}
}

// printedSummary is the human verdict for the default (non-rollup) self-assess
// run: it reports the scope and notes that unasserted practices are recorded
// not-attained.
func printedSummary(system, target string, n int) []byte {
	return []byte(fmt.Sprintf(
		"self-assessment for %s against %s: %d practice(s) in scope\n  self-assess --rollup to see the weak-link MIL rollup and SP attainment",
		system, target, n))
}

// rollupText renders a self-assessment rollup as deterministic lines: per-domain
// lowest attained-gap MIL and the overall MIL, then the SP verdict.
func rollupText(r aescsf.Rollup) []string {
	out := []string{}
	if len(r.DomainMil) == 0 {
		out = append(out, "  all practices attained; overall MIL "+r.OverallMil)
	} else {
		for _, d := range sortedKeys(r.DomainMil) {
			out = append(out, "  "+d+": lowest gap at "+r.DomainMil[d])
		}
		out = append(out, "  overall MIL "+r.OverallMil+" (weakest domain)")
	}
	if r.SPAttained {
		out = append(out, "  Security Profile attained: yes")
	} else {
		out = append(out, "  Security Profile attained: no (every practice in scope must be attained)")
	}
	return out
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// loadWorkbook reads the filled workbook and returns its bytes (for the input
// digest) and the rows the reader recognised.
func loadWorkbook(path string) ([]byte, []ar.Finding, error) {
	data, err := resolveInput(path)
	if err != nil {
		return nil, nil, fmt.Errorf("read workbook: %w", err)
	}
	rows, err := findingsxlsx.Extract(data, path)
	if err != nil {
		return nil, nil, err
	}
	return data, rows, nil
}

// applyPlanScope rejects rows outside the plan and returns the plan reference
// the results will import.
func applyPlanScope(findings []ar.Finding, planPath string) (string, error) {
	scope, err := planScope(planPath)
	if err != nil {
		return "", err
	}
	var outside []string
	for _, f := range findings {
		if !scope[f.ControlID] {
			outside = append(outside, f.ControlID)
		}
	}
	if len(outside) > 0 {
		sort.Strings(outside)
		return "", fmt.Errorf("workbook rows outside the plan's scope: %s", strings.Join(outside, ", "))
	}
	return planPath, nil
}

// hashesFor digests the evidence artefacts, when a directory was given.
func hashesFor(dir string, findings []ar.Finding) (map[string]ar.EvidenceHash, error) {
	if dir == "" {
		return nil, nil
	}
	return hashEvidence(dir, findings)
}

// idsOf is the scope list Assemble carries in reviewed-controls.
func idsOf(mu map[string]string) []string {
	out := make([]string, 0, len(mu))
	for id := range mu {
		out = append(out, id)
	}
	return out
}

// emitPOAM writes the plan of action and milestones for what failed.
func emitPOAM(system, title, version, stamp string, arOpts ar.Options, findings []ar.Finding) {
	out, err := poam.Build(poam.Options{
		SystemID:              system,
		Title:                 title,
		Version:               version,
		LastModified:          stamp,
		AssessmentResultsUUID: ar.UUID(arOpts),
		Items:                 remediationItems(findings),
	})
	if err != nil {
		fatal(err)
	}
	fmt.Println(string(out))
}

// stringList is a repeatable string flag (--ar a.json --ar b.json).
type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }

func (s *stringList) Set(v string) error {
	*s = append(*s, v)
	return nil
}

// cmdRollup reads several assessment-results documents and prints one row per
// system. It reports what the documents say; it does not judge a system it has
// no document for, and it says so rather than showing a zero.
func cmdRollup(args []string) {
	fs := flag.NewFlagSet("rollup", flag.ExitOnError)
	var ars stringList
	fs.Var(&ars, "ar", "assessment-results document to include (repeatable)")
	format := fs.String("format", "text", "output format: text | csv | json")
	fs.Parse(args)

	*format = formatAllowed("rollup", *format, "text", "csv", "json")
	require(len(ars) > 0, fs)

	docs := make([]rollup.Document, 0, len(ars))
	for _, path := range ars {
		data, err := resolveInput(path)
		if err != nil {
			fatal(fmt.Errorf("read %s: %w", path, err))
		}
		docs = append(docs, rollup.Document{Name: path, Data: data})
	}
	rows, err := rollup.Summarize(docs)
	if err != nil {
		fatal(err)
	}
	if err := writeRollup(os.Stdout, rows, *format); err != nil {
		fatal(err)
	}
}

// cmdPlan issues the assessment scope: the controls an assessor is asked to work
// to, against a named system security plan. It is authored before the workbook,
// which is what makes the results document's import-ap a reference rather than a
// dead URN.
func cmdPlan(args []string) {
	fs := flag.NewFlagSet("plan", flag.ExitOnError)
	controls := fs.String("controls", "", "path to controls JSON (a control array)")
	catalog := fs.String("catalog", "", "path to an OSCAL catalog; mutually exclusive with --controls")
	system := fs.String("system", "", "system being assessed (required)")
	ssp := fs.String("ssp", "", "path or URI of the system security plan this plan assesses (required)")
	title := fs.String("title", "", "assessment plan title (defaults to 'Assessment plan')")
	version := fs.String("version", "", "assessment plan version (default 1)")
	lastModified := fs.String("last-modified", "", "metadata.last-modified stamp (RFC 3339); default SOURCE_DATE_EPOCH, else a fixed sentinel")
	format := fs.String("format", "json", "output format: json | text")
	fs.Parse(args)

	*format = formatAllowed("plan", *format, "json", "text")
	both := *controls != "" && *catalog != ""
	require((*controls != "" || *catalog != "") && !both && *system != "" && *ssp != "", fs)

	var ids []string
	if *catalog != "" {
		cat, err := readCatalog(*catalog)
		if err != nil {
			fatal(err)
		}
		for _, c := range cat.Catalog.Controls {
			ids = append(ids, c.ID)
		}
	} else {
		cs, err := readControls(*controls)
		if err != nil {
			fatal(err)
		}
		for _, c := range cs {
			ids = append(ids, c.ID)
		}
	}

	stamp := resolveStamp(*lastModified, *format == "json")
	data, err := ap.Build(ap.Options{
		SystemID:     *system,
		SSPHref:      *ssp,
		ControlIDs:   ids,
		Title:        *title,
		Version:      *version,
		LastModified: stamp,
	})
	if err != nil {
		fatal(err)
	}
	if *format == "json" {
		fmt.Println(string(data))
		return
	}
	fmt.Printf("assessment plan for %s: %d control(s) in scope, importing %s\n", *system, len(ids), *ssp)
}

// cmdStale compares the baseline version a plan recorded with the version now
// current. It is a check, so an out-of-date plan exits 1: CI needs a non-zero
// status for "fell behind", not a line of prose someone has to read.
func cmdStale(args []string) {
	fs := flag.NewFlagSet("stale", flag.ExitOnError)
	sspPath := fs.String("ssp", "", "path/URL/stdin (-) to the system security plan")
	latest := fs.String("latest", "", "the baseline version now current (e.g. the tag you just fetched)")
	format := fs.String("format", "text", "output format: text | json")
	fs.Parse(args)

	*format = formatAllowed("stale", *format, "text", "json")
	require(*sspPath != "" && *latest != "", fs)

	data, err := resolveInput(*sspPath)
	if err != nil {
		fatal(fmt.Errorf("read ssp: %w", err))
	}
	recorded, err := sspBaselineVersion(data)
	if err != nil {
		fatal(err)
	}

	behind := recorded == "" || recorded != *latest
	if *format == "json" {
		out, err := json.MarshalIndent(struct {
			System   string `json:"system"`
			Recorded string `json:"recorded-baseline"`
			Latest   string `json:"latest-baseline"`
			Stale    bool   `json:"stale"`
		}{System: sspSystemID(data), Recorded: recorded, Latest: *latest, Stale: behind}, "", "  ")
		if err != nil {
			fatal(err)
		}
		fmt.Println(string(out))
	} else {
		writeStaleText(os.Stdout, recorded, *latest)
	}
	if behind {
		os.Exit(1)
	}
}

// sspBaselineVersion reads the au:baseline-version prop from a plan's metadata.
// A document that is not a plan is an error, not a plan with no stamp: the two
// failures need different fixes.
func sspBaselineVersion(data []byte) (string, error) {
	var probe map[string]json.RawMessage
	if err := json.Unmarshal(data, &probe); err != nil {
		return "", fmt.Errorf("not an OSCAL document: %w", err)
	}
	raw, ok := probe["system-security-plan"]
	if !ok {
		return "", fmt.Errorf("not a system-security-plan document")
	}
	var doc struct {
		Metadata struct {
			Props []oscal.Prop `json:"props"`
		} `json:"metadata"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return "", fmt.Errorf("system-security-plan: %w", err)
	}
	return oscal.PropValue(doc.Metadata.Props, "au:baseline-version"), nil
}

// inheritedControls reads the controls an SSP binds to a provider (by-component
// carrying the inheritance prop). That document is the record of what is
// inherited; the workbook cannot know.
func inheritedControls(path string) (map[string]bool, error) {
	data, err := resolveInput(path)
	if err != nil {
		return nil, fmt.Errorf("read ssp: %w", err)
	}
	return inheritedControlsBytes(data)
}

// readInventory reads the control inventory once and returns both its bytes
// (for the digest the results record) and the id set Assemble validates against.
func readInventory(catalogPath, controlsPath string) ([]byte, map[string]string, error) {
	source := catalogPath
	if source == "" {
		source = controlsPath
	}
	data, err := resolveInput(source)
	if err != nil {
		if catalogPath != "" {
			return nil, nil, fmt.Errorf("read catalogue: %w", err)
		}
		return nil, nil, fmt.Errorf("read controls: %w", err)
	}
	var mu map[string]string
	if catalogPath != "" {
		mu, err = inventoryFrom(data, nil)
	} else {
		mu, err = inventoryFrom(nil, data)
	}
	if err != nil {
		return nil, nil, err
	}
	return data, mu, nil
}

// dropInherited removes the rows the SSP records as implemented by a provider,
// returning what is left and what was dropped (so the caller can say so).
func dropInherited(findings []ar.Finding, sspPath string) ([]ar.Finding, []string) {
	inherited, err := inheritedControls(sspPath)
	if err != nil {
		fatal(err)
	}
	kept := make([]ar.Finding, 0, len(findings))
	var dropped []string
	for _, f := range findings {
		if inherited[f.ControlID] {
			dropped = append(dropped, f.ControlID)
			continue
		}
		kept = append(kept, f)
	}
	return kept, dropped
}

// inputDigests records what the document was computed from, by digest.
func inputDigests(workbook, source []byte, fromCatalog bool, planPath string) ([]ar.InputDigest, error) {
	inputs := []ar.InputDigest{{Label: "workbook", SHA256: digest.Bytes(workbook)}}
	label := "controls"
	if fromCatalog {
		label = "catalogue"
	}
	inputs = append(inputs, ar.InputDigest{Label: label, SHA256: digest.Bytes(source)})
	if planPath != "" {
		planBytes, err := resolveInput(planPath)
		if err != nil {
			return nil, fmt.Errorf("read plan: %w", err)
		}
		inputs = append(inputs, ar.InputDigest{Label: "plan", SHA256: digest.Bytes(planBytes)})
	}
	return inputs, nil
}

// planScope reads the control ids an assessment plan puts in scope.
func planScope(path string) (map[string]bool, error) {
	data, err := resolveInput(path)
	if err != nil {
		return nil, fmt.Errorf("read plan: %w", err)
	}
	return planScopeBytes(data, path)
}

// evidenceSlug renders an evidence label as a filename stem: lower-case
// alphanumerics, every run of anything else collapsed to one dash. It is how a
// workbook label ("Exercise report, plan v3") finds its file.
func evidenceSlug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		default:
			if !dash && b.Len() > 0 {
				b.WriteByte('-')
				dash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}

// hashEvidence matches each distinct evidence label against the files in dir and
// records the digest and modification date of the ones it finds. A label with no
// matching file stays unverified — the toolchain will not invent a hash.
func hashEvidence(dir string, findings []ar.Finding) (map[string]ar.EvidenceHash, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read evidence dir: %w", err)
	}
	bySlug := map[string]string{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		stem := strings.TrimSuffix(name, filepath.Ext(name))
		slug := evidenceSlug(stem)
		if prev, dup := bySlug[slug]; dup {
			return nil, fmt.Errorf("evidence dir: %s and %s both map to slug %q; rename one so each evidence string matches one file", prev, filepath.Join(dir, name), slug)
		}
		bySlug[slug] = filepath.Join(dir, name)
	}

	out := map[string]ar.EvidenceHash{}
	seen := map[string]bool{}
	for _, f := range findings {
		if f.Evidence == "" || seen[f.Evidence] {
			continue
		}
		seen[f.Evidence] = true
		path, ok := bySlug[evidenceSlug(f.Evidence)]
		if !ok {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read evidence %s: %w", path, err)
		}
		sumHex := digest.Bytes(data)
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		out[f.Evidence] = ar.EvidenceHash{
			SHA256:     sumHex,
			RecordedAt: info.ModTime().UTC().Format(time.RFC3339),
		}
	}
	return out, nil
}

// remediationItems selects the findings a plan of action must carry: the ones
// the assessor recorded as not met. A "Satisfied" control needs no remediation,
// and a blank one has no finding to remediate — neither is invented into work.
func remediationItems(findings []ar.Finding) []poam.Item {
	items := make([]poam.Item, 0, len(findings))
	for _, f := range findings {
		if f.AssessorStatus != "Not Satisfied" && f.AssessorStatus != "Partially Satisfied" {
			continue
		}
		items = append(items, poam.Item{
			ControlID:      f.ControlID,
			AssessorStatus: f.AssessorStatus,
			// The assessor's implementation note is what describes the gap. The
			// raw assessor_finding cell is often just the status word, which tells
			// the owner nothing; when there is no note, poam.Build says what is
			// known rather than repeating the status as a description.
			Finding:    f.Implementation,
			Evidence:   f.Evidence,
			Owner:      f.Owner,
			Due:        f.Due,
			Severity:   f.Severity,
			Likelihood: f.Likelihood,
			Impact:     f.Impact,
		})
	}
	return items
}

// emitFindingsText prints a readable summary of the extracted findings: the
// total, a count per assessor status, and one 'control: status' line per
// finding. It only echoes the recorded statuses — never a synthetic pass/fail.
// An absent status (the scaffold left blank) is shown as 'Not Assessed'.
func emitFindingsText(findings []ar.Finding) {
	writeFindingsText(os.Stdout, findings)
}

// displayStatus renders an AssessorStatus for the text summary; an empty
// status (the assessor recorded nothing) is shown as 'Not Assessed' rather
// than hidden or fabricated into a pass/fail.
func displayStatus(s string) string {
	if s == "" {
		return "Not Assessed"
	}
	return s
}

// cmdComponents diffs a governed component register against an IaC state
// snapshot and prints the drift. It is a change signal only: it reads both
// JSON files and reports stale / unmapped / changed names; it never writes to
// the register or SSP and never asserts that a discovered resource satisfies
// a control.
func cmdComponents(args []string) {
	fs := flag.NewFlagSet("components", flag.ExitOnError)
	regP := fs.String("register", "", "governed component register JSON ({name,type[,address]} array)")
	stateP := fs.String("state", "", "IaC state snapshot JSON ({name,type[,address]} array)")
	format := fs.String("format", "text", "output format: text | json")
	fs.Parse(args)

	*format = formatAllowed("components", *format, "text", "json")

	require(*regP != "" && *stateP != "", fs)

	regData, err := resolveInput(*regP)
	if err != nil {
		fatal(err)
	}
	stateData, err := resolveInput(*stateP)
	if err != nil {
		fatal(err)
	}

	var register []components.RegisterComponent
	if err := json.Unmarshal(regData, &register); err != nil {
		fatal(fmt.Errorf("parse register %s: %w", *regP, err))
	}
	var iac []components.IacComponent
	if err := json.Unmarshal(stateData, &iac); err != nil {
		fatal(fmt.Errorf("parse IaC snapshot %s: %w", *stateP, err))
	}

	res := components.Diff(register, iac)
	if *format == "json" {
		printJSON(components.ResultJSON(res))
		return
	}
	writeComponentsText(os.Stdout, res)
}

// addrSuffix renders an "(address: ...)" suffix, or an empty string when the
// name carries no IaC address, so the traffic signal stays readable without
// padding every line.
func addrSuffix(addr string) string {
	if addr == "" {
		return ""
	}
	return fmt.Sprintf("  (address: %s)", addr)
}

func cmdValidate(args []string) {
	fs := flag.NewFlagSet("validate", flag.ExitOnError)
	in := fs.String("file", "", "path to an OSCAL document (catalog, SSP, component-definition or assessment-results JSON)")
	full := fs.Bool("full", false, "also check the document against the pinned NIST OSCAL JSON Schema for its model (strict conformance; OFF by default because inbound vendor documents often omit mandatory metadata)")
	format := fs.String("format", "text", "output format: text | json")
	fs.Parse(args)

	*format = formatAllowed("validate", *format, "text", "json")

	require(*in != "", fs)
	// A path of "-" reads stdin, so oscal-cli can pipe between verbs
	// (e.g. legacy --format controls | ssp --controls - | validate --file -);
	// an http(s) URL is fetched directly.
	data, err := resolveInput(*in)
	if err != nil {
		fatal(err)
	}
	res := validate.Validate(data)
	if *full {
		strict := validate.FullValidate(data)
		// A strict run reports BOTH: the structural problems and (when the
		// structural pass already conceded conformance) any schema problem the
		// strict check additionally found.
		if strict.OK {
			// full pass overrides: the document is reference-schema conformant
			// (which is stricter than the structural check), so its verdict is
			// authoritative.
			res = strict
		} else {
			// structural pass failed a gate the schema also enforces; carry
			// both lists so the reader sees every problem once.
			res.Problems = append(res.Problems, strict.Problems...)
			res.OK = false
			if res.Kind == "unknown" {
				res.Kind = strict.Kind
			}
		}
	}
	if *format == "json" {
		printJSON(validate.ProblemsJSON(res))
		// The machine-readable mode must carry the same verdict as the text
		// mode: printing {"ok":false} and exiting 0 let a CI gate keyed on the
		// exit code pass a non-conformant document.
		if !res.OK {
			os.Exit(1)
		}
		return
	}
	if res.OK {
		fmt.Printf("ok: %s is a conformant %s document\n", *in, res.Kind)
		return
	}
	text, err := validate.ProblemsText(res)
	if err != nil {
		fatal(err)
	}
	fmt.Fprintf(os.Stderr, "%s is NOT a conformant %s document:\n%s", *in, res.Kind, text)
	os.Exit(1)
}

// cmdAssess renders an assessor workbook from a component-definition document.
// It harvests each component's control-implementations (the hardening controls
// each security domain supports, with provenance) and renders them as a locked
// factual scaffold with editable assessor columns, so an assessor can record
// implementation / evidence / a finding against every control.
func cmdAssess(args []string) {
	fs := flag.NewFlagSet("assess", flag.ExitOnError)
	in := fs.String("component-def", "", "path to a component-definition OSCAL document")
	format := fs.String("format", "xlsx", "output format: xlsx (default) | json | text")
	out := fs.String("out", "", "output file path (required for --format xlsx)")
	fs.Parse(args)

	*format = formatAllowed("assess", *format, "xlsx", "json", "text")

	require(*in != "", fs)
	data, err := resolveInput(*in)
	if err != nil {
		fatal(err)
	}
	reqs, err := componentdef.FlattenForAssessment(data)
	if err != nil {
		fatal(fmt.Errorf("assess: %w", err))
	}

	switch *format {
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
		printJSON(json.MarshalIndent(map[string]any{"rows": rows}, "", "  "))
	case "xlsx":
		if *out == "" {
			fatal(fmt.Errorf("--format xlsx requires --out PATH for the workbook"))
		}
		data, err := render.AssessorXLSX(reqs)
		if err != nil {
			fatal(fmt.Errorf("render xlsx: %w", err))
		}
		if err := os.WriteFile(*out, data, 0o644); err != nil {
			fatal(fmt.Errorf("write %s: %w", *out, err))
		}
		fmt.Fprintf(os.Stderr, "wrote assessor scaffold workbook to %s (%d controls)\n", *out, len(reqs))
	default:
		writeAssessText(os.Stdout, reqs)
	}
}

func cmdLegacy(args []string) {
	fs := flag.NewFlagSet("legacy", flag.ExitOnError)
	in := fs.String("input", "", "path to adapter rows JSON, or a workbook/PDF when --connector is set")
	threshold := fs.Float64("threshold", 0.8, "confidence below which a row goes to the review queue")
	format := fs.String("format", "text", "output format: text | json | controls")
	connector := fs.String("connector", "", "extract rows from a file first: xlsx | pdf (else --input is raw RawRow JSON)")
	fs.Parse(args)

	*format = formatAllowed("legacy", *format, "text", "json", "controls")

	require(*in != "", fs)
	data, err := resolveInput(*in)
	if err != nil {
		fatal(err)
	}
	var rows []legacy.RawRow
	if *connector != "" {
		rows, err = runConnector(*connector, data, *in)
		if err != nil {
			fatal(err)
		}
	} else {
		if err := json.Unmarshal(data, &rows); err != nil {
			fatal(fmt.Errorf("parse raw rows: %w", err))
		}
	}
	out, err := legacy.Normalize(rows, legacy.Options{Threshold: *threshold})
	if err != nil {
		fatal(err)
	}
	switch *format {
	case "controls":
		// Accepts is a two-step pipe: legacy --format controls -> ssp --controls.
		// Emits the accepted rows as an oscal control array so they can be fed
		// straight into the ssp verb.
		controls, err := out.ToControls()
		if err != nil {
			fatal(err)
		}
		b, err := json.MarshalIndent(controls, "", "  ")
		if err != nil {
			fatal(err)
		}
		fmt.Println(string(b))
		return
	case "json":
		fmt.Println(out.JSON())
		return
	}
	writeLegacyText(os.Stdout, out, *threshold)
}

// runConnector extracts RawRow claims from a legacy file via the reference
// connectors, so `legacy --connector xlsx|pdf --input <file>` is the
// walkthrough's one-command extraction. The connector used depends on the
// structure of the data in the file; a file whose layout differs from what
// the connector expects needs the connector's parsing adjusted first.
func runConnector(name string, data []byte, source string) ([]legacy.RawRow, error) {
	switch name {
	case "xlsx":
		return legacyxlsx.Extract(data, "excel:"+source)
	case "pdf":
		return legacypdf.Extract(data, "pdf:"+source)
	default:
		return nil, fmt.Errorf("unsupported connector %q (supported: xlsx, pdf)", name)
	}
}

// httpClient is shared by resolveInput across verbs, with a bounded timeout
// so a hung fetch cannot stall a year-end demo.
var httpClient = &http.Client{Timeout: 30 * time.Second}

// resolveInput reads a source arg that may be a local path, a "-" (stdin),
// or an http(s) URL. Piping between verbs and pulling a catalog straight from
// a URL (e.g. the SHIELD-AI catalog on GitHub) both work:
//
//	curl URL | oscal-cli validate --file -          (stdin)
//	oscal-cli matrix --irap --catalog URL            (direct URL)
func resolveInput(path string) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(os.Stdin)
	}
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		resp, err := httpClient.Get(path)
		if err != nil {
			return nil, fmt.Errorf("get %s: %w", path, err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("get %s: HTTP %s", path, resp.Status)
		}
		return io.ReadAll(resp.Body)
	}
	return os.ReadFile(path)
}

// readCatalog loads an OSCAL catalog from a path, URL, or "-"; it routes
// every source through resolveInput (which already handles local / stdin /
// http(s) uniformly) and then CatalogFromBytes, so apply / diff / matrix can
// ingest from a URL or a pipe exactly as they read a file.
func readCatalog(path string) (oscal.Catalog, error) {
	data, err := resolveInput(path)
	if err != nil {
		return oscal.Catalog{}, err
	}
	return ingest.CatalogFromBytes(data)
}

// parseComponents turns a "--components" value of the form "name=uuid,name=uuid"
// into []ssp.Component. An empty string yields an empty (nil) slice, so the
// system-components key stays absent from the emitted SSP when the flag is not
// used. Each name=uuid may carry optional "@name:value" provenance props
// (e.g. "db=uuid@terraform-address:module.rds.main"), parsed into OSCAL props
// on the component; a value with no "@" keeps the historical behaviour.
// UUIDs are passed through verbatim, not validated.
func parseComponents(raw string) ([]ssp.Component, error) {
	if raw == "" {
		return nil, nil
	}
	var comps []ssp.Component
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		name, rest, ok := strings.Cut(part, "=")
		if !ok || name == "" || rest == "" {
			return nil, fmt.Errorf("invalid component %q: want name=uuid", part)
		}
		uuid := rest
		var props []oscal.Prop
		if i := strings.IndexByte(uuid, '@'); i >= 0 {
			suffix := uuid[i+1:] // preserve the @name:value tokens before truncating
			uuid = uuid[:i]
			if uuid == "" {
				return nil, fmt.Errorf("invalid component %q: want name=uuid", part)
			}
			for _, tok := range strings.Split(suffix, "@") {
				if tok == "" {
					continue
				}
				pn, pv, ok := strings.Cut(tok, ":")
				if !ok || pn == "" || pv == "" {
					return nil, fmt.Errorf("invalid component prop %q: want name:value", tok)
				}
				props = append(props, oscal.Prop{Name: strings.TrimSpace(pn), Value: strings.TrimSpace(pv)})
			}
		}
		comps = append(comps, ssp.Component{
			UUID:  strings.TrimSpace(uuid),
			Type:  "service",
			Title: strings.TrimSpace(name),
			Props: props,
		})
	}
	return comps, nil
}

// printJSON writes indented JSON to stdout, exiting on any marshal error. It
// centralises the repeated "render something, then print it" tail so each
// verb ends in one line instead of four.
func printJSON(data []byte, err error) {
	if err != nil {
		fatal(err)
	}
	fmt.Println(string(data))
}

// readControls parses a JSON control array. A path of "-" reads stdin.
func readControls(path string) ([]oscal.Control, error) {
	data, err := resolveInput(path)
	if err != nil {
		return nil, err
	}
	var arr []oscal.Control
	if err := json.Unmarshal(data, &arr); err != nil {
		return nil, fmt.Errorf("parse controls array: %w", err)
	}
	return arr, nil
}

// formatAllowed validates a verb's --format against the values that verb
// implements, returning the normalised value. An unrecognised value used to
// fall through to the verb's default branch, so a typo like "--format ymal"
// emitted text (or JSON, for component-def) and exited 0: the caller got the
// wrong artifact with no error. An unknown value is now a usage error (exit 2)
// that names the legal set.
// versionAllowed rejects an unusable --version at the usage layer, so a typo in
// a tag exits 2 like an unknown --format, not 1 like an invalid document. The
// value gets interpolated into a request path and a cache path, which is why
// mirror.ValidateVersion exists at all.
func versionAllowed(verb, v string) string {
	if err := mirror.ValidateVersion(v); err != nil {
		fmt.Fprintf(os.Stderr, "error: %s: %v\n", verb, err)
		os.Exit(2)
	}
	return v
}

func formatAllowed(verb, got string, allowed ...string) string {
	v := strings.ToLower(strings.TrimSpace(got))
	for _, a := range allowed {
		if v == a {
			return v
		}
	}
	fmt.Fprintf(os.Stderr, "error: %s: invalid --format %q (allowed: %s)\n",
		verb, got, strings.Join(allowed, ", "))
	os.Exit(2)
	return ""
}

// require prints the flag-set usage and exits 2 when cond is false. Every
// verb's missing-argument guard collapses to one call instead of ten copies
// of `fs.Usage(); os.Exit(2)`.
func require(cond bool, fs *flag.FlagSet) {
	if cond {
		return
	}
	fs.Usage()
	os.Exit(2)
}

// resolveStamp resolves metadata.last-modified for an authored document. The
// precedence is the flag, then SOURCE_DATE_EPOCH, then a fixed sentinel, so the
// default output stays byte-identical across runs. When the sentinel is used for
// a document that is actually emitted, say so: a placeholder date must never be
// mistaken for a record of when the document was written.
func resolveStamp(explicit string, emit bool) string {
	stamp, err := oscalmeta.Resolve(explicit)
	if err != nil {
		fatal(err)
	}
	if emit && stamp.Synthetic() {
		fmt.Fprintf(os.Stderr,
			"note: metadata.last-modified stamped %s (pass --last-modified or set SOURCE_DATE_EPOCH for a real date)\n",
			stamp.LastModified)
	}
	return stamp.LastModified
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

// ---- shared text renderers ----
//
// The human-readable text output of each verb is written through these
// io.Writer helpers, used by both the CLI (os.Stdout) and the serve API
// (a strings.Builder), so the two front ends cannot drift apart.

func writeApplyText(w io.Writer, controls []oscal.Control) {
	for _, c := range controls {
		fmt.Fprintf(w, "%s\t%s\n", c.ID, c.Title)
	}
}

func writeDiffText(w io.Writer, res diff.Result) {
	fmt.Fprintf(w, "added: %d, removed: %d, changed: %d\n", len(res.Added), len(res.Removed), len(res.Changed))
	for _, id := range res.Added {
		fmt.Fprintf(w, "  + %s\n", id)
	}
	for _, id := range res.Removed {
		fmt.Fprintf(w, "  - %s\n", id)
	}
	for _, id := range res.Changed {
		fmt.Fprintf(w, "  ~ %s\n", id)
	}
}

func writeFindingsText(w io.Writer, findings []ar.Finding) {
	counts := map[string]int{}
	for _, f := range findings {
		counts[displayStatus(f.AssessorStatus)]++
	}
	fmt.Fprintf(w, "total findings: %d\n", len(findings))
	fmt.Fprintln(w, "assessor status counts:")
	for _, s := range []string{"Satisfied", "Partially Satisfied", "Not Satisfied", "Not Assessed"} {
		if n := counts[s]; n > 0 {
			fmt.Fprintf(w, "  %s: %d\n", s, n)
		}
	}
	fmt.Fprintln(w, "by control:")
	for _, f := range findings {
		fmt.Fprintf(w, "  %s: %s\n", f.ControlID, displayStatus(f.AssessorStatus))
	}
}

func writeComponentsText(w io.Writer, res components.Result) {
	fmt.Fprintf(w, "stale: %d, unmapped: %d, changed: %d\n", len(res.Stale), len(res.Unmapped), len(res.Changed))
	for _, name := range res.Stale {
		fmt.Fprintf(w, "  - %s%s  (in register, absent from IaC)\n", name, addrSuffix(res.AddressByKey[name]))
	}
	for _, name := range res.Unmapped {
		fmt.Fprintf(w, "  + %s%s  (in IaC, not in register)\n", name, addrSuffix(res.AddressByKey[name]))
	}
	for _, name := range res.Changed {
		fmt.Fprintf(w, "  ~ %s%s  (type drift between register and IaC)\n", name, addrSuffix(res.AddressByKey[name]))
	}
}

func writeComponentDefText(w io.Writer, doc componentdef.Document) {
	for _, c := range doc.ComponentDefinition.Components {
		ids := []string{}
		for _, ci := range c.ControlImps {
			for _, r := range ci.ImplementedReqs {
				ids = append(ids, r.ControlID)
			}
		}
		supports := strings.Join(ids, ",")
		if supports == "" {
			supports = "none"
		}
		fmt.Fprintf(w, "component %s (%s) supports: %s\n", c.Title, c.UUID, supports)
	}
}

func writeAssessText(w io.Writer, reqs []componentdef.ControlReq) {
	for _, r := range reqs {
		// An authored document may carry no source-id (a flat manifest lists
		// control ids, not benchmark numbering), so print the parenthetical
		// only when there is something in it.
		if r.SourceID == "" {
			fmt.Fprintf(w, "[%s] %s — %s\n", r.Domain, r.ControlID, r.Description)
			continue
		}
		fmt.Fprintf(w, "[%s] %s (%s) — %s\n", r.Domain, r.ControlID, r.SourceID, r.Description)
	}
}

func writeLegacyText(w io.Writer, out legacy.Normalized, threshold float64) {
	fmt.Fprintf(w, "accepted: %d   review queue: %d (threshold %.2f)\n", len(out.Accepted), len(out.ReviewQueue), threshold)
	if len(out.Accepted) > 0 {
		fmt.Fprintln(w, "\naccepted:")
		for _, r := range out.Accepted {
			fmt.Fprintf(w, "  acc  %s  %s  %s\n", r.System, r.ControlID, legacy.OrDash(r.Status))
		}
	}
	if len(out.ReviewQueue) > 0 {
		fmt.Fprintln(w, "\nreview queue (decide before any of these become load-bearing):")
		fmt.Fprint(w, out.ReviewText())
	}
}

// writeRollup renders the portfolio roll-up in the requested format. Shared by
// the CLI and the serve API.
func writeRollup(w io.Writer, rows []rollup.Row, format string) error {
	switch format {
	case "json":
		out, err := json.MarshalIndent(rows, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(w, string(out))
	case "csv":
		cw := csv.NewWriter(w)
		_ = cw.Write([]string{"system", "scope", "satisfied", "not-satisfied", "undetermined", "last-modified"})
		for _, r := range rows {
			_ = cw.Write([]string{
				render.CSVText(r.System),
				strconv.Itoa(r.Scope),
				strconv.Itoa(r.Satisfied),
				strconv.Itoa(r.NotSatisfied),
				strconv.Itoa(r.Undetermined),
				render.CSVText(r.LastModified),
			})
		}
		cw.Flush()
	default:
		tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "system\tscope\tsatisfied\tnot-satisfied\tundetermined\tlast-modified")
		for _, r := range rows {
			fmt.Fprintf(tw, "%s\t%d\t%d\t%d\t%d\t%s\n",
				r.System, r.Scope, r.Satisfied, r.NotSatisfied, r.Undetermined, r.LastModified)
		}
		_ = tw.Flush()
	}
	return nil
}

// writeStaleText renders the staleness verdict. Shared by the CLI and the API.
func writeStaleText(w io.Writer, recorded, latest string) {
	switch {
	case recorded == "":
		fmt.Fprintf(w, "no baseline version recorded in this plan; rebuild it with --baseline-version so staleness is checkable\n")
	case recorded != latest:
		fmt.Fprintf(w, "stale: built for %s, latest is %s\n", recorded, latest)
	default:
		fmt.Fprintf(w, "fresh: built for %s, latest is %s\n", recorded, latest)
	}
}

// sspSystemID returns the system id a system-security-plan names, or "".
func sspSystemID(data []byte) string {
	var probe struct {
		SSP struct {
			SystemCharacteristics struct {
				SystemIDs []struct {
					ID string `json:"id"`
				} `json:"system-ids"`
			} `json:"system-characteristics"`
		} `json:"system-security-plan"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return ""
	}
	if len(probe.SSP.SystemCharacteristics.SystemIDs) > 0 {
		return probe.SSP.SystemCharacteristics.SystemIDs[0].ID
	}
	return ""
}

// cmdReport builds the report model. Rendering is a separate step on purpose:
// the model is the thing that can be tested, diffed and guarded, and every
// format is a view of it.

// cmdTrend compares two snapshots. It answers the question a single document
// cannot: what changed since last time.
func cmdTrend(args []string) {
	fs := flag.NewFlagSet("trend", flag.ExitOnError)
	oldPath := fs.String("old", "", "earlier assessment-results document")
	newPath := fs.String("new", "", "later assessment-results document")
	format := fs.String("format", "text", "output format: text | json")
	fs.Parse(args)

	*format = formatAllowed("trend", *format, "text", "json")
	require(*oldPath != "" && *newPath != "", fs)

	oldData, err := resolveInput(*oldPath)
	if err != nil {
		fatal(fmt.Errorf("read old: %w", err))
	}
	newData, err := resolveInput(*newPath)
	if err != nil {
		fatal(fmt.Errorf("read new: %w", err))
	}
	r, err := trend.Compare(oldData, newData)
	if err != nil {
		fatal(err)
	}
	if *format == "json" {
		out, err := json.MarshalIndent(r, "", "  ")
		if err != nil {
			fatal(err)
		}
		fmt.Println(string(out))
		return
	}
	writeTrendText(os.Stdout, r)
}

func writeTrendText(w io.Writer, r trend.Result) {
	fmt.Fprintf(w, "%-12s %-15s %-15s %-16s %-9s %s\n", "control", "was", "now", "change", "severity", "owner")
	for _, row := range r.Rows {
		fmt.Fprintf(w, "%-12s %-15s %-15s %-16s %-9s %s\n",
			row.ControlID, dashIfEmpty(row.Was), dashIfEmpty(row.Now), row.Change, dashIfEmpty(row.Severity), row.Owner)
	}
	s := r.Summary
	fmt.Fprintf(w, "\nclosed %d  reopened %d  still-open %d  still-satisfied %d  new %d  dropped %d\n",
		s.Closed, s.Reopened, s.StillOpen, s.StillSatisfied, s.New, s.Dropped)
}

func dashIfEmpty(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// cmdRemediate merges the client's response into a POA&M. The document is the
// output; the summary says what changed, because a merge that reports nothing is
// indistinguishable from a merge that did nothing.
func cmdRemediate(args []string) {
	fs := flag.NewFlagSet("remediate", flag.ExitOnError)
	poamPath := fs.String("poam", "", "plan of action and milestones to update")
	input := fs.String("input", "", "response workbook (.xlsx): control_id, status, completed_on, evidence, note")
	outPath := fs.String("out", "", "write the updated POA&M here (default stdout)")
	by := fs.String("by", "", "who recorded the response (risk-log logged-by)")
	lastModified := fs.String("last-modified", "", "merge timestamp (RFC 3339); default SOURCE_DATE_EPOCH, else a fixed sentinel")
	format := fs.String("format", "text", "summary format: text | json")
	fs.Parse(args)

	*format = formatAllowed("remediate", *format, "text", "json")
	require(*poamPath != "" && *input != "", fs)

	poamData, err := resolveInput(*poamPath)
	if err != nil {
		fatal(fmt.Errorf("read poam: %w", err))
	}
	wb, err := resolveInput(*input)
	if err != nil {
		fatal(fmt.Errorf("read response workbook: %w", err))
	}
	rows, err := remediate.ReadResponses(wb, *input)
	if err != nil {
		fatal(err)
	}
	doc, res, err := remediate.Merge(remediate.Options{
		POAM:  poamData,
		Stamp: resolveStamp(*lastModified, false),
		By:    *by,
		Rows:  rows,
	})
	if err != nil {
		fatal(err)
	}

	if *outPath != "" {
		if err := os.WriteFile(*outPath, doc, 0o600); err != nil {
			fatal(fmt.Errorf("write %s: %w", *outPath, err))
		}
		fmt.Fprintf(os.Stderr, "wrote %s (%d bytes)\n", *outPath, len(doc))
	} else {
		os.Stdout.Write(doc)
	}

	if *format == "json" {
		out, err := json.MarshalIndent(res, "", "  ")
		if err != nil {
			fatal(err)
		}
		fmt.Fprintln(os.Stderr, string(out))
		return
	}
	fmt.Fprintf(os.Stderr, "advanced %d  closed %d  reopened %d  unchanged %d\n",
		len(res.Advanced), len(res.Closed), len(res.Reopened), len(res.Unchanged))
}

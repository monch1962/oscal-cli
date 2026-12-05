package main

// The report and publish verbs. Both are views of the report model: report
// renders it, publish sends it somewhere. They live apart from main.go because
// neither shares a helper with the OSCAL document verbs.

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/monch1962/oscal-cli/internal/confluence"
	"github.com/monch1962/oscal-cli/internal/digest"
	"github.com/monch1962/oscal-cli/internal/docx"
	"github.com/monch1962/oscal-cli/internal/pdf"
	"github.com/monch1962/oscal-cli/internal/report"
)

func cmdReport(args []string) {
	fs := flag.NewFlagSet("report", flag.ExitOnError)
	arPath := fs.String("ar", "", "path/URL/stdin (-) to the assessment-results document")
	poamPath := fs.String("poam", "", "path/URL/stdin (-) to the plan of action and milestones")
	client := fs.String("client", "", "client name for the cover page")
	marking := fs.String("marking", "", "classification marking, e.g. PROTECTED")
	title := fs.String("title", "", "report title (default: Security assessment — <system>)")
	brandPath := fs.String("brand", "", "path to a brand pack (report/brand/<pack>/brand.json) for md/html/docx/pdf")
	outPath := fs.String("out", "", "write the rendered document here (required for docx|pdf)")
	pdfEngine := fs.String("pdf-engine", pdf.Auto, "PDF engine: auto | soffice | chromium | none")
	doctor := fs.Bool("doctor", false, "report which renderers this machine can use")
	checkTemplate := fs.Bool("check-template", false, "validate a brand pack (needs --brand) and stop")
	format := fs.String("format", "json", "output format: json | text | md | docx | pdf | html")
	fs.Parse(args)

	if *doctor {
		fmt.Println(docx.Doctor())
		fmt.Println(pdf.Doctor())
		return
	}
	if *checkTemplate {
		require(*brandPath != "", fs)
		b, err := docx.LoadBrand(*brandPath)
		if err != nil {
			fatal(err)
		}
		bad := 0
		for _, issue := range docx.Check(b) {
			fmt.Fprintln(os.Stderr, issue.String())
			if issue.Level == "error" {
				bad++
			}
		}
		if bad > 0 {
			os.Exit(1)
		}
		fmt.Printf("template %s: ok\n", b.ID)
		return
	}
	*format = formatAllowed("report", *format, "json", "text", "md", "docx", "pdf", "html")
	require(*arPath != "", fs)
	switch *format {
	case "md", "html":
		require(*brandPath != "", fs)
	case "docx", "pdf":
		require(*brandPath != "" && *outPath != "", fs)
	}

	arData, err := resolveInput(*arPath)
	if err != nil {
		fatal(fmt.Errorf("read assessment results: %w", err))
	}
	var poamData []byte
	if *poamPath != "" {
		if poamData, err = resolveInput(*poamPath); err != nil {
			fatal(fmt.Errorf("read poam: %w", err))
		}
	}

	m, err := report.Build(report.Options{
		AR: arData, ARName: *arPath, POAM: poamData,
		Client: *client, Marking: *marking, Title: *title,
	})
	if err != nil {
		fatal(err)
	}

	switch *format {
	case "json":
		out, err := json.MarshalIndent(m, "", "  ")
		if err != nil {
			fatal(err)
		}
		fmt.Println(string(out))
	case "text":
		writeReportText(os.Stdout, m)
	default:
		renderBranded(m, *format, *brandPath, *outPath, *pdfEngine)
	}
}

// renderBranded is the "everything with a template" half of report: md, html,
// docx and pdf are the same model through the same brand pack, differing only in
// the converter and the bytes that come back.
func renderBranded(m report.Model, format, brandPath, outPath, pdfEngine string) {
	b, err := docx.LoadBrand(brandPath)
	if err != nil {
		fatal(err)
	}
	m.Report.Provenance.Renderer = docx.Engine()
	m.Report.Provenance.Template = &report.Template{ID: b.ID, SHA256: refDigest(b.ReferenceDoc)}

	var data []byte
	switch format {
	case "md":
		data, err = docx.Markdown(m, b)
	case "html":
		data, err = docx.HTML(m, b)
	case "docx":
		data, err = docx.Render(m, b)
	case "pdf":
		var engine string
		if engine, err = pdf.Select(pdfEngine); err != nil {
			fatal(err)
		}
		m.Report.Provenance.Renderer += "+pdf/" + engine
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
		if err == nil {
			fmt.Fprintf(os.Stderr, "pdf via %s\n", engine)
		}
	}
	if err != nil {
		fatal(err)
	}
	if outPath == "" && (format == "md" || format == "html") {
		os.Stdout.Write(data)
		return
	}
	mode := os.FileMode(0o600)
	if format == "md" || format == "html" {
		mode = 0o644
	}
	if err := os.WriteFile(outPath, data, mode); err != nil {
		fatal(fmt.Errorf("write %s: %w", outPath, err))
	}
	fmt.Fprintf(os.Stderr, "wrote %s (%d bytes, template %s, %s)\n", outPath, len(data), b.ID, m.Report.Provenance.Renderer)
}

func writeReportText(w io.Writer, m report.Model) {
	r := m.Report
	fmt.Fprintln(w, r.Title)
	for _, line := range []struct{ k, v string }{
		{"Client", r.Client}, {"System", r.System}, {"Marking", r.Marking},
	} {
		if line.v != "" {
			fmt.Fprintf(w, "%-8s %s\n", line.k+":", line.v)
		}
	}
	fmt.Fprintf(w, "\nscope %d  satisfied %d  not-satisfied %d  undetermined %d\n",
		r.Summary.Scope, r.Summary.Satisfied, r.Summary.NotSatisfied, r.Summary.Undetermined)
	if len(r.Exceptions) == 0 {
		fmt.Fprintln(w, "\nno exceptions recorded")
	} else {
		fmt.Fprintf(w, "\nexceptions (%d):\n", len(r.Exceptions))
		for _, c := range r.Exceptions {
			note := c.Text
			if strings.TrimSpace(note) == "" {
				note = c.Remarks
			}
			if strings.TrimSpace(note) == "" {
				note = "(no note recorded)"
			}
			fmt.Fprintf(w, "  %-12s %s\n", c.ControlID, note)
		}
	}
	fmt.Fprintf(w, "\n%s\n", r.Notice)
}

func refDigest(path string) string {
	sum, err := digest.File(path)
	if err != nil {
		return ""
	}
	return sum
}

// cmdPublish sends the report to Confluence. The dangerous failure is not a
// failed request, it is a successful one against somebody else's page, so the
// record of what this tool created is the gate.
func cmdPublish(args []string) {
	fs := flag.NewFlagSet("publish", flag.ExitOnError)
	arPath := fs.String("ar", "", "path/URL to the assessment-results document")
	brandPath := fs.String("brand", "", "brand pack (report/brand/<pack>/brand.json)")
	space := fs.String("space", "", "Confluence space key")
	base := fs.String("base", "", "Confluence base URL, e.g. https://acme.atlassian.net")
	email := fs.String("email", "", "Atlassian account email (or CONFLUENCE_EMAIL)")
	title := fs.String("title", "", "page title (default: the report title)")
	state := fs.String("state", "", "publish record (default: <ar>.confluence.json beside a local AR)")
	tokenEnv := fs.String("token-env", "CONFLUENCE_TOKEN", "environment variable holding the API token")
	dry := fs.Bool("dry-run", false, "print what would be published, and stop")
	fs.Parse(args)

	require(*arPath != "" && *brandPath != "" && *space != "" && *base != "", fs)

	arData, err := resolveInput(*arPath)
	if err != nil {
		fatal(fmt.Errorf("read assessment results: %w", err))
	}
	m, err := report.Build(report.Options{AR: arData, ARName: *arPath})
	if err != nil {
		fatal(err)
	}
	b, err := docx.LoadBrand(*brandPath)
	if err != nil {
		fatal(err)
	}
	body, err := docx.Fragment(m, b)
	if err != nil {
		fatal(err)
	}

	if *title == "" {
		*title = m.Report.Title
	}
	if *state == "" {
		if strings.HasPrefix(*arPath, "http://") || strings.HasPrefix(*arPath, "https://") || *arPath == "-" {
			fatal(fmt.Errorf("--state is required when the assessment results are not a local file"))
		}
		*state = *arPath + ".confluence.json"
	}

	if *dry {
		fmt.Printf("would publish %q to space %s at %s\n  body: %d bytes, sha256 %s\n  record: %s\n",
			*title, *space, strings.TrimRight(*base, "/"), len(body), digest.Bytes(body)[:12], *state)
		return
	}

	token := os.Getenv(*tokenEnv)
	if token == "" {
		fatal(fmt.Errorf("no API token: set %s (a Confluence API token, paired with the account email)", *tokenEnv))
	}
	if *email == "" {
		*email = os.Getenv("CONFLUENCE_EMAIL")
	}
	if *email == "" {
		fatal(fmt.Errorf("no account email: pass --email or set CONFLUENCE_EMAIL"))
	}

	out, err := confluence.Publish(confluence.Client{Base: *base, Email: *email, Token: token}, confluence.Request{
		Space: *space, Title: *title, Body: string(body), State: *state,
	})
	if err != nil {
		fatal(err)
	}
	if out.URL == "" {
		fmt.Printf("%s: page %s\n", out.Action, out.PageID)
	} else {
		fmt.Printf("%s: page %s %s\n", out.Action, out.PageID, out.URL)
	}
}

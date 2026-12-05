// Package pdf renders the report as a PDF, through whichever engine the machine
// has.
//
// Two engines, chosen for fidelity rather than convenience:
//
//   - soffice (LibreOffice) converts the DOCX, so the PDF is the branded Word
//     document and nothing about the layout is re-implemented;
//   - chromium prints the HTML projection of the same Markdown, which is what a
//     machine without LibreOffice can manage.
//
// Chrome stamps the PDF with the wall clock. The stamps are fixed-length
// strings, so they are replaced in place with a fixed date: same length, no xref
// offset moves, and two runs become byte-identical.
package pdf

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// Engines named on the command line.
const (
	Auto     = "auto"
	Soffice  = "soffice"
	Chromium = "chromium"
	None     = "none"
)

var lookPath = exec.LookPath

// macChromePath is the app-bundle location a Mac has even when PATH is minimal;
// it is a variable so tests can pretend the machine has no browser.
var macChromePath = "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"

// Select resolves an engine name to one this machine can run.
func Select(engine string) (string, error) {
	switch engine {
	case "", Auto:
		if _, err := lookPath("soffice"); err == nil {
			return Soffice, nil
		}
		if _, err := ChromePath(); err == nil {
			return Chromium, nil
		}
		return "", fmt.Errorf("no PDF engine available: install libreoffice (soffice, converts the DOCX, best fidelity) or a Chromium browser (chromium, prints the HTML)")
	case Soffice:
		if _, err := lookPath("soffice"); err != nil {
			return "", fmt.Errorf("--pdf-engine soffice: libreoffice not found on PATH")
		}
		return Soffice, nil
	case Chromium:
		if _, err := ChromePath(); err != nil {
			return "", err
		}
		return Chromium, nil
	case None:
		return "", fmt.Errorf("--pdf-engine none: PDF rendering is disabled")
	default:
		return "", fmt.Errorf("unknown --pdf-engine %q (auto | soffice | chromium | none)", engine)
	}
}

// ChromePath finds a Chromium-family browser.
func ChromePath() (string, error) {
	for _, name := range []string{"google-chrome", "chromium", "chromium-browser", "chrome"} {
		if p, err := lookPath(name); err == nil {
			return p, nil
		}
	}
	if _, err := os.Stat(macChromePath); err == nil {
		return macChromePath, nil
	}
	return "", fmt.Errorf("no Chromium-family browser found (looked for google-chrome, chromium, chromium-browser and %s)", macChromePath)
}

// FromDOCX converts the DOCX (soffice only; the branded document is the source).
func FromDOCX(docx []byte) ([]byte, error) {
	if _, err := lookPath("soffice"); err != nil {
		return nil, fmt.Errorf("soffice not found on PATH")
	}
	dir, err := os.MkdirTemp("", "oscal-pdf")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	src := filepath.Join(dir, "report.docx")
	if err := os.WriteFile(src, docx, 0o600); err != nil {
		return nil, err
	}
	cmd := exec.Command("soffice", "--headless", "--convert-to", "pdf", "--outdir", dir, src)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("soffice: %w: %s", err, stderr.String())
	}
	out, err := os.ReadFile(filepath.Join(dir, "report.pdf"))
	if err != nil {
		return nil, fmt.Errorf("soffice produced no PDF: %w", err)
	}
	return normalise(out), nil
}

// FromMarkdown renders the HTML projection and prints it with a browser.
func FromMarkdown(md []byte) ([]byte, error) {
	chrome, err := ChromePath()
	if err != nil {
		return nil, err
	}
	if _, err := lookPath("pandoc"); err != nil {
		return nil, fmt.Errorf("pandoc not found on PATH (it builds the HTML the browser prints)")
	}
	dir, err := os.MkdirTemp("", "oscal-pdf")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)

	src := filepath.Join(dir, "report.md")
	html := filepath.Join(dir, "report.html")
	out := filepath.Join(dir, "report.pdf")
	if err := os.WriteFile(src, md, 0o600); err != nil {
		return nil, err
	}
	// A print stylesheet: the browser's default margins are cramped, and the
	// body needs a readable measure at A4 width.
	css := filepath.Join(dir, "print.css")
	if err := os.WriteFile(css, []byte("@page { size: A4; margin: 20mm }\nbody { font-family: -apple-system, Segoe UI, Helvetica, Arial, sans-serif; font-size: 10.5pt; line-height: 1.4 }\ntable { border-collapse: collapse; width: 100% }\nth, td { border: 1px solid #999; padding: 4px 6px; text-align: left }\nth { background: #1F3864; color: #fff }\n"), 0o600); err != nil {
		return nil, err
	}
	build := exec.Command("pandoc", "--from=markdown", "--to=html5", "--standalone", "--css="+css, "--output="+html, src)
	var stderr bytes.Buffer
	build.Stderr = &stderr
	if err := build.Run(); err != nil {
		return nil, fmt.Errorf("pandoc: %w: %s", err, stderr.String())
	}

	print := exec.Command(chrome, "--headless", "--disable-gpu", "--no-pdf-header-footer",
		"--run-all-compositor-stages-before-draw", "--virtual-time-budget=2000",
		"--print-to-pdf="+out, "file://"+html)
	stderr.Reset()
	print.Stderr = &stderr
	if err := print.Run(); err != nil {
		return nil, fmt.Errorf("chromium print-to-pdf: %w: %s", err, stderr.String())
	}
	data, err := os.ReadFile(out)
	if err != nil {
		return nil, fmt.Errorf("the browser produced no PDF: %w", err)
	}
	return normalise(data), nil
}

// normalise replaces the engine's wall-clock stamps with a fixed date. The
// strings are the same length, so every cross-reference offset stays valid.
var dateRe = regexp.MustCompile(`D:\d{14}`)

func normalise(pdf []byte) []byte {
	return dateRe.ReplaceAll(pdf, []byte("D:19700101000000"))
}

// Doctor says what this machine can produce.
func Doctor() string {
	var parts []string
	if _, err := lookPath("soffice"); err == nil {
		parts = append(parts, "soffice")
	}
	if p, err := ChromePath(); err == nil {
		parts = append(parts, "chromium ("+filepath.Base(p)+")")
	}
	if len(parts) == 0 {
		return "pdf: no engine — install libreoffice or a Chromium browser"
	}
	return "pdf: " + strings.Join(parts, ", ")
}

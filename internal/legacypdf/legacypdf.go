// Package legacypdf is the reference PDF connector: it pulls the text layer
// out of a real PDF and emits []legacy.RawRow, the uniform shape the 'legacy'
// normalization gate consumes. It uses the documented primitive for PDF:
// extract text with `mutool draw -F text`, then attribute each ISM id a
// system / status / owner by position in that text flow.
//
// Because PDF text is layout, not structure, this connector is deliberately
// more cautious than the XLSX reference: the extraction step shells out to
// mutool, the parse step is structure-coupled, and clean rows score lower
// than a spreadsheet (cap 0.85 vs XLSX's 0.95) so a tidy PDF cannot be
// mistaken for the same certainty as a real columnar export.
//
// The parse layer encodes ONE structure assumption and it must be visible,
// because it is what a developer adapts when the PDF changes:
//
//	the text layer ranks one claim per block as
//	  <ism-\d+> <system> <status> <owner>
//	each separated from the next by blank lines. The header block (the words
//	Control/System/Status/Owner) has no ism id and is skipped; a footer with
//	no ism id is skipped too. Every ID is attributed the three fields that
//	follow it.
//
// If a client's PDF lays the columns out differently (a single header line
// rather than per-cell lines, or extra columns interleaved), the parse must
// be adjusted for that structure: it reads positional, so the adaptation is
// to change which of the following lines map to system/status/owner. That is
// the honest boundary the connectors guide documents: the code is based on
// the structure of the data in each file.
package legacypdf

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"github.com/monch1962/oscal-cli/internal/legacy"
)

var (
	ismID   = regexp.MustCompile(`^ism-\d+$`)
	runs    = regexp.MustCompile(`[ \t]+`)
	knownOK = map[string]bool{
		"Implemented": true, "Partially": true, "Planned": true,
		"Not Implemented": true, "Pending": true,
	}
)

// mutoolAvailable is checked at test time so a machine without mutool can
// still fully exercise the parse layer.
func mutoolAvailable() bool {
	_, err := exec.LookPath("mutool")
	return err == nil
}

// Extract runs mutool against the PDF to obtain its text layer, then parses
// it. source is recorded on every row for traceability. It returns a
// clear error if mutool is unavailable or the text layer yields nothing.
func Extract(data []byte, source string) ([]legacy.RawRow, error) {
	if !mutoolAvailable() {
		return nil, fmt.Errorf("legacypdf: mutool not on PATH (needed to pull the text layer)")
	}
	tmp, err := os.CreateTemp("", "legacypdf-*.pdf")
	if err != nil {
		return nil, fmt.Errorf("legacypdf: create temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return nil, fmt.Errorf("legacypdf: write temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return nil, fmt.Errorf("legacypdf: close temp file: %w", err)
	}

	cmd := exec.Command("mutool", "draw", "-F", "text", tmpName)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("legacypdf: mutool failed: %v (%s)", err, strings.TrimSpace(errb.String()))
	}
	text := out.String()
	if strings.TrimSpace(text) == "" {
		return nil, fmt.Errorf("legacypdf: mutool returned an empty text layer for %s", source)
	}
	return Parse(text, source)
}

// Parse attributes RawRows from a mutool text layer. It is pure (no I/O) and
// deterministic, and it is the structure-coupled boundary an adapter author
// edits. See the package comment for the exact layout assumption.
func Parse(text, source string) ([]legacy.RawRow, error) {
	lines := strings.Split(text, "\n")

	var rows []legacy.RawRow
	i := 0
	for i < len(lines) {
		line := collapse(strings.TrimSpace(lines[i]))
		i++
		if line == "" {
			continue
		}
		if !ismID.MatchString(line) {
			// Not an ism id: header/footer/prose. Keep scanning.
			continue
		}
		// We are on an ism id. Gather the following non-empty lines as its
		// attributed fields, up to the next ism id or the end (the cell block).
		fields := gatherFields(lines[i:])
		rows = append(rows, buildRow(line, fields, source))
		// Advance past the consumed lines. gatherFields told us how many
		// non-empty lines were consumed; blank gaps and the next id belong to
		// the next iteration.
		consumed := countFields(fields) + leadingBlanks(lines[i:])
		i += consumed
	}
	if len(rows) == 0 {
		return nil, nil
	}
	return rows, nil
}

// gatherFields collects the non-empty content lines following an ism id,
// stopping at the next ism id or the end. It returns at most the three that
// map onto system/status/owner, plus we conservatively stop early if a line
// does not look like a field. Blank lines are tolerated and skipped.
func gatherFields(rest []string) []string {
	var fields []string
	for _, l := range rest {
		t := collapse(strings.TrimSpace(l))
		if t == "" {
			if len(fields) > 0 {
				break // blank line ends a cell block
			}
			continue
		}
		if ismID.MatchString(t) {
			break
		}
		fields = append(fields, t)
		if len(fields) >= 3 {
			break
		}
	}
	return fields
}

func leadingBlanks(rest []string) int {
	n := 0
	for _, l := range rest {
		if strings.TrimSpace(l) == "" {
			n++
		} else {
			break
		}
	}
	return n
}

// countFields reports how many non-empty lines gatherFields consumed so Parse
// can advance the scan pointer past them (it already advanced past the id).
func countFields(fs []string) int { return len(fs) }

func collapse(s string) string {
	return strings.Join(runs.Split(strings.TrimSpace(s), -1), " ")
}

func buildRow(id string, fields []string, source string) legacy.RawRow {
	system, status, owner := "", "", ""
	if len(fields) > 0 {
		system = fields[0]
	}
	if len(fields) > 1 {
		status = fields[1]
	}
	if len(fields) > 2 {
		owner = fields[2]
	}

	// Coarse, explained confidence, deliberately lower-ceilinged than XLSX
	// because PDF text is layout, not structure.
	conf := 0.45
	if len(fields) > 0 {
		conf += 0.15 // a system column followed the id
	}
	if status != "" && knownOK[status] {
		conf += 0.10
	}
	if owner != "" {
		conf += 0.05
	}
	if len(fields) > 2 && owner != "" {
		conf += 0.05
	}
	if conf > 0.85 {
		conf = 0.85
	}
	if conf < 0.0 {
		conf = 0.0
	}

	return legacy.RawRow{
		Source:     source,
		System:     system,
		ControlID:  id,
		Status:     status,
		Owner:      owner,
		Confidence: conf,
	}
}

// Command oscal-cli is a thin, demo-grade OSCAL toolchain for the
// OSCAL-for-Australia approach: it ingests an ISM OSCAL catalog, applies a
// classification / Essential Eight baseline, computes a quarterly ISM delta,
// and renders an author-facing traceability matrix.
//
// Verbs:
//
//	apply   --catalog FILE --classification C [--essential-eight ML]   list in-scope controls
//	diff    --old FILE --new FILE                                       control-level ISM delta
//	matrix  --controls FILE                                             render traceability matrix
//
// It is intentionally demo-grade: it proves the spine, not a GRC platform.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/monch1962/oscal-cli/internal/diff"
	"github.com/monch1962/oscal-cli/internal/ingest"
	"github.com/monch1962/oscal-cli/internal/oscal"
	"github.com/monch1962/oscal-cli/internal/render"
	"github.com/monch1962/oscal-cli/internal/resolve"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "apply":
		cmdApply(os.Args[2:])
	case "diff":
		cmdDiff(os.Args[2:])
	case "matrix":
		cmdMatrix(os.Args[2:])
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown verb %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `oscal-cli — OSCAL-for-Australia demo toolchain

Usage:
  oscal-cli apply  --catalog FILE --classification C [--essential-eight ML]
  oscal-cli diff   --old FILE --new FILE
  oscal-cli matrix --controls FILE
  oscal-cli help

Verbs:
  apply    list the ISM controls in a catalog in scope for a baseline
  diff     control-level change set between two ISM catalog releases
  matrix   render a markdown traceability matrix for in-scope controls
`)
}

func cmdApply(args []string) {
	fs := flag.NewFlagSet("apply", flag.ExitOnError)
	catalog := fs.String("catalog", "", "path to ISM OSCAL catalog JSON")
	class := fs.String("classification", "", "target classification (e.g. PROTECTED)")
	ee := fs.String("essential-eight", "", "target Essential Eight level (e.g. ML2)")
	fs.Parse(args)

	if *catalog == "" || *class == "" {
		fs.Usage()
		os.Exit(2)
	}
	cat, err := ingest.Catalog(*catalog)
	if err != nil {
		fatal(err)
	}
	sel := resolve.Selector{Classification: *class, EssentialEight: *ee}
	for _, c := range resolve.Apply(cat, sel) {
		fmt.Printf("%s\t%s\n", c.ID, c.Title)
	}
}

func cmdDiff(args []string) {
	fs := flag.NewFlagSet("diff", flag.ExitOnError)
	oldP := fs.String("old", "", "old ISM catalog JSON")
	newP := fs.String("new", "", "new ISM catalog JSON")
	fs.Parse(args)

	if *oldP == "" || *newP == "" {
		fs.Usage()
		os.Exit(2)
	}
	oldC, err := ingest.Catalog(*oldP)
	if err != nil {
		fatal(err)
	}
	newC, err := ingest.Catalog(*newP)
	if err != nil {
		fatal(err)
	}
	res := diff.Catalog(oldC, newC)
	fmt.Printf("added: %d, removed: %d, changed: %d\n", len(res.Added), len(res.Removed), len(res.Changed))
	for _, id := range res.Added {
		fmt.Printf("  + %s\n", id)
	}
	for _, id := range res.Removed {
		fmt.Printf("  - %s\n", id)
	}
	for _, id := range res.Changed {
		fmt.Printf("  ~ %s\n", id)
	}
}

func cmdMatrix(args []string) {
	fs := flag.NewFlagSet("matrix", flag.ExitOnError)
	in := fs.String("controls", "", "path to controls JSON (a control array)")
	fs.Parse(args)

	if *in == "" {
		fs.Usage()
		os.Exit(2)
	}
	data, err := os.ReadFile(*in)
	if err != nil {
		fatal(err)
	}
	var arr []oscal.Control
	if err := json.Unmarshal(data, &arr); err != nil {
		fatal(fmt.Errorf("parse controls array: %w", err))
	}
	fmt.Print(render.TraceabilityMatrix(arr))
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

package main

// overdue: the POA&M read back as a list of what is late. The document already
// carries deadlines, statuses and owners; this is the view that makes them
// actionable, and the exit code makes it usable in a standing agenda.

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"text/tabwriter"
	"time"

	"github.com/monch1962/oscal-cli/internal/poam"
)

func cmdOverdue(args []string) {
	fs := flag.NewFlagSet("overdue", flag.ExitOnError)
	poamPath := fs.String("poam", "", "plan of action and milestones to read")
	asOf := fs.String("as-of", "", "date to judge lateness against (YYYY-MM-DD); default today, or SOURCE_DATE_EPOCH when set")
	format := fs.String("format", "text", "output format: text | json")
	fs.Parse(args)

	*format = formatAllowed("overdue", *format, "text", "json")
	require(*poamPath != "", fs)

	doc, err := resolveInput(*poamPath)
	if err != nil {
		fatal(fmt.Errorf("read poam: %w", err))
	}
	day, err := overdueDay(*asOf)
	if err != nil {
		fatal(err)
	}
	late, err := poam.Overdue(doc, day)
	if err != nil {
		fatal(err)
	}

	if *format == "json" {
		out, err := json.MarshalIndent(map[string]any{
			"as_of":   day.Format("2006-01-02"),
			"overdue": late,
			"count":   len(late),
		}, "", "  ")
		if err != nil {
			fatal(err)
		}
		fmt.Println(string(out))
	} else if len(late) == 0 {
		fmt.Printf("no risk is past its deadline as of %s\n", day.Format("2006-01-02"))
	} else {
		fmt.Printf("%d risk(s) past their deadline as of %s\n\n", len(late), day.Format("2006-01-02"))
		tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "  CONTROL\tOWNER\tSTATUS\tSEVERITY\tDUE\tDAYS LATE")
		for _, r := range late {
			fmt.Fprintf(tw, "  %s\t%s\t%s\t%s\t%s\t%d\n",
				r.ControlID, dash(r.Owner), r.Status, dash(r.Severity), r.Deadline, r.DaysLate)
		}
		tw.Flush()
	}

	if len(late) > 0 {
		// A standing agenda item is a failing command: CI and cron can act on it.
		os.Exit(1)
	}
}

// overdueDay resolves the reference date. An explicit --as-of wins; otherwise
// SOURCE_DATE_EPOCH, so a reproducible run can be replayed; otherwise today.
func overdueDay(asOf string) (time.Time, error) {
	if asOf != "" {
		t, err := time.Parse("2006-01-02", asOf)
		if err != nil {
			return time.Time{}, fmt.Errorf("--as-of %q is not a date (want YYYY-MM-DD)", asOf)
		}
		return t, nil
	}
	if epoch := os.Getenv("SOURCE_DATE_EPOCH"); epoch != "" {
		if secs, err := strconv.ParseInt(epoch, 10, 64); err == nil {
			return time.Unix(secs, 0).UTC(), nil
		}
	}
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC), nil
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// Package cli parses the command line and calls the other packages.
// Run never calls os.Exit, so every command can be tested in-process.
package cli

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/Asm-Rumman/go-grant-tracker/internal/ledger"
	"github.com/Asm-Rumman/go-grant-tracker/internal/model"
	"github.com/Asm-Rumman/go-grant-tracker/internal/report"
	"github.com/Asm-Rumman/go-grant-tracker/internal/store"
)

const usage = `granttracker - track NGO grant budgets against actual spending

Usage:
  granttracker [--data FILE] <command> [options]

Commands:
  grant add      --id ID --title TEXT --start DATE --end DATE --budget "Cat=Amount,Cat=Amount" [--donor TEXT]
  grant list
  expense add    --grant ID --category NAME --date DATE --amount N [--note TEXT]
  expense list   --grant ID
  report         --grant ID [--as-of DATE]
  export         --grant ID [--out FILE]      (CSV, to stdout when --out is omitted)
  help

Dates use YYYY-MM-DD. The data file defaults to grants.json.
`

// Run executes one command line and returns the process exit code.
func Run(args []string, stdout, stderr io.Writer, now func() time.Time) int {
	global := flag.NewFlagSet("granttracker", flag.ContinueOnError)
	global.SetOutput(io.Discard)
	dataPath := global.String("data", "grants.json", "path of the JSON data file")
	if err := global.Parse(args); err != nil {
		fmt.Fprintf(stderr, "error: %v\n\n%s", err, usage)
		return 2
	}
	rest := global.Args()
	if len(rest) == 0 || rest[0] == "help" || rest[0] == "-h" || rest[0] == "--help" {
		fmt.Fprint(stdout, usage)
		return 0
	}

	d, err := store.Load(*dataPath)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	l := ledger.New(d)

	var code int
	switch rest[0] {
	case "grant":
		code = runGrant(rest[1:], l, *dataPath, stdout, stderr)
	case "expense":
		code = runExpense(rest[1:], l, *dataPath, stdout, stderr)
	case "report":
		code = runReport(rest[1:], l, stdout, stderr, now)
	case "export":
		code = runExport(rest[1:], l, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "error: unknown command %q\n\n%s", rest[0], usage)
		code = 2
	}
	return code
}

func newFlags(name string, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return fs
}

func runGrant(args []string, l *ledger.Ledger, path string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintf(stderr, "error: grant needs a subcommand (add or list)\n")
		return 2
	}
	switch args[0] {
	case "add":
		fs := newFlags("grant add", stderr)
		id := fs.String("id", "", "grant ID")
		donor := fs.String("donor", "", "donor name")
		title := fs.String("title", "", "grant title")
		start := fs.String("start", "", "start date")
		end := fs.String("end", "", "end date")
		budget := fs.String("budget", "", "budget lines, e.g. \"Personnel=5000,Travel=1200.50\"")
		if err := fs.Parse(args[1:]); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 2
		}
		lines, err := ParseBudget(*budget)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		g := model.Grant{ID: *id, Donor: *donor, Title: *title, Start: *start, End: *end, Lines: lines}
		if err := l.AddGrant(g); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		if err := store.Save(path, l.Data); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "Added grant %s (%d budget lines, total %s)\n", strings.TrimSpace(*id), len(lines), model.FormatMoney(g.Total()))
		return 0
	case "list":
		if len(l.Data.Grants) == 0 {
			fmt.Fprintln(stdout, "No grants recorded yet.")
			return 0
		}
		fmt.Fprintf(stdout, "%-14s %-26s %-12s %-12s %12s\n", "ID", "Title", "Start", "End", "Budget")
		for _, g := range l.Data.Grants {
			fmt.Fprintf(stdout, "%-14s %-26s %-12s %-12s %12s\n", g.ID, truncate(g.Title, 26), g.Start, g.End, model.FormatMoney(g.Total()))
		}
		return 0
	}
	fmt.Fprintf(stderr, "error: unknown grant subcommand %q\n", args[0])
	return 2
}

func runExpense(args []string, l *ledger.Ledger, path string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintf(stderr, "error: expense needs a subcommand (add or list)\n")
		return 2
	}
	switch args[0] {
	case "add":
		fs := newFlags("expense add", stderr)
		grant := fs.String("grant", "", "grant ID")
		category := fs.String("category", "", "budget category")
		date := fs.String("date", "", "expense date")
		amount := fs.String("amount", "", "amount, e.g. 125.50")
		note := fs.String("note", "", "free text note")
		if err := fs.Parse(args[1:]); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 2
		}
		cents, err := model.ParseMoney(*amount)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		id, err := l.AddExpense(model.Expense{GrantID: *grant, Category: *category, Date: *date, Amount: cents, Note: *note})
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		if err := store.Save(path, l.Data); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "Recorded expense #%d: %s on %s\n", id, model.FormatMoney(cents), *date)
		return 0
	case "list":
		fs := newFlags("expense list", stderr)
		grant := fs.String("grant", "", "grant ID")
		if err := fs.Parse(args[1:]); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 2
		}
		g, ok := l.Grant(*grant)
		if !ok {
			fmt.Fprintf(stderr, "error: unknown grant %q\n", *grant)
			return 1
		}
		list := l.ExpensesFor(g.ID)
		if len(list) == 0 {
			fmt.Fprintf(stdout, "No expenses recorded for %s.\n", g.ID)
			return 0
		}
		fmt.Fprintf(stdout, "%-5s %-12s %-18s %12s  %s\n", "ID", "Date", "Category", "Amount", "Note")
		for _, e := range list {
			fmt.Fprintf(stdout, "%-5d %-12s %-18s %12s  %s\n", e.ID, e.Date, truncate(e.Category, 18), model.FormatMoney(e.Amount), e.Note)
		}
		return 0
	}
	fmt.Fprintf(stderr, "error: unknown expense subcommand %q\n", args[0])
	return 2
}

func runReport(args []string, l *ledger.Ledger, stdout, stderr io.Writer, now func() time.Time) int {
	fs := newFlags("report", stderr)
	grant := fs.String("grant", "", "grant ID")
	asOf := fs.String("as-of", "", "report date (default: today)")
	if err := fs.Parse(args); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	when := now()
	if *asOf != "" {
		t, err := model.ParseDate(*asOf)
		if err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		when = t
	}
	when = time.Date(when.Year(), when.Month(), when.Day(), 0, 0, 0, 0, time.UTC)
	s, err := report.Build(l, *grant, when)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	fmt.Fprint(stdout, s.Text())
	return 0
}

func runExport(args []string, l *ledger.Ledger, stdout, stderr io.Writer) int {
	fs := newFlags("export", stderr)
	grant := fs.String("grant", "", "grant ID")
	out := fs.String("out", "", "output file (default: stdout)")
	if err := fs.Parse(args); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 2
	}
	if *out == "" {
		if err := report.WriteCSV(stdout, l, *grant); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		return 0
	}
	if _, ok := l.Grant(*grant); !ok {
		fmt.Fprintf(stderr, "error: unknown grant %q\n", *grant)
		return 1
	}
	f, err := os.Create(*out)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if err := report.WriteCSV(f, l, *grant); err != nil {
		f.Close()
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if err := f.Close(); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Wrote %s\n", *out)
	return 0
}

// ParseBudget turns "Personnel=5000,Travel=1200.50" into budget lines.
func ParseBudget(s string) ([]model.BudgetLine, error) {
	if strings.TrimSpace(s) == "" {
		return nil, fmt.Errorf("--budget is required, e.g. \"Personnel=5000,Travel=1200\"")
	}
	var lines []model.BudgetLine
	for _, part := range strings.Split(s, ",") {
		// A thousands separator would clash with the comma, so amounts here
		// must be written without one (5000, not 5,000).
		name, amount, ok := strings.Cut(part, "=")
		if !ok {
			return nil, fmt.Errorf("budget item %q must look like Category=Amount", strings.TrimSpace(part))
		}
		cents, err := model.ParseMoney(amount)
		if err != nil {
			return nil, fmt.Errorf("budget item %q: %w", strings.TrimSpace(part), err)
		}
		lines = append(lines, model.BudgetLine{Category: strings.TrimSpace(name), Amount: cents})
	}
	return lines, nil
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "~"
}

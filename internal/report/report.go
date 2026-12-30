// Package report turns a ledger into budget-versus-actual summaries.
package report

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	"github.com/Asm-Rumman/go-grant-tracker/internal/ledger"
	"github.com/Asm-Rumman/go-grant-tracker/internal/model"
)

// Status labels used for each budget line.
const (
	StatusOK   = "OK"
	StatusWarn = "WARN" // 90% of the line or more is used
	StatusOver = "OVER" // more than the approved amount is spent
)

// PaceTolerance is how many percentage points spending may run ahead of the
// calendar before the report raises a pace alert.
const PaceTolerance = 10.0

// Line is one budget category with its actuals.
type Line struct {
	Category    string
	Budget      int64
	Spent       int64
	Remaining   int64
	PercentUsed float64
	Status      string
}

// Summary is the full budget-versus-actual picture of one grant.
type Summary struct {
	GrantID        string
	Title          string
	Donor          string
	AsOf           string
	Lines          []Line
	TotalBudget    int64
	TotalSpent     int64
	TotalRemaining int64
	PercentSpent   float64
	PercentTime    float64
	DaysLeft       int
	Alerts         []string
}

// Build computes the summary of a grant as of the given day. Expenses dated
// after asOf are ignored, so a report can be rerun for any past date.
func Build(l *ledger.Ledger, grantID string, asOf time.Time) (Summary, error) {
	g, ok := l.Grant(grantID)
	if !ok {
		return Summary{}, fmt.Errorf("unknown grant %q", grantID)
	}
	start, err := model.ParseDate(g.Start)
	if err != nil {
		return Summary{}, err
	}
	end, err := model.ParseDate(g.End)
	if err != nil {
		return Summary{}, err
	}
	asOfText := asOf.Format(model.DateLayout)
	spent := l.SpentByCategory(g.ID, asOfText)

	s := Summary{GrantID: g.ID, Title: g.Title, Donor: g.Donor, AsOf: asOfText}
	for _, bl := range g.Lines {
		line := Line{Category: bl.Category, Budget: bl.Amount, Spent: spent[bl.Category]}
		line.Remaining = line.Budget - line.Spent
		line.PercentUsed = percent(line.Spent, line.Budget)
		switch {
		case line.Spent > line.Budget:
			line.Status = StatusOver
			s.Alerts = append(s.Alerts, fmt.Sprintf("%s is overspent by %s", line.Category, model.FormatMoney(-line.Remaining)))
		case line.PercentUsed >= 90:
			line.Status = StatusWarn
			s.Alerts = append(s.Alerts, fmt.Sprintf("%s has used %.1f%% of its budget", line.Category, line.PercentUsed))
		default:
			line.Status = StatusOK
		}
		s.TotalBudget += line.Budget
		s.TotalSpent += line.Spent
		s.Lines = append(s.Lines, line)
	}
	s.TotalRemaining = s.TotalBudget - s.TotalSpent
	s.PercentSpent = percent(s.TotalSpent, s.TotalBudget)
	s.PercentTime = timeElapsed(start, end, asOf)
	s.DaysLeft = daysLeft(end, asOf)

	if asOf.Before(start) {
		s.Alerts = append(s.Alerts, "the grant has not started yet")
	} else if s.PercentSpent > s.PercentTime+PaceTolerance {
		s.Alerts = append(s.Alerts, fmt.Sprintf("spending is ahead of schedule: %.1f%% spent but only %.1f%% of the period has passed", s.PercentSpent, s.PercentTime))
	}
	if asOf.After(end) && s.TotalRemaining > 0 {
		s.Alerts = append(s.Alerts, fmt.Sprintf("the grant has ended with %s unspent", model.FormatMoney(s.TotalRemaining)))
	}
	return s, nil
}

func percent(part, whole int64) float64 {
	if whole <= 0 {
		return 0
	}
	return math.Round(float64(part)/float64(whole)*1000) / 10
}

// timeElapsed returns how much of [start, end] has passed on asOf, as 0 to 100.
func timeElapsed(start, end, asOf time.Time) float64 {
	if !asOf.After(start) {
		return 0
	}
	if !asOf.Before(end) {
		return 100
	}
	total := end.Sub(start).Hours() + 24 // both end days count
	done := asOf.Sub(start).Hours() + 24
	p := math.Round(done/total*1000) / 10
	if p > 100 {
		p = 100
	}
	return p
}

func daysLeft(end, asOf time.Time) int {
	if !asOf.Before(end) {
		return 0
	}
	return int(end.Sub(asOf).Hours() / 24)
}

// Text renders the summary as a fixed-width table for the terminal.
func (s Summary) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Grant %s: %s\n", s.GrantID, s.Title)
	if s.Donor != "" {
		fmt.Fprintf(&b, "Donor: %s\n", s.Donor)
	}
	fmt.Fprintf(&b, "As of %s | %.1f%% of period elapsed | %d days left\n\n", s.AsOf, s.PercentTime, s.DaysLeft)
	fmt.Fprintf(&b, "%-20s %12s %12s %12s %7s  %s\n", "Category", "Budget", "Spent", "Remaining", "Used", "Status")
	for _, l := range s.Lines {
		fmt.Fprintf(&b, "%-20s %12s %12s %12s %6.1f%%  %s\n",
			clip(l.Category, 20), model.FormatMoney(l.Budget), model.FormatMoney(l.Spent), model.FormatMoney(l.Remaining), l.PercentUsed, l.Status)
	}
	fmt.Fprintf(&b, "%-20s %12s %12s %12s %6.1f%%\n", "TOTAL",
		model.FormatMoney(s.TotalBudget), model.FormatMoney(s.TotalSpent), model.FormatMoney(s.TotalRemaining), s.PercentSpent)
	if len(s.Alerts) > 0 {
		b.WriteString("\nAlerts:\n")
		for _, a := range s.Alerts {
			fmt.Fprintf(&b, "  - %s\n", a)
		}
	} else {
		b.WriteString("\nNo alerts.\n")
	}
	return b.String()
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "~"
}

// WriteCSV writes every expense of a grant as CSV, oldest first.
func WriteCSV(w io.Writer, l *ledger.Ledger, grantID string) error {
	g, ok := l.Grant(grantID)
	if !ok {
		return fmt.Errorf("unknown grant %q", grantID)
	}
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"expense_id", "grant_id", "date", "category", "amount", "note"}); err != nil {
		return err
	}
	for _, e := range l.ExpensesFor(g.ID) {
		row := []string{fmt.Sprint(e.ID), e.GrantID, e.Date, e.Category, model.FormatMoney(e.Amount), e.Note}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

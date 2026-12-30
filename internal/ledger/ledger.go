// Package ledger holds the business rules: which grants and expenses are
// valid, and how they are looked up.
package ledger

import (
	"fmt"
	"sort"
	"strings"

	"github.com/Asm-Rumman/go-grant-tracker/internal/model"
)

// Ledger wraps a data set and enforces the rules when it is changed.
type Ledger struct {
	Data *model.Data
}

// New returns a ledger around d.
func New(d *model.Data) *Ledger {
	if d.NextExpenseID < 1 {
		d.NextExpenseID = 1
	}
	return &Ledger{Data: d}
}

// Grant looks a grant up by ID (case-insensitive).
func (l *Ledger) Grant(id string) (*model.Grant, bool) {
	for i := range l.Data.Grants {
		if strings.EqualFold(l.Data.Grants[i].ID, strings.TrimSpace(id)) {
			return &l.Data.Grants[i], true
		}
	}
	return nil, false
}

// AddGrant validates and stores a new grant.
func (l *Ledger) AddGrant(g model.Grant) error {
	g.ID = strings.TrimSpace(g.ID)
	g.Donor = strings.TrimSpace(g.Donor)
	g.Title = strings.TrimSpace(g.Title)
	if g.ID == "" {
		return fmt.Errorf("grant id is required")
	}
	if g.Title == "" {
		return fmt.Errorf("grant title is required")
	}
	if _, exists := l.Grant(g.ID); exists {
		return fmt.Errorf("grant %q already exists", g.ID)
	}
	start, err := model.ParseDate(g.Start)
	if err != nil {
		return fmt.Errorf("start: %w", err)
	}
	end, err := model.ParseDate(g.End)
	if err != nil {
		return fmt.Errorf("end: %w", err)
	}
	if end.Before(start) {
		return fmt.Errorf("end date %s is before start date %s", g.End, g.Start)
	}
	if len(g.Lines) == 0 {
		return fmt.Errorf("a grant needs at least one budget line")
	}
	seen := map[string]bool{}
	for i := range g.Lines {
		g.Lines[i].Category = strings.TrimSpace(g.Lines[i].Category)
		key := strings.ToLower(g.Lines[i].Category)
		if key == "" {
			return fmt.Errorf("budget line %d has no category", i+1)
		}
		if seen[key] {
			return fmt.Errorf("budget category %q is listed twice", g.Lines[i].Category)
		}
		seen[key] = true
		if g.Lines[i].Amount <= 0 {
			return fmt.Errorf("budget for %q must be greater than zero", g.Lines[i].Category)
		}
	}
	l.Data.Grants = append(l.Data.Grants, g)
	return nil
}

// AddExpense validates and stores an expense, returning its new ID.
// The category is matched case-insensitively and stored in the grant's spelling.
func (l *Ledger) AddExpense(e model.Expense) (int, error) {
	g, ok := l.Grant(e.GrantID)
	if !ok {
		return 0, fmt.Errorf("unknown grant %q", e.GrantID)
	}
	e.GrantID = g.ID
	canonical := ""
	for _, line := range g.Lines {
		if strings.EqualFold(line.Category, strings.TrimSpace(e.Category)) {
			canonical = line.Category
			break
		}
	}
	if canonical == "" {
		return 0, fmt.Errorf("category %q is not in the budget of %s (known: %s)", e.Category, g.ID, strings.Join(Categories(g), ", "))
	}
	e.Category = canonical
	d, err := model.ParseDate(e.Date)
	if err != nil {
		return 0, err
	}
	start, _ := model.ParseDate(g.Start)
	end, _ := model.ParseDate(g.End)
	if d.Before(start) || d.After(end) {
		return 0, fmt.Errorf("date %s is outside the grant period %s to %s", e.Date, g.Start, g.End)
	}
	if e.Amount <= 0 {
		return 0, fmt.Errorf("amount must be greater than zero")
	}
	e.Note = strings.TrimSpace(e.Note)
	e.ID = l.Data.NextExpenseID
	l.Data.NextExpenseID++
	l.Data.Expenses = append(l.Data.Expenses, e)
	return e.ID, nil
}

// Categories lists the category names of a grant in budget order.
func Categories(g *model.Grant) []string {
	names := make([]string, 0, len(g.Lines))
	for _, line := range g.Lines {
		names = append(names, line.Category)
	}
	return names
}

// ExpensesFor returns the expenses of a grant ordered by date, then ID.
func (l *Ledger) ExpensesFor(grantID string) []model.Expense {
	var out []model.Expense
	for _, e := range l.Data.Expenses {
		if strings.EqualFold(e.GrantID, grantID) {
			out = append(out, e)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Date != out[j].Date {
			return out[i].Date < out[j].Date
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// SpentByCategory sums the expenses of a grant per category, optionally only
// those dated on or before asOf (pass "" for no limit).
func (l *Ledger) SpentByCategory(grantID, asOf string) map[string]int64 {
	spent := map[string]int64{}
	for _, e := range l.ExpensesFor(grantID) {
		if asOf != "" && e.Date > asOf {
			continue
		}
		spent[e.Category] += e.Amount
	}
	return spent
}

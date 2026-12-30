// Package model holds the plain data types shared by every other package,
// plus the small money and date helpers they all rely on.
package model

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// DateLayout is the only date format the tool reads and writes.
const DateLayout = "2006-01-02"

// BudgetLine is the approved budget for one category of a grant.
// Amounts are stored in cents so that totals never drift.
type BudgetLine struct {
	Category string `json:"category"`
	Amount   int64  `json:"amount_cents"`
}

// Grant is one funding agreement with a donor.
type Grant struct {
	ID    string       `json:"id"`
	Donor string       `json:"donor"`
	Title string       `json:"title"`
	Start string       `json:"start"`
	End   string       `json:"end"`
	Lines []BudgetLine `json:"lines"`
}

// Expense is one payment charged against a grant category.
type Expense struct {
	ID       int    `json:"id"`
	GrantID  string `json:"grant_id"`
	Category string `json:"category"`
	Date     string `json:"date"`
	Amount   int64  `json:"amount_cents"`
	Note     string `json:"note,omitempty"`
}

// Data is the whole contents of one JSON data file.
type Data struct {
	Grants        []Grant   `json:"grants"`
	Expenses      []Expense `json:"expenses"`
	NextExpenseID int       `json:"next_expense_id"`
}

// Total returns the sum of all budget lines of the grant.
func (g Grant) Total() int64 {
	var sum int64
	for _, l := range g.Lines {
		sum += l.Amount
	}
	return sum
}

// ParseDate parses a YYYY-MM-DD string.
func ParseDate(s string) (time.Time, error) {
	t, err := time.Parse(DateLayout, strings.TrimSpace(s))
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date %q (use YYYY-MM-DD)", s)
	}
	return t, nil
}

// ParseMoney converts text such as "1250", "1250.5" or "1,250.50" to cents.
// Negative values and more than two decimals are rejected.
func ParseMoney(s string) (int64, error) {
	clean := strings.ReplaceAll(strings.TrimSpace(s), ",", "")
	if clean == "" {
		return 0, fmt.Errorf("amount is empty")
	}
	if strings.HasPrefix(clean, "-") {
		return 0, fmt.Errorf("amount %q must not be negative", s)
	}
	whole, frac := clean, ""
	if i := strings.Index(clean, "."); i >= 0 {
		whole, frac = clean[:i], clean[i+1:]
	}
	if len(frac) > 2 {
		return 0, fmt.Errorf("amount %q has more than two decimals", s)
	}
	for len(frac) < 2 {
		frac += "0"
	}
	if whole == "" {
		whole = "0"
	}
	w, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid amount %q", s)
	}
	f, err := strconv.ParseInt(frac, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid amount %q", s)
	}
	return w*100 + f, nil
}

// FormatMoney renders cents as a plain decimal such as "1250.50".
func FormatMoney(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}

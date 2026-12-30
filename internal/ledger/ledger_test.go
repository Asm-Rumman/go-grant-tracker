package ledger

import (
	"strings"
	"testing"

	"github.com/Asm-Rumman/go-grant-tracker/internal/model"
)

func sampleGrant() model.Grant {
	return model.Grant{
		ID: "G1", Donor: "Donor", Title: "Water project",
		Start: "2026-01-01", End: "2026-12-31",
		Lines: []model.BudgetLine{{Category: "Personnel", Amount: 500000}, {Category: "Travel", Amount: 100000}},
	}
}

func newLedger(t *testing.T) *Ledger {
	t.Helper()
	l := New(&model.Data{})
	if err := l.AddGrant(sampleGrant()); err != nil {
		t.Fatal(err)
	}
	return l
}

func TestAddGrantRules(t *testing.T) {
	bad := map[string]func(g *model.Grant){
		"id":        func(g *model.Grant) { g.ID = " " },
		"title":     func(g *model.Grant) { g.Title = "" },
		"start":     func(g *model.Grant) { g.Start = "01-01-2026" },
		"end":       func(g *model.Grant) { g.End = "nope" },
		"order":     func(g *model.Grant) { g.End = "2025-12-31" },
		"nolines":   func(g *model.Grant) { g.Lines = nil },
		"zero":      func(g *model.Grant) { g.Lines[0].Amount = 0 },
		"duplicate": func(g *model.Grant) { g.Lines[1].Category = "personnel" },
		"nocat":     func(g *model.Grant) { g.Lines[0].Category = "" },
	}
	for name, mutate := range bad {
		l := New(&model.Data{})
		g := sampleGrant()
		g.Lines = append([]model.BudgetLine(nil), g.Lines...)
		mutate(&g)
		if err := l.AddGrant(g); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestDuplicateGrantIDIsRejectedCaseInsensitively(t *testing.T) {
	l := newLedger(t)
	g := sampleGrant()
	g.ID = "g1"
	if err := l.AddGrant(g); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Errorf("expected duplicate error, got %v", err)
	}
}

func TestAddExpenseHappyPathAndCanonicalCategory(t *testing.T) {
	l := newLedger(t)
	id, err := l.AddExpense(model.Expense{GrantID: "g1", Category: "travel", Date: "2026-03-01", Amount: 2500, Note: " bus "})
	if err != nil {
		t.Fatal(err)
	}
	if id != 1 {
		t.Errorf("id = %d, want 1", id)
	}
	e := l.Data.Expenses[0]
	if e.Category != "Travel" || e.GrantID != "G1" || e.Note != "bus" {
		t.Errorf("expense not normalised: %+v", e)
	}
	id2, _ := l.AddExpense(model.Expense{GrantID: "G1", Category: "Travel", Date: "2026-03-02", Amount: 100})
	if id2 != 2 {
		t.Errorf("second id = %d, want 2", id2)
	}
}

func TestAddExpenseRejections(t *testing.T) {
	l := newLedger(t)
	cases := map[string]model.Expense{
		"unknown grant": {GrantID: "X", Category: "Travel", Date: "2026-03-01", Amount: 1},
		"unknown cat":   {GrantID: "G1", Category: "Food", Date: "2026-03-01", Amount: 1},
		"before start":  {GrantID: "G1", Category: "Travel", Date: "2025-12-31", Amount: 1},
		"after end":     {GrantID: "G1", Category: "Travel", Date: "2027-01-01", Amount: 1},
		"bad date":      {GrantID: "G1", Category: "Travel", Date: "yesterday", Amount: 1},
		"zero amount":   {GrantID: "G1", Category: "Travel", Date: "2026-03-01", Amount: 0},
		"negative":      {GrantID: "G1", Category: "Travel", Date: "2026-03-01", Amount: -5},
	}
	for name, e := range cases {
		if _, err := l.AddExpense(e); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	if len(l.Data.Expenses) != 0 {
		t.Errorf("rejected expenses must not be stored, have %d", len(l.Data.Expenses))
	}
	if l.Data.NextExpenseID != 1 {
		t.Errorf("failed adds must not consume ids, next = %d", l.Data.NextExpenseID)
	}
}

func TestExpensesForIsSortedAndFiltered(t *testing.T) {
	l := newLedger(t)
	other := sampleGrant()
	other.ID = "G2"
	l.AddGrant(other)
	l.AddExpense(model.Expense{GrantID: "G1", Category: "Travel", Date: "2026-05-01", Amount: 1})
	l.AddExpense(model.Expense{GrantID: "G2", Category: "Travel", Date: "2026-01-01", Amount: 1})
	l.AddExpense(model.Expense{GrantID: "G1", Category: "Travel", Date: "2026-02-01", Amount: 1})
	got := l.ExpensesFor("G1")
	if len(got) != 2 || got[0].Date != "2026-02-01" || got[1].Date != "2026-05-01" {
		t.Errorf("unexpected order: %+v", got)
	}
}

func TestSpentByCategoryRespectsAsOf(t *testing.T) {
	l := newLedger(t)
	l.AddExpense(model.Expense{GrantID: "G1", Category: "Travel", Date: "2026-02-01", Amount: 1000})
	l.AddExpense(model.Expense{GrantID: "G1", Category: "Travel", Date: "2026-08-01", Amount: 4000})
	l.AddExpense(model.Expense{GrantID: "G1", Category: "Personnel", Date: "2026-02-01", Amount: 7000})
	all := l.SpentByCategory("G1", "")
	if all["Travel"] != 5000 || all["Personnel"] != 7000 {
		t.Errorf("all = %v", all)
	}
	early := l.SpentByCategory("G1", "2026-06-30")
	if early["Travel"] != 1000 {
		t.Errorf("early = %v", early)
	}
}

package report

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/Asm-Rumman/go-grant-tracker/internal/ledger"
	"github.com/Asm-Rumman/go-grant-tracker/internal/model"
)

func day(s string) time.Time {
	t, err := model.ParseDate(s)
	if err != nil {
		panic(err)
	}
	return t
}

func fixture(t *testing.T) *ledger.Ledger {
	t.Helper()
	l := ledger.New(&model.Data{})
	err := l.AddGrant(model.Grant{
		ID: "G1", Donor: "Donor", Title: "Clinic support",
		Start: "2026-01-01", End: "2026-12-31",
		Lines: []model.BudgetLine{{Category: "Personnel", Amount: 100000}, {Category: "Supplies", Amount: 50000}, {Category: "Travel", Amount: 20000}},
	})
	if err != nil {
		t.Fatal(err)
	}
	add := func(cat, date string, cents int64) {
		if _, err := l.AddExpense(model.Expense{GrantID: "G1", Category: cat, Date: date, Amount: cents}); err != nil {
			t.Fatal(err)
		}
	}
	add("Personnel", "2026-02-01", 40000)
	add("Supplies", "2026-03-01", 46000) // 92% -> WARN
	add("Travel", "2026-04-01", 25000)   // over
	return l
}

func TestBuildTotalsAndStatuses(t *testing.T) {
	s, err := Build(fixture(t), "g1", day("2026-07-01"))
	if err != nil {
		t.Fatal(err)
	}
	if s.TotalBudget != 170000 || s.TotalSpent != 111000 || s.TotalRemaining != 59000 {
		t.Errorf("totals wrong: %+v", s)
	}
	want := map[string]string{"Personnel": StatusOK, "Supplies": StatusWarn, "Travel": StatusOver}
	for _, l := range s.Lines {
		if l.Status != want[l.Category] {
			t.Errorf("%s status = %s, want %s", l.Category, l.Status, want[l.Category])
		}
	}
	if s.Lines[2].Remaining != -5000 {
		t.Errorf("overspent remaining = %d", s.Lines[2].Remaining)
	}
	joined := strings.Join(s.Alerts, "|")
	if !strings.Contains(joined, "Travel is overspent by 50.00") || !strings.Contains(joined, "Supplies has used 92.0%") {
		t.Errorf("alerts missing: %v", s.Alerts)
	}
}

func TestBuildAsOfIgnoresLaterExpenses(t *testing.T) {
	s, _ := Build(fixture(t), "G1", day("2026-02-15"))
	if s.TotalSpent != 40000 {
		t.Errorf("TotalSpent = %d, want 40000", s.TotalSpent)
	}
}

func TestPaceAlert(t *testing.T) {
	s, _ := Build(fixture(t), "G1", day("2026-04-30"))
	found := false
	for _, a := range s.Alerts {
		if strings.Contains(a, "ahead of schedule") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected pace alert, got %v (spent %.1f%%, time %.1f%%)", s.Alerts, s.PercentSpent, s.PercentTime)
	}
	late, _ := Build(fixture(t), "G1", day("2026-12-01"))
	for _, a := range late.Alerts {
		if strings.Contains(a, "ahead of schedule") {
			t.Errorf("no pace alert expected late in the year: %v", late.Alerts)
		}
	}
}

func TestTimeElapsedBounds(t *testing.T) {
	s, _ := Build(fixture(t), "G1", day("2025-06-01"))
	if s.PercentTime != 0 || !strings.Contains(strings.Join(s.Alerts, "|"), "not started") {
		t.Errorf("before start: %+v", s)
	}
	e, _ := Build(fixture(t), "G1", day("2027-03-01"))
	if e.PercentTime != 100 || e.DaysLeft != 0 || !strings.Contains(strings.Join(e.Alerts, "|"), "ended with 590.00 unspent") {
		t.Errorf("after end: pct=%v days=%d alerts=%v", e.PercentTime, e.DaysLeft, e.Alerts)
	}
	mid, _ := Build(fixture(t), "G1", day("2026-07-02"))
	if mid.PercentTime < 49 || mid.PercentTime > 51 {
		t.Errorf("mid-year should be about 50%%, got %v", mid.PercentTime)
	}
}

func TestUnknownGrant(t *testing.T) {
	if _, err := Build(fixture(t), "nope", day("2026-01-01")); err == nil {
		t.Error("expected error")
	}
}

func TestTextContainsTableAndAlerts(t *testing.T) {
	s, _ := Build(fixture(t), "G1", day("2026-07-01"))
	out := s.Text()
	for _, want := range []string{"Grant G1: Clinic support", "Category", "TOTAL", "OVER", "WARN", "Alerts:"} {
		if !strings.Contains(out, want) {
			t.Errorf("text report missing %q:\n%s", want, out)
		}
	}
}

func TestWriteCSV(t *testing.T) {
	l := fixture(t)
	var buf bytes.Buffer
	if err := WriteCSV(&buf, l, "G1"); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 4 || lines[0] != "expense_id,grant_id,date,category,amount,note" {
		t.Errorf("unexpected csv:\n%s", buf.String())
	}
	if !strings.Contains(lines[1], "2026-02-01,Personnel,400.00") {
		t.Errorf("first row wrong: %s", lines[1])
	}
	if err := WriteCSV(&buf, l, "zzz"); err == nil {
		t.Error("expected error for unknown grant")
	}
}

package store

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Asm-Rumman/go-grant-tracker/internal/model"
)

func TestLoadMissingFileGivesEmptyData(t *testing.T) {
	d, err := Load(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Grants) != 0 || d.NextExpenseID != 1 {
		t.Errorf("unexpected empty data: %+v", d)
	}
}

func TestSaveThenLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	in := &model.Data{
		Grants:        []model.Grant{{ID: "G1", Donor: "D", Title: "T", Start: "2026-01-01", End: "2026-12-31", Lines: []model.BudgetLine{{Category: "Travel", Amount: 5000}}}},
		Expenses:      []model.Expense{{ID: 4, GrantID: "G1", Category: "Travel", Date: "2026-02-01", Amount: 1250, Note: "bus"}},
		NextExpenseID: 5,
	}
	if err := Save(path, in); err != nil {
		t.Fatal(err)
	}
	out, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Grants) != 1 || out.Grants[0].Lines[0].Amount != 5000 || out.Expenses[0].Note != "bus" || out.NextExpenseID != 5 {
		t.Errorf("round trip changed data: %+v", out)
	}
	left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), "*.tmp"))
	if len(left) != 0 {
		t.Errorf("temp files left behind: %v", left)
	}
}

func TestLoadRejectsBrokenJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.json")
	os.WriteFile(path, []byte("{not json"), 0o600)
	if _, err := Load(path); err == nil {
		t.Error("expected a parse error")
	}
}

func TestLoadRepairsNextExpenseID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.json")
	os.WriteFile(path, []byte(`{"grants":[],"expenses":[{"id":7,"grant_id":"G","category":"C","date":"2026-01-01","amount_cents":1}]}`), 0o600)
	d, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if d.NextExpenseID != 8 {
		t.Errorf("NextExpenseID = %d, want 8", d.NextExpenseID)
	}
}

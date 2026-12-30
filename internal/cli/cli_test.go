package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var fixedNow = func() time.Time { return time.Date(2026, 7, 1, 15, 30, 0, 0, time.UTC) }

// run executes the CLI against a data file inside dir and returns code, stdout, stderr.
func run(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	full := append([]string{"--data", filepath.Join(dir, "data.json")}, args...)
	code := Run(full, &out, &errb, fixedNow)
	return code, out.String(), errb.String()
}

func mustOK(t *testing.T, dir string, args ...string) string {
	t.Helper()
	code, out, errs := run(t, dir, args...)
	if code != 0 {
		t.Fatalf("%v failed with %d: %s", args, code, errs)
	}
	return out
}

func addGrant(t *testing.T, dir string) {
	mustOK(t, dir, "grant", "add", "--id", "G1", "--donor", "Donor", "--title", "Water project",
		"--start", "2026-01-01", "--end", "2026-12-31", "--budget", "Personnel=5000,Travel=1200.50")
}

func TestHelpAndUnknownCommand(t *testing.T) {
	dir := t.TempDir()
	code, out, _ := run(t, dir, "help")
	if code != 0 || !strings.Contains(out, "Usage:") {
		t.Errorf("help: %d %q", code, out)
	}
	code, _, errs := run(t, dir, "frobnicate")
	if code != 2 || !strings.Contains(errs, "unknown command") {
		t.Errorf("unknown: %d %q", code, errs)
	}
}

func TestGrantAddAndList(t *testing.T) {
	dir := t.TempDir()
	if out := mustOK(t, dir, "grant", "list"); !strings.Contains(out, "No grants") {
		t.Errorf("empty list: %q", out)
	}
	addGrant(t, dir)
	out := mustOK(t, dir, "grant", "list")
	if !strings.Contains(out, "G1") || !strings.Contains(out, "6200.50") {
		t.Errorf("list output: %q", out)
	}
	code, _, errs := run(t, dir, "grant", "add", "--id", "G1", "--title", "Again", "--start", "2026-01-01", "--end", "2026-02-01", "--budget", "A=1")
	if code != 1 || !strings.Contains(errs, "already exists") {
		t.Errorf("duplicate: %d %q", code, errs)
	}
}

func TestGrantAddValidation(t *testing.T) {
	dir := t.TempDir()
	cases := [][]string{
		{"grant", "add", "--id", "X", "--title", "T", "--start", "2026-01-01", "--end", "2026-02-01"},
		{"grant", "add", "--id", "X", "--title", "T", "--start", "2026-01-01", "--end", "2026-02-01", "--budget", "Travel"},
		{"grant", "add", "--id", "X", "--title", "T", "--start", "2026-01-01", "--end", "2026-02-01", "--budget", "Travel=abc"},
		{"grant", "add", "--id", "X", "--title", "T", "--start", "2026-03-01", "--end", "2026-02-01", "--budget", "Travel=5"},
	}
	for _, c := range cases {
		if code, _, _ := run(t, dir, c...); code == 0 {
			t.Errorf("%v should fail", c)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "data.json")); err == nil {
		t.Error("failed commands must not create the data file")
	}
}

func TestExpenseFlowAndReport(t *testing.T) {
	dir := t.TempDir()
	addGrant(t, dir)
	out := mustOK(t, dir, "expense", "add", "--grant", "g1", "--category", "travel", "--date", "2026-02-10", "--amount", "1,300", "--note", "field visit")
	if !strings.Contains(out, "expense #1") {
		t.Errorf("add output: %q", out)
	}
	mustOK(t, dir, "expense", "add", "--grant", "G1", "--category", "Personnel", "--date", "2026-03-01", "--amount", "2000")
	list := mustOK(t, dir, "expense", "list", "--grant", "G1")
	if !strings.Contains(list, "field visit") || !strings.Contains(list, "1300.00") {
		t.Errorf("list: %q", list)
	}
	rep := mustOK(t, dir, "report", "--grant", "G1")
	if !strings.Contains(rep, "As of 2026-07-01") || !strings.Contains(rep, "OVER") || !strings.Contains(rep, "Travel is overspent by 99.50") {
		t.Errorf("report: %q", rep)
	}
	past := mustOK(t, dir, "report", "--grant", "G1", "--as-of", "2026-02-28")
	if !strings.Contains(past, "As of 2026-02-28") || strings.Contains(past, "OVER") == false {
		t.Errorf("past report: %q", past)
	}
}

func TestExpenseErrors(t *testing.T) {
	dir := t.TempDir()
	addGrant(t, dir)
	cases := [][]string{
		{"expense", "add", "--grant", "G1", "--category", "Food", "--date", "2026-02-10", "--amount", "5"},
		{"expense", "add", "--grant", "G1", "--category", "Travel", "--date", "2027-02-10", "--amount", "5"},
		{"expense", "add", "--grant", "G1", "--category", "Travel", "--date", "2026-02-10", "--amount", "-5"},
		{"expense", "add", "--grant", "G1", "--category", "Travel", "--date", "2026-02-10", "--amount", "x"},
		{"expense", "add", "--grant", "ZZ", "--category", "Travel", "--date", "2026-02-10", "--amount", "5"},
		{"expense", "list", "--grant", "ZZ"},
		{"report", "--grant", "ZZ"},
		{"report", "--grant", "G1", "--as-of", "soon"},
	}
	for _, c := range cases {
		if code, _, errs := run(t, dir, c...); code == 0 || !strings.HasPrefix(errs, "error:") {
			t.Errorf("%v should fail with an error message, got code %d %q", c, code, errs)
		}
	}
	if out := mustOK(t, dir, "expense", "list", "--grant", "G1"); !strings.Contains(out, "No expenses") {
		t.Errorf("no expenses expected: %q", out)
	}
}

func TestExportToStdoutAndFile(t *testing.T) {
	dir := t.TempDir()
	addGrant(t, dir)
	mustOK(t, dir, "expense", "add", "--grant", "G1", "--category", "Travel", "--date", "2026-02-10", "--amount", "10.5", "--note", "bus, taxi")
	out := mustOK(t, dir, "export", "--grant", "G1")
	if !strings.Contains(out, `"bus, taxi"`) || !strings.HasPrefix(out, "expense_id,") {
		t.Errorf("csv: %q", out)
	}
	target := filepath.Join(dir, "out.csv")
	mustOK(t, dir, "export", "--grant", "G1", "--out", target)
	raw, err := os.ReadFile(target)
	if err != nil || !strings.Contains(string(raw), "10.50") {
		t.Errorf("file export: %v %q", err, raw)
	}
	if code, _, _ := run(t, dir, "export", "--grant", "nope", "--out", filepath.Join(dir, "x.csv")); code == 0 {
		t.Error("unknown grant should fail")
	}
	if _, err := os.Stat(filepath.Join(dir, "x.csv")); err == nil {
		t.Error("no file should be created for an unknown grant")
	}
}

func TestParseBudget(t *testing.T) {
	lines, err := ParseBudget(" Personnel = 5000 , Travel=12.5 ")
	if err != nil || len(lines) != 2 || lines[0].Category != "Personnel" || lines[0].Amount != 500000 || lines[1].Amount != 1250 {
		t.Errorf("got %+v, %v", lines, err)
	}
	for _, bad := range []string{"", "   ", "A", "A=", "=5", "A=1,B"} {
		got, err := ParseBudget(bad)
		if bad == "=5" {
			// An empty category is caught later by the ledger, not by the parser.
			if err != nil || len(got) != 1 {
				t.Errorf("%q: %v %v", bad, got, err)
			}
			continue
		}
		if err == nil {
			t.Errorf("%q should fail", bad)
		}
	}
}

func TestBrokenDataFileIsReported(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "data.json"), []byte("oops"), 0o600)
	if code, _, errs := run(t, dir, "grant", "list"); code != 1 || !strings.Contains(errs, "parse") {
		t.Errorf("got %d %q", code, errs)
	}
}

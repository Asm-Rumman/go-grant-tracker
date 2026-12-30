package model

import "testing"

func TestParseMoney(t *testing.T) {
	good := map[string]int64{
		"0":         0,
		"12":        1200,
		"12.5":      1250,
		"12.05":     1205,
		"1,250.50":  125050,
		".75":       75,
		" 300 ":     30000,
		"1000000.1": 100000010,
	}
	for in, want := range good {
		got, err := ParseMoney(in)
		if err != nil || got != want {
			t.Errorf("ParseMoney(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "abc", "-5", "1.234", "1.2.3", "12a"} {
		if _, err := ParseMoney(in); err == nil {
			t.Errorf("ParseMoney(%q) should fail", in)
		}
	}
}

func TestFormatMoney(t *testing.T) {
	cases := map[int64]string{0: "0.00", 5: "0.05", 1250: "12.50", 125050: "1250.50", -250: "-2.50"}
	for in, want := range cases {
		if got := FormatMoney(in); got != want {
			t.Errorf("FormatMoney(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestParseDate(t *testing.T) {
	if _, err := ParseDate("2026-02-30"); err == nil {
		t.Error("30 February should be rejected")
	}
	if _, err := ParseDate("30/01/2026"); err == nil {
		t.Error("wrong layout should be rejected")
	}
	d, err := ParseDate("2026-03-15")
	if err != nil || d.Month() != 3 || d.Day() != 15 {
		t.Errorf("unexpected result %v, %v", d, err)
	}
}

func TestGrantTotal(t *testing.T) {
	g := Grant{Lines: []BudgetLine{{"A", 100}, {"B", 250}}}
	if g.Total() != 350 {
		t.Errorf("Total = %d, want 350", g.Total())
	}
}

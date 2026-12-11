package pageranges_test

import (
	"errors"
	"testing"

	"app/support/pageranges"
)

func TestParseAcceptsRanges(t *testing.T) {
	cases := []struct {
		input string
		total int64
		text  string
		pages int64
	}{
		{"", 10, "", 10},
		{"  ", 10, "", 10},
		{"all", 10, "", 10},
		{"ALL", 3, "", 3},
		{"1-5, 8", 10, "1-5, 8", 6},
		{"8,1-5", 10, "1-5, 8", 6},
		{"1-5,3-7", 10, "1-7", 7},
		{"1-3,4-6", 10, "1-6", 6},
		{"2", 10, "2", 1},
		{"2,2,2", 10, "2", 1},
		{"7-", 10, "7-10", 4},
		{"-3", 10, "1-3", 3},
		{"1–4", 10, "1-4", 4},
		{" 3 - 4 ; 9 ", 10, "3-4, 9", 3},
		{"1-10", 10, "", 10},
		{"1-5,6-10", 10, "", 10},
		{"1", 1, "", 1},
	}

	for _, c := range cases {
		got, err := pageranges.Parse(c.input, c.total)
		if err != nil {
			t.Errorf("Parse(%q, %d) failed: %v", c.input, c.total, err)
			continue
		}
		if got.Text != c.text || got.Pages != c.pages {
			t.Errorf("Parse(%q, %d) = %+v, want text %q and %d pages", c.input, c.total, got, c.text, c.pages)
		}
	}
}

func TestParseRefusesBadRanges(t *testing.T) {
	cases := []struct {
		input string
		total int64
	}{
		{"0", 10},
		{"11", 10},
		{"5-11", 10},
		{"5-2", 10},
		{"abc", 10},
		{"1-2-3", 10},
		{"-", 10},
		{",", 10},
		{"1.5", 10},
		{"9999999", 10},
		{"1", 0},
	}

	for _, c := range cases {
		_, err := pageranges.Parse(c.input, c.total)
		var friendly *pageranges.Error
		if !errors.As(err, &friendly) || friendly.Message == "" {
			t.Errorf("Parse(%q, %d) = %v, want a message for the customer", c.input, c.total, err)
		}
	}
}

func TestParseLimitsItsSize(t *testing.T) {
	long := ""
	for i := range 60 {
		if i > 0 {
			long += ","
		}
		long += "1"
	}
	if _, err := pageranges.Parse(long, 10); err == nil {
		t.Error("a range with 60 parts was accepted")
	}
}

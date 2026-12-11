package audit

import "testing"

func TestAnonymizeKeepsOnlyTheNetwork(t *testing.T) {
	cases := map[string]string{
		"203.0.113.77":          "203.0.113.0",
		"::ffff:203.0.113.77":   "203.0.113.0",
		"2001:db8:1234:5678::1": "2001:db8:1234::",
		"not an address":        "",
		"":                      "",
	}
	for in, want := range cases {
		if got := Anonymize(in); got != want {
			t.Errorf("Anonymize(%q) = %q, want %q", in, got, want)
		}
	}
}

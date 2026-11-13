package main

import "testing"

func TestShellQuoteDash(t *testing.T) {
	cases := map[string]string{
		"":              "''",
		"abc-123_x.y/z": "abc-123_x.y/z",
		"a b":           "'a b'",
		"x; rm -rf ~":   "'x; rm -rf ~'",
		"a|b":           "'a|b'",
		"a&b":           "'a&b'",
		"`id`":          "'`id`'",
		"$(id)":         "'$(id)'",
		"a\nb":          "'a\nb'",
		"it's":          `'it'\''s'`,
		"a>b":           "'a>b'",
	}
	for in, want := range cases {
		if got := shellQuoteDash(in); got != want {
			t.Errorf("shellQuoteDash(%q) = %q, want %q", in, got, want)
		}
	}
}

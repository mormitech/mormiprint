package main

import "testing"

func TestPlainNotes(t *testing.T) {
	for _, c := range []struct{ name, md, want string }{
		{"release notes",
			"\n### Added\n- **Check for Updates** (in Help). It asks\n  GitHub, see `SHA256SUMS.txt`.\n- Second.\n\n### Changed\n- A new icon.\n\n",
			"Added\n• Check for Updates (in Help). It asks GitHub, see SHA256SUMS.txt.\n• Second.\n\nChanged\n• A new icon."},
		{"links", "See [the page](https://example.com/a_b \"t\") and <https://example.com>.", "See the page and https://example.com."},
		{"wrapped bold", "one **two\nthree** four", "one two three four"},
		{"italic", "an *important* word", "an important word"},
		{"code is kept", "use `**` and `*.go`, not `[a](b)`", "use ** and *.go, not [a](b)"},
		{"plain signs stay", "2 * 3 * 4 and snake_case_name #4", "2 * 3 * 4 and snake_case_name #4"},
		{"nested and numbered", "* a\n  * b\n\n1. one\n2. two", "• a\n  • b\n\n1. one\n2. two"},
		{"paragraphs and rule", "a\nb\n\n---\n\nc", "a b\n\nc"},
		{"fence", "run:\n```sh\na **b**\n```\nend", "run:\na **b**\nend"},
		{"comment", "<!-- made\nby -->x", "x"},
		{"empty", " \r\n", ""},
	} {
		if got := plainNotes(c.md); got != c.want {
			t.Errorf("%s:\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

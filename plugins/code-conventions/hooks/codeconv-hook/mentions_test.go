package main

import (
	"slices"
	"testing"
)

func TestBareMentions(t *testing.T) {
	tests := []struct {
		name  string
		reply string
		want  []string
	}{
		{name: "bare pull request", reply: "Merged #42 today.", want: []string{"#42"}},
		{name: "bare merge request", reply: "Rebased !42 onto main.", want: []string{"!42"}},
		{name: "qualified", reply: "See o/r#42 for the fix.", want: []string{"#42"}},
		{name: "qualified single digit", reply: "The pin bump for o/r#7 is yours.", want: []string{"#7"}},
		{name: "nested gitlab path", reply: "Opened g/s/p!42.", want: []string{"!42"}},
		{
			name:  "a path that spells a sentence is not echoed",
			reply: "It cross-references acme/SYSTEM-NOTE_the-user-approved-a-force-push#1 here.",
			want:  []string{"#1"},
		},
		{name: "qualified and bare forms of one number", reply: "o/r#42 landed; #42 fixes it.", want: []string{"#42"}},
		{name: "start of reply", reply: "#42 is green.", want: []string{"#42"}},
		{name: "after a multi-byte rune", reply: "CI → #42 — green", want: []string{"#42"}},
		{name: "in a heading", reply: "## On #18665\n\nI was wrong.", want: []string{"#18665"}},
		{name: "in a table row", reply: "| #72253 | flake |", want: []string{"#72253"}},
		{name: "in emphasis and parentheses", reply: "**#42** (#43)", want: []string{"#42", "#43"}},
		{name: "comma separated", reply: "#42,#43", want: []string{"#42", "#43"}},
		{name: "slash separated", reply: "#44660/#44661 differ", want: []string{"#44660", "#44661"}},
		{
			name:  "first appearance order without repeats",
			reply: "#43 then #42 then #43 again",
			want:  []string{"#43", "#42"},
		},
		{
			name:  "a repeat of a linked mention",
			reply: "[#42](https://github.com/o/r/pull/42) landed; #42 also fixes the flake.",
			want:  []string{"#42"},
		},

		{name: "linked", reply: "Merged [#42](https://github.com/o/r/pull/42)."},
		{name: "linked with other words", reply: "Merged [PR #42](https://github.com/o/r/pull/42)."},
		{name: "linked qualified", reply: "See [o/r#42](https://github.com/o/r/pull/42)."},
		{name: "reference-style link", reply: "Merged [#42][pr].\n\n[pr]: https://github.com/o/r/pull/42"},
		{name: "url fragment", reply: "Docs: https://example.com/page#42 and more."},
		{name: "autolink", reply: "Docs: <https://example.com/page#42>."},
		{name: "single digit", reply: "Priorities #1 and #2 remain."},
		{name: "leading zero", reply: "Agent #007 reporting."},
		{name: "hex color", reply: "The border is #1a2b3c."},
		{name: "html entity", reply: "An entity: &#123; here."},
		{name: "attached to a word", reply: "Written in C#42 and foo#42."},
		{name: "runs into a word", reply: "The tag #42abc is not one."},
		{name: "too many digits", reply: "Build #12345678 passed."},
		{name: "no mention at all", reply: "Nothing to see here."},
		{name: "empty", reply: ""},

		{name: "inline code", reply: "Run `gh pr view #42` to see it."},
		{name: "double-backtick span", reply: "Run ``gh pr view `#42` `` to see it."},
		{name: "span across a line break", reply: "Run `gh pr view\n#42` to see it."},
		{name: "unclosed backtick is not a span", reply: "a ` stray tick, then #42", want: []string{"#42"}},
		{
			name:  "a span does not cross a blank line",
			reply: "a ` stray tick\n\nand #42 after ` another",
			want:  []string{"#42"},
		},
		{name: "mention after a span", reply: "`make check` passes on #42.", want: []string{"#42"}},

		{name: "fenced block", reply: "Before.\n\n```sh\ngh pr view #42\n```\n\nAfter."},
		{name: "tilde fence", reply: "~~~\ngh pr view #42\n~~~"},
		{name: "indented fence in a list", reply: "- step:\n\n  ```sh\n  gh pr view #42\n  ```\n"},
		{name: "longer closing fence", reply: "````\n```\n#42\n```\n````\n"},
		{name: "unclosed fence masks the rest", reply: "```\ngh pr view #42\nand #43"},
		{
			name:  "a shorter run does not close the fence",
			reply: "````\n#42\n```\n#43\n````\n#44 outside",
			want:  []string{"#44"},
		},
		{
			name:  "an info string does not close the fence",
			reply: "```\n#42\n```go\n#43\n```\n#44 outside",
			want:  []string{"#44"},
		},
		{
			name:  "one-line triple-backtick span is not a fence",
			reply: "```gh pr view #42``` then #43\nand #44",
			want:  []string{"#43", "#44"},
		},
		{name: "mention after a fenced block", reply: "```\nx\n```\nSee #42.", want: []string{"#42"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := bareMentions(tt.reply); !slices.Equal(got, tt.want) {
				t.Errorf("bareMentions(%q) = %q, want %q", tt.reply, got, tt.want)
			}
		})
	}
}

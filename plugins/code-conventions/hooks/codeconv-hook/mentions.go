package main

import (
	"regexp"
	"slices"
	"strings"
)

var (
	// An inline link with its text and target, and a URL standing alone or
	// inside an autolink's angle brackets: text that is already a link.
	linkedRE = regexp.MustCompile(`\[[^\]\n]*\]\([^)\n]*\)|https?://[^\s<>]+`)

	// RE2 has no lookbehind, so the character before a mention is matched and
	// left out of the captures. A word character there means the `#` belongs
	// to that word, `&` an HTML entity, `#` a longer run of them, `[` a
	// reference-style link's text.
	//
	// A number standing alone needs two digits: in prose `#3` is a list
	// position as often as it is a pull request. A path in front of it makes
	// one digit unambiguous. Seven digits is past any tracker's numbering and
	// short of a build or run id.
	//
	// Only the number is captured, in one group or the other. The path is
	// text the reply may have quoted from anywhere, and its alphabet is wide
	// enough to spell a sentence in kebab case; the number's is not.
	mentionRE = regexp.MustCompile(
		`(?:^|[^A-Za-z0-9_&#\[])` +
			`(?:[A-Za-z0-9_.\-]+(?:/[A-Za-z0-9_.\-]+)+([#!][1-9][0-9]{0,6})|([#!][1-9][0-9]{1,6}))\b`)
)

// bareMentions returns the number — `#N` or `!N` — of each pull request,
// merge request, and issue mention in a Markdown reply that is not a link,
// in order of first appearance and without repeats.
func bareMentions(reply string) []string {
	text := linkedRE.ReplaceAllLiteralString(maskCodeSpans(maskFences(reply)), " ")

	var numbers []string
	for _, m := range mentionRE.FindAllStringSubmatch(text, -1) {
		number := m[1] + m[2]
		if !slices.Contains(numbers, number) {
			numbers = append(numbers, number)
		}
	}
	return numbers
}

// maskFences blanks every fenced code block, its fence lines included. An
// unclosed fence runs to the end of the reply, as it does when rendered. The
// blanked lines stay as line breaks, so a code span cannot pair across a
// block.
func maskFences(s string) string {
	var b strings.Builder
	open := ""
	for line := range strings.SplitSeq(s, "\n") {
		run, rest := fenceRun(line)
		switch {
		case open == "" && opensFence(run, rest):
			open = run
		case open != "" && closesFence(open, run, rest):
			open = ""
		case open == "":
			b.WriteString(line)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// fenceRun splits a line into the run of three or more backticks or tildes it
// starts with and what follows the run. Any indentation is accepted, and a
// block-quote marker with it: a fence nested in a list or a quote sits deeper
// than CommonMark's three spaces.
func fenceRun(line string) (run, rest string) {
	line = strings.TrimLeft(line, " \t>")
	if line == "" || (line[0] != '`' && line[0] != '~') {
		return "", line
	}

	rest = strings.TrimLeft(line, line[:1])
	run = line[:len(line)-len(rest)]
	if len(run) < 3 {
		return "", line
	}
	return run, rest
}

// A backtick fence's info string cannot hold a backtick, which is what tells
// an opening fence from a code span that opens a line on three backticks.
func opensFence(run, rest string) bool {
	return run != "" && (run[0] != '`' || !strings.Contains(rest, "`"))
}

func closesFence(open, run, rest string) bool {
	return run != "" && run[0] == open[0] && len(run) >= len(open) && strings.TrimSpace(rest) == ""
}

// maskCodeSpans replaces each inline code span with a space. A span opens on
// a run of backticks and closes on the next run of the same length.
func maskCodeSpans(s string) string {
	var b strings.Builder
	for {
		i := strings.IndexByte(s, '`')
		if i < 0 {
			b.WriteString(s)
			return b.String()
		}
		b.WriteString(s[:i])
		s = s[i:]

		n := len(s) - len(strings.TrimLeft(s, "`"))
		end := closingRun(s[n:], n)
		if end < 0 {
			b.WriteString(s[:n])
			s = s[n:]
			continue
		}
		b.WriteByte(' ')
		s = s[n+end+n:]
	}
}

// closingRun returns the offset in s of the first run of exactly n backticks,
// or -1 when a blank line or the end of s comes first. Stopping at the blank
// line keeps one stray backtick from hiding the rest of the reply.
func closingRun(s string, n int) int {
	if paragraph, _, found := strings.Cut(s, "\n\n"); found {
		s = paragraph
	}

	for i := 0; i < len(s); {
		if s[i] != '`' {
			i++
			continue
		}
		run := len(s[i:]) - len(strings.TrimLeft(s[i:], "`"))
		if run == n {
			return i
		}
		i += run
	}
	return -1
}

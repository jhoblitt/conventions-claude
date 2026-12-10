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

	// A number named by a word instead of a sigil. It takes the two digits a
	// bare `#N` does, and for the same reason: a plan numbers the pull
	// requests it will open, and a review its findings as issues. The
	// abbreviations are upper case only, so `Mr 42` stays a name.
	wordMentionRE = regexp.MustCompile(
		`(?:^|[^A-Za-z0-9_\[])(PR|MR|[Pp]ull request|[Mm]erge request|[Ii]ssue) +([1-9][0-9]{1,6})\b`)

	// GitHub draws advisory ids from this alphabet, which leaves out the
	// characters that read alike.
	advisoryRE = regexp.MustCompile(
		`(?:^|[^A-Za-z0-9_\-/\[])(GHSA(?:-[23456789cfghjmpqrvwx]{4}){3})\b`)

	// Seven is the shortest abbreviation git prints, forty a full SHA-1. RE2
	// cannot test what touches the run, so commitAt does.
	commitRE = regexp.MustCompile(`\b[0-9a-f]{7,40}\b`)
)

type mention struct {
	at     int
	text   string
	commit bool
}

// bareMentions returns each mention of a pull request, merge request, issue,
// security advisory, or commit in a Markdown reply that is not a link, in
// order of first appearance and without repeats. A pull request, merge
// request, or issue comes back as its sigil and number — `#N`, `!N` — or as
// its word and number, `PR N`; an advisory or a commit as its id.
func bareMentions(reply string) []mention {
	text := linkedRE.ReplaceAllLiteralString(maskCodeSpans(maskFences(reply)), " ")

	var found []mention
	for _, m := range mentionRE.FindAllStringSubmatchIndex(text, -1) {
		found = append(found, capture(text, m, 1), capture(text, m, 2))
	}
	for _, m := range wordMentionRE.FindAllStringSubmatchIndex(text, -1) {
		word, number := capture(text, m, 1), capture(text, m, 2)
		found = append(found, mention{at: word.at, text: word.text + " " + number.text})
	}
	for _, m := range advisoryRE.FindAllStringSubmatchIndex(text, -1) {
		found = append(found, capture(text, m, 1))
	}
	for _, m := range commitRE.FindAllStringIndex(text, -1) {
		if commitAt(text, m[0], m[1]) {
			found = append(found, mention{at: m[0], text: text[m[0]:m[1]], commit: true})
		}
	}

	slices.SortStableFunc(found, func(a, b mention) int { return a.at - b.at })

	var mentions []mention
	for _, m := range found {
		if m.text != "" && !slices.ContainsFunc(mentions, func(n mention) bool { return n.text == m.text }) {
			mentions = append(mentions, m)
		}
	}
	return mentions
}

func texts(mentions []mention) []string {
	out := make([]string, len(mentions))
	for i, m := range mentions {
		out[i] = m.text
	}
	return out
}

// capture returns the text of submatch group n of the match m, and where it
// starts; the zero mention when the group took no part in the match.
func capture(text string, m []int, n int) mention {
	if m[2*n] < 0 {
		return mention{}
	}
	return mention{at: m[2*n], text: text[m[2*n]:m[2*n+1]]}
}

// commitAt reports whether the hex run text[start:end] reads as a commit.
// It must mix digits and letters: digits alone are a number, letters alone a
// word such as `defaced`. Nothing touching it may make it part of something
// longer — a UUID, a pseudo-version, a path, a `sha256:` digest, a label
// value after `=`, a pin after `@`, a color after `#`, a file name or a
// version joined to it by a `.`.
func commitAt(text string, start, end int) bool {
	run := text[start:end]
	if !strings.ContainsAny(run, "0123456789") || !strings.ContainsAny(run, "abcdef") {
		return false
	}
	if start > 0 {
		switch before := text[start-1]; {
		case strings.IndexByte("-/:=@#&[", before) >= 0:
			return false
		case before == '.' && start > 1 && isAlnum(text[start-2]):
			return false
		}
	}
	if end == len(text) {
		return true
	}
	switch text[end] {
	case '-', '/', '@':
		return false
	case '.':
		return end+1 == len(text) || !isAlnum(text[end+1])
	}
	return true
}

func isAlnum(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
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

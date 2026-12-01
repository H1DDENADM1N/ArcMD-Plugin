// Package pangu inserts the spaces Chinese typography wants between CJK and
// Latin text: "使用Go语言" becomes "使用 Go 语言". It only touches that one
// boundary — it never reflows, rewraps, or edits punctuation — so a padded
// document stays recognisably the same document.
package pangu

import (
	"sort"
	"strings"
)

// Options tunes what is left alone.
type Options struct {
	// IgnoreWords are spellings to keep glued to their neighbours, as
	// "iPhone15" or "C++".
	IgnoreWords []string
}

// Pad returns text with CJK/Latin boundaries spaced, and how many spaces it
// inserted.
func Pad(text string, opt Options) (string, int) {
	crlf := strings.Contains(text, "\r\n")
	src := strings.ReplaceAll(text, "\r\n", "\n")

	lines := strings.Split(src, "\n")
	inFence := false
	inFront := false
	var fenceChar byte
	inMath := false
	added := 0

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)

		if inFront {
			if trimmed == "---" || trimmed == "..." {
				inFront = false
			}
			continue
		}
		if i == 0 && trimmed == "---" {
			inFront = true
			continue
		}
		if inFence {
			if c, n := fenceOf(trimmed); c == fenceChar && n >= 3 {
				inFence = false
			}
			continue
		}
		if c, n := fenceOf(trimmed); c != 0 && n >= 3 {
			inFence, fenceChar = true, c
			continue
		}
		if inMath {
			if trimmed == "$$" {
				inMath = false
			}
			continue
		}
		if trimmed == "$$" {
			inMath = true
			continue
		}
		if trimmed == "" || strings.HasPrefix(trimmed, "<") {
			continue
		}

		padded, n := padLine(line, opt)
		lines[i] = padded
		added += n
	}

	out := strings.Join(lines, "\n")
	if crlf {
		out = strings.ReplaceAll(out, "\n", "\r\n")
	}
	return out, added
}

func fenceOf(trimmed string) (byte, int) {
	if trimmed == "" {
		return 0, 0
	}
	c := trimmed[0]
	if c != '`' && c != '~' {
		return 0, 0
	}
	n := 0
	for n < len(trimmed) && trimmed[n] == c {
		n++
	}
	if n < 3 {
		return 0, 0
	}
	return c, n
}

type span struct {
	start, end int
	// hard spans are code, math, URLs and HTML: never split inside them.
	// soft spans are ignore words: also never split at their edges, so a
	// word the user listed stays glued to the text around it.
	hard bool
}

// padLine spaces one line, leaving inline code, math, URLs, HTML and the
// configured ignore words untouched.
func padLine(line string, opt Options) (string, int) {
	protected := protectedSpans(line, opt)
	if len(protected) == 0 && !hasCJKBoundary(line) {
		return line, 0
	}

	var b strings.Builder
	b.Grow(len(line) + 8)
	added := 0
	prevRune := rune(0)
	prevSize := 0
	prevEnd := 0

	for i, r := range line {
		if prevRune != 0 && i == prevEnd {
			if needSpace(prevRune, r) && !inSpans(protected, prevEnd-1, i) {
				b.WriteByte(' ')
				added++
			}
		}
		b.WriteRune(r)
		prevRune = r
		prevSize = len(string(r))
		prevEnd = i + prevSize
	}
	return b.String(), added
}

func needSpace(a, b rune) bool {
	if isCJK(a) && isLatinWord(b) {
		return true
	}
	if isLatinWord(a) && isCJK(b) {
		return true
	}
	return false
}

func isLatinWord(r rune) bool {
	return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
}

func isCJK(r rune) bool {
	switch {
	case r >= 0x4E00 && r <= 0x9FFF, // CJK Unified Ideographs
		r >= 0x3400 && r <= 0x4DBF,   // Extension A
		r >= 0xF900 && r <= 0xFAFF,   // Compatibility Ideographs
		r >= 0x20000 && r <= 0x2FA1F, // Extensions B–F
		r >= 0x3040 && r <= 0x30FF,   // Hiragana, Katakana
		r >= 0xAC00 && r <= 0xD7AF:   // Hangul syllables
		return true
	}
	return false
}

func hasCJKBoundary(line string) bool {
	var prev rune
	for _, r := range line {
		if prev != 0 && needSpace(prev, r) {
			return true
		}
		prev = r
	}
	return false
}

// protectedSpans finds the regions where spacing must not be inserted: inline
// code, inline math, link targets, HTML tags and the ignore words.
func protectedSpans(line string, opt Options) []span {
	var out []span

	// Inline code spans: `code`, ``code``.
	for i := 0; i < len(line); i++ {
		if line[i] != '`' {
			continue
		}
		j := i
		for j < len(line) && line[j] == '`' {
			j++
		}
		ticks := line[i:j]
		if k := strings.Index(line[j:], ticks); k >= 0 {
			out = append(out, span{i, j + k + len(ticks), true})
			i = j + k + len(ticks) - 1
		}
	}

	// Inline math: $...$ and $$...$$.
	for i := 0; i < len(line); i++ {
		if line[i] != '$' {
			continue
		}
		delim := "$"
		if i+1 < len(line) && line[i+1] == '$' {
			delim = "$$"
		}
		start := i + len(delim)
		if k := strings.Index(line[start:], delim); k > 0 {
			end := start + k + len(delim)
			out = append(out, span{i, end, true})
			i = end - 1
		}
	}

	// Link and image targets: ](…)
	for i := 0; i+1 < len(line); i++ {
		if line[i] == ']' && line[i+1] == '(' {
			if k := strings.IndexByte(line[i+2:], ')'); k >= 0 {
				out = append(out, span{i + 2, i + 2 + k + 1, true})
				i += 2 + k
			}
		}
	}

	// HTML tags.
	for i := 0; i < len(line); i++ {
		if line[i] != '<' {
			continue
		}
		if k := strings.IndexByte(line[i:], '>'); k > 0 {
			out = append(out, span{i, i + k + 1, true})
			i += k
		}
	}

	// Ignore words, matched case-insensitively.
	for _, w := range opt.IgnoreWords {
		if w == "" {
			continue
		}
		lower := strings.ToLower(line)
		lw := strings.ToLower(w)
		for from := 0; ; {
			k := strings.Index(lower[from:], lw)
			if k < 0 {
				break
			}
			start := from + k
			out = append(out, span{start, start + len(w), false})
			from = start + len(lw)
		}
	}

	sort.Slice(out, func(i, j int) bool { return out[i].start < out[j].start })
	return out
}

// inSpans reports whether the boundary between byte prevEnd and nextStart may
// not be spaced.
func inSpans(spans []span, prevEnd, nextStart int) bool {
	for _, s := range spans {
		if s.hard {
			if s.start < nextStart && s.end > prevEnd {
				return true
			}
			continue
		}
		// Ignore words also keep their edges glued.
		if s.start <= prevEnd && s.end >= prevEnd {
			return true
		}
	}
	return false
}

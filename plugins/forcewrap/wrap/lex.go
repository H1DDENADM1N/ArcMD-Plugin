package wrap

import (
	"strings"
	"unicode/utf8"

	"arcmdplugin/plugins/forcewrap/dict"
)

// piece is one unbreakable unit on a line. The packer may only insert a line
// break between pieces, never inside one.
type piece struct {
	text string
	kind pieceKind
}

type pieceKind uint8

const (
	pieceWord  pieceKind = iota // a CJK word from the dictionary
	pieceToken                  // a Latin word, URL, code span, ... kept whole
	piecePunct                  // punctuation, may be forbidden at line start
	pieceSpace                  // whitespace, glue between the surrounding pieces
)

// lexLine splits one text line into pieces. The concatenation of all piece
// texts is byte-for-byte the input. Protected spans (code, math, links,
// images, autolinks, inline HTML) become single tokens; CJK runs go through
// the dictionary; Latin runs are split on whitespace into whole words.
func lexLine(s string, d *dict.Dict) []piece {
	var out []piece
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		next := i + size

		if isSpaceRune(r) {
			j := next
			for j < len(s) {
				rr, sz := utf8.DecodeRuneInString(s[j:])
				if !isSpaceRune(rr) {
					break
				}
				j += sz
			}
			out = append(out, piece{s[i:j], pieceSpace})
			i = j
			continue
		}

		// Inline code spans: `...` or ``...``; never split inside them.
		if r == '`' {
			if j, ok := scanDelimited(s, i, '`'); ok {
				out = append(out, piece{s[i:j], pieceToken})
				i = j
				continue
			}
		}
		// Inline math: $...$ and $$...$$ on a single line.
		if r == '$' {
			if j, ok := scanDelimited(s, i, '$'); ok {
				out = append(out, piece{s[i:j], pieceToken})
				i = j
				continue
			}
		}
		// Autolinks and inline HTML: <http://...>, <a@b.c>, <br/>.
		if r == '<' {
			if j, ok := scanAngle(s, i); ok {
				out = append(out, piece{s[i:j], pieceToken})
				i = j
				continue
			}
		}
		// Images and links: ![alt](url), [text](url). The label is wrapped
		// whole so a break can never land between the bracket and the target.
		if r == '!' && strings.HasPrefix(s[next:], "[") {
			if j, ok := scanBracket(s, next); ok {
				out = append(out, piece{s[i:j], pieceToken})
				i = j
				continue
			}
		}
		if r == '[' {
			if j, ok := scanBracket(s, i); ok {
				out = append(out, piece{s[i:j], pieceToken})
				i = j
				continue
			}
		}

		if isHan(r) {
			j := next
			for j < len(s) {
				rr, sz := utf8.DecodeRuneInString(s[j:])
				if !isHan(rr) {
					break
				}
				j += sz
			}
			if d != nil {
				for _, w := range d.Cut(s[i:j]) {
					out = append(out, piece{w, pieceWord})
				}
			} else {
				out = append(out, piece{s[i:j], pieceWord})
			}
			i = j
			continue
		}

		if isTokenRune(r) {
			j := next
			for j < len(s) {
				rr, sz := utf8.DecodeRuneInString(s[j:])
				if !isTokenRune(rr) {
					break
				}
				j += sz
			}
			out = append(out, piece{s[i:j], pieceToken})
			i = j
			continue
		}

		out = append(out, piece{s[i:next], piecePunct})
		i = next
	}
	return out
}

// scanDelimited finds the matching run of delimiters, returning the byte
// index just after it. A run of N backticks only closes with N backticks.
func scanDelimited(s string, start int, delim byte) (int, bool) {
	n := 0
	for i := start; i < len(s) && s[i] == delim; i++ {
		n++
	}
	if n == 0 {
		return 0, false
	}
	for i := start + n; i < len(s); {
		if s[i] != delim {
			i++
			continue
		}
		m := 0
		for i+m < len(s) && s[i+m] == delim {
			m++
		}
		if m == n {
			return i + m, true
		}
		i += m
	}
	return 0, false
}

// scanAngle recognizes an autolink (<scheme:...>, <user@host>) or an inline
// HTML tag. A bare "<" stays punctuation.
func scanAngle(s string, start int) (int, bool) {
	if start+1 >= len(s) {
		return 0, false
	}
	first := s[start+1]
	if !(first == '/' || first == '!' || isASCIIAlpha(first)) {
		return 0, false
	}
	for i := start + 1; i < len(s); i++ {
		switch s[i] {
		case '>':
			return i + 1, true
		case '\n', '<':
			return 0, false
		}
	}
	return 0, false
}

// scanBracket recognizes [label](target) starting at start (a '[').
func scanBracket(s string, start int) (int, bool) {
	if start >= len(s) || s[start] != '[' {
		return 0, false
	}
	depth := 0
	close := -1
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '[':
			depth++
		case ']':
			depth--
			if depth == 0 {
				close = i
			}
		case '\n':
			return 0, false
		}
		if close >= 0 {
			break
		}
	}
	if close < 0 || close+1 >= len(s) || s[close+1] != '(' {
		return 0, false
	}
	depth = 0
	for i := close + 1; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i + 1, true
			}
		case '\n':
			return 0, false
		}
	}
	return 0, false
}

func isSpaceRune(r rune) bool {
	return r == ' ' || r == '\t' || r == '\u00a0'
}

func isHan(r rune) bool {
	return (r >= 0x3400 && r <= 0x9fff) ||
		(r >= 0xf900 && r <= 0xfaff) ||
		(r >= 0x20000 && r <= 0x3ffff)
}

// isTokenRune covers bytes that stay together: ASCII word characters plus
// URL/password punctuation. Non-ASCII that is not Han falls through to a
// punctuation piece (still one rune, still countable).
func isTokenRune(r rune) bool {
	if r >= 0x80 {
		return false
	}
	switch {
	case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		return true
	}
	switch r {
	case '-', '_', '.', '/', ':', '?', '#', '=', '&', '%', '+', '@', '~', '$', '*', '!', '\'':
		return true
	}
	return false
}

func isASCIIAlpha(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

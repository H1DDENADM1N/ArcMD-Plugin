package wrap

import (
	"strings"
	"unicode/utf8"
)

// displayWidth counts East Asian wide runes as two columns and combining
// marks as zero, matching the editor's visual column width.
func displayWidth(s string) int {
	w := 0
	for _, r := range s {
		if r == '\u200d' || isCombining(r) {
			continue
		}
		if isWide(r) {
			w += 2
			continue
		}
		w++
	}
	return w
}

func isCombining(r rune) bool {
	return r >= 0x0300 && r <= 0x036f || r >= 0x1ab0 && r <= 0x1aff ||
		r >= 0x1dc0 && r <= 0x1dff || r >= 0x20d0 && r <= 0x20ff ||
		r >= 0xfe20 && r <= 0xfe2f
}

func isWide(r rune) bool {
	return r >= 0x1100 && (r <= 0x115f || r == 0x2329 || r == 0x232a ||
		(r >= 0x2e80 && r <= 0xa4cf && r != 0x303f) ||
		(r >= 0xac00 && r <= 0xd7a3) ||
		(r >= 0xf900 && r <= 0xfaff) ||
		(r >= 0xfe10 && r <= 0xfe19) ||
		(r >= 0xfe30 && r <= 0xfe6f) ||
		(r >= 0xff00 && r <= 0xff60) ||
		(r >= 0xffe0 && r <= 0xffe6) ||
		(r >= 0x20000 && r <= 0x3fffd))
}

func measure(s, countBy string) int {
	if countBy == CountCodePoints {
		return utf8.RuneCountInString(s)
	}
	return displayWidth(s)
}

// cantStartLine lists punctuation that Chinese typography keeps on the
// previous line. Breaking before one is allowed only as a last resort.
var cantStartLine = map[string]bool{
	"，": true, "。": true, "！": true, "？": true, "：": true, "；": true,
	"、": true, "）": true, "》": true, "】": true, "」": true, "』": true,
	"”": true, "’": true, "…": true, "%": true, "‰": true,
	",": true, ".": true, ";": true, ":": true, "?": true, "!": true,
	")": true, "]": true, "}": true,
}

// gluePunctuation folds punctuation that may not start a line into the piece
// before it. The pair is then packed as one unit, so the punctuation can never
// overflow the limit or be left dangling at the start of a new line.
func gluePunctuation(pieces []piece) []piece {
	if len(pieces) == 0 {
		return pieces
	}
	out := make([]piece, 0, len(pieces))
	for _, p := range pieces {
		if cantStartLine[p.text] && len(out) > 0 {
			out[len(out)-1].text += p.text
			continue
		}
		out = append(out, p)
	}
	return out
}

// packPieces greedily fills lines up to the limit, breaking only between
// pieces. It never splits a piece, so an overly long word stays whole and is
// reported through overlong.
func packPieces(src []piece, limit int, countBy string) (lines []string, overlong int) {
	pieces := gluePunctuation(src)
	var cur []piece
	curW := 0
	flush := func() {
		s := concat(cur)
		if s != "" {
			lines = append(lines, s)
		}
		cur = nil
		curW = 0
	}
	for _, p := range pieces {
		w := measure(p.text, countBy)
		if w > limit {
			overlong++
		}
		// Don't break before glue (a space) or before punctuation that
		// must stay on the previous line.
		breakable := p.kind != pieceSpace && !cantStartLine[p.text]
		if len(cur) > 0 && curW+w > limit && breakable {
			flush()
		}
		cur = append(cur, p)
		curW += w
	}
	flush()
	return lines, overlong
}

// concat joins pieces verbatim. Spaces are deliberately kept: when a break
// falls between two Latin words the separating space stays at the end of the
// previous line, so stripping the break marker restores the original bytes.
func concat(pieces []piece) string {
	var b strings.Builder
	for _, p := range pieces {
		b.WriteString(p.text)
	}
	return b.String()
}

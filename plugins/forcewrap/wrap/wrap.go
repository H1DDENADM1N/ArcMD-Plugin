// Package wrap breaks over-long body lines at word boundaries without ever
// splitting a word. CJK runs are segmented with the bundled dictionary, Latin
// runs are split on whitespace, and protected spans (code, math, links) stay
// whole. Structural Markdown lines are left untouched.
package wrap

import (
	"strings"

	"arcmdplugin/plugins/forcewrap/dict"
)

// Supported values of Options.CountBy.
const (
	CountDisplayWidth = "displayWidth"
	CountCodePoints   = "codePoints"
)

// Supported values of Options.BreakMode.
const (
	// BreakHard is Markdown's hard break: two spaces before the newline.
	BreakHard = "hard"
	// BreakBackslash uses a trailing backslash before the newline.
	BreakBackslash = "backslash"
	// BreakSoft is a bare newline; renderers may join the lines again.
	BreakSoft = "soft"
)

// Options are the validated settings passed to Transform.
type Options struct {
	MaxChars       int
	CountBy        string
	BreakMode      string
	SkipStructural bool
	// Dict is the embedded index overlaid with the space's small word list.
	Dict *dict.Dict
}

// DefaultOptions mirrors the defaults in arcmd-plugin.json.
func DefaultOptions() Options {
	return Options{
		MaxChars:       80,
		CountBy:        CountDisplayWidth,
		BreakMode:      BreakHard,
		SkipStructural: true,
	}
}

// Change is one source line and its replacement. After may contain inserted
// line breaks; the report renders it as a single table cell.
type Change struct {
	Line   int // 1-based line number in the source file
	Before string
	After  string
}

// Result is what Transform returns to the command shell.
type Result struct {
	Text           string
	Changes        []Change
	BreaksInserted int
	// OverlongTokens counts words that cannot be split without breaking a
	// word, so the user knows why a line may still exceed the limit.
	OverlongTokens int
}

// Transform rewrites over-long lines in src. It is pure and idempotent: a
// second pass over its own output produces identical text.
func Transform(src string, opt Options) Result {
	res := Result{Text: src}
	if opt.MaxChars <= 0 || src == "" {
		return res
	}
	if opt.CountBy == "" {
		opt.CountBy = CountDisplayWidth
	}
	if opt.BreakMode == "" {
		opt.BreakMode = BreakHard
	}

	eol := detectEOL(src)
	lines, trailing := splitLines(src, eol)
	state := newBlockState()
	out := make([]string, 0, len(lines))

	for i, raw := range lines {
		lineNo := i + 1
		content := stripMarker(raw, opt.BreakMode)

		protected := state.protect(lineNo, raw)
		if protected || (opt.SkipStructural && isStructuralLine(raw)) {
			out = append(out, raw)
			continue
		}
		if measure(content, opt.CountBy) <= opt.MaxChars {
			out = append(out, raw)
			continue
		}

		// The break marker occupies visible columns too, so leave room for it
		// and keep the physical line within MaxChars.
		packLimit := opt.MaxChars - len(marker(opt.BreakMode))
		if packLimit < 1 {
			packLimit = 1
		}
		sublines, overlong := packPieces(lexLine(content, opt.Dict), packLimit, opt.CountBy)
		res.OverlongTokens += overlong
		if len(sublines) <= 1 {
			out = append(out, raw)
			continue
		}

		after := joinWithBreaks(sublines, opt.BreakMode, eol)
		out = append(out, after)
		res.BreaksInserted += len(sublines) - 1
		res.Changes = append(res.Changes, Change{Line: lineNo, Before: raw, After: after})
	}

	text := strings.Join(out, eol)
	if trailing {
		text += eol
	}
	res.Text = text
	return res
}

// joinWithBreaks puts each sub-line on its own line with the configured
// Markdown break marker and the document's line ending.
func joinWithBreaks(sublines []string, mode, eol string) string {
	var b strings.Builder
	for i, sl := range sublines {
		if i > 0 {
			b.WriteString(marker(mode))
			b.WriteString(eol)
		}
		b.WriteString(sl)
	}
	return b.String()
}

func marker(mode string) string {
	switch mode {
	case BreakHard:
		return "  "
	case BreakBackslash:
		return "\\"
	default:
		return ""
	}
}

// stripMarker removes a trailing break marker so an already-wrapped line
// measured on its own stays within the limit. This is what makes Transform
// idempotent even in hard/backslash mode.
func stripMarker(line, mode string) string {
	switch mode {
	case BreakHard:
		return strings.TrimRight(line, " ")
	case BreakBackslash:
		return strings.TrimSuffix(line, "\\")
	default:
		return line
	}
}

func detectEOL(src string) string {
	if strings.Contains(src, "\r\n") {
		return "\r\n"
	}
	return "\n"
}

// splitLines removes line endings and reports whether the document ended
// with one, so the exact ending style can be restored after wrapping.
func splitLines(src, eol string) ([]string, bool) {
	parts := strings.Split(src, "\n")
	trailing := strings.HasSuffix(src, "\n")
	if trailing {
		parts = parts[:len(parts)-1]
	}
	if eol == "\r\n" {
		for i := range parts {
			parts[i] = strings.TrimSuffix(parts[i], "\r")
		}
	}
	if len(parts) == 0 {
		parts = []string{""}
	}
	return parts, trailing
}

// blockState tracks fenced code, frontmatter and math blocks that span more
// than one line. Every line inside one of these is protected.
type blockState struct {
	inFence       bool
	fenceChar     byte
	fenceLen      int
	inFrontmatter bool
	inMath        bool
}

func newBlockState() *blockState { return &blockState{} }

// protect updates the multi-line block state and reports whether line should
// be left untouched.
func (s *blockState) protect(lineNo int, line string) bool {
	t := strings.TrimSpace(line)

	if s.inFence {
		if isFenceClose(t, s.fenceChar, s.fenceLen) {
			s.inFence = false
		}
		return true
	}
	if c, n, ok := fenceInfo(t); ok {
		s.fenceChar, s.fenceLen, s.inFence = c, n, true
		return true
	}

	if lineNo == 1 && (t == "---" || t == "+++") {
		s.inFrontmatter = true
		return true
	}
	if s.inFrontmatter {
		if t == "---" || t == "+++" || t == "..." {
			s.inFrontmatter = false
		}
		return true
	}

	if strings.HasPrefix(t, "$$") {
		if s.inMath {
			s.inMath = false
			return true
		}
		if len(t) == 2 || !strings.HasSuffix(t, "$$") {
			s.inMath = true
		}
		return true
	}
	if s.inMath {
		return true
	}
	return false
}

func fenceInfo(t string) (byte, int, bool) {
	if len(t) < 3 {
		return 0, 0, false
	}
	c := t[0]
	if c != '`' && c != '~' {
		return 0, 0, false
	}
	n := 0
	for n < len(t) && t[n] == c {
		n++
	}
	if n >= 3 {
		return c, n, true
	}
	return 0, 0, false
}

func isFenceClose(t string, c byte, n int) bool {
	if len(t) < n {
		return false
	}
	for i := 0; i < n; i++ {
		if t[i] != c {
			return false
		}
	}
	return strings.Trim(t[n:], " ") == ""
}

// isStructuralLine detects single-line Markdown constructs that must not be
// reflowed: headings, tables, quotes, list items, rules and HTML blocks.
func isStructuralLine(line string) bool {
	t := strings.TrimSpace(line)
	if t == "" {
		return true
	}
	if strings.HasPrefix(t, "#") { // ATX heading
		return true
	}
	if strings.HasPrefix(t, "|") { // table row
		return true
	}
	if strings.HasPrefix(t, ">") { // blockquote
		return true
	}
	if strings.HasPrefix(t, "<!--") || strings.HasPrefix(t, "</") || looksLikeHTMLTag(t) {
		return true
	}
	if isHorizontalRule(t) || isListMarker(t) {
		return true
	}
	if strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t") { // indented code
		return true
	}
	return false
}

func isHorizontalRule(t string) bool {
	count := 0
	mark := byte(0)
	for i := 0; i < len(t); i++ {
		c := t[i]
		if c == ' ' {
			continue
		}
		if c != '-' && c != '*' && c != '_' {
			return false
		}
		if mark == 0 {
			mark = c
		}
		if c != mark {
			return false
		}
		count++
	}
	return count >= 3
}

func isListMarker(t string) bool {
	if len(t) < 2 {
		return false
	}
	switch t[0] {
	case '-', '*', '+':
		return t[1] == ' '
	}
	i := 0
	for i < len(t) && t[i] >= '0' && t[i] <= '9' {
		i++
	}
	return i > 0 && i+1 < len(t) && (t[i] == '.' || t[i] == ')') && t[i+1] == ' '
}

func looksLikeHTMLTag(t string) bool {
	if len(t) < 2 || t[0] != '<' {
		return false
	}
	i := 1
	if t[1] == '/' {
		i = 2
	}
	if i >= len(t) || !isASCIIAlpha(t[i]) {
		return false
	}
	return strings.ContainsAny(t, ">")
}

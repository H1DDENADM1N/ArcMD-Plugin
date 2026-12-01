package lint

import (
	"regexp"
	"strings"
)

// Kind classifies a line for the rules. The parser is line-oriented on
// purpose: every rule this plugin implements is a statement about lines and
// their neighbours, so a full CommonMark tree would be more machinery than
// value.
type Kind int

const (
	KindBlank Kind = iota
	KindText
	KindHeading
	KindFence // the ``` or ~~~ line itself
	KindCode  // fenced or indented code content
	KindMath  // $$ ... $$ block
	KindHTML
	KindHR
	KindListItem
	KindQuote
	KindTable
	KindFrontMatter
)

// Line is one source line with what the rules need to know about it.
type Line struct {
	Num    int // 1-based
	Text   string
	Kind   Kind
	Indent int

	// Heading
	Level       int
	Heading     string // text after the #s, trimmed of closing #s
	HashSpace   int    // spaces between the #s and the text
	ClosedATX   bool
	Setext      bool
	IndentHead  bool // ATX heading with leading whitespace
	MissingHash bool // "#Heading" with no space

	// Fenced code
	FenceChar byte
	FenceLen  int
	Info      string
	Open      bool // this fence line opens a block (not closes it)
	InFence   bool // this line is the content of a fenced block

	// Lists
	Marker  string
	Ordered bool
	Number  int

	// Tables
	TableCols  int  // cells in this row
	TableHead  bool // the delimiter row
	TableLead  bool // row starts with a pipe
	TableTrail bool // row ends with a pipe
}

// Doc is a parsed document.
type Doc struct {
	Lines []Line
	// EndsWithNewline reports whether the source ended with "\n".
	EndsWithNewline bool
	// TrailingNewlines counts the newlines at the end of the source.
	TrailingNewlines int
}

var (
	reATX     = regexp.MustCompile(`^( {0,3})(#{1,6})(.*)$`)
	reSetext  = regexp.MustCompile(`^ {0,3}(=+|-+)[ \t]*$`)
	reList    = regexp.MustCompile(`^( *)([-*+]|\d{1,9}[.)])( +|$)`)
	reQuote   = regexp.MustCompile(`^ {0,3}>`)
	reFence   = regexp.MustCompile("^( {0,3})(`{3,}|~{3,})(.*)$")
	reTableDe = regexp.MustCompile(`^ *\|? *:?-+:? *(\| *:?-+:? *)*\|? *$`)
	reHTML    = regexp.MustCompile(`^ {0,3}<[a-zA-Z/!?]`)
)

// isHR reports whether the line is a thematic break: three or more of the same
// marker, spaces allowed between. Go's regexp has no backreferences, so this is
// a hand-written scan.
func isHR(text string) bool {
	if indentOf(text) > 3 {
		return false
	}
	t := strings.TrimSpace(text)
	if len(t) < 3 {
		return false
	}
	c := t[0]
	if c != '-' && c != '*' && c != '_' {
		return false
	}
	n := 0
	for i := 0; i < len(t); i++ {
		switch t[i] {
		case c:
			n++
		case ' ', '\t':
		default:
			return false
		}
	}
	return n >= 3
}

// Parse splits source into lines and classifies them.
func Parse(src string) *Doc {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")

	d := &Doc{EndsWithNewline: strings.HasSuffix(src, "\n")}
	raw := strings.Split(src, "\n")
	if d.EndsWithNewline {
		// The final element is the empty string after the last newline.
		for i := len(raw) - 1; i >= 0 && raw[i] == ""; i-- {
			d.TrailingNewlines++
		}
		raw = raw[:len(raw)-1]
	}
	for i, text := range raw {
		d.Lines = append(d.Lines, Line{Num: i + 1, Text: text, Indent: indentOf(text)})
	}
	d.classify()
	return d
}

func indentOf(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case ' ':
			n++
		case '\t':
			n += 4
		default:
			return n
		}
	}
	return n
}

func isBlank(s string) bool { return strings.TrimSpace(s) == "" }

func (d *Doc) classify() {
	lines := d.Lines
	n := len(lines)

	// Front matter: a leading "---" block.
	start := 0
	if n > 0 && strings.TrimSpace(lines[0].Text) == "---" {
		for i := 1; i < n; i++ {
			if t := strings.TrimSpace(lines[i].Text); t == "---" || t == "..." {
				for j := 0; j <= i; j++ {
					lines[j].Kind = KindFrontMatter
				}
				start = i + 1
				break
			}
		}
	}

	fenceChar := byte(0)
	fenceLen := 0
	inMath := false
	prevCode := false

	for i := start; i < n; i++ {
		ln := &lines[i]
		text := ln.Text
		trimmed := strings.TrimSpace(text)

		// Inside a fenced block: only a closing fence of the same kind ends it.
		if fenceChar != 0 {
			if c, l, rest := fenceOf(trimmed); c == fenceChar && l >= fenceLen && strings.TrimSpace(rest) == "" {
				ln.Kind = KindFence
				ln.FenceChar, ln.FenceLen = c, l
				fenceChar, fenceLen = 0, 0
			} else {
				ln.Kind = KindCode
				ln.InFence = true
			}
			continue
		}

		if inMath {
			ln.Kind = KindMath
			if trimmed == "$$" {
				inMath = false
			}
			continue
		}

		if trimmed == "" {
			ln.Kind = KindBlank
			prevCode = false
			continue
		}

		if c, l, rest := fenceOf(trimmed); c != 0 && ln.Indent <= 3 {
			ln.Kind = KindFence
			ln.FenceChar, ln.FenceLen = c, l
			ln.Info = strings.TrimSpace(rest)
			ln.Open = true
			fenceChar, fenceLen = c, l
			prevCode = false
			continue
		}

		if trimmed == "$$" {
			ln.Kind = KindMath
			inMath = true
			prevCode = false
			continue
		}

		if m := reATX.FindStringSubmatch(text); m != nil {
			ln.Kind = KindHeading
			ln.Level = len(m[2])
			ln.IndentHead = m[1] != ""
			rest := m[3]
			ln.HashSpace = leadingSpaces(rest)
			body := strings.TrimLeft(rest, " \t")
			ln.MissingHash = body != "" && ln.HashSpace == 0
			body, ln.ClosedATX = trimClosingHashes(body)
			ln.Heading = strings.TrimSpace(body)
			prevCode = false
			continue
		}

		if isHR(text) {
			// A "---" right under a paragraph is a setext heading, not a rule;
			// that is fixed up below.
			ln.Kind = KindHR
			prevCode = false
			continue
		}

		if reQuote.MatchString(text) {
			ln.Kind = KindQuote
			prevCode = false
			continue
		}

		if m := reList.FindStringSubmatch(text); m != nil {
			ln.Kind = KindListItem
			ln.Marker = m[2]
			ln.Ordered = m[2][0] >= '0' && m[2][0] <= '9'
			if ln.Ordered {
				ln.Number = atoiPrefix(m[2])
			}
			prevCode = false
			continue
		}

		if reTableDe.MatchString(text) && strings.Contains(text, "-") && (strings.Contains(text, "|") || strings.Contains(text, ":")) {
			ln.Kind = KindTable
			prevCode = false
			continue
		}

		if reHTML.MatchString(text) {
			ln.Kind = KindHTML
			prevCode = false
			continue
		}

		if ln.Indent >= 4 && (prevCode || (i > start && lines[i-1].Kind == KindBlank)) {
			ln.Kind = KindCode
			prevCode = true
			continue
		}

		ln.Kind = KindText
		prevCode = false
	}

	d.markTables()
	d.markSetext()
}

// markTables marks table rows the way GFM parses them: a header line, the
// delimiter row, then every non-blank line until the next block-level
// construct — including lines with no pipe at all, which become a one-cell row.
// That last part is what makes a paragraph glued under a table a real defect
// (MD055/MD056), instead of a blank-line complaint.
func (d *Doc) markTables() {
	for i := 0; i < len(d.Lines); i++ {
		if d.Lines[i].Kind != KindTable {
			continue
		}
		delim := i
		head := delim - 1
		if head < 0 || d.Lines[head].Kind != KindText || !strings.Contains(d.Lines[head].Text, "|") {
			continue // not a table after all
		}
		d.markTableRow(head)
		d.markTableRow(delim)
		d.Lines[delim].TableHead = true
		for j := delim + 1; j < len(d.Lines); j++ {
			ln := &d.Lines[j]
			if ln.Kind == KindBlank || startsBlock(ln) {
				break
			}
			if ln.Kind != KindText && ln.Kind != KindTable {
				break
			}
			d.markTableRow(j)
		}
	}
}

func (d *Doc) markTableRow(i int) {
	ln := &d.Lines[i]
	cells, lead, trail := tableCells(ln.Text)
	ln.Kind = KindTable
	ln.TableCols = len(cells)
	ln.TableLead, ln.TableTrail = lead, trail
}

func startsBlock(ln *Line) bool {
	switch ln.Kind {
	case KindHeading, KindFence, KindHR, KindListItem, KindQuote, KindFrontMatter, KindCode, KindMath, KindHTML:
		return true
	}
	return false
}

// tableCells splits a row on unescaped pipes and reports whether the row has a
// leading and a trailing pipe.
func tableCells(text string) (cells []string, lead, trail bool) {
	s := strings.TrimSpace(text)
	lead = strings.HasPrefix(s, "|")
	trail = strings.HasSuffix(s, "|") && !strings.HasSuffix(s, `\|`)
	var parts []string
	var cur strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			cur.WriteByte(s[i])
			cur.WriteByte(s[i+1])
			i++
			continue
		}
		if s[i] == '|' {
			parts = append(parts, cur.String())
			cur.Reset()
			continue
		}
		cur.WriteByte(s[i])
	}
	parts = append(parts, cur.String())
	if lead && len(parts) > 0 {
		parts = parts[1:]
	}
	if trail && len(parts) > 0 {
		parts = parts[:len(parts)-1]
	}
	return parts, lead, trail
}

// markSetext turns "text\n===" into a level-1 heading (and "---" into level 2),
// which the ATX regex cannot see.
func (d *Doc) markSetext() {
	for i := 0; i+1 < len(d.Lines); i++ {
		ln, next := &d.Lines[i], &d.Lines[i+1]
		if ln.Kind != KindText || (next.Kind != KindHR && next.Kind != KindText) {
			continue
		}
		m := reSetext.FindStringSubmatch(next.Text)
		if m == nil {
			continue
		}
		level := 2
		if m[1][0] == '=' {
			level = 1
		}
		ln.Kind = KindHeading
		ln.Level = level
		ln.Heading = strings.TrimSpace(ln.Text)
		ln.Setext = true
		next.Kind = KindHR
		next.Setext = true
		i++
	}
}

func fenceOf(trimmed string) (byte, int, string) {
	if trimmed == "" {
		return 0, 0, ""
	}
	c := trimmed[0]
	if c != '`' && c != '~' {
		return 0, 0, ""
	}
	n := 0
	for n < len(trimmed) && trimmed[n] == c {
		n++
	}
	if n < 3 {
		return 0, 0, ""
	}
	return c, n, trimmed[n:]
}

func leadingSpaces(s string) int {
	n := 0
	for n < len(s) && (s[n] == ' ' || s[n] == '\t') {
		n++
	}
	return n
}

func trimClosingHashes(s string) (string, bool) {
	t := strings.TrimRight(s, " \t")
	if !strings.HasSuffix(t, "#") {
		return s, false
	}
	body := strings.TrimRight(t, "#")
	if body == "" || strings.HasSuffix(body, " ") || strings.HasSuffix(body, "\t") {
		return strings.TrimRight(body, " \t"), true
	}
	return s, false
}

func atoiPrefix(s string) int {
	n := 0
	for i := 0; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
		n = n*10 + int(s[i]-'0')
	}
	return n
}

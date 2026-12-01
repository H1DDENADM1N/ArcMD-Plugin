package lint

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

func isCodeish(k Kind) bool {
	switch k {
	case KindCode, KindFence, KindFrontMatter, KindMath:
		return true
	}
	return false
}

func ruleHeadingIncrement(d *Doc, _ *Config) []Diag {
	var out []Diag
	prev := 0
	for _, ln := range d.Lines {
		if ln.Kind != KindHeading {
			continue
		}
		if prev > 0 && ln.Level > prev+1 {
			out = append(out, diag(ln.Num, 1, "MD001", "标题层级跳跃：H%d 之后直接出现 H%d", prev, ln.Level))
		}
		prev = ln.Level
	}
	return out
}

func headingStyleOf(ln *Line) string {
	switch {
	case ln.Setext:
		return "setext"
	case ln.ClosedATX:
		return "atx_closed"
	}
	return "atx"
}

func ruleHeadingStyle(d *Doc, cfg *Config) []Diag {
	want := cfg.HeadingStyle
	if want == "" {
		want = "consistent"
	}
	var out []Diag
	first := ""
	for i := range d.Lines {
		ln := &d.Lines[i]
		if ln.Kind != KindHeading {
			continue
		}
		style := headingStyleOf(ln)
		if first == "" {
			first = style
		}
		expect := want
		if expect == "consistent" {
			expect = first
		}
		if style == expect {
			continue
		}
		dg := diag(ln.Num, 1, "MD003", "标题样式是 %s，应为 %s", style, expect)
		// Only ATX variants can be rewritten in place; a setext heading would
		// need its underline removed too.
		if !ln.Setext && expect != "setext" {
			text := strings.Repeat("#", ln.Level) + " " + ln.Heading
			dg = withFix(dg, &Fix{Line: ln.Num, Kind: FixReplace, Text: text})
		}
		out = append(out, dg)
	}
	return out
}

func ruleListMarker(d *Doc, _ *Config) []Diag {
	var out []Diag
	style := map[int]string{}
	for _, ln := range d.Lines {
		if ln.Kind != KindListItem || ln.Ordered {
			continue
		}
		prev, seen := style[ln.Indent]
		if seen && prev != ln.Marker {
			dg := diag(ln.Num, 1, "MD004", "同层无序列表标记不一致：应为 %q，此处是 %q", prev, ln.Marker)
			dg = withFix(dg, &Fix{Line: ln.Num, Kind: FixReplace, Text: replaceMarker(ln.Text, ln.Marker, prev)})
			out = append(out, dg)
			continue
		}
		if !seen {
			style[ln.Indent] = ln.Marker
		}
	}
	return out
}

func replaceMarker(text, old, want string) string {
	i := strings.Index(text, old)
	if i < 0 {
		return text
	}
	return text[:i] + want + text[i+len(old):]
}

func ruleTrailingSpaces(d *Doc, _ *Config) []Diag {
	var out []Diag
	for _, ln := range d.Lines {
		if isCodeish(ln.Kind) {
			continue
		}
		trimmed := strings.TrimRight(ln.Text, " ")
		n := len(ln.Text) - len(trimmed)
		// Two trailing spaces are a deliberate hard line break.
		if n == 0 || n == 2 {
			continue
		}
		dg := diag(ln.Num, len(trimmed)+1, "MD009", "行尾有 %d 个多余空格", n)
		dg = withFix(dg, &Fix{Line: ln.Num, Kind: FixReplace, Text: trimmed})
		out = append(out, dg)
	}
	return out
}

func ruleHardTabs(d *Doc, _ *Config) []Diag {
	var out []Diag
	for _, ln := range d.Lines {
		if isCodeish(ln.Kind) {
			continue
		}
		i := strings.IndexByte(ln.Text, '\t')
		if i < 0 {
			continue
		}
		dg := diag(ln.Num, i+1, "MD010", "正文中有硬制表符")
		dg = withFix(dg, &Fix{Line: ln.Num, Kind: FixReplace, Text: strings.ReplaceAll(ln.Text, "\t", "    ")})
		out = append(out, dg)
	}
	return out
}

func ruleMultipleBlanks(d *Doc, _ *Config) []Diag {
	var out []Diag
	run := 0
	for _, ln := range d.Lines {
		if ln.Kind == KindBlank {
			run++
			if run > 1 {
				dg := diag(ln.Num, 1, "MD012", "连续第 %d 个空行", run)
				dg = withFix(dg, &Fix{Line: ln.Num, Kind: FixDeleteLine})
				out = append(out, dg)
			}
			continue
		}
		run = 0
	}
	return out
}

func ruleLineLength(d *Doc, cfg *Config) []Diag {
	var out []Diag
	limit := cfg.MaxLineLength
	for _, ln := range d.Lines {
		switch ln.Kind {
		case KindCode, KindFence, KindTable, KindFrontMatter, KindMath:
			continue
		}
		// A long URL cannot be wrapped; markdownlint ignores it too.
		if !strings.Contains(ln.Text, " ") && strings.Contains(ln.Text, "://") {
			continue
		}
		if n := utf8.RuneCountInString(ln.Text); n > limit {
			out = append(out, diag(ln.Num, limit+1, "MD013", "行宽 %d 超过 %d", n, limit))
		}
	}
	return out
}

func ruleATXSpace(d *Doc, _ *Config) []Diag {
	var out []Diag
	for _, ln := range d.Lines {
		if ln.Kind != KindHeading || !ln.MissingHash {
			continue
		}
		hashes := strings.Repeat("#", ln.Level)
		dg := diag(ln.Num, 1, "MD018", "标题的 # 后缺少空格")
		dg = withFix(dg, &Fix{Line: ln.Num, Kind: FixReplace, Text: hashes + " " + ln.Heading})
		out = append(out, dg)
	}
	return out
}

func ruleATXMultiSpace(d *Doc, _ *Config) []Diag {
	var out []Diag
	for _, ln := range d.Lines {
		if ln.Kind != KindHeading || ln.HashSpace <= 1 {
			continue
		}
		hashes := strings.Repeat("#", ln.Level)
		text := hashes + " " + ln.Heading
		if ln.ClosedATX {
			text = hashes + " " + ln.Heading + " " + hashes
		}
		dg := diag(ln.Num, 1, "MD019", "标题的 # 后有 %d 个空格", ln.HashSpace)
		dg = withFix(dg, &Fix{Line: ln.Num, Kind: FixReplace, Text: text})
		out = append(out, dg)
	}
	return out
}

func ruleBlanksAroundHeadings(d *Doc, _ *Config) []Diag {
	var out []Diag
	for i, ln := range d.Lines {
		if ln.Kind != KindHeading {
			continue
		}
		if i > 0 {
			prev := d.Lines[i-1].Kind
			if prev != KindBlank && prev != KindFrontMatter {
				dg := diag(ln.Num, 1, "MD022", "标题前应有空行")
				dg = withFix(dg, &Fix{Line: ln.Num, Kind: FixInsertBlankBefore})
				out = append(out, dg)
			}
		}
		// A setext heading's next line is its underline; look past it.
		j := i + 1
		if ln.Setext {
			j = i + 2
		}
		if j < len(d.Lines) && d.Lines[j].Kind != KindBlank {
			dg := diag(ln.Num, 1, "MD022", "标题后应有空行")
			dg = withFix(dg, &Fix{Line: j + 1, Kind: FixInsertBlankBefore})
			out = append(out, dg)
		}
	}
	return out
}

func ruleHeadingStartLeft(d *Doc, _ *Config) []Diag {
	var out []Diag
	for _, ln := range d.Lines {
		if ln.Kind != KindHeading || !ln.IndentHead {
			continue
		}
		dg := diag(ln.Num, 1, "MD023", "标题前有缩进")
		dg = withFix(dg, &Fix{Line: ln.Num, Kind: FixReplace, Text: strings.TrimLeft(ln.Text, " \t")})
		out = append(out, dg)
	}
	return out
}

func ruleDuplicateHeading(d *Doc, _ *Config) []Diag {
	var out []Diag
	seen := map[string]int{}
	for _, ln := range d.Lines {
		if ln.Kind != KindHeading || ln.Heading == "" {
			continue
		}
		key := strings.Repeat("#", ln.Level) + " " + strings.ToLower(ln.Heading)
		if first, ok := seen[key]; ok {
			out = append(out, diag(ln.Num, 1, "MD024", "与第 %d 行的标题重复：%s", first, ln.Heading))
			continue
		}
		seen[key] = ln.Num
	}
	return out
}

func ruleSingleH1(d *Doc, _ *Config) []Diag {
	var out []Diag
	first := 0
	for _, ln := range d.Lines {
		if ln.Kind != KindHeading || ln.Level != 1 {
			continue
		}
		if first == 0 {
			first = ln.Num
			continue
		}
		out = append(out, diag(ln.Num, 1, "MD025", "第二个一级标题（第一个在第 %d 行）", first))
	}
	return out
}

func ruleHeadingPunctuation(d *Doc, _ *Config) []Diag {
	const punct = ".,;:!?。，；：！？、"
	var out []Diag
	for _, ln := range d.Lines {
		if ln.Kind != KindHeading || ln.Heading == "" {
			continue
		}
		r, size := utf8.DecodeLastRuneInString(ln.Heading)
		if !strings.ContainsRune(punct, r) {
			continue
		}
		body := strings.TrimRight(ln.Heading[:len(ln.Heading)-size], " ")
		hashes := strings.Repeat("#", ln.Level)
		text := hashes + " " + body
		if ln.ClosedATX {
			text = hashes + " " + body + " " + hashes
		}
		dg := diag(ln.Num, 1, "MD026", "标题末尾有标点 %q", string(r))
		dg = withFix(dg, &Fix{Line: ln.Num, Kind: FixReplace, Text: text})
		out = append(out, dg)
	}
	return out
}

// listBlock is a run of list items sharing a marker kind. A change of bullet
// character — or of the ordered delimiter — starts a new list in CommonMark,
// so the blank-line rule applies to each of them separately.
type listBlock struct {
	start, end int // indexes into Doc.Lines
	items      []Line
}

func listBlocks(d *Doc) []listBlock {
	var out []listBlock
	var cur listBlock
	key := func(ln Line) string {
		if ln.Ordered {
			return "o" + ln.Marker[len(ln.Marker)-1:]
		}
		return "u" + ln.Marker
	}
	flush := func() {
		if len(cur.items) > 0 {
			out = append(out, cur)
		}
		cur = listBlock{}
	}
	for i, ln := range d.Lines {
		if ln.Kind == KindListItem {
			if len(cur.items) == 0 {
				cur.start, cur.end = i, i
				cur.items = []Line{ln}
				continue
			}
			if key(cur.items[0]) == key(ln) {
				cur.end = i
				cur.items = append(cur.items, ln)
				continue
			}
			flush()
			cur.start, cur.end = i, i
			cur.items = []Line{ln}
			continue
		}
		if ln.Kind == KindBlank || ln.Kind == KindCode {
			continue // keeps the block open across a lazy continuation
		}
		// A wrapped line indented under the item belongs to the item, not to
		// the paragraph after the list.
		if len(cur.items) > 0 && ln.Indent > cur.items[0].Indent {
			cur.end = i
			continue
		}
		flush()
	}
	flush()
	return out
}

func ruleOrderedListPrefix(d *Doc, _ *Config) []Diag {
	var out []Diag
	for _, b := range listBlocks(d) {
		var items []Line
		for _, it := range b.items {
			if it.Ordered {
				items = append(items, it)
			}
		}
		if len(items) == 0 {
			continue
		}
		allOne := true
		for _, it := range items {
			if it.Number != 1 {
				allOne = false
				break
			}
		}
		if allOne {
			continue
		}
		expected := items[0].Number
		for _, it := range items {
			if it.Number != expected {
				dg := diag(it.Num, 1, "MD029", "有序列表编号不连续：应为 %d，此处是 %d", expected, it.Number)
				dg = withFix(dg, &Fix{Line: it.Num, Kind: FixReplace, Text: replaceNumber(it.Text, it.Number, expected)})
				out = append(out, dg)
			}
			expected++
		}
	}
	return out
}

func replaceNumber(text string, old, want int) string {
	from := itoa(old)
	to := itoa(want)
	i := strings.Index(text, from)
	if i < 0 {
		return text
	}
	return text[:i] + to + text[i+len(from):]
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func ruleBlanksAroundFences(d *Doc, _ *Config) []Diag {
	var out []Diag
	for i, ln := range d.Lines {
		if ln.Kind != KindFence {
			continue
		}
		// The blank line MD031 wants is outside the block: above the opening
		// fence, below the closing one.
		if ln.Open {
			if i > 0 {
				prev := d.Lines[i-1].Kind
				if prev != KindBlank && prev != KindFrontMatter {
					dg := diag(ln.Num, 1, "MD031", "代码块前应有空行")
					dg = withFix(dg, &Fix{Line: ln.Num, Kind: FixInsertBlankBefore})
					out = append(out, dg)
				}
			}
			continue
		}
		if i+1 < len(d.Lines) && d.Lines[i+1].Kind != KindBlank {
			dg := diag(ln.Num, 1, "MD031", "代码块后应有空行")
			dg = withFix(dg, &Fix{Line: i + 2, Kind: FixInsertBlankBefore})
			out = append(out, dg)
		}
	}
	return out
}

func ruleBlanksAroundLists(d *Doc, _ *Config) []Diag {
	var out []Diag
	for _, b := range listBlocks(d) {
		if b.start > 0 {
			prev := d.Lines[b.start-1].Kind
			if prev != KindBlank && prev != KindFrontMatter {
				dg := diag(d.Lines[b.start].Num, 1, "MD032", "列表前应有空行")
				dg = withFix(dg, &Fix{Line: b.start + 1, Kind: FixInsertBlankBefore})
				out = append(out, dg)
			}
		}
		if b.end+1 < len(d.Lines) && d.Lines[b.end+1].Kind != KindBlank {
			dg := diag(d.Lines[b.end].Num, 1, "MD032", "列表后应有空行")
			dg = withFix(dg, &Fix{Line: b.end + 2, Kind: FixInsertBlankBefore})
			out = append(out, dg)
		}
	}
	return out
}

func ruleInlineHTML(d *Doc, _ *Config) []Diag {
	var out []Diag
	for _, ln := range d.Lines {
		if ln.Kind == KindHTML {
			out = append(out, diag(ln.Num, 1, "MD033", "正文中有内联 HTML"))
		}
	}
	return out
}

var reURL = regexp.MustCompile(`https?://[^\s<>()\[\]"'` + "`" + `，。；、）】]+`)

func ruleBareURL(d *Doc, _ *Config) []Diag {
	var out []Diag
	for _, ln := range d.Lines {
		switch ln.Kind {
		case KindText, KindQuote, KindListItem:
		default:
			continue
		}
		masked := maskInlineCode(ln.Text)
		for _, loc := range reURL.FindAllStringIndex(masked, -1) {
			if loc[0] > 0 {
				switch masked[loc[0]-1] {
				case '(', '<', '=':
					continue
				}
			}
			url := masked[loc[0]:loc[1]]
			text := ln.Text[:loc[0]] + "<" + url + ">" + ln.Text[loc[1]:]
			dg := diag(ln.Num, loc[0]+1, "MD034", "裸链接：%s", truncate(url, 40))
			dg = withFix(dg, &Fix{Line: ln.Num, Kind: FixReplace, Text: text})
			out = append(out, dg)
		}
	}
	return out
}

func ruleEmphasisAsHeading(d *Doc, _ *Config) []Diag {
	var out []Diag
	for _, ln := range d.Lines {
		if ln.Kind != KindText {
			continue
		}
		t := strings.TrimSpace(ln.Text)
		if len(t) < 4 {
			continue
		}
		marker := ""
		for _, m := range []string{"**", "__", "*", "_"} {
			if strings.HasPrefix(t, m) && strings.HasSuffix(t, m) && len(t) > 2*len(m) {
				marker = m
				break
			}
		}
		if marker == "" {
			continue
		}
		inner := t[len(marker) : len(t)-len(marker)]
		if strings.HasPrefix(inner, " ") || strings.HasSuffix(inner, " ") {
			continue
		}
		if inner != "" && !strings.ContainsAny(inner, "*_") {
			out = append(out, diag(ln.Num, 1, "MD036", "整行强调被当作标题使用"))
		}
	}
	return out
}

// maskInlineCode blanks out inline code spans, keeping byte offsets, so rules
// that pattern-match prose do not fire inside code.
func maskInlineCode(s string) string {
	b := []byte(s)
	for i := 0; i < len(s); {
		if s[i] != '`' {
			i++
			continue
		}
		j := i
		for j < len(s) && s[j] == '`' {
			j++
		}
		ticks := s[i:j]
		k := strings.Index(s[j:], ticks)
		if k < 0 {
			i = j
			continue
		}
		end := j + k + len(ticks)
		for p := i; p < end && p < len(b); p++ {
			b[p] = ' '
		}
		i = end
	}
	return string(b)
}

// ruleSpaceInEmphasis reports a space glued to an emphasis marker at either end
// of a line's content, which is the typo markdownlint calls MD037. Inline pairs
// are left alone: without CommonMark's flanking rules a heuristic cannot tell
// "a **b**" from "** b **" and would report prose that is perfectly fine.
func ruleSpaceInEmphasis(d *Doc, _ *Config) []Diag {
	var out []Diag
	for _, ln := range d.Lines {
		if isCodeish(ln.Kind) {
			continue
		}
		prefix, body := splitListPrefix(ln.Text)
		for _, mark := range []string{"**", "__", "*", "_"} {
			lead := strings.HasPrefix(body, mark+" ")
			trail := strings.HasSuffix(body, " "+mark)
			if !lead && !trail {
				continue
			}
			// One marker style per line: "** x **" is two problems of MD037,
			// not four.
			if lead {
				text := prefix + mark + strings.TrimPrefix(body, mark+" ")
				dg := diag(ln.Num, len(prefix)+1, "MD037", "强调符号内有空格")
				dg = withFix(dg, &Fix{Line: ln.Num, Kind: FixReplace, Text: text})
				out = append(out, dg)
			}
			if trail {
				text := prefix + strings.TrimSuffix(body, " "+mark) + mark
				dg := diag(ln.Num, len(prefix)+len(body)-len(mark), "MD037", "强调符号内有空格")
				dg = withFix(dg, &Fix{Line: ln.Num, Kind: FixReplace, Text: text})
				out = append(out, dg)
			}
			break
		}
	}
	return out
}

// splitListPrefix separates leading indentation, blockquote markers and a list
// marker from the line's content, so "1. ** x **" is treated like "** x **".
func splitListPrefix(s string) (prefix, body string) {
	i := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '>') {
		i++
	}
	if m := reList.FindStringSubmatch(s[i:]); m != nil {
		i += len(m[0])
	}
	return s[:i], s[i:]
}

// ruleSpaceInCode walks code spans by hand: pairing backtick runs with a regex
// pairs the closing run of one span with the opening run of the next.
func ruleSpaceInCode(d *Doc, _ *Config) []Diag {
	var out []Diag
	for _, ln := range d.Lines {
		if isCodeish(ln.Kind) {
			continue
		}
		s := ln.Text
		for i := 0; i < len(s); {
			if s[i] != '`' {
				i++
				continue
			}
			j := i
			for j < len(s) && s[j] == '`' {
				j++
			}
			ticks := s[i:j]
			k := strings.Index(s[j:], ticks)
			if k < 0 {
				i = j
				continue
			}
			inner := s[j : j+k]
			if len(inner) >= 2 && codeSpanHasStraySpace(inner) {
				body := strings.TrimSuffix(strings.TrimPrefix(inner, " "), " ")
				fixed := s[:i] + ticks + body + ticks + s[j+k+len(ticks):]
				dg := diag(ln.Num, i+1, "MD038", "行内代码内有空格")
				dg = withFix(dg, &Fix{Line: ln.Num, Kind: FixReplace, Text: fixed})
				out = append(out, dg)
			}
			i = j + k + len(ticks)
		}
	}
	return out
}

// codeSpanHasStraySpace mirrors markdownlint's MD038: one space at both ends is
// stripped by the parser and therefore fine, anything else is a typo.
func codeSpanHasStraySpace(inner string) bool {
	lead := inner[0] == ' ' || inner[0] == '\t'
	trail := inner[len(inner)-1] == ' ' || inner[len(inner)-1] == '\t'
	if !lead && !trail {
		return false
	}
	if !lead || !trail {
		return true
	}
	body := inner[1 : len(inner)-1]
	if strings.TrimSpace(body) == "" {
		return true
	}
	return strings.HasPrefix(body, " ") || strings.HasSuffix(body, " ")
}

var reLinkText = regexp.MustCompile(`\[([^\]\n]*)\]\(`)

func ruleSpaceInLink(d *Doc, _ *Config) []Diag {
	var out []Diag
	for _, ln := range d.Lines {
		if isCodeish(ln.Kind) {
			continue
		}
		masked := maskInlineCode(ln.Text)
		for _, m := range reLinkText.FindAllStringSubmatchIndex(masked, -1) {
			inner := masked[m[2]:m[3]]
			lead := strings.HasPrefix(inner, " ")
			trail := strings.HasSuffix(inner, " ")
			if !lead && !trail {
				continue
			}
			if lead {
				text := ln.Text[:m[2]] + strings.TrimPrefix(ln.Text[m[2]:m[3]], " ") + ln.Text[m[3]:]
				dg := diag(ln.Num, m[2]+1, "MD039", "链接文字内有空格")
				dg = withFix(dg, &Fix{Line: ln.Num, Kind: FixReplace, Text: text})
				out = append(out, dg)
			}
			if trail {
				text := ln.Text[:m[2]] + strings.TrimSuffix(ln.Text[m[2]:m[3]], " ") + ln.Text[m[3]:]
				dg := diag(ln.Num, m[3], "MD039", "链接文字内有空格")
				dg = withFix(dg, &Fix{Line: ln.Num, Kind: FixReplace, Text: text})
				out = append(out, dg)
			}
		}
	}
	return out
}

func ruleFenceLanguage(d *Doc, _ *Config) []Diag {
	var out []Diag
	for _, ln := range d.Lines {
		if ln.Kind == KindFence && ln.Open && strings.TrimSpace(ln.Info) == "" {
			out = append(out, diag(ln.Num, 1, "MD040", "围栏代码块未标注语言"))
		}
	}
	return out
}

func ruleFirstLineHeading(d *Doc, _ *Config) []Diag {
	for _, ln := range d.Lines {
		if ln.Kind == KindBlank || ln.Kind == KindFrontMatter {
			continue
		}
		if ln.Kind != KindHeading || ln.Level != 1 {
			return []Diag{diag(ln.Num, 1, "MD041", "文档第一行应是一级标题")}
		}
		return nil
	}
	return nil
}

func ruleProperNames(d *Doc, cfg *Config) []Diag {
	var out []Diag
	for _, name := range cfg.ProperNames {
		if name == "" {
			continue
		}
		re := regexp.MustCompile(`(?i)` + regexp.QuoteMeta(name))
		for _, ln := range d.Lines {
			if isCodeish(ln.Kind) {
				continue
			}
			for _, m := range re.FindAllString(ln.Text, -1) {
				if m != name {
					out = append(out, diag(ln.Num, 1, "MD044", "专有名词应写作 %q，此处是 %q", name, m))
				}
			}
		}
	}
	return out
}

func ruleCodeBlockStyle(d *Doc, _ *Config) []Diag {
	var fenced, indented bool
	for _, ln := range d.Lines {
		if ln.Kind != KindCode {
			continue
		}
		if ln.InFence {
			fenced = true
		} else {
			indented = true
		}
	}
	if !fenced || !indented {
		return nil
	}
	var out []Diag
	for _, ln := range d.Lines {
		if ln.Kind == KindCode && !ln.InFence {
			out = append(out, diag(ln.Num, 1, "MD046", "混用了缩进式与围栏式代码块"))
		}
	}
	return out
}

func ruleSingleTrailingNewline(d *Doc, _ *Config) []Diag {
	if !d.EndsWithNewline {
		dg := diag(len(d.Lines), 1, "MD047", "文件末尾缺少换行")
		dg = withFix(dg, &Fix{Kind: FixTrailingNewline, Text: "\n"})
		return []Diag{dg}
	}
	if d.TrailingNewlines > 1 {
		dg := diag(len(d.Lines), 1, "MD047", "文件末尾有 %d 个空行", d.TrailingNewlines-1)
		dg = withFix(dg, &Fix{Kind: FixTrailingNewline, Text: "\n"})
		return []Diag{dg}
	}
	return nil
}

func ruleFenceStyle(d *Doc, _ *Config) []Diag {
	var out []Diag
	var style byte
	for _, ln := range d.Lines {
		if ln.Kind != KindFence || !ln.Open {
			continue
		}
		if style == 0 {
			style = ln.FenceChar
			continue
		}
		if ln.FenceChar != style {
			out = append(out, diag(ln.Num, 1, "MD048", "围栏标记不一致：应为 %q，此处是 %q", string(style), string(ln.FenceChar)))
		}
	}
	return out
}

// ruleTablePipeStyle checks that every row uses the same leading and trailing
// pipe as the header row, which is what markdownlint calls "consistent".
func ruleTablePipeStyle(d *Doc, cfg *Config) []Diag {
	want := cfg.TablePipeStyle
	if want == "" {
		want = "consistent"
	}
	var out []Diag
	var lead, trail bool
	inTable := false
	for _, ln := range d.Lines {
		if ln.Kind != KindTable {
			inTable = false
			continue
		}
		if !inTable {
			inTable = true
			lead, trail = ln.TableLead, ln.TableTrail
			switch want {
			case "leading_and_trailing":
				lead, trail = true, true
			case "no_leading_or_trailing":
				lead, trail = false, false
			}
			continue
		}
		if ln.TableLead != lead {
			msg := "表格缺少开头的竖线"
			if !lead {
				msg = "表格多了开头的竖线"
			}
			out = append(out, diag(ln.Num, 1, "MD055", "%s", msg))
		}
		if ln.TableTrail != trail {
			msg := "表格缺少结尾的竖线"
			if !trail {
				msg = "表格多了结尾的竖线"
			}
			out = append(out, diag(ln.Num, 1, "MD055", "%s", msg))
		}
	}
	return out
}

func ruleTableColumnCount(d *Doc, _ *Config) []Diag {
	var out []Diag
	expect := 0
	for _, ln := range d.Lines {
		if ln.Kind != KindTable {
			expect = 0
			continue
		}
		if expect == 0 {
			expect = ln.TableCols
			continue
		}
		if ln.TableCols == expect {
			continue
		}
		msg := "表格列数偏多"
		if ln.TableCols < expect {
			msg = "表格列数偏少"
		}
		out = append(out, diag(ln.Num, 1, "MD056", "%s：应为 %d 列，实际 %d 列", msg, expect, ln.TableCols))
	}
	return out
}

func ruleBlanksAroundTables(d *Doc, _ *Config) []Diag {
	var out []Diag
	for i := 0; i < len(d.Lines); i++ {
		if d.Lines[i].Kind != KindTable {
			continue
		}
		if i > 0 {
			prev := d.Lines[i-1].Kind
			if prev != KindBlank && prev != KindFrontMatter {
				dg := diag(d.Lines[i].Num, 1, "MD058", "表格前应有空行")
				dg = withFix(dg, &Fix{Line: i + 1, Kind: FixInsertBlankBefore})
				out = append(out, dg)
			}
		}
		j := i
		for j+1 < len(d.Lines) && d.Lines[j+1].Kind == KindTable {
			j++
		}
		if j+1 < len(d.Lines) && d.Lines[j+1].Kind != KindBlank {
			dg := diag(d.Lines[j].Num, 1, "MD058", "表格后应有空行")
			dg = withFix(dg, &Fix{Line: j + 2, Kind: FixInsertBlankBefore})
			out = append(out, dg)
		}
		i = j
	}
	return out
}

func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return string(r[:n]) + "…"
}

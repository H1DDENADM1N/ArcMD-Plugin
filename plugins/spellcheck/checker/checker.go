// Package checker is the language-agnostic core of the spellcheck plugin: it
// turns document text into the report and patch block specified in
// docs/spellcheck-spec.md.
//
// It is deliberately pure Go with no wasm, host or filesystem dependency, so
// the acceptance cases in §5 of the spec run as an ordinary `go test`.
package checker

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
)

// Rule is one kind of finding.
type Rule string

const (
	RuleFullwidth Rule = "fullwidth"
	RuleTermCase  Rule = "term-case"
	RuleGlossary  Rule = "glossary"
	RuleDupChar   Rule = "dup-char"
	RuleDupWord   Rule = "dup-word"
	// RuleBanned comes from words.txt [deny]: reported, never patched, because
	// there is nothing to replace it with.
	RuleBanned Rule = "banned"
	// RuleSpell is the English dictionary saying "this is not a word". Also
	// report-only: the likely candidate is a product name or a typo the user
	// wants to keep, and there is no way to tell from here.
	RuleSpell Rule = "spell"
)

// priority decides which candidate survives when two overlap (lower wins).
var priority = map[Rule]int{
	RuleFullwidth: 0,
	RuleTermCase:  1,
	RuleGlossary:  2,
	RuleSpell:     3,
	RuleDupChar:   4,
	RuleDupWord:   5,
	RuleBanned:    6,
}

// Words is the dictionary behind the spell rule. A nil Words turns the rule off.
type Words interface {
	Known(word string) bool
	Suggest(word string, limit int) []string
}

// Confidence levels; "likely" needs an explicit human yes before applying.
const (
	Certain = "certain"
	Likely  = "likely"
)

// Options configures one check.
type Options struct {
	// Terms maps a lowercase word to its canonical spelling: "arcmd" -> "ArcMD".
	Terms map[string]string
	// Glossary maps a wrong word to the right one, word level and any length:
	// "再接再励" -> "再接再厉". Findings are Likely, never Certain.
	Glossary map[string]string
	// Allow lists words no rule may report, matched case-insensitively against
	// the text a rule matched. It wins over every other rule, Deny included.
	Allow []string
	// Deny lists words that are always worth a look. They are reported and
	// never patched (words.txt [deny]).
	Deny []string
	// Words is the optional English dictionary; nil disables the spell rule.
	Words Words
	// MaxRows caps the report table and the patch list (default 200).
	MaxRows int
	// MaxOldRunes caps how far old is widened before it is given up (default 200).
	MaxOldRunes int
	// Now is injectable so tests get a stable checkedAt.
	Now func() time.Time
}

// DefaultOptions returns the vocabulary the plugin ships with; the real
// terms.tsv and words.txt come from the user's space later.
func DefaultOptions() Options {
	return Options{
		Terms: map[string]string{
			"arcmd":       "ArcMD",
			"webassembly": "WebAssembly",
			"github":      "GitHub",
			"yaml":        "YAML",
			"json":        "JSON",
			"markdown":    "Markdown",
			"macos":       "macOS",
		},
		MaxRows:     200,
		MaxOldRunes: 200,
		Now:         time.Now,
	}
}

// Item is one row of the report. Applicable items also become patches.
type Item struct {
	ID          string
	Rule        Rule
	Line        int
	Col         int
	Old         string
	New         string
	Unique      bool
	Occurrences int
	Confidence  string
	Note        string
	Applicable  bool
	// Reason explains why an item is not applicable ("" when it is).
	Reason string
}

// Report is everything one check produces.
type Report struct {
	Path      string
	Space     string
	SHA256    string
	CheckedAt string
	// Total counts every finding before truncation.
	Total     int
	Truncated bool
	Items     []Item
	// Scope says which part of the document was reported on, e.g.
	// "选区 第 3–7 行". Empty means the whole document.
	Scope string
}

// Check runs every rule over text and returns the report.
func Check(text, path, space string, opt Options) Report {
	opt = withDefaults(opt)
	lines := strings.Split(text, "\n")

	cands := collect(lines, opt)
	cands = resolve(text, lines, cands, opt)

	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].line != cands[j].line {
			return cands[i].line < cands[j].line
		}
		return cands[i].lo < cands[j].lo
	})

	rep := Report{
		Path:      path,
		Space:     space,
		SHA256:    Sum(text),
		CheckedAt: opt.Now().UTC().Format(time.RFC3339),
		Total:     len(cands),
	}

	id := 0
	ids := make([]string, len(cands))
	for i, c := range cands {
		if applyable(c, path) {
			id++
			ids[i] = fmt.Sprintf("p%d", id)
		}
	}

	for i, c := range cands {
		it := Item{
			ID:          ids[i],
			Rule:        c.rule,
			Line:        c.line,
			Col:         c.lo + 1,
			Old:         c.old,
			New:         c.new,
			Unique:      c.unique,
			Occurrences: c.occ,
			Confidence:  c.conf,
			Note:        c.note,
			Applicable:  applyable(c, path),
		}
		switch {
		case c.rule == RuleBanned:
			it.Reason = "禁用词，需人工改写"
		case c.rule == RuleSpell:
			it.Reason = "词典不认识，需人工确认"
		case c.dropped:
			it.Reason = fmt.Sprintf("与 %s 重叠，修复后需重跑", ids[c.droppedBy])
		case !c.unique:
			it.Reason = fmt.Sprintf("需确认（出现 %d 次）", c.occ)
		case path == "":
			it.Reason = "文档未保存到空间，无法定位"
		}
		rep.Items = append(rep.Items, it)
	}

	if len(rep.Items) > opt.MaxRows {
		rep.Items = rep.Items[:opt.MaxRows]
		rep.Truncated = true
	}
	return rep
}

// Patches returns the applicable items, already capped by MaxRows.
func (r Report) Patches() []Item {
	var out []Item
	for _, it := range r.Items {
		if it.Applicable {
			out = append(out, it)
		}
	}
	return out
}

// Sum is the lowercase hex sha256 of s, as the block's sha256 field carries it.
func Sum(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func withDefaults(opt Options) Options {
	if opt.MaxRows <= 0 {
		opt.MaxRows = 200
	}
	if opt.MaxOldRunes <= 0 {
		opt.MaxOldRunes = 200
	}
	if opt.Now == nil {
		opt.Now = time.Now
	}
	return opt
}

// --- candidate generation -------------------------------------------------

type cand struct {
	rule Rule
	line int
	lo   int // merged match start, rune index in the line
	hi   int // merged match end
	wlo  int // widened window, rune index in the line
	whi  int
	repl string // replacement for [lo,hi)
	conf string
	old  string
	new  string
	note string

	unique     bool
	occ        int
	dropped    bool
	droppedBy  int
	reportOnly bool // no replacement: never widen, never patch
}

var (
	reFullwidth  = regexp.MustCompile(`[\x{3000}\x{FF21}-\x{FF3A}\x{FF41}-\x{FF5A}\x{FF10}-\x{FF19}]+`)
	reToken      = regexp.MustCompile(`[A-Za-z0-9_.@/\-]+`)
	reAlpha      = regexp.MustCompile(`^[A-Za-z]+$`)
	reGapOK      = regexp.MustCompile(`^[\s\x{3000}，。、；：！？·—]*$`)
	reMaskInline = []*regexp.Regexp{
		regexp.MustCompile("`[^`]*`"),
		regexp.MustCompile(`https?://\S+`),
		regexp.MustCompile(`<[^>]+>`),
		regexp.MustCompile(`\]\([^)]*\)`),
	}
)

// dupWord catches "the the": Go's regexp has no backreferences, so the pair is
// found by hand. span is [start, end) and endFirst marks the first word's end.
type dupSpan struct {
	lo, hi   int
	firstEnd int
}

func dupWordSpans(runes []rune) []dupSpan {
	var out []dupSpan
	i := 0
	for i < len(runes) {
		if !isASCIILetter(runes[i]) {
			i++
			continue
		}
		j := i
		for j < len(runes) && isASCIILetter(runes[j]) {
			j++
		}
		k := j
		for k < len(runes) && (runes[k] == ' ' || runes[k] == '\t') {
			k++
		}
		l := k
		for l < len(runes) && isASCIILetter(runes[l]) {
			l++
		}
		if k > j && l-k >= 2 && j-i >= 2 && strings.EqualFold(string(runes[i:j]), string(runes[k:l])) {
			out = append(out, dupSpan{lo: i, hi: l, firstEnd: j})
			i = l
			continue
		}
		i = j
	}
	return out
}

func isASCIILetter(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
}

// dupChars are the function characters whose doubling is always a typo.
const dupChars = "的了是在和就不我你他这那有都也很被对把么吗呢吧啊"

// dupWordAllow are grammatical repetitions; dupWordTriggers keeps the English
// rule on function words so a repeated noun is never reported.
var (
	dupWordAllow    = map[string]bool{"had": true, "that": true}
	dupWordTriggers = map[string]bool{
		"the": true, "and": true, "is": true, "a": true, "to": true, "of": true,
		"in": true, "for": true, "on": true, "with": true, "it": true,
	}
)

func ruleLabel(r Rule) string {
	switch r {
	case RuleFullwidth:
		return "全角字符"
	case RuleTermCase:
		return "术语大小写"
	case RuleGlossary:
		return "混淆词"
	case RuleDupChar:
		return "重字"
	case RuleDupWord:
		return "重词"
	case RuleBanned:
		return "禁用词"
	case RuleSpell:
		return "拼写"
	}
	return string(r)
}

// collect walks the document, skipping frontmatter and fenced code.
func collect(lines []string, opt Options) []cand {
	var out []cand
	inFence := false
	fence := ""
	inFM := len(lines) > 0 && strings.TrimSpace(lines[0]) == "---"

	for i, line := range lines {
		n := i + 1
		if inFM {
			if n > 1 && strings.TrimSpace(line) == "---" {
				inFM = false
			}
			continue
		}
		if s := strings.TrimSpace(line); strings.HasPrefix(s, "```") || strings.HasPrefix(s, "~~~") {
			f := s[:3]
			if !inFence {
				inFence, fence = true, f
			} else if f == fence {
				inFence = false
			}
			continue
		}
		if inFence {
			continue
		}
		out = append(out, lineCandidates(n, line, opt)...)
	}
	return out
}

func lineCandidates(lineNo int, line string, opt Options) []cand {
	runes := []rune(line)
	masked := maskedSpans(line)

	var cands []cand
	add := func(rule Rule, lo, hi int, repl, conf string) {
		cands = append(cands, cand{rule: rule, line: lineNo, lo: lo, hi: hi, repl: repl, conf: conf})
	}

	for _, m := range reFullwidth.FindAllStringIndex(line, -1) {
		lo, hi := runeIndex(line, m[0]), runeIndex(line, m[1])
		if maskedRune(masked, lo, hi) {
			continue
		}
		var b strings.Builder
		for _, r := range runes[lo:hi] {
			if r == '\u3000' {
				b.WriteRune(' ')
			} else {
				b.WriteRune(r - 0xFEE0)
			}
		}
		add(RuleFullwidth, lo, hi, b.String(), Certain)
	}

	for i := 1; i < len(runes); i++ {
		if runes[i] != runes[i-1] || !unicode.Is(unicode.Han, runes[i]) {
			continue
		}
		if !strings.ContainsRune(dupChars, runes[i]) || maskedRune(masked, i-1, i+1) {
			continue
		}
		add(RuleDupChar, i-1, i+1, string(runes[i]), Certain)
		i++
	}

	for wrong, right := range opt.Glossary {
		w := []rune(wrong)
		if len(w) == 0 {
			continue
		}
		for i := 0; i+len(w) <= len(runes); i++ {
			if string(runes[i:i+len(w)]) != wrong || maskedRune(masked, i, i+len(w)) {
				continue
			}
			add(RuleGlossary, i, i+len(w), right, Likely)
		}
	}

	for _, d := range dupWordSpans(runes) {
		word := string(runes[d.lo:d.firstEnd])
		low := strings.ToLower(word)
		if dupWordAllow[low] || !dupWordTriggers[low] {
			continue
		}
		if maskedRune(masked, d.lo, d.hi) {
			continue
		}
		add(RuleDupWord, d.lo, d.hi, word, Certain)
	}

	for _, m := range reToken.FindAllStringIndex(line, -1) {
		tok := line[m[0]:m[1]]
		if !reAlpha.MatchString(tok) {
			continue
		}
		lo, hi := runeIndex(line, m[0]), runeIndex(line, m[1])
		if maskedRune(masked, lo, hi) {
			continue
		}
		canon, ok := opt.Terms[strings.ToLower(tok)]
		if !ok || canon == tok {
			continue
		}
		add(RuleTermCase, lo, hi, canon, Certain)
	}

	for _, w := range opt.Deny {
		word := []rune(w)
		if len(word) == 0 {
			continue
		}
		for i := 0; i+len(word) <= len(runes); i++ {
			if string(runes[i:i+len(word)]) != w || maskedRune(masked, i, i+len(word)) {
				continue
			}
			c := cand{rule: RuleBanned, line: lineNo, lo: i, hi: i + len(word), repl: "", conf: Certain, reportOnly: true}
			cands = append(cands, c)
		}
	}

	cands = append(cands, spellCandidates(lineNo, line, runes, masked, opt)...)

	out := mergeAdjacent(cands, runes)
	if len(opt.Allow) == 0 {
		return out
	}
	kept := out[:0]
	for _, c := range out {
		if matchesAnyFold(opt.Allow, string(runes[c.lo:c.hi])) {
			continue
		}
		kept = append(kept, c)
	}
	return kept
}

// matchesAnyFold reports whether s equals one of list, ignoring ASCII case.
func matchesAnyFold(list []string, s string) bool {
	for _, w := range list {
		if strings.EqualFold(w, s) {
			return true
		}
	}
	return false
}

// mergeAdjacent joins same-rule candidates separated only by whitespace or
// punctuation, so two edits can never overlap (spec §3.3 step 2).
func mergeAdjacent(cands []cand, runes []rune) []cand {
	if len(cands) == 0 {
		return nil
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].lo != cands[j].lo {
			return cands[i].lo < cands[j].lo
		}
		return priority[cands[i].rule] < priority[cands[j].rule]
	})
	out := []cand{cands[0]}
	for _, c := range cands[1:] {
		p := &out[len(out)-1]
		// Report-only rules (spell, banned) have no replacement; merging them
		// would glue two words into one row and invent a replacement out of the
		// gap between them.
		if p.repl == "" || c.repl == "" {
			out = append(out, c)
			continue
		}
		if p.rule == c.rule && c.lo >= p.hi && reGapOK.MatchString(string(runes[p.hi:c.lo])) {
			p.repl += string(runes[p.hi:c.lo]) + c.repl
			p.hi = c.hi
			continue
		}
		out = append(out, c)
	}
	return out
}

// applyable reports whether a candidate may be applied without asking: it must
// be the only occurrence and the document must live in a space.
func applyable(c cand, path string) bool {
	return !c.dropped && c.unique && path != "" && c.new != ""
}

// resolve widens every candidate to uniqueness, then drops the ones that
// overlap a higher-priority survivor (spec §3.3 steps 3 and 4).
func resolve(text string, lines []string, cands []cand, opt Options) []cand {
	sort.SliceStable(cands, func(i, j int) bool { return priority[cands[i].rule] < priority[cands[j].rule] })

	kept := make([]cand, 0, len(cands))
	for _, c := range cands {
		runes := []rune(lines[c.line-1])
		c = widen(text, runes, c, opt.MaxOldRunes)
		if idx := overlap(c, kept); idx >= 0 {
			c.dropped, c.droppedBy = true, idx
		}
		kept = append(kept, c)
	}
	return kept
}

// overlap returns the index in kept of the survivor c collides with, or -1.
func overlap(c cand, kept []cand) int {
	for i, k := range kept {
		if k.dropped || k.line != c.line {
			continue
		}
		if c.wlo < k.whi && k.wlo < c.whi {
			return i
		}
	}
	return -1
}

// countOcc counts s in text including overlapping matches. strings.Count
// counts non-overlapping ones, which makes a long window look unique just
// because two copies cannot both fit inside it.
func countOcc(text, s string) int {
	if s == "" {
		return 0
	}
	n, pos := 0, 0
	for {
		i := strings.Index(text[pos:], s)
		if i < 0 {
			return n
		}
		n++
		pos += i + 1
	}
}

// widen grows the window right then left until old appears exactly once in the
// document, stopping at the line bounds or max runes (spec §3.3 step 3).
func widen(text string, runes []rune, c cand, max int) cand {
	lo, hi := c.lo, c.hi
	guard := c.rule == RuleTermCase || c.rule == RuleGlossary || c.rule == RuleDupWord

	// A report-only finding is not a patch, so uniqueness buys nothing and
	// widening would drag punctuation and neighbouring words into the row.
	for !c.reportOnly && countOcc(text, string(runes[lo:hi])) != 1 {
		moved := false
		for hi < len(runes) {
			hi++
			if guard && hi < len(runes) && isASCIIAlnum(runes[hi-1]) && isASCIIAlnum(runes[hi]) {
				continue
			}
			moved = true
			break
		}
		if !moved {
			for lo > 0 {
				lo--
				if guard && lo > 0 && isASCIIAlnum(runes[lo-1]) && isASCIIAlnum(runes[lo]) {
					continue
				}
				moved = true
				break
			}
		}
		if !moved || hi-lo > max {
			break
		}
	}

	c.wlo, c.whi = lo, hi
	c.old = string(runes[lo:hi])
	if c.repl == "" {
		c.new = "" // nothing to replace it with: report only
	} else {
		c.new = string(runes[lo:c.lo]) + c.repl + string(runes[c.hi:hi])
	}
	c.occ = countOcc(text, c.old)
	// Over the cap the window is a guess, not a location: give it up even if it
	// happens to occur once (spec §3.3 step 3).
	c.unique = c.occ == 1 && hi-lo <= max
	if c.note == "" {
		c.note = fmt.Sprintf("%s：%s → %s", ruleLabel(c.rule), string(runes[c.lo:c.hi]), c.repl)
	}
	return c
}

func isASCIIAlnum(r rune) bool {
	return r < 0x80 && (r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z')
}

// maskedSpans returns the rune ranges that no rule may touch: inline code,
// bare URLs, HTML tags and link destinations.
func maskedSpans(line string) [][2]int {
	var out [][2]int
	for _, re := range reMaskInline {
		for _, m := range re.FindAllStringIndex(line, -1) {
			out = append(out, [2]int{runeIndex(line, m[0]), runeIndex(line, m[1])})
		}
	}
	return out
}

func maskedRune(spans [][2]int, lo, hi int) bool {
	for _, s := range spans {
		if s[0] <= lo && hi <= s[1] {
			return true
		}
	}
	return false
}

func runeIndex(s string, byteOff int) int {
	return len([]rune(s[:byteOff]))
}

// Restrict keeps only the items whose position falls inside the byte range
// [start, end) of text, and renumbers the survivors. It exists for the
// "check selection" command: the check itself always runs on the whole
// document, because a patch is only safe when old is unique in the document,
// and only the report is narrowed afterwards.
func (r Report) Restrict(text string, start, end int) Report {
	if start <= 0 && end <= 0 {
		return r
	}
	starts, lines := lineStarts(text)

	kept := make([]Item, 0, len(r.Items))
	for _, it := range r.Items {
		if off, ok := itemOffset(it, starts, lines); ok && off >= start && off < end {
			kept = append(kept, it)
		}
	}

	id := 0
	for i := range kept {
		if !kept[i].Applicable {
			continue
		}
		id++
		kept[i].ID = fmt.Sprintf("p%d", id)
	}
	r.Items = kept
	r.Total = len(kept)
	return r
}

// lineStarts returns the byte offset of each line and the lines themselves.
func lineStarts(text string) ([]int, []string) {
	lines := strings.Split(text, "\n")
	starts := make([]int, len(lines))
	off := 0
	for i, l := range lines {
		starts[i] = off
		off += len(l) + 1
	}
	return starts, lines
}

// itemOffset converts an item's line/column hint into a byte offset.
func itemOffset(it Item, starts []int, lines []string) (int, bool) {
	idx := it.Line - 1
	if idx < 0 || idx >= len(lines) {
		return 0, false
	}
	runes := []rune(lines[idx])
	col := it.Col - 1
	if col < 0 {
		col = 0
	}
	if col > len(runes) {
		col = len(runes)
	}
	return starts[idx] + len(string(runes[:col])), true
}

// UTF16ToByte converts a UTF-16 code-unit offset to a byte offset in text.
//
// ArcMD's editor positions (and therefore Request.Document.Selection) are UTF-16
// code units — document.Len counts them and document.ByteOffset converts them.
// The SDK comment says "bytes", which is wrong; treating them as bytes makes
// every selection in a Chinese document look empty, because 3 bytes per
// character means the byte offset is far larger than the unit offset.
func UTF16ToByte(text string, units int) int {
	if units <= 0 {
		return 0
	}
	n := 0
	for i, r := range text {
		w := 1
		if r > 0xffff {
			w = 2
		}
		if n+w > units {
			return i
		}
		n += w
	}
	return len(text)
}

// ScopeLines describes a byte range as 1-based line numbers for the report
// header, so the user can see which part was checked.
func ScopeLines(text string, start, end int) (int, int) {
	first := strings.Count(text[:clampBytes(text, start)], "\n") + 1
	// end is exclusive: the last byte touched is end-1, otherwise a selection
	// that stops right before the next line would claim that line too.
	lastAt := end - 1
	if lastAt < start {
		lastAt = start
	}
	last := strings.Count(text[:clampBytes(text, lastAt)], "\n") + 1
	return first, last
}

func clampBytes(text string, i int) int {
	if i < 0 {
		return 0
	}
	if i > len(text) {
		return len(text)
	}
	return i
}

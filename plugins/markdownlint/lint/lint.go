package lint

import (
	"fmt"
	"sort"
)

// FixKind says how to apply a Fix to a line.
type FixKind int

const (
	// FixReplace replaces the whole line with Fix.Text.
	FixReplace FixKind = iota
	// FixInsertBlankBefore inserts one empty line before Fix.Line.
	FixInsertBlankBefore
	// FixDeleteLine removes Fix.Line.
	FixDeleteLine
	// FixTrailingNewline sets how the file ends: Fix.Text is the exact suffix,
	// as one newline or none.
	FixTrailingNewline
)

// Fix is a change that removes a diagnostic. ArcMD does not apply
// Response.Edits, so a fix is applied by the plugin to the whole file and
// written back through the space API.
type Fix struct {
	Line int
	Kind FixKind
	Text string
}

// Diag is one problem found in the document.
type Diag struct {
	Line    int
	Col     int
	Rule    string
	Message string
	Fix     *Fix
}

// Config is the plugin's settings, as far as the rules care.
type Config struct {
	// Disabled lists rule ids to skip, as "MD013".
	Disabled []string
	// MaxLineLength enables MD013 when > 0.
	MaxLineLength int
	// ProperNames enables MD044 for the given spellings.
	ProperNames []string
	// AllowHTML turns MD033 into a rule instead of noise.
	AllowHTML bool
	// HeadingStyle is "consistent" (default), "atx" or "setext".
	HeadingStyle string
	// TablePipeStyle is "consistent" (default), "leading_and_trailing" or
	// "no_leading_or_trailing".
	TablePipeStyle string
}

// rule is one check.
type rule struct {
	id   string
	desc string
	// offByDefault rules only run when configured to.
	offByDefault bool
	fn           func(*Doc, *Config) []Diag
}

// rules is every rule this plugin implements, in report order.
var rules = []rule{
	{"MD001", "标题层级只能逐级递增", false, ruleHeadingIncrement},
	{"MD003", "标题样式应统一", false, ruleHeadingStyle},
	{"MD004", "无序列表标记应保持一致", false, ruleListMarker},
	{"MD009", "行尾不应有多余空格", false, ruleTrailingSpaces},
	{"MD010", "正文中不应有硬制表符", false, ruleHardTabs},
	{"MD012", "不应有连续多个空行", false, ruleMultipleBlanks},
	{"MD013", "行长度超限", true, ruleLineLength},
	{"MD018", "标题的 # 后应有空格", false, ruleATXSpace},
	{"MD019", "标题的 # 后只能有一个空格", false, ruleATXMultiSpace},
	{"MD022", "标题前后应有空行", false, ruleBlanksAroundHeadings},
	{"MD023", "标题应顶格书写", false, ruleHeadingStartLeft},
	{"MD024", "同级标题不应重名", false, ruleDuplicateHeading},
	{"MD025", "只应有一个一级标题", false, ruleSingleH1},
	{"MD026", "标题末尾不应有标点", false, ruleHeadingPunctuation},
	{"MD029", "有序列表编号应连续或全为 1", false, ruleOrderedListPrefix},
	{"MD031", "代码块前后应有空行", false, ruleBlanksAroundFences},
	{"MD032", "列表前后应有空行", false, ruleBlanksAroundLists},
	{"MD033", "正文中不应有内联 HTML", true, ruleInlineHTML},
	{"MD034", "裸链接应写成 [文字](链接)", false, ruleBareURL},
	{"MD036", "不应把加粗文字当作标题", false, ruleEmphasisAsHeading},
	{"MD037", "强调符号内不应有空格", false, ruleSpaceInEmphasis},
	{"MD038", "行内代码内不应有多余空格", false, ruleSpaceInCode},
	{"MD039", "链接文字内不应有多余空格", false, ruleSpaceInLink},
	{"MD040", "围栏代码块应标注语言", false, ruleFenceLanguage},
	{"MD041", "文档第一行应是一级标题", false, ruleFirstLineHeading},
	{"MD044", "专有名词大小写应统一", true, ruleProperNames},
	{"MD046", "代码块风格应统一", false, ruleCodeBlockStyle},
	{"MD047", "文件应以单个换行结尾", false, ruleSingleTrailingNewline},
	{"MD048", "围栏标记应统一", false, ruleFenceStyle},
	{"MD055", "表格竖线样式应统一", false, ruleTablePipeStyle},
	{"MD056", "表格列数应一致", false, ruleTableColumnCount},
	{"MD058", "表格前后应有空行", false, ruleBlanksAroundTables},
}

// Rules describes every rule, for the report's legend.
func Rules() []struct{ ID, Desc string } {
	out := make([]struct{ ID, Desc string }, 0, len(rules))
	for _, r := range rules {
		out = append(out, struct{ ID, Desc string }{r.id, r.desc})
	}
	return out
}

// Implemented reports whether this plugin has a rule with that id.
func Implemented(id string) bool {
	for _, r := range rules {
		if r.id == id {
			return true
		}
	}
	return false
}

// Run checks text and returns the problems, ordered by line then rule.
func Run(text string, cfg Config) []Diag {
	doc := Parse(text)
	disabled := map[string]bool{}
	for _, id := range cfg.Disabled {
		disabled[id] = true
	}
	var out []Diag
	for _, r := range rules {
		if disabled[r.id] {
			continue
		}
		if r.offByDefault && !enabled(r.id, cfg) {
			continue
		}
		out = append(out, r.fn(doc, &cfg)...)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Line != out[j].Line {
			return out[i].Line < out[j].Line
		}
		if out[i].Rule != out[j].Rule {
			return out[i].Rule < out[j].Rule
		}
		return out[i].Col < out[j].Col
	})
	return out
}

func enabled(id string, cfg Config) bool {
	switch id {
	case "MD013":
		return cfg.MaxLineLength > 0
	case "MD044":
		return len(cfg.ProperNames) > 0
	case "MD033":
		return cfg.AllowHTML
	}
	return false
}

func diag(line, col int, id, format string, args ...any) Diag {
	if col < 1 {
		col = 1
	}
	return Diag{Line: line, Col: col, Rule: id, Message: fmt.Sprintf(format, args...)}
}

// withFix attaches a fix to a diagnostic.
func withFix(d Diag, f *Fix) Diag {
	d.Fix = f
	return d
}

// CountByRule summarises diagnostics as rule -> count.
func CountByRule(ds []Diag) map[string]int {
	m := map[string]int{}
	for _, d := range ds {
		m[d.Rule]++
	}
	return m
}

// Fixable counts the diagnostics that carry a fix.
func Fixable(ds []Diag) int {
	n := 0
	for _, d := range ds {
		if d.Fix != nil {
			n++
		}
	}
	return n
}

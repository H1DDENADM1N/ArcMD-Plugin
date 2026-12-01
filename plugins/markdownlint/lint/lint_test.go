package lint

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

func keys(ds []Diag) []string {
	out := make([]string, 0, len(ds))
	for _, d := range ds {
		out = append(out, fmt.Sprintf("%d:%s", d.Line, d.Rule))
	}
	sort.Strings(out)
	return out
}

func TestRun(t *testing.T) {
	clean := "# 标题\n\n正文。\n\n## 小节\n\n- 项目一\n- 项目二\n\n```go\nx := 1\n```\n"
	long := "# 标题\n\n这是一段足够长的中文正文内容，用来触发行宽检查。\n"

	cases := []struct {
		name string
		src  string
		cfg  Config
		want []string
	}{
		{"clean document", clean, Config{}, nil},
		{"two trailing spaces is a hard break", "# 标题\n\n正文  \n", Config{}, nil},
		{"one trailing space", "# 标题\n\n正文 \n", Config{}, []string{"3:MD009"}},
		{"three trailing spaces", "# 标题\n\n正文   \n", Config{}, []string{"3:MD009"}},
		{"consecutive blank lines", "# 标题\n\n\n正文\n", Config{}, []string{"3:MD012"}},
		{"heading skips a level", "# 标题\n\n### 三级\n", Config{}, []string{"3:MD001"}},
		{"hash without space", "#标题\n", Config{}, []string{"1:MD018"}},
		{"two spaces after hash", "#  标题\n", Config{}, []string{"1:MD019"}},
		{"heading ends with punctuation", "# 标题。\n", Config{}, []string{"1:MD026"}},
		{"duplicate heading", "# A\n\n## B\n\n## B\n", Config{}, []string{"5:MD024"}},
		{"two h1", "# A\n\n# B\n", Config{}, []string{"3:MD025"}},
		{"bare url", "# A\n\n见 https://example.com 处。\n", Config{}, []string{"3:MD034"}},
		{"url inside code span is fine", "# A\n\n`https://example.com`\n", Config{}, nil},
		{"fence without language", "# A\n\n```\nx\n```\n", Config{}, []string{"3:MD040"}},
		{"missing final newline", "# A\n\n正文", Config{}, []string{"3:MD047"}},
		{"extra final newlines", "# A\n\n正文\n\n\n", Config{}, []string{"5:MD012", "5:MD047"}},
		{"hard tab", "# A\n\n正文\t结尾\n", Config{}, []string{"3:MD010"}},
		{"spaces inside strong", "# A\n\n** 粗 **\n", Config{}, []string{"3:MD037", "3:MD037"}},
		{"spaces inside code span", "# A\n\n` 代码`\n", Config{}, []string{"3:MD038"}},
		{"balanced spaces in code span are fine", "# A\n\n` 代码 `\n", Config{}, nil},
		{"inline emphasis with spaces is left alone", "# A\n\n他说 ** 重点 ** 这里\n", Config{}, nil},
		{"spaces inside link text", "# A\n\n[ 链接 ](https://a.b)\n", Config{}, []string{"3:MD039", "3:MD039"}},
		{"list without blank above", "# A\n\n正文\n- 项\n", Config{}, []string{"4:MD032"}},
		{"list with a wrapped item", "# A\n\n- 第一项\n  续行\n- 第二项\n", Config{}, nil},
		{"paragraph right after a list", "# A\n\n- 项\n正文\n", Config{}, []string{"3:MD032"}},
		{"heading without blank above", "# A\n\n正文\n## B\n", Config{}, []string{"4:MD022"}},
		{"ordered list skips a number", "# A\n\n1. 一\n3. 三\n", Config{}, []string{"4:MD029"}},
		{"ordered list of ones is fine", "# A\n\n1. 一\n1. 二\n", Config{}, nil},
		{"first line is not a heading", "正文\n\n# 标题\n", Config{}, []string{"1:MD041"}},
		{"setext heading", "标题\n===\n\n正文\n", Config{}, nil},
		{"front matter is skipped", "---\ntitle: x\n---\n\n# A\n\n正文\n", Config{}, nil},
		{"mixed code block styles", "# A\n\n    indented\n\n```go\nfenced\n```\n", Config{}, []string{"3:MD046"}},
		{"paragraph glued under a table becomes a row", "# A\n\n| a | b |\n| --- | --- |\n| 1 | 2 |\n正文\n", Config{}, []string{"6:MD055", "6:MD055", "6:MD056"}},
		{"table without blank before", "# A\n\n正文\n| a | b |\n| --- | --- |\n", Config{}, []string{"4:MD058"}},
		{"line length off by default", long, Config{}, nil},
		{"line length on", long, Config{MaxLineLength: 20}, []string{"3:MD013"}},
		{"disabled rule", "# A\n\n正文 \n", Config{Disabled: []string{"MD009"}}, nil},
		{"inline html off by default", "# A\n\n<div>x</div>\n", Config{}, nil},
		{"inline html on", "# A\n\n<div>x</div>\n", Config{AllowHTML: true}, []string{"3:MD033"}},
		{"proper names", "# A\n\n使用 arcmd 写作。\n", Config{ProperNames: []string{"ArcMD"}}, []string{"3:MD044"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := keys(Run(tc.src, tc.cfg))
			if strings.Join(got, ",") != strings.Join(tc.want, ",") {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestParseStructure(t *testing.T) {
	src := "---\ntitle: x\n---\n\n# 标题\n\n```js\ncode\n```\n\n> 引用\n"
	d := Parse(src)
	want := []Kind{KindFrontMatter, KindFrontMatter, KindFrontMatter, KindBlank, KindHeading, KindBlank, KindFence, KindCode, KindFence, KindBlank, KindQuote}
	if len(d.Lines) != len(want) {
		t.Fatalf("got %d lines, want %d", len(d.Lines), len(want))
	}
	for i, k := range want {
		if d.Lines[i].Kind != k {
			t.Errorf("line %d: got kind %v, want %v (%q)", i+1, d.Lines[i].Kind, k, d.Lines[i].Text)
		}
	}
	if !d.Lines[6].Open || !d.Lines[7].InFence {
		t.Errorf("fence flags wrong: open=%v infence=%v", d.Lines[6].Open, d.Lines[7].InFence)
	}
}

func TestDiagnosticsAreSorted(t *testing.T) {
	ds := Run("# A\n\n正文 \n\n\n- x\n", Config{})
	for i := 1; i < len(ds); i++ {
		if ds[i-1].Line > ds[i].Line {
			t.Fatalf("diagnostics not sorted: %v", keys(ds))
		}
	}
}

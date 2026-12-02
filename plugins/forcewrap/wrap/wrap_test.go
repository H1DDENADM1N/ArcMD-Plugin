package wrap

import (
	"strings"
	"testing"

	"arcmdplugin/plugins/forcewrap/dict"
)

var testDictOnce *dict.Dict

func testDict(t *testing.T) *dict.Dict {
	t.Helper()
	if testDictOnce == nil {
		d, err := dict.LoadEmbedded()
		if err != nil {
			t.Fatalf("load embedded dict: %v", err)
		}
		d.AddWords([]string{"强制换行", "显示宽度", "按空白", "词边界", "默认", "分词", "超长", "断行", "换行", "强制", "不能", "保持原样"})
		testDictOnce = d
	}
	return testDictOnce
}

func opts(t *testing.T) Options {
	t.Helper()
	o := DefaultOptions()
	o.Dict = testDict(t)
	return o
}

// stripMarkers reverses joinWithBreaks so the pieces can be compared to the
// source content.
func stripMarkers(text, eol, mode string) string {
	text = strings.ReplaceAll(text, marker(mode)+eol, "")
	return strings.TrimSuffix(text, eol)
}

func TestTransformChinese(t *testing.T) {
	src := "强制换行插件用于在单行文本超过设定字符数后追加回车强制换行。中文按显示宽度计数，一个汉字算两列，英文字符和空格算一列，因此默认每行八十列大约相当于四十个汉字。断行时必须在词边界处进行，不能把词从中间拆开；中文使用内嵌的结巴词典做分词，英文按空白切词，超长链接或单词保持原样并给出提示。"
	o := opts(t)
	res := Transform(src, o)
	if res.BreaksInserted < 2 {
		t.Fatalf("breaks = %d, want a real reflow: %q", res.BreaksInserted, res.Text)
	}
	if len(res.Changes) == 0 || res.Changes[0].Line != 1 {
		t.Fatalf("changes = %+v", res.Changes)
	}
	lines := strings.Split(res.Text, "\n")
	for i, ln := range lines {
		if w := displayWidth(strings.TrimRight(ln, " ")); w > o.MaxChars {
			t.Errorf("line %d width = %d > %d: %q", i+1, w, o.MaxChars, ln)
		}
	}
	if got := stripMarkers(res.Text, "\n", BreakHard); got != src {
		t.Fatalf("bytes lost during reflow:\n got %q\nwant %q", got, src)
	}
	if again := Transform(res.Text, o); again.Text != res.Text {
		t.Fatalf("not idempotent:\nfirst  %q\nsecond %q", res.Text, again.Text)
	}
}

func TestTransformEnglish(t *testing.T) {
	src := "The quick brown fox jumps over the lazy dog and then runs away quickly with a very long sentence."
	o := opts(t)
	o.MaxChars = 20
	res := Transform(src, o)
	if res.BreaksInserted < 3 {
		t.Fatalf("breaks = %d, want several: %q", res.BreaksInserted, res.Text)
	}
	for _, ln := range strings.Split(res.Text, "\n") {
		if w := displayWidth(strings.TrimRight(ln, " ")); w > 20 {
			t.Errorf("line too wide (%d): %q", w, ln)
		}
	}
	if got := stripMarkers(res.Text, "\n", BreakHard); got != src {
		t.Fatalf("bytes lost: %q != %q", got, src)
	}
	// stripping the break markers must restore the exact word sequence
	if got := strings.Join(strings.Fields(stripMarkers(res.Text, "\n", BreakHard)), " "); got != src {
		t.Fatalf("words altered:\n got %q\nwant %q", got, src)
	}
}

func TestTransformStructuralLines(t *testing.T) {
	long := "这是一段足够长的正文内容用来触发强制换行行为它包含很多汉字应该被拆成多行并且保持在词边界处断行不会把任何词从中间断开。"
	src := strings.Join([]string{
		"---",
		"title: 测试文档",
		"---",
		"# 标题" + long,
		"```go",
		"var " + long,
		"```",
		"| 列 | 列 |",
		"| --- | --- |",
		"> " + long,
		"- " + long,
		"    " + long,
		"$$",
		long,
		"$$",
		long, // the one and only body line to wrap
	}, "\n")
	o := opts(t)
	res := Transform(src, o)
	if len(res.Changes) != 1 || res.Changes[0].Line != 16 {
		t.Fatalf("changes = %+v, want only line 16", res.Changes)
	}
	lines := strings.Split(res.Text, "\n")
	if lines[1] != "title: 测试文档" || lines[5] != "var "+long || lines[13] != long {
		t.Fatalf("structural lines were rewritten: %q", lines)
	}
}

func TestTransformStructuralCanBeDisabled(t *testing.T) {
	long := "这是一段足够长的正文内容用来触发强制换行行为它包含很多汉字应该被拆成多行并且保持在词边界处断行不会把任何词从中间断开。"
	o := opts(t)
	o.SkipStructural = false
	res := Transform("# "+long, o)
	if res.BreaksInserted == 0 {
		t.Fatal("heading was not wrapped with skipStructural=false")
	}
}

func TestTransformCRLF(t *testing.T) {
	long := "这是一段足够长的正文内容用来触发强制换行行为它包含很多汉字应该被拆成多行并且保持在词边界处断行不会把任何词从中间断开。"
	o := opts(t)
	src := strings.Join([]string{"短行", long}, "\r\n") + "\r\n"
	res := Transform(src, o)
	if !strings.Contains(res.Text, "  \r\n") {
		t.Fatalf("CRLF break marker missing: %q", res.Text)
	}
	if strings.Contains(strings.ReplaceAll(res.Text, "\r\n", ""), "\n") {
		t.Fatalf("bare LF appeared in CRLF document: %q", res.Text)
	}
	if !strings.HasSuffix(res.Text, "\r\n") {
		t.Fatalf("trailing CRLF lost: %q", res.Text)
	}
	if again := Transform(res.Text, o); again.Text != res.Text {
		t.Fatal("CRLF output is not idempotent")
	}
}

func TestTransformBreakModes(t *testing.T) {
	long := "这是一段足够长的正文内容用来触发强制换行行为它包含很多汉字应该被拆成多行并且保持在词边界处断行不会把任何词从中间断开。"
	for _, tc := range []struct {
		mode   string
		marker string
	}{
		{BreakHard, "  "},
		{BreakBackslash, "\\"},
		{BreakSoft, ""},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			o := opts(t)
			o.BreakMode = tc.mode
			res := Transform(long, o)
			if res.BreaksInserted == 0 {
				t.Fatal("no break")
			}
			if !strings.Contains(res.Text, tc.marker+"\n") && tc.marker != "" {
				t.Fatalf("marker %q not found: %q", tc.marker, res.Text)
			}
			if again := Transform(res.Text, o); again.Text != res.Text {
				t.Fatalf("%s output is not idempotent: %q vs %q", tc.mode, res.Text, again.Text)
			}
		})
	}
}

func TestTransformProtectedSpans(t *testing.T) {
	o := opts(t)
	o.MaxChars = 24
	src := "看这里 `code span with spaces` 和 [链接文字和很多很多的说明](https://example.com/a/very/long/path) 都不会被拆开。"
	res := Transform(src, o)
	if !strings.Contains(res.Text, "`code span with spaces`") {
		t.Fatalf("code span was split: %q", res.Text)
	}
	if !strings.Contains(res.Text, "[链接文字和很多很多的说明](https://example.com/a/very/long/path)") {
		t.Fatalf("link was split: %q", res.Text)
	}
}

func TestTransformOverlongToken(t *testing.T) {
	o := opts(t)
	o.MaxChars = 20
	token := strings.Repeat("a", 60)
	res := Transform(token, o)
	if res.OverlongTokens < 1 {
		t.Fatalf("overlong = %d, want >= 1", res.OverlongTokens)
	}
	if strings.Contains(res.Text, "\n") {
		t.Fatalf("overlong word was split: %q", res.Text)
	}
}

func TestTransformCodePoints(t *testing.T) {
	long := "这是一段足够长的正文内容用来触发强制换行行为它包含很多汉字应该被拆成多行并且保持在词边界处断行不会把任何词从中间断开。"
	o := opts(t)
	o.CountBy = CountCodePoints
	o.MaxChars = 40
	res := Transform(long, o)
	for _, ln := range strings.Split(res.Text, "\n") {
		if n := len([]rune(strings.TrimSuffix(ln, "  "))); n > 40 {
			t.Errorf("line has %d runes > 40: %q", n, ln)
		}
	}
}

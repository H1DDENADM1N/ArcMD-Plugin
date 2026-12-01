package dict

import (
	"strings"
	"testing"
	"testing/fstest"
)

const sampleBody = `# 注释
[terms]
ArcMD	arcmd,ARCMD	产品名
WebAssembly	webassembly|Webassembly
[allow]
cgo
  wasm  
[deny]
说白了
[fix]
再接再励	再接再厉
按耐不住	按捺不住
`

func TestParseSections(t *testing.T) {
	s, err := Parse("list.txt", strings.NewReader(sampleBody))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for wrong, canon := range map[string]string{
		"arcmd":       "ArcMD",
		"webassembly": "WebAssembly",
	} {
		if got := s.Terms[wrong]; got != canon {
			t.Fatalf("%s -> %q, want %q", wrong, got, canon)
		}
	}
	if len(s.Allow) != 2 || s.Allow[0] != "cgo" || s.Allow[1] != "wasm" {
		t.Fatalf("allow = %v", s.Allow)
	}
	if len(s.Deny) != 1 || s.Deny[0] != "说白了" {
		t.Fatalf("deny = %v", s.Deny)
	}
	if s.Glossary["再接再励"] != "再接再厉" || s.Glossary["按耐不住"] != "按捺不住" {
		t.Fatalf("glossary = %v", s.Glossary)
	}
	if len(s.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", s.Warnings)
	}
}

const sampleDoc = "# 我的词表\n\n说明文字。\n\n```spellcheck\n[terms]\nArcMD\tarcmd\n[allow]\ncgo\n```\n\n后面还有正文。\n"

func TestParseMarkdownExtractsBlock(t *testing.T) {
	s, err := Parse("拼写检查词表.md", strings.NewReader(sampleDoc))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Terms["arcmd"] != "ArcMD" {
		t.Fatalf("terms = %v", s.Terms)
	}
	if len(s.Allow) != 1 || s.Allow[0] != "cgo" {
		t.Fatalf("allow = %v", s.Allow)
	}
}

func TestParseMarkdownErrorLinePointsAtDocument(t *testing.T) {
	// The bad row is the 7th line of the document.
	doc := "# 词表\n\n```spellcheck\n[terms]\nArcMD\tarcmd\n[fix]\n的\t的\n```\n"
	_, err := Parse("list.md", strings.NewReader(doc))
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "list.md:7") {
		t.Fatalf("error should point at document line 7, got %q", err.Error())
	}
}

func TestParseMarkdownNeedsBlock(t *testing.T) {
	if _, err := Parse("list.md", strings.NewReader("# 只有正文\n")); err == nil ||
		!strings.Contains(err.Error(), "没有找到") {
		t.Fatalf("missing block must be reported, got %v", err)
	}
	if _, err := Parse("list.md", strings.NewReader("```spellcheck\n[allow]\ncgo\n")); err == nil ||
		!strings.Contains(err.Error(), "没有闭合") {
		t.Fatalf("unclosed block must be reported, got %v", err)
	}
}

func TestParseErrorCases(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"before section", "cgo\n", "必须写在"},
		{"unknown section", "[忽略]\n", "未知段名"},
		{"missing bracket", "[allow\n", "右方括号"},
		{"terms one column", "[terms]\nArcMD\n", "需要两列"},
		{"terms empty canon", "[terms]\n\tarcmd\n", "规范写法为空"},
		{"terms no variant", "[terms]\nArcMD\t,|\n", "没有变体"},
		{"terms conflict", "[terms]\nArcMD\tarcmd\nArcMD2\tarcmd\n", "已指向"},
		{"fix one column", "[fix]\n再接再励\n", "[fix] 需要两列"},
		{"fix same", "[fix]\n的\t的\n", "两列相同"},
		{"fix conflict", "[fix]\n的\t得\n的\t地\n", "已修正为"},
		{"allow deny clash", "[allow]\ncgo\n[deny]\ncgo\n", "同时出现"},
		{"tab in allow", "[allow]\nc\tgo\n", "只接受单个词"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := Parse("list.txt", strings.NewReader(c.src))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("want error containing %q, got %v", c.want, err)
			}
		})
	}
}

func TestParseSameAsCanonicalIsWarning(t *testing.T) {
	s, err := Parse("list.txt", strings.NewReader("[terms]\nYAML\tyaml,YAML\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Terms["yaml"] != "YAML" {
		t.Fatalf("yaml -> %q", s.Terms["yaml"])
	}
	if len(s.Warnings) != 1 || !strings.Contains(s.Warnings[0], "相同") {
		t.Fatalf("expected one no-op warning, got %v", s.Warnings)
	}
}

func TestMergeSpaceOverridesDefault(t *testing.T) {
	base, err := Default()
	if err != nil {
		t.Fatalf("defaults must parse: %v", err)
	}
	space, err := Parse("list.txt", strings.NewReader("[terms]\nArcMD\tarkmd\n"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	base.Merge(space)
	if base.Terms["arkmd"] != "ArcMD" {
		t.Fatalf("space term missing: %v", base.Terms["arkmd"])
	}
	if base.Terms["arcmd"] != "ArcMD" {
		t.Fatal("defaults must survive a space merge")
	}
	if base.Glossary["再接再励"] != "再接再厉" {
		t.Fatal("default fixes must survive")
	}
}

func TestLoad(t *testing.T) {
	fsys := fstest.MapFS{
		DefaultDoc: &fstest.MapFile{Data: []byte(sampleDoc)},
	}
	s, err := Load(fsys, DefaultDoc)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Terms["arcmd"] != "ArcMD" {
		t.Fatalf("terms = %v", s.Terms)
	}

	if _, err := Load(fsys, "nothere.md"); err == nil {
		t.Fatal("a missing document must return the fs error for the caller to interpret")
	}
}

func TestDefaultSetIsUsable(t *testing.T) {
	s, err := Default()
	if err != nil {
		t.Fatalf("defaults must parse: %v", err)
	}
	terms, glossary, allow, deny := s.Counts()
	if terms == 0 || glossary == 0 || allow == 0 {
		t.Fatalf("defaults look empty: terms=%d glossary=%d allow=%d deny=%d", terms, glossary, allow, deny)
	}
	if deny != 0 {
		t.Fatalf("default deny should stay empty, got %v", s.Deny)
	}
	if s.Terms["arcmd"] != "ArcMD" || s.Glossary["再接再励"] != "再接再厉" {
		t.Fatalf("unexpected defaults: %v / %v", s.Terms["arcmd"], s.Glossary["再接再励"])
	}
	if !strings.Contains(DefaultText(), "[terms]") {
		t.Fatal("DefaultText must expose the embedded list")
	}
}

package words

import (
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

const spaceDoc = "# 我的词表\n\n正文插件不看。\n\n```force-wrap\n[words]\n# 注释\n强制换行\n断行\n显示宽度\n```\n"

func TestParseDocument(t *testing.T) {
	set, err := Parse("词表.md", strings.NewReader(spaceDoc))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	want := []string{"强制换行", "断行", "显示宽度"}
	if strings.Join(set.Words, "/") != strings.Join(want, "/") {
		t.Fatalf("words = %v, want %v", set.Words, want)
	}
}

func TestParseBareBodyAndComments(t *testing.T) {
	set, err := Parse("list.txt", strings.NewReader("[words]\n// 注释\n换行\n\n按空白\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if strings.Join(set.Words, "/") != "按空白/换行" {
		t.Fatalf("words = %v", set.Words)
	}
}

func TestParseErrorsPointAtDocumentLines(t *testing.T) {
	src := "# 笔记\n\n```force-wrap\n[words]\n强制换行\n单\n词 有空格\n[other]\nx\n```\n"
	_, err := Parse("词表.md", strings.NewReader(src))
	if err == nil {
		t.Fatal("bad list accepted")
	}
	msg := err.Error()
	for _, want := range []string{"词表.md:6", "至少要有两个字", "词表.md:7", "不能有空格", "词表.md:8", "未知段名"} {
		if !strings.Contains(msg, want) {
			t.Errorf("error %q missing %q", msg, want)
		}
	}
}

func TestParseMissingOrUnclosedBlock(t *testing.T) {
	if _, err := Parse("a.md", strings.NewReader("没有代码块")); err == nil || !strings.Contains(err.Error(), "没有找到") {
		t.Fatalf("err = %v", err)
	}
	if _, err := Parse("a.md", strings.NewReader("```force-wrap\n[words]\n换行\n")); err == nil || !strings.Contains(err.Error(), "没有闭合") {
		t.Fatalf("err = %v", err)
	}
}

func TestParseDuplicateWarns(t *testing.T) {
	set, err := Parse("list.txt", strings.NewReader("[words]\n换行\n换行\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(set.Words) != 1 || len(set.Warnings) != 1 || !strings.Contains(set.Warnings[0], "重复") {
		t.Fatalf("words=%v warnings=%v", set.Words, set.Warnings)
	}
}

func TestShippedTemplateParses(t *testing.T) {
	f, err := os.Open("../../../templates/强制换行词表.md")
	if err != nil {
		t.Fatalf("open template: %v", err)
	}
	defer f.Close()
	set, err := Parse("强制换行词表.md", f)
	if err != nil {
		t.Fatalf("template must parse: %v", err)
	}
	if len(set.Words) < 10 {
		t.Fatalf("template has only %d words", len(set.Words))
	}
	for _, want := range []string{"强制换行", "断行", "显示宽度", "按空白"} {
		found := false
		for _, w := range set.Words {
			if w == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("template missing %q", want)
		}
	}
}

func TestLoadFromFS(t *testing.T) {
	fsys := fstest.MapFS{DefaultDoc: &fstest.MapFile{Data: []byte(spaceDoc)}}
	set, err := Load(fsys, DefaultDoc)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(set.Words) != 3 {
		t.Fatalf("words = %v", set.Words)
	}
	if _, err := Load(fsys, "不存在.md"); err == nil {
		t.Fatal("missing doc should return fs.ErrNotExist")
	}
}

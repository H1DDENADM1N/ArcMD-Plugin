package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"arcmdplugin/plugins/spellcheck/checker"
	"arcmdplugin/plugins/spellcheck/config"
	"arcmdplugin/plugins/spellcheck/dict"
	"arcmdplugin/plugins/spellcheck/encheck"
	endata "arcmdplugin/plugins/spellcheck/encheck/data"
)

// The fixtures live in testdata/spellcheck and are the same files a person can
// open in ArcMD to see what the plugin does, so these tests double as examples.
func fixture(t *testing.T, name string) string {
	t.Helper()
	path := filepath.Join("..", "..", "testdata", "spellcheck", name)
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("fixture %s: %v", name, err)
	}
	return string(b)
}

type wantPatch struct {
	ID   string `json:"id"`
	Rule string `json:"rule"`
	Line int    `json:"line"`
	Col  int    `json:"col"`
	Old  string `json:"old"`
	New  string `json:"new"`
}

func checkText(t *testing.T, text, path string, opt checker.Options) checker.Report {
	t.Helper()
	return checker.Check(text, path, "sp_test", opt)
}

// issues.md 走过五类规则 + 掩膜 + 无法唯一定位的那条路径。
func TestFixtureIssues(t *testing.T) {
	opt, _, err := config.Load(checker.DefaultOptions(), nil, "")
	if err != nil {
		t.Fatalf("defaults: %v", err)
	}
	rep := checkText(t, fixture(t, "issues.md"), "testdata/spellcheck/issues.md", opt)

	var want []wantPatch
	if err := json.Unmarshal([]byte(fixture(t, "issues.expected.json")), &want); err != nil {
		t.Fatalf("expected json: %v", err)
	}

	got := rep.Patches()
	if len(got) != len(want) {
		for _, it := range rep.Items {
			t.Logf("item %s %s line=%d old=%q reason=%q", it.ID, it.Rule, it.Line, it.Old, it.Reason)
		}
		t.Fatalf("patches = %d, want %d", len(got), len(want))
	}
	for i, w := range want {
		g := got[i]
		if g.ID != w.ID || string(g.Rule) != w.Rule || g.Line != w.Line || g.Col != w.Col ||
			g.Old != w.Old || g.New != w.New {
			t.Fatalf("patch %d = {%s %s line=%d col=%d %q→%q}, want {%s %s line=%d col=%d %q→%q}",
				i, g.ID, g.Rule, g.Line, g.Col, g.Old, g.New,
				w.ID, w.Rule, w.Line, w.Col, w.Old, w.New)
		}
	}

	// 两行重复的 pdf 无法唯一定位，只能进报告表。
	if rep.Total != 9 {
		t.Fatalf("total = %d, want 9 (7 patches + 2 ambiguous)", rep.Total)
	}
	if got := len(rep.Items) - len(want); got != 2 {
		t.Fatalf("expected 2 report-only rows, got %d", got)
	}
}

// clean.md 必须零命中：它是误报回归用的。
func TestFixtureClean(t *testing.T) {
	opt, _, err := config.Load(checker.DefaultOptions(), nil, "")
	if err != nil {
		t.Fatalf("defaults: %v", err)
	}
	rep := checkText(t, fixture(t, "clean.md"), "testdata/spellcheck/clean.md", opt)
	if len(rep.Items) != 0 {
		for _, it := range rep.Items {
			t.Logf("unexpected %s at line %d: %q", it.Rule, it.Line, it.Old)
		}
		t.Fatalf("clean document produced %d findings", len(rep.Items))
	}
}

// spelling.md 走真词典：两个错拼被认出，驼峰/缩写/连字符/首字母大写都被跳过。
func TestFixtureSpelling(t *testing.T) {
	opt, _, err := config.Load(checker.DefaultOptions(), nil, "")
	if err != nil {
		t.Fatalf("defaults: %v", err)
	}
	opt.Words = encheck.New(endata.Aff, endata.Dic)

	rep := checkText(t, fixture(t, "spelling.md"), "testdata/spellcheck/spelling.md", opt)

	var spells []checker.Item
	for _, it := range rep.Items {
		if it.Rule == checker.RuleSpell {
			spells = append(spells, it)
		}
	}
	if len(spells) != 2 {
		for _, it := range rep.Items {
			t.Logf("item %s line=%d %q", it.Rule, it.Line, it.Old)
		}
		t.Fatalf("spell rows = %d, want 2 (teh, recieve)", len(spells))
	}
	if spells[0].Old != "teh" || spells[1].Old != "recieve" {
		t.Fatalf("unexpected spell rows: %q, %q", spells[0].Old, spells[1].Old)
	}
	if len(rep.Patches()) != 0 {
		t.Fatalf("spell findings must never become patches")
	}
}

// wordlist.md 是空间词表：四段一起生效。
func TestFixtureWordList(t *testing.T) {
	fsys := fstest.MapFS{
		dict.DefaultDoc: &fstest.MapFile{Data: []byte(fixture(t, "wordlist.md"))},
	}
	opt, warnings, err := config.Load(checker.DefaultOptions(), fsys, "")
	if err != nil {
		t.Fatalf("space list: %v", err)
	}
	if len(warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", warnings)
	}

	text := "用 arcmd 打开，mytool 上线，说白了不行，按装完成。\n"
	rep := checkText(t, text, "笔记/词表.md", opt)

	byRule := map[checker.Rule]string{}
	for _, p := range rep.Patches() {
		byRule[p.Rule] = p.Old + "→" + p.New
	}
	if got := byRule[checker.RuleTermCase]; got != "mytool→MyTool" {
		t.Fatalf("space term did not apply: %v", byRule)
	}
	if got := byRule[checker.RuleGlossary]; got != "按装→安装" {
		t.Fatalf("space fix did not apply: %v", byRule)
	}

	var banned, allowed bool
	for _, it := range rep.Items {
		if it.Rule == checker.RuleTermCase && it.Old == "arcmd" {
			allowed = false
		}
		if it.Rule == checker.RuleBanned && it.Old == "说白了" {
			banned = true
		}
	}
	if !banned {
		t.Fatal("space deny list did not produce a banned row")
	}
	if allowed {
		t.Fatal("space allow list did not suppress arcmd")
	}
}

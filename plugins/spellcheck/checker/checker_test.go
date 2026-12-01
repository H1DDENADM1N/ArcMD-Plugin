package checker

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

// These cases are docs/spellcheck-spec.md §5. Keep the numbering.
const testPath = "笔记/Go 并发.md"

func testOptions() Options {
	o := DefaultOptions()
	o.Now = func() time.Time { return time.Date(2026, 12, 2, 5, 40, 0, 0, time.UTC) }
	return o
}

func check(text string) Report { return Check(text, testPath, "sp_8f2c1a", testOptions()) }

type want struct {
	id   string
	rule Rule
	line int
	col  int
	old  string
	new  string
}

func got(rep Report) []want {
	out := []want{}
	for _, p := range rep.Patches() {
		out = append(out, want{p.ID, p.Rule, p.Line, p.Col, p.Old, p.New})
	}
	return out
}

func assertPatches(t *testing.T, rep Report, exp []want) {
	t.Helper()
	g := got(rep)
	if len(g) == 0 && len(exp) == 0 {
		return
	}
	if !reflect.DeepEqual(g, exp) {
		t.Fatalf("patches mismatch\n got: %#v\nwant: %#v", g, exp)
	}
}

// C1 正文里的术语小写。
func TestC1TermCaseInProse(t *testing.T) {
	rep := check("用 arcmd 打开，再用 webassembly 编译。")
	assertPatches(t, rep, []want{
		{"p1", RuleTermCase, 1, 3, "arcmd", "ArcMD"},
		{"p2", RuleTermCase, 1, 15, "webassembly", "WebAssembly"},
	})
}

// C2 行内码与围栏块里的同样文本不参与。
func TestC2MaskedCode(t *testing.T) {
	rep := check("用 `arcmd` 打开。\n\n```bash\nwebassembly\n```\n")
	assertPatches(t, rep, nil)
	if len(rep.Items) != 0 {
		t.Fatalf("expected no rows, got %d", len(rep.Items))
	}
}

// C3 路径、扩展名、包名不触发术语规则（回归红线）。
func TestC3PathsAndExtensions(t *testing.T) {
	rep := check("配置在 prefs.json，源码在 egoist/mygo，CI 在 .github/workflows/build.yml。")
	assertPatches(t, rep, nil)
	if len(rep.Items) != 0 {
		t.Fatalf("expected no rows, got %d: %#v", len(rep.Items), rep.Items)
	}
}

// C4 同一词隔句出现两次：扩张到唯一，两条 old 不同。
func TestC4WidenToUnique(t *testing.T) {
	rep := check("arcmd 启动快。arcmd 也很稳。")
	assertPatches(t, rep, []want{
		{"p1", RuleTermCase, 1, 1, "arcmd 启", "ArcMD 启"},
		{"p2", RuleTermCase, 1, 11, "arcmd 也", "ArcMD 也"},
	})
}

// C5 整行完全重复：行内扩张到行界仍不唯一，不进 patches。
func TestC5WholeLineDuplicate(t *testing.T) {
	rep := check("arcmd\narcmd\n")
	assertPatches(t, rep, nil)
	if len(rep.Items) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rep.Items))
	}
	for _, it := range rep.Items {
		if it.Unique || it.Applicable {
			t.Fatalf("item must be neither unique nor applicable: %#v", it)
		}
		if !strings.Contains(it.Reason, "需确认") {
			t.Fatalf("reason should say 需确认, got %q", it.Reason)
		}
	}
}

// C6 重字命中，合法叠词不报。
func TestC6DupChar(t *testing.T) {
	rep := check("我们的的确确认真，常常检查，渐渐变好。")
	assertPatches(t, rep, []want{
		{"p1", RuleDupChar, 1, 3, "的的", "的"},
	})
	if len(rep.Items) != 1 {
		t.Fatalf("合法叠词不应报出，rows=%d %#v", len(rep.Items), rep.Items)
	}
}

// C7 重词命中（大小写不敏感），had had 不报。
func TestC7DupWord(t *testing.T) {
	rep := check("The the end. He had had enough.")
	assertPatches(t, rep, []want{
		{"p1", RuleDupWord, 1, 1, "The the", "The"},
	})
}

// C8 全角字母数字与全角空格，且两处不得合并。
func TestC8Fullwidth(t *testing.T) {
	rep := check("ＡＢＣ１２３ 与\u3000空格")
	assertPatches(t, rep, []want{
		{"p1", RuleFullwidth, 1, 1, "ＡＢＣ１２３", "ABC123"},
		{"p2", RuleFullwidth, 1, 9, "\u3000", " "},
	})
}

// C9 围栏块内的全角不动。
func TestC9FullwidthInFence(t *testing.T) {
	rep := check("```text\nＡＢＣ\n```\n")
	assertPatches(t, rep, nil)
}

// C10 唯一化超过 200 runes：放弃，只进报告。
func TestC10WidenGivesUp(t *testing.T) {
	rep := check(strings.Repeat("arcmd 测试。", 40))
	assertPatches(t, rep, nil)
	if len(rep.Items) != 40 {
		t.Fatalf("expected 40 rows, got %d", len(rep.Items))
	}
	for _, it := range rep.Items {
		if it.Applicable {
			t.Fatalf("no item may be applicable: %#v", it)
		}
	}
}

// C11 行号漂移：按 old 匹配仍然成功。
func TestC11LineDrift(t *testing.T) {
	rep := check("用 arcmd 打开。")
	blk := rep.Block()
	if len(blk.Patches) != 1 || blk.Patches[0].Line != 1 {
		t.Fatalf("fixture should produce one patch on line 1: %#v", blk.Patches)
	}
	drifted := "\n\n用 arcmd 打开。"
	out, res := Apply(drifted, blk)
	if len(res) != 1 || !res[0].OK {
		t.Fatalf("apply should succeed despite drift: %#v", res)
	}
	if out != "\n\n用 ArcMD 打开。" {
		t.Fatalf("unexpected result %q", out)
	}
}

// C12 陈旧报告：sha256 不符只提示，old 找不到才跳过。
func TestC12StaleBlock(t *testing.T) {
	rep := check("用 arcmd 打开。")
	blk := rep.Block()
	later := "用 arcmd 打开。\n又加了一行。"
	if !blk.Stale(later) {
		t.Fatal("expected the block to be stale")
	}
	if _, res := Apply(later, blk); !res[0].OK {
		t.Fatalf("stale block should still apply: %#v", res)
	}
	gone := "用别的文字。"
	out, res := Apply(gone, blk)
	if res[0].OK || res[0].Reason != "not-found" {
		t.Fatalf("missing old must be skipped: %#v", res)
	}
	if out != gone {
		t.Fatalf("text must be untouched, got %q", out)
	}
}

// C13 相邻同规则候选合并成一条，不产生两条重叠补丁。
func TestC13MergeAdjacent(t *testing.T) {
	rep := check("yaml yaml 很常见。")
	assertPatches(t, rep, []want{
		{"p1", RuleTermCase, 1, 1, "yaml yaml", "YAML YAML"},
	})
	if len(rep.Items) != 1 {
		t.Fatalf("expected exactly one row, got %d %#v", len(rep.Items), rep.Items)
	}
}

// C14 文档干净：不出补丁块。
func TestC14CleanDocument(t *testing.T) {
	rep := check("今天写完了，没有问题。")
	assertPatches(t, rep, nil)
	md := rep.Markdown()
	if !strings.Contains(md, NoIssues) {
		t.Fatalf("expected the no-issues line, got:\n%s", md)
	}
	if strings.Contains(md, BlockHeading) {
		t.Fatalf("clean document must not carry a patch block:\n%s", md)
	}
}

// C15 未保存 / 无空间：有报告，无补丁块。
func TestC15NoSpace(t *testing.T) {
	rep := Check("用 arcmd 打开。", "", "", testOptions())
	assertPatches(t, rep, nil)
	if len(rep.Items) != 1 {
		t.Fatalf("report should still list the row, got %d", len(rep.Items))
	}
	if strings.Contains(rep.Markdown(), BlockHeading) {
		t.Fatalf("no-space document must not carry a patch block:\n%s", rep.Markdown())
	}
}

// C16 命中超过 200：截断，total 为真实总数。
func TestC16Truncated(t *testing.T) {
	var b strings.Builder
	for i := 1; i <= 250; i++ {
		fmt.Fprintf(&b, "第%d行 arcmd 测试\n", i)
	}
	rep := check(b.String())
	if !rep.Truncated {
		t.Fatal("expected truncated")
	}
	if rep.Total != 250 {
		t.Fatalf("total should be 250, got %d", rep.Total)
	}
	if n := len(rep.Patches()); n != 200 {
		t.Fatalf("expected 200 patches, got %d", n)
	}
	if blk := rep.Block(); !blk.Truncated || len(blk.Patches) != 200 {
		t.Fatalf("block should carry truncation: %+v", blk.Truncated)
	}
}

// C17 幂等：应用后命中减少且不新增；同一份报告再应用全部 not-found。
func TestC17Idempotent(t *testing.T) {
	text := "用 arcmd 打开，再用 webassembly 编译。\n"
	first := check(text)
	blk := first.Block()
	if len(blk.Patches) != 2 {
		t.Fatalf("fixture should produce 2 patches: %#v", blk.Patches)
	}

	fixed, res := Apply(text, blk)
	for _, r := range res {
		if !r.OK {
			t.Fatalf("apply failed: %#v", res)
		}
	}
	second := check(fixed)
	if len(second.Items) != 0 {
		t.Fatalf("fix introduced new findings: %#v", second.Items)
	}

	if _, again := Apply(fixed, blk); len(again) != 2 {
		t.Fatalf("expected two results, got %#v", again)
	} else {
		for _, r := range again {
			if r.OK || r.Reason != "not-found" {
				t.Fatalf("second apply must be a no-op: %#v", again)
			}
		}
	}
}

// C18 用户混淆词表：命中即建议，置信为 likely。
func TestC18Glossary(t *testing.T) {
	o := testOptions()
	o.Glossary = map[string]string{"再接再励": "再接再厉"}
	rep := Check("他再接再励，终于成功。", testPath, "sp_8f2c1a", o)
	assertPatches(t, rep, []want{
		{"p1", RuleGlossary, 1, 2, "再接再励", "再接再厉"},
	})
	if p := rep.Patches()[0]; p.Confidence != Likely {
		t.Fatalf("glossary findings must be likely, got %q", p.Confidence)
	}
}

// The block must stay machine-readable and self-describing.
func TestBlockShape(t *testing.T) {
	rep := check("用 arcmd 打开。")
	raw := rep.Block().JSON()

	var back PatchBlock
	if err := json.Unmarshal([]byte(raw), &back); err != nil {
		t.Fatalf("block is not valid JSON: %v", err)
	}
	if back.Format != BlockFormat || back.Version != BlockVersion {
		t.Fatalf("bad identity: %+v", back)
	}
	if back.Path != testPath || back.Space != "sp_8f2c1a" {
		t.Fatalf("bad target: %+v", back)
	}
	if back.SHA256 != Sum("用 arcmd 打开。") {
		t.Fatalf("sha256 should cover the checked text")
	}
	if len(back.Patches) != 1 || back.Patches[0].Old != "arcmd" {
		t.Fatalf("unexpected patches: %+v", back.Patches)
	}
	if !strings.Contains(rep.Markdown(), BlockHeading) {
		t.Fatalf("markdown must carry the block heading")
	}
	// ids in the table must match the block one-to-one.
	for _, p := range back.Patches {
		if !strings.Contains(rep.Markdown(), "| "+p.ID+" |") {
			t.Fatalf("table row for %s missing", p.ID)
		}
	}
}

// C19 words.txt [allow]：命中的词不再报，大小写无关。
func TestC19AllowSuppresses(t *testing.T) {
	o := testOptions()
	o.Allow = []string{"ARCMD"}
	rep := Check("用 arcmd 打开，arcmd 也行。", testPath, "sp_8f2c1a", o)
	assertPatches(t, rep, nil)
	if len(rep.Items) != 0 {
		t.Fatalf("allow must silence every rule, got %#v", rep.Items)
	}
}

// C20 words.txt [deny]：报出来但不改，因为没有可替换的东西。
func TestC20DenyReportsWithoutPatch(t *testing.T) {
	o := testOptions()
	o.Deny = []string{"的地得"}
	rep := Check("这是的地得的用法。", testPath, "sp_8f2c1a", o)
	assertPatches(t, rep, nil)
	if len(rep.Items) != 1 {
		t.Fatalf("expected one row, got %#v", rep.Items)
	}
	it := rep.Items[0]
	if it.Rule != RuleBanned || it.New != "" || it.Applicable {
		t.Fatalf("banned item shape wrong: %#v", it)
	}
	if !strings.Contains(it.Reason, "禁用词") {
		t.Fatalf("reason should explain, got %q", it.Reason)
	}
	if !strings.Contains(rep.Markdown(), "| — |") {
		t.Fatalf("suggestion column should show a dash:\n%s", rep.Markdown())
	}
}

// allow 优先于 deny：同一个词两边都写了，以 allow 为准。
func TestAllowBeatsDeny(t *testing.T) {
	o := testOptions()
	o.Allow = []string{"的地得"}
	o.Deny = []string{"的地得"}
	rep := Check("这是的地得的用法。", testPath, "sp_8f2c1a", o)
	if len(rep.Items) != 0 {
		t.Fatalf("allow must win, got %#v", rep.Items)
	}
}

// 选区模式：只保留范围内的条目，且重新编号。
func TestRestrictToSelection(t *testing.T) {
	text := "第一行 arcmd 没问题。\n第二行 arcmd 也没问题。\n第三行 arcmd 同样。\n"
	rep := check(text)
	if len(rep.Patches()) != 3 {
		t.Fatalf("fixture should produce 3 patches: %#v", rep.Items)
	}
	// Select only the second line.
	start := strings.Index(text, "第二行")
	end := strings.Index(text, "第三行")
	sel := rep.Restrict(text, start, end)

	if len(sel.Items) != 1 {
		t.Fatalf("expected 1 item in the selection, got %#v", sel.Items)
	}
	if sel.Items[0].Line != 2 || sel.Items[0].ID != "p1" {
		t.Fatalf("item must be renumbered and on line 2: %#v", sel.Items[0])
	}
	if sel.Total != 1 {
		t.Fatalf("total should follow the selection, got %d", sel.Total)
	}
	if !strings.Contains(sel.Markdown(), "| p1 |") {
		t.Fatalf("markdown should render the survivor:\n%s", sel.Markdown())
	}
}

// 空选区等于不限制。
func TestRestrictNoop(t *testing.T) {
	rep := check("用 arcmd 打开。")
	if got := rep.Restrict("用 arcmd 打开。", 0, 0); len(got.Items) != len(rep.Items) {
		t.Fatalf("empty range must not filter, got %#v", got.Items)
	}
}

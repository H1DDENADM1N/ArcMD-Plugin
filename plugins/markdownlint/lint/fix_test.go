package lint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixAll(t *testing.T, text string) (string, int) {
	t.Helper()
	total := 0
	for pass := 0; pass < 5; pass++ {
		next, n := Apply(text, Run(text, Config{}))
		if n == 0 || next == text {
			break
		}
		total += n
		text = next
	}
	return text, total
}

// TestApplyFixesFixture repairs the shipped fixture and checks both what
// changed and what could not be changed automatically.
func TestApplyFixesFixture(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "lint-sample.md"))
	if err != nil {
		t.Fatal(err)
	}
	fixed, applied := fixAll(t, string(src))
	if applied == 0 {
		t.Fatal("no fixes were applied")
	}

	// Whitespace and marker problems are gone...
	for _, bad := range []string{
		"** 加粗前后有空格 **",
		"` 行内代码有空格`",
		"[ 链接文字有空格 ]",
		"https://example.com 直接",
		"1. 第一步\n3. 第三步",
		"* 星号列表\n- 减号列表",
	} {
		if strings.Contains(fixed, bad) {
			t.Errorf("fix left %q in place", bad)
		}
	}
	// ...and what is left is genuinely unfixable by machine.
	left := Run(fixed, Config{})
	for _, d := range left {
		if d.Fix != nil {
			t.Errorf("still fixable after 5 passes: line %d %s", d.Line, d.Rule)
		}
	}
	// Applying again changes nothing.
	again, n := Apply(fixed, left)
	if n != 0 || again != fixed {
		t.Errorf("fixes are not idempotent: applied %d", n)
	}
	if len(left) == 0 {
		t.Log("fixture fully repaired")
	}
}

func TestApplyInsertsBlankLines(t *testing.T) {
	src := "# A\n正文\n"
	out, n := fixAll(t, src)
	if n == 0 {
		t.Fatal("expected a fix for the missing blank line")
	}
	if out != "# A\n\n正文\n" {
		t.Fatalf("got %q, want %q", out, "# A\n\n正文\n")
	}
}

func TestApplyDeletesExtraBlanks(t *testing.T) {
	out, _ := fixAll(t, "# A\n\n\n\n正文\n")
	if out != "# A\n\n正文\n" {
		t.Fatalf("got %q", out)
	}
}

func TestApplyTrailingNewline(t *testing.T) {
	out, _ := fixAll(t, "# A\n\n正文")
	if out != "# A\n\n正文\n" {
		t.Fatalf("got %q", out)
	}
	out, _ = fixAll(t, "# A\n\n正文\n\n\n")
	if out != "# A\n\n正文\n" {
		t.Fatalf("got %q", out)
	}
}

func TestApplyTableRowGluedToParagraph(t *testing.T) {
	// A paragraph glued under a table becomes a one-cell row; the fix cannot
	// invent a blank line, so this must stay unfixed rather than be mangled.
	src := "# A\n\n| a | b |\n| --- | --- |\n| 1 | 2 |\n正文\n"
	out, _ := fixAll(t, src)
	if !strings.Contains(out, "正文") {
		t.Fatalf("text was lost: %q", out)
	}
}

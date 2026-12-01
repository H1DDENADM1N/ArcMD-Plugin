package checker

import (
	"strings"
	"testing"
)

// 宿主的选区是 UTF-16 码元：中文 1 个码元 3 个字节，emoji 2 个码元 4 个字节。
func TestUTF16ToByte(t *testing.T) {
	text := "中文abc😀尾"
	cases := map[int]int{
		0: 0,  // 开头
		1: 3,  // "中" 之后 = 3 字节
		2: 6,  // "中文"
		5: 9,  // "中文abc"
		7: 13, // 再加上 emoji 的 4 字节
	}
	for units, want := range cases {
		if got := UTF16ToByte(text, units); got != want {
			t.Fatalf("UTF16ToByte(%d) = %d, want %d", units, got, want)
		}
	}
	if got := UTF16ToByte(text, 999); got != len(text) {
		t.Fatalf("overflow must clamp, got %d want %d", got, len(text))
	}
	if got := UTF16ToByte(text, -5); got != 0 {
		t.Fatalf("negative must clamp to 0, got %d", got)
	}
}

func TestScopeLines(t *testing.T) {
	text := "第一行 arcmd\n第二行 arcmd\n第三行 arcmd\n"
	start := strings.Index(text, "第二行")
	end := strings.Index(text, "第三行")
	first, last := ScopeLines(text, start, end)
	if first != 2 || last != 2 {
		t.Fatalf("scope = %d-%d, want 2-2", first, last)
	}
}

// 回放真实场景：中文文档里选中第二行，宿主给的是 UTF-16 码元。
func TestRestrictWithHostUnits(t *testing.T) {
	text := "第一行 arcmd 没问题。\n第二行 arcmd 也没问题。\n第三行 arcmd 同样。\n"
	rep := check(text)
	if len(rep.Patches()) != 3 {
		t.Fatalf("fixture should give 3 patches: %#v", rep.Items)
	}

	unitStart := utf16Len(text[:strings.Index(text, "第二行")])
	unitEnd := utf16Len(text[:strings.Index(text, "第三行")])

	got := rep.Restrict(text, UTF16ToByte(text, unitStart), UTF16ToByte(text, unitEnd))
	if len(got.Items) != 1 || got.Items[0].Line != 2 {
		t.Fatalf("selection filter picked the wrong rows: %#v", got.Items)
	}
	if got.Items[0].ID != "p1" {
		t.Fatalf("survivor should be renumbered, got %q", got.Items[0].ID)
	}
}

func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		if r > 0xffff {
			n += 2
			continue
		}
		n++
	}
	return n
}

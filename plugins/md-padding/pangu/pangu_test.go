package pangu

import "testing"

func TestPad(t *testing.T) {
	cases := []struct {
		name      string
		in        string
		ignore    []string
		want      string
		wantAdded int
	}{
		{"cjk and latin", "使用Go语言", nil, "使用 Go 语言", 2},
		{"cjk and digits", "第3章", nil, "第 3 章", 2},
		{"already spaced", "使用 Go 语言", nil, "使用 Go 语言", 0},
		{"no cjk", "hello world", nil, "hello world", 0},
		{"mixed run", "ABC中文123", nil, "ABC 中文 123", 2},
		{"inline code untouched", "运行`go build`命令", nil, "运行`go build`命令", 0},
		{"fenced block untouched", "```\n使用Go\n```\n", nil, "```\n使用Go\n```\n", 0},
		{"math untouched", "$x+1$与y", nil, "$x+1$与 y", 1},
		{"link target untouched", "[见](https://a.b/c)地址", nil, "[见](https://a.b/c)地址", 0},
		{"ignore word", "iPhone15手机", []string{"iPhone15"}, "iPhone15手机", 0},
		{"without ignore word", "iPhone15手机", nil, "iPhone15 手机", 1},
		{"html line untouched", "<div>使用Go</div>", nil, "<div>使用Go</div>", 0},
		{"crlf preserved", "使用Go语言\r\n第二行\r\n", nil, "使用 Go 语言\r\n第二行\r\n", 2},
		{"chinese punctuation", "你好，world", nil, "你好，world", 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, added := Pad(tc.in, Options{IgnoreWords: tc.ignore})
			if got != tc.want || added != tc.wantAdded {
				t.Fatalf("Pad(%q) = (%q, %d), want (%q, %d)", tc.in, got, added, tc.want, tc.wantAdded)
			}
		})
	}
}

func TestPadIsIdempotent(t *testing.T) {
	once, _ := Pad("使用Go语言和Node22", Options{})
	twice, added := Pad(once, Options{})
	if twice != once || added != 0 {
		t.Fatalf("second pass changed the text: %q -> %q (%d insertions)", once, twice, added)
	}
}

func TestPadKeepsFrontMatter(t *testing.T) {
	src := "---\ntitle: 使用Go\n---\n\n正文Go\n"
	got, _ := Pad(src, Options{})
	want := "---\ntitle: 使用Go\n---\n\n正文 Go\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

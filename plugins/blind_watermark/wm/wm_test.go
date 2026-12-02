package wm

import (
	"strings"
	"testing"
)

// Golden vectors produced by text_blind_watermark 0.4.2 with crypt_tool
// 0.1.3. Render must be byte-for-byte identical for Python interoperability.
const (
	vectorHello = "\uFEFF\u2060\uFEFF\uFEFF\u2060\uFEFF\uFEFF\u2060\uFEFF\uFEFF\u2060\u2060\u2060\u2060\u2060\u2060\uFEFF\u2060\uFEFF\u2060\uFEFF\uFEFF\u2060\u2060\u2060\uFEFF\uFEFF\uFEFF\u2060\u2060\uFEFF\uFEFF\uFEFF\u2060\u2060\uFEFF\uFEFF\uFEFF\u2060\uFEFF\uFEFF\u2060\u2060\u2060\uFEFF\u2060\u2060\uFEFF\u2060\u2060\u2060\uFEFF\u2060\u2060\u2060\u2060\u2060\uFEFF\uFEFF\uFEFF\uFEFF\u2060\uFEFF\uFEFF\uFEFF\uFEFF\uFEFF\u2060\uFEFF\u2060\uFEFF\uFEFF\u2060\u2060\u2060\u2060\uFEFF\u2060\uFEFF\uFEFF\uFEFF\uFEFF\uFEFF\uFEFF\uFEFF\uFEFF\uFEFF\u2060\u2060\u2060\uFEFF\u2060\u2060\u2060\u2060\u2060"
	vectorABC   = "\u2060\u2060\uFEFF\uFEFF\uFEFF\uFEFF\uFEFF\u2060\u2060\uFEFF\u2060\uFEFF\u2060\u2060\u2060\u2060\uFEFF\u2060\u2060\u2060\uFEFF\u2060\uFEFF\u2060"
	vectorCN    = "\u2060\u2060\uFEFF\uFEFF\uFEFF\u2060\u2060\u2060\u2060\u2060\uFEFF\uFEFF\uFEFF\u2060\u2060\uFEFF\u2060\uFEFF\uFEFF\uFEFF\uFEFF\u2060\uFEFF\u2060\uFEFF\uFEFF\uFEFF\uFEFF\uFEFF\u2060\uFEFF\u2060\u2060\uFEFF\u2060\uFEFF\uFEFF\uFEFF\u2060\uFEFF\u2060\u2060\uFEFF\u2060\uFEFF\uFEFF\uFEFF\uFEFF\uFEFF\uFEFF\u2060\uFEFF\uFEFF\u2060\u2060\uFEFF\uFEFF\u2060\u2060\u2060\u2060\u2060\uFEFF\u2060"
)

func TestRenderMatchesPythonVectors(t *testing.T) {
	cases := []struct {
		name  string
		pwd   string
		plain string
		want  string
	}{
		{"ascii+chinese", "p@ssw0rd", "hello 中文", vectorHello},
		{"empty password", "", "abc", vectorABC},
		{"chinese plaintext", "p@ssw0rd", "机密-A", vectorCN},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Render([]byte(tc.pwd), tc.plain); got != tc.want {
				t.Fatalf("Render mismatch\n got: %q\nwant: %q", got, tc.want)
			}
			plain, err := Decode(tc.want, []byte(tc.pwd))
			if err != nil {
				t.Fatalf("Decode: %v", err)
			}
			if plain != tc.plain {
				t.Fatalf("Decode = %q, want %q", plain, tc.plain)
			}
		})
	}
}

func TestDecodeRejectsWrongPassword(t *testing.T) {
	for _, pwd := range []string{"wrong", "p@ssw0rD"} {
		if _, err := Decode(vectorHello, []byte(pwd)); err == nil {
			t.Errorf("password %q unexpectedly decoded the watermark", pwd)
		}
	}
}

func TestAddRoundtripUsesRuneIndices(t *testing.T) {
	src := "# 标题\n\n正文 😀 中文。\n"
	out, err := Add(src, "水印值", []byte("secret"), AtEnd)
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	fs := Scan(out, [][]byte{[]byte("secret")}, "")
	if len(fs) != 1 || fs[0].Plain != "水印值" {
		t.Fatalf("scan = %+v", fs)
	}
	if fs[0].Start != len([]rune(src)) {
		t.Fatalf("watermark was not inserted at the end: start=%d, want %d", fs[0].Start, len([]rune(src)))
	}
	clean, chars := RemoveAll(out, true)
	if chars != len([]byte("水印值"))*8 {
		t.Fatalf("removed %d chars, want %d", chars, len([]byte("水印值"))*8)
	}
	if clean != src {
		t.Fatalf("clean = %q, want %q", clean, src)
	}
}

func TestAddReplacesExistingWatermark(t *testing.T) {
	out, _ := Add("原文", "旧值", []byte("a"), AtEnd)
	out, err := Add(out, "新值", []byte("b"), AtEnd)
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if got := Scan(out, [][]byte{[]byte("a")}, ""); len(got) != 0 {
		t.Errorf("old password still decodes: %+v", got)
	}
	if got := Scan(out, [][]byte{[]byte("b")}, ""); len(got) != 1 || got[0].Plain != "新值" {
		t.Errorf("new watermark = %+v", got)
	}
}

func TestLeadingFEFFBOMDoesNotBreakScan(t *testing.T) {
	// A BOM followed by a Python vector whose first bit is also U+FEFF.
	text := string(One) + vectorHello + "正文"
	fs := Scan(text, [][]byte{[]byte("p@ssw0rd")}, "")
	if len(fs) != 1 || fs[0].Plain != "hello 中文" {
		t.Fatalf("scan with BOM = %+v", fs)
	}
	clean, _, _ := Delete(text, [][]byte{[]byte("p@ssw0rd")}, "", false)
	if clean != string(One)+"正文" {
		t.Fatalf("delete kept %q", clean)
	}
	clean, _, _ = Delete(text, nil, "", true)
	if clean != string(One)+"正文" {
		t.Fatalf("force delete kept %q", clean)
	}
}

func TestScanFindsEveryRunAndDeleteIsSelective(t *testing.T) {
	good := Render([]byte("right"), "正确")
	bad := Render([]byte("wrong"), "错误")
	text := "甲" + good + "乙" + bad + "丙"
	fs := Scan(text, [][]byte{[]byte("right")}, "")
	if len(fs) != 1 || fs[0].Plain != "正确" {
		t.Fatalf("scan = %+v", fs)
	}
	clean, runs, chars := Delete(text, [][]byte{[]byte("right")}, "", false)
	if runs != 1 || chars != len([]rune(good)) || clean != "甲乙"+bad+"丙" {
		t.Fatalf("delete runs=%d chars=%d clean=%q", runs, chars, clean)
	}
}

func TestDeleteVerifyMustMatchPlaintext(t *testing.T) {
	text := "文" + Render([]byte("pwd"), "实际明文")
	if got := Scan(text, [][]byte{[]byte("pwd")}, "别的明文"); len(got) != 0 {
		t.Fatalf("verify mode accepted a mismatch: %+v", got)
	}
	clean, runs, _ := Delete(text, [][]byte{[]byte("pwd")}, "实际明文", false)
	if runs != 1 || clean != "文" {
		t.Fatalf("verified delete: runs=%d clean=%q", runs, clean)
	}
}

func TestUpdateChangesPlaintextAndPassword(t *testing.T) {
	text, err := Add("文档正文", "旧明文", []byte("old"), AtEnd)
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	_, out, err := Update(text, "新明文", [][]byte{[]byte("old")}, []byte("new"), AtEnd, false)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if got := Scan(out, [][]byte{[]byte("old")}, ""); len(got) != 0 {
		t.Errorf("old password still works: %+v", got)
	}
	if got := Scan(out, [][]byte{[]byte("new")}, ""); len(got) != 1 || got[0].Plain != "新明文" {
		t.Errorf("new watermark = %+v", got)
	}
}

func TestUpdateRequiresOldWatermarkUnlessForced(t *testing.T) {
	if _, _, err := Update("无水印文档", "新值", [][]byte{[]byte("old")}, []byte("new"), AtEnd, false); err == nil {
		t.Fatal("Update unexpectedly succeeded without an old watermark")
	}
	_, out, err := Update("无水印文档", "新值", [][]byte{[]byte("old")}, []byte("new"), AtEnd, true)
	if err != nil {
		t.Fatalf("forced Update: %v", err)
	}
	if got := Scan(out, [][]byte{[]byte("new")}, ""); len(got) != 1 {
		t.Fatalf("forced update did not embed: %+v", got)
	}
}

func TestRandomNeverInsertsAtRuneZero(t *testing.T) {
	for i := 0; i < 20; i++ {
		out, err := Add("一段比较长的正文", "值", []byte("pwd"), AtRandom)
		if err != nil {
			t.Fatalf("Add: %v", err)
		}
		runs := FindRuns(out)
		if len(runs) != 1 || runs[0].Start == 0 {
			t.Fatalf("random insertion at rune 0: %+v", runs)
		}
	}
}

func TestEmptyPlaintextAndLongPlaintext(t *testing.T) {
	long := strings.Repeat("长", 200)
	out, err := Add("正文", long, []byte("pwd"), AtEnd)
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	fs := Scan(out, [][]byte{[]byte("pwd")}, "")
	if len(fs) != 1 || fs[0].Plain != long {
		t.Fatalf("long plaintext roundtrip failed: %d findings", len(fs))
	}
}

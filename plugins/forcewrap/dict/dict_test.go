package dict

import (
	"bytes"
	"encoding/binary"
	"sort"
	"strings"
	"testing"
)

type testEntry struct {
	word string
	freq uint32
}

func encodeForTest(groups map[rune][]testEntry) []byte {
	runes := make([]rune, 0, len(groups))
	for r := range groups {
		runes = append(runes, r)
	}
	sort.Slice(runes, func(i, j int) bool { return runes[i] < runes[j] })

	var blob bytes.Buffer
	index := new(bytes.Buffer)
	writeU32 := func(v uint32) {
		var b [4]byte
		binary.LittleEndian.PutUint32(b[:], v)
		index.Write(b[:])
	}
	writeU32(uint32(len(runes)))
	for _, r := range runes {
		start := blob.Len()
		for _, e := range groups[r] {
			blob.WriteByte(byte(len(e.word)))
			var b [4]byte
			binary.LittleEndian.PutUint32(b[:], e.freq)
			blob.Write(b[:])
			blob.WriteString(e.word)
		}
		writeU32(uint32(r))
		writeU32(uint32(start))
		writeU32(uint32(len(groups[r])))
	}
	return append(index.Bytes(), blob.Bytes()...)
}

func TestLoadAndCut(t *testing.T) {
	bin := encodeForTest(map[rune][]testEntry{
		'你': {{"你", 1}, {"你好", 10}},
		'世': {{"世界", 8}},
	})
	d, err := Load(bin)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := d.Groups(), 2; got != want {
		t.Fatalf("groups = %d, want %d", got, want)
	}
	if got, want := d.Words(), 3; got != want {
		t.Fatalf("words = %d, want %d", got, want)
	}
	if got, want := d.Cut("你好世界"), []string{"你好", "世界"}; strings.Join(got, "/") != strings.Join(want, "/") {
		t.Fatalf("Cut = %v, want %v", got, want)
	}
	if got, want := d.Cut("你X好"), []string{"你", "X", "好"}; strings.Join(got, "/") != strings.Join(want, "/") {
		t.Fatalf("OOV Cut = %v, want %v", got, want)
	}
	if got := d.Cut(""); len(got) != 0 {
		t.Fatalf("Cut(\"\") = %v", got)
	}
}

func TestAddWordsOverridesEmbeddedPath(t *testing.T) {
	bin := encodeForTest(map[rune][]testEntry{
		'断': {{"断", 7773}},
		'行': {{"行", 22128}},
	})
	d, err := Load(bin)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(d.Cut("断行"), "/"), "断/行"; got != want {
		t.Fatalf("before overlay Cut = %q, want %q", got, want)
	}
	added := d.AddWords([]string{"断", "断行", "断行"})
	if added != 1 || d.ExtraWords() != 1 {
		t.Fatalf("added=%d extra=%d, want 1 and 1", added, d.ExtraWords())
	}
	if got, want := strings.Join(d.Cut("断行之后"), "/"), "断行/之/后"; got != want {
		t.Fatalf("after overlay Cut = %q, want %q", got, want)
	}
	if got, want := strings.Join(d.Cut("你好"), "/"), "你/好"; got != want {
		t.Fatalf("overlay changed unrelated text: %q", got)
	}
}

func TestLoadRejectsCorruptData(t *testing.T) {
	cases := []struct {
		name string
		data []byte
	}{
		{"short header", []byte{1, 2, 3}},
		{"short index", []byte{1, 0, 0, 0, 0, 0}},
		{"group out of bounds", func() []byte {
			b := encodeForTest(map[rune][]testEntry{'你': {{"你好", 1}}})
			binary.LittleEndian.PutUint32(b[8:12], ^uint32(0))
			return b
		}()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Load(tc.data); err == nil {
				t.Fatal("corrupt data accepted")
			}
		})
	}
}

func TestEmbeddedDictionary(t *testing.T) {
	d, err := LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	if d.Groups() < 10000 || d.Words() < 300000 {
		t.Fatalf("embedded dictionary too small: %d groups, %d words", d.Groups(), d.Words())
	}
	sample := "在单行文本超过设定字符数后追加回车强制换行"
	words := d.Cut(sample)
	if strings.Join(words, "") != sample {
		t.Fatalf("Cut did not cover input: %v", words)
	}
	if len(words) < 2 || len(words) > len([]rune(sample)) {
		t.Fatalf("unexpected token count %d for %q", len(words), sample)
	}
}

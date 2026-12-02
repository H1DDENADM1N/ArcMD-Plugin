package main

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"arcmdplugin/plugins/blind_watermark/wm"
)

// The fixtures in testdata/blind_watermark were produced by the Python
// reference library, not by this Go implementation, so these tests pin the
// wire format rather than just checking that Go agrees with itself.
type fixtureSet struct {
	File          string `json:"file"`
	Password      string `json:"password"`
	Plain         string `json:"plain"`
	VisibleRunes  int    `json:"visibleRunes"`
	WatermarkBits int    `json:"watermarkBits"`
	RunStart      int    `json:"runStart"`
	RunEnd        int    `json:"runEnd"`
}

type fixtureMeta struct {
	Clean string       `json:"clean"`
	Sets  []fixtureSet `json:"sets"`
}

func blindFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "blind_watermark", name))
	if err != nil {
		t.Fatalf("fixture %s: %v", name, err)
	}
	return string(b)
}

func loadBlindFixtures(t *testing.T) (string, fixtureMeta) {
	t.Helper()
	var meta fixtureMeta
	if err := json.Unmarshal([]byte(blindFixture(t, "fixtures.json")), &meta); err != nil {
		t.Fatalf("fixtures.json: %v", err)
	}
	return blindFixture(t, meta.Clean), meta
}

func fixtureFor(t *testing.T, meta fixtureMeta, file string) fixtureSet {
	t.Helper()
	for _, s := range meta.Sets {
		if s.File == file {
			return s
		}
	}
	t.Fatalf("no fixture metadata for %s", file)
	return fixtureSet{}
}

func TestGoldenBlindWatermarkSample(t *testing.T) {
	clean, meta := loadBlindFixtures(t)
	s := fixtureFor(t, meta, "sample.watermarked.md")
	want := blindFixture(t, s.File)

	got, err := wm.Add(clean, s.Plain, []byte(s.Password), wm.AtEnd)
	if err != nil {
		t.Fatalf("add: %v", err)
	}
	if got != want {
		t.Fatalf("watermarked bytes differ from the Python fixture\ngot  %q\nwant %q", got, want)
	}

	runs := wm.FindRuns(want)
	if len(runs) != 1 || runs[0].Start != s.RunStart || runs[0].End != s.RunEnd || runs[0].Bits != s.WatermarkBits {
		t.Fatalf("runs = %+v, want one run [%d,%d) of %d bits", runs, s.RunStart, s.RunEnd, s.WatermarkBits)
	}
	// Non-ASCII plaintext expands to several UTF-8 bytes, so the metadata
	// records the real bit count; only require a whole number of bytes here.
	if s.WatermarkBits%8 != 0 {
		t.Fatalf("watermark bits = %d", s.WatermarkBits)
	}
	fs := wm.Scan(want, [][]byte{[]byte(s.Password)}, "")
	if len(fs) != 1 || fs[0].Plain != s.Plain {
		t.Fatalf("scan = %+v, want %q", fs, s.Plain)
	}

	restored, n, chars := wm.Delete(want, [][]byte{[]byte(s.Password)}, "", false)
	if restored != clean || n != 1 || chars != s.WatermarkBits {
		t.Fatalf("delete = %q, %d runs, %d chars", restored, n, chars)
	}
	again, err := wm.Add(clean, s.Plain, []byte(s.Password), wm.AtEnd)
	if err != nil || again != want {
		t.Fatalf("add is not idempotent: %q", again)
	}
}

func TestGoldenLegacyEmptyPassword(t *testing.T) {
	clean, meta := loadBlindFixtures(t)
	s := fixtureFor(t, meta, "legacy-empty-password.md")
	marked := blindFixture(t, s.File)

	fs := wm.Scan(marked, [][]byte{[]byte("")}, "")
	if len(fs) != 1 || fs[0].Plain != s.Plain {
		t.Fatalf("scan = %+v, want %q", fs, s.Plain)
	}
	restored, _, _ := wm.Delete(marked, [][]byte{[]byte("")}, "", false)
	if restored != clean {
		t.Fatalf("delete did not restore the clean sample: %q", restored)
	}
}

func TestGoldenForeignPasswordIsNotDecodable(t *testing.T) {
	_, meta := loadBlindFixtures(t)
	s := fixtureFor(t, meta, "foreign-password.md")
	marked := blindFixture(t, s.File)

	fs := wm.Scan(marked, [][]byte{[]byte("p@ssw0rd")}, "")
	if len(fs) != 0 {
		t.Fatalf("foreign watermark decoded with the wrong password: %+v", fs)
	}
	fs = wm.Scan(marked, [][]byte{[]byte(s.Password)}, "")
	if len(fs) != 1 || fs[0].Plain != s.Plain {
		t.Fatalf("scan = %+v, want %q", fs, s.Plain)
	}
}

func TestGoldenPythonVectors(t *testing.T) {
	f, err := os.Open(filepath.Join("..", "..", "testdata", "blind_watermark", "python-vectors.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	count := 0
	for sc.Scan() {
		var v struct {
			Password string `json:"password"`
			Plain    string `json:"plain"`
			Bits     int    `json:"bits"`
			Stream   string `json:"stream"`
		}
		if err := json.Unmarshal(sc.Bytes(), &v); err != nil {
			t.Fatalf("vector line %d: %v", count+1, err)
		}
		count++
		if got := wm.Render([]byte(v.Password), v.Plain); got != v.Stream {
			t.Fatalf("render %q: got %d bits, want %d", v.Plain, len([]rune(got)), v.Bits)
		}
		if len([]rune(v.Stream)) != v.Bits {
			t.Fatalf("%q: stream has %d bits, want %d", v.Plain, len([]rune(v.Stream)), v.Bits)
		}
		plain, err := wm.Decode(v.Stream, []byte(v.Password))
		if err != nil || plain != v.Plain {
			t.Fatalf("decode %q: got %q, err %v", v.Plain, plain, err)
		}
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Fatalf("read %d vectors, want 3", count)
	}
}

package main

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"arcmdplugin/plugins/forcewrap/config"
	"arcmdplugin/plugins/forcewrap/wrap"
)

// The fixtures in testdata/forcewrap are also documents a person can open in
// ArcMD: sample.md is the input, wordlist.md is the space-side word list, and
// sample.expected.md pins the exact output of the shipped engine.
func forcewrapFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", "forcewrap", name))
	if err != nil {
		t.Fatalf("fixture %s: %v", name, err)
	}
	return string(b)
}

func TestGoldenForceWrapSample(t *testing.T) {
	src := forcewrapFixture(t, "sample.md")
	want := forcewrapFixture(t, "sample.expected.md")

	fsys := fstest.MapFS{
		"wordlist.md": &fstest.MapFile{Data: []byte(forcewrapFixture(t, "wordlist.md"))},
	}
	d, warnings, err := config.Load(fsys, "wordlist.md")
	if err != nil {
		t.Fatalf("load word list: %v", err)
	}
	if len(warnings) > 0 {
		t.Fatalf("word list warnings: %v", warnings)
	}
	if d.ExtraWords() != 51 {
		t.Fatalf("extra words = %d, want 51", d.ExtraWords())
	}

	o := wrap.DefaultOptions()
	o.Dict = d
	res := wrap.Transform(src, o)
	if res.Text != want {
		t.Fatalf("wrapped text differs from golden file\n--- got ---\n%s\n--- want ---\n%s", res.Text, want)
	}
	if res.BreaksInserted != 7 {
		t.Errorf("breaks inserted = %d, want 7", res.BreaksInserted)
	}
	if len(res.Changes) != 4 {
		t.Errorf("changed lines = %d, want 4", len(res.Changes))
	}
	if res.OverlongTokens != 1 {
		t.Errorf("overlong tokens = %d, want 1", res.OverlongTokens)
	}

	// Structural lines (lines 8, 10, 12, 33 in sample.md are body text) must
	// be untouched; a second pass over the golden output changes nothing.
	if again := wrap.Transform(want, o); again.Text != want {
		t.Fatal("golden output is not idempotent")
	}
}

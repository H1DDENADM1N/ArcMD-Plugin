package main

import (
	"os"
	"path/filepath"
	"testing"

	"arcmdplugin/plugins/md-padding/pangu"
)

// TestGoldenPadSample pins the formatting of the fixture in testdata/: prose is
// spaced, while inline code, math, link targets and fenced code are left alone.
func TestGoldenPadSample(t *testing.T) {
	in, err := os.ReadFile(filepath.Join("..", "..", "testdata", "pad-sample.md"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join("..", "..", "testdata", "pad-sample.expected.md"))
	if err != nil {
		t.Fatal(err)
	}

	got, added := pangu.Pad(string(in), pangu.Options{})
	if got != string(want) {
		t.Fatalf("padded text differs from the golden file\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
	if added != 9 {
		t.Errorf("inserted %d spaces, want 9", added)
	}
}

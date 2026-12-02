package main

import (
	"strings"
	"testing"

	"arcmdplugin/plugins/forcewrap/dict"
)

func TestCompileAndEncodeRoundTrip(t *testing.T) {
	src := "你好 10 n\n世界 8 n\n你好 5 n\nA 3 n\n"
	groups, n, err := compile(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("words = %d, want 3 (duplicate 你好 kept once)", n)
	}
	bin, err := Encode(groups)
	if err != nil {
		t.Fatal(err)
	}
	d, err := dict.Load(bin)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := d.Cut("你好世界"), []string{"你好", "世界"}; strings.Join(got, "/") != strings.Join(want, "/") {
		t.Fatalf("Cut = %v, want %v", got, want)
	}
	if got, want := d.Groups(), 3; got != want {
		t.Fatalf("groups = %d, want %d", got, want)
	}
}

func TestCompileRejectsBadFrequency(t *testing.T) {
	if _, _, err := compile(strings.NewReader("你好 x n\n")); err == nil {
		t.Fatal("bad frequency accepted")
	}
}

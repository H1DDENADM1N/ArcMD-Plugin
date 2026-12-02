package config

import (
	"strings"
	"testing"
	"testing/fstest"

	"arcmdplugin/plugins/forcewrap/words"
)

const spaceDoc = "# 我的词表\n\n```force-wrap\n[words]\n断行\n强制换行\n```\n"

func TestLoadDefaultsOnly(t *testing.T) {
	d, warn, err := Load(nil, "")
	if err != nil || len(warn) != 0 {
		t.Fatalf("defaults must load: %v (warnings %v)", err, warn)
	}
	if d.Words() < 300000 || d.ExtraWords() != 0 {
		t.Fatalf("embedded dict: %d words, %d extra", d.Words(), d.ExtraWords())
	}
}

func TestLoadSpaceWordsOverrideEmbeddedPath(t *testing.T) {
	fsys := fstest.MapFS{words.DefaultDoc: &fstest.MapFile{Data: []byte(spaceDoc)}}
	d, _, err := Load(fsys, "")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if d.ExtraWords() != 2 {
		t.Fatalf("extra words = %d, want 2", d.ExtraWords())
	}
	if got, want := strings.Join(d.Cut("断行时必须"), "/"), "断行/时/必须"; got != want {
		t.Fatalf("Cut = %q, want %q", got, want)
	}
}

func TestLoadMissingDocIsFine(t *testing.T) {
	fsys := fstest.MapFS{"其他.md": &fstest.MapFile{Data: []byte("x")}}
	d, _, err := Load(fsys, words.DefaultDoc)
	if err != nil {
		t.Fatalf("a space without a list must not fail: %v", err)
	}
	if d.ExtraWords() != 0 {
		t.Fatalf("extra words = %d, want 0", d.ExtraWords())
	}
}

func TestLoadBrokenDocStillUsable(t *testing.T) {
	fsys := fstest.MapFS{
		words.DefaultDoc: &fstest.MapFile{Data: []byte("```force-wrap\n[words]\n单\n断行\n```\n")},
	}
	d, _, err := Load(fsys, "")
	if err == nil || !strings.Contains(err.Error(), "至少要有两个字") {
		t.Fatalf("err = %v, want a line error", err)
	}
	if d.ExtraWords() != 1 {
		t.Fatalf("good line must still be applied, extra = %d", d.ExtraWords())
	}
	if got := strings.Join(d.Cut("断行"), "/"); got != "断行" {
		t.Fatalf("Cut = %q", got)
	}
}

func TestLoadCustomDocName(t *testing.T) {
	fsys := fstest.MapFS{
		"配置/分词.md": &fstest.MapFile{Data: []byte("```force-wrap\n[words]\n按空白\n```\n")},
	}
	d, _, err := Load(fsys, "配置/分词.md")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if got := strings.Join(d.Cut("按空白切词"), "/"); got != "按空白/切/词" {
		t.Fatalf("Cut = %q", got)
	}
}

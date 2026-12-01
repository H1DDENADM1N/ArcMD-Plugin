package config

import (
	"strings"
	"testing"
	"testing/fstest"

	"arcmdplugin/plugins/spellcheck/checker"
	"arcmdplugin/plugins/spellcheck/dict"
)

const spaceDoc = "# 我的词表\n\n```spellcheck\n[terms]\nMyTool\tmytool\n[allow]\narcmd\n```\n"

func TestLoadDefaultsOnly(t *testing.T) {
	opt, warn, err := Load(checker.DefaultOptions(), nil, "")
	if err != nil {
		t.Fatalf("defaults must load: %v (warnings %v)", err, warn)
	}
	rep := checker.Check("用 arcmd 打开，他再接再励。", "笔记/a.md", "sp_1", opt)
	if len(rep.Patches()) != 2 {
		t.Fatalf("defaults should catch both, got %#v", rep.Items)
	}
}

func TestLoadSpaceOverridesDefaults(t *testing.T) {
	fsys := fstest.MapFS{dict.DefaultDoc: &fstest.MapFile{Data: []byte(spaceDoc)}}
	opt, _, err := Load(checker.DefaultOptions(), fsys, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opt.Terms["mytool"] != "MyTool" {
		t.Fatalf("space term missing: %v", opt.Terms["mytool"])
	}
	if opt.Terms["arcmd"] != "ArcMD" {
		t.Fatal("default terms must survive")
	}
	// allow came from the space, so the default term must be silenced.
	rep := checker.Check("用 arcmd 打开。", "笔记/a.md", "sp_1", opt)
	if len(rep.Items) != 0 {
		t.Fatalf("space allow must silence the default term, got %#v", rep.Items)
	}
}

func TestLoadMissingDocIsFine(t *testing.T) {
	fsys := fstest.MapFS{"other.md": &fstest.MapFile{Data: []byte("x")}}
	_, _, err := Load(checker.DefaultOptions(), fsys, dict.DefaultDoc)
	if err != nil {
		t.Fatalf("a space without a list must not fail: %v", err)
	}
}

func TestLoadBrokenDocStillUsable(t *testing.T) {
	fsys := fstest.MapFS{
		dict.DefaultDoc: &fstest.MapFile{Data: []byte("```spellcheck\n[terms]\nArcMD\n```\n")},
	}
	opt, _, err := Load(checker.DefaultOptions(), fsys, "")
	if err == nil {
		t.Fatal("a broken list must be reported")
	}
	if !strings.Contains(err.Error(), "需要两列") {
		t.Fatalf("error should explain the row, got %v", err)
	}
	if opt.Terms["arcmd"] != "ArcMD" {
		t.Fatal("defaults must still apply when the space list is broken")
	}
}

func TestLoadAppendsToGivenOptions(t *testing.T) {
	base := checker.DefaultOptions()
	base.Allow = []string{"mine"}
	opt, _, err := Load(base, nil, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var found bool
	for _, w := range opt.Allow {
		if w == "mine" {
			found = true
		}
	}
	if !found {
		t.Fatalf("caller-provided allow must be kept, got %v", opt.Allow)
	}
}

func TestLoadCustomDocName(t *testing.T) {
	fsys := fstest.MapFS{
		"词表/我的.md": &fstest.MapFile{Data: []byte("```spellcheck\n[allow]\nzzz\n```\n")},
	}
	opt, _, err := Load(checker.DefaultOptions(), fsys, "词表/我的.md")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var found bool
	for _, w := range opt.Allow {
		if w == "zzz" {
			found = true
		}
	}
	if !found {
		t.Fatalf("custom document not read: %v", opt.Allow)
	}
}

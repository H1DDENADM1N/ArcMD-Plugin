package checker

import (
	"strings"
	"testing"
)

// fakeWords keeps the spell tests deterministic and independent of the shipped
// dictionary; the real one is exercised in the encheck package.
type fakeWords struct {
	known map[string]bool
	sugs  map[string][]string
}

func (f fakeWords) Known(w string) bool { return f.known[strings.ToLower(w)] }

func (f fakeWords) Suggest(w string, n int) []string {
	s := f.sugs[strings.ToLower(w)]
	if len(s) > n {
		return s[:n]
	}
	return s
}

func spellOptions() Options {
	o := testOptions()
	o.Words = fakeWords{
		known: map[string]bool{"this": true, "is": true, "word": true, "hello": true},
		sugs:  map[string][]string{"teh": {"the", "ten"}},
	}
	return o
}

// C21 词典不认识才报，报出建议，且永远不进补丁块。
func TestC21Spell(t *testing.T) {
	rep := Check("This is teh word.", testPath, "sp_8f2c1a", spellOptions())
	assertPatches(t, rep, nil)
	if len(rep.Items) != 1 {
		t.Fatalf("expected one row, got %#v", rep.Items)
	}
	it := rep.Items[0]
	if it.Rule != RuleSpell || it.Old != "teh" || it.Applicable {
		t.Fatalf("spell item shape wrong: %#v", it)
	}
	if !strings.Contains(it.Note, "the") {
		t.Fatalf("note should carry suggestions, got %q", it.Note)
	}
	if !strings.Contains(it.Reason, "词典不认识") {
		t.Fatalf("reason should explain, got %q", it.Reason)
	}
}

// C22 产品名、缩写、标识符、术语一律不进拼写规则。
func TestC22SpellSkips(t *testing.T) {
	o := spellOptions()
	o.Terms = map[string]string{"arcmd": "ArcMD"}
	o.Allow = []string{"myword", "arcmd"}

	text := "ArcMD arcmd CLI README myword build.yml uint32 config_value"
	rep := Check(text, testPath, "sp_8f2c1a", o)
	if len(rep.Items) != 0 {
		t.Fatalf("none of these should be spell-checked, got %#v", rep.Items)
	}
}

// C23 [allow] 对拼写规则同样一票否决。
func TestC23AllowSuppressesSpell(t *testing.T) {
	o := spellOptions()
	o.Allow = []string{"teh"}
	if got := Check("this is teh word", testPath, "sp_8f2c1a", o); len(got.Items) != 0 {
		t.Fatalf("allow must silence the spell rule, got %#v", got.Items)
	}
}

// 没有词典时拼写规则整体关闭。
func TestSpellDisabledWithoutDictionary(t *testing.T) {
	rep := Check("This is teh word.", testPath, "sp_8f2c1a", testOptions())
	if len(rep.Items) != 0 {
		t.Fatalf("rule must be off without a dictionary, got %#v", rep.Items)
	}
}

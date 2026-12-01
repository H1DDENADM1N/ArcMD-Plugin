package encheck

import (
	"strings"
	"testing"
)

// A three-word Hunspell pair: enough to test the wrapper, small enough that no
// antivirus cares about the test binary.
const tinyAff = "SET UTF-8\n"

const tinyDic = "3\nhello\nworld\nwrite/S\n"

func tiny() *Words { return New([]byte(tinyAff), []byte(tinyDic)) }

func TestKnown(t *testing.T) {
	w := tiny()
	if err := w.Err(); err != nil {
		t.Fatalf("dictionary must load: %v", err)
	}
	for _, word := range []string{"hello", "world"} {
		if !w.Known(word) {
			t.Fatalf("%q should be known", word)
		}
	}
	for _, word := range []string{"teh", "recieve", "helloo"} {
		if w.Known(word) {
			t.Fatalf("%q should be rejected", word)
		}
	}
}

func TestSuggest(t *testing.T) {
	w := tiny()
	sugs := w.Suggest("hellp", 3)
	if len(sugs) == 0 {
		t.Fatal("expected suggestions")
	}
	var found bool
	for _, s := range sugs {
		if s == "hello" {
			found = true
		}
	}
	if !found {
		t.Fatalf("hello should be suggested, got %v", sugs)
	}
	if got := w.Suggest("hellp", 1); len(got) != 1 {
		t.Fatalf("limit not honoured: %v", got)
	}
}

// A broken dictionary must not accuse every word.
func TestBrokenDictionaryAcceptsEverything(t *testing.T) {
	w := New([]byte("SET UTF-8\n"), []byte("not-a-count\n"))
	if err := w.Err(); err != nil {
		// gospell rejects the header: the safe answer is "known".
		if !w.Known("teh") {
			t.Fatal("a broken dictionary must not report words")
		}
	}
	if sugs := w.Suggest("teh", 3); len(sugs) > 0 && w.Err() != nil {
		t.Fatalf("no suggestions from a broken dictionary, got %v", sugs)
	}
}

func TestLazyLoad(t *testing.T) {
	w := tiny()
	if w.gs != nil {
		t.Fatal("New must not parse until the first question")
	}
	_ = w.Known("hello")
	if w.gs == nil {
		t.Fatal("the first question must load the dictionary")
	}
}

func TestEmptyInput(t *testing.T) {
	w := New(nil, nil)
	if !w.Known(strings.Repeat("x", 30)) {
		t.Fatal("without data, every word is accepted")
	}
}

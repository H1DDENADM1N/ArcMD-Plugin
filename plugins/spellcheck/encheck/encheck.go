// Package encheck wraps gospell to answer "is this an English word?", so the
// checker can stay ignorant of dictionaries and Hunspell.
//
// The data itself lives in the data subpackage; this package takes it as bytes
// so it can be tested with a three-word dictionary.
package encheck

import (
	"bytes"
	"compress/gzip"
	"io"
	"sync"

	"github.com/client9/gospell"
)

// Words answers the checker's dictionary questions.
type Words struct {
	aff, dic []byte
	once     sync.Once
	gs       *gospell.GoSpell
	err      error
}

// New returns a lazy checker: the dictionary is parsed on first use, because an
// invocation that never reaches a Latin word should not pay for it.
func New(aff, dic []byte) *Words {
	return &Words{aff: aff, dic: dic}
}

func (w *Words) load() (*gospell.GoSpell, error) {
	w.once.Do(func() {
		w.gs, w.err = gospell.NewGoSpellReader(bytes.NewReader(w.aff), dictReader(w.dic))
	})
	return w.gs, w.err
}

// dictReader accepts either a gzipped or a plain dictionary, so the shipped
// data can stay compressed while tests pass a few bytes of plain text.
func dictReader(data []byte) io.Reader {
	if len(data) > 2 && data[0] == 0x1f && data[1] == 0x8b {
		zr, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return bytes.NewReader(data)
		}
		raw, err := io.ReadAll(zr)
		_ = zr.Close()
		if err != nil {
			return bytes.NewReader(data)
		}
		return bytes.NewReader(raw)
	}
	return bytes.NewReader(data)
}

// Known reports whether word is in the dictionary, honouring Hunspell case and
// affix rules through gospell.
func (w *Words) Known(word string) bool {
	gs, err := w.load()
	if err != nil || gs == nil {
		// Never accuse a word when the dictionary failed to load.
		return true
	}
	return gs.Spell(word)
}

// Suggest returns at most limit spelling suggestions, best first.
func (w *Words) Suggest(word string, limit int) []string {
	gs, err := w.load()
	if err != nil || gs == nil {
		return nil
	}
	sugs, err := gs.Suggest(word, limit)
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(sugs))
	for _, s := range sugs {
		if s.Word != "" {
			out = append(out, s.Word)
		}
		if len(out) == limit {
			break
		}
	}
	return out
}

// Err reports why the dictionary is unavailable, if it is.
func (w *Words) Err() error {
	_, err := w.load()
	return err
}

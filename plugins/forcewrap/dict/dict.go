// Package dict loads the precompiled jieba unigram dictionary and segments
// text by the maximum-frequency path through its DAG. The binary format is
// produced by tools/jiebadict at build time; the guest never parses the
// original text dictionary.
package dict

import (
	"encoding/binary"
	"fmt"
	"unicode/utf8"
)

type group struct{ start, count int }

type extraWord struct{ rs []rune }

// ExternalFreq is far above any jieba frequency (the largest in the shipped
// dictionary is 883,634), so a word the user lists wins over a path of single
// characters even when those characters are very common.
const ExternalFreq = 1 << 28

// Dict is a loaded dictionary index plus an optional space-side overlay.
// A Dict is safe for concurrent reads once built.
type Dict struct {
	groups map[rune]group
	blob   []byte
	words  int
	extra  map[rune][]extraWord
}

// Load decodes a binary index produced by tools/jiebadict.
func Load(data []byte) (*Dict, error) {
	if len(data) < 4 {
		return nil, fmt.Errorf("dict: short header")
	}
	n := int(binary.LittleEndian.Uint32(data[:4]))
	if n < 0 || len(data) < 4+12*n {
		return nil, fmt.Errorf("dict: short index (%d groups)", n)
	}
	groups := make(map[rune]group, n)
	words := 0
	p := 4
	for i := 0; i < n; i++ {
		r := rune(binary.LittleEndian.Uint32(data[p : p+4]))
		start := int(binary.LittleEndian.Uint32(data[p+4 : p+8]))
		count := int(binary.LittleEndian.Uint32(data[p+8 : p+12]))
		p += 12
		if _, dup := groups[r]; dup {
			return nil, fmt.Errorf("dict: duplicate group U+%04X", r)
		}
		groups[r] = group{start: start, count: count}
		words += count
	}
	blob := data[p:]
	for r, g := range groups {
		if g.start < 0 || g.count < 0 || g.start > len(blob) || g.count > len(blob)-g.start {
			return nil, fmt.Errorf("dict: group U+%04X out of bounds", r)
		}
	}
	return &Dict{groups: groups, blob: blob, words: words}, nil
}

// Groups reports how many first-rune buckets the index has.
func (d *Dict) Groups() int { return len(d.groups) }

// Words reports how many embedded words the index holds.
func (d *Dict) Words() int { return d.words }

// AddWords overlays space-side words on the embedded dictionary. Words of one
// rune are ignored: they cannot change a segmentation decision. It returns the
// number of words actually added.
func (d *Dict) AddWords(words []string) int {
	if d.extra == nil {
		d.extra = make(map[rune][]extraWord)
	}
	added := 0
	for _, w := range words {
		rs := []rune(w)
		if len(rs) < 2 || len(rs) > 64 {
			continue
		}
		bucket := d.extra[rs[0]]
		dup := false
		for _, e := range bucket {
			if len(e.rs) == len(rs) && string(e.rs) == string(rs) {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		d.extra[rs[0]] = append(bucket, extraWord{rs: rs})
		added++
	}
	return added
}

// ExtraWords reports how many space-side words are overlaid.
func (d *Dict) ExtraWords() int {
	n := 0
	for _, list := range d.extra {
		n += len(list)
	}
	return n
}

// Cut segments s into words. Characters with no dictionary entry fall back to
// single runes, so the result always covers the input exactly. For force-wrap
// the caller should hand it CJK runs; punctuation and Latin words are handled
// by the wrapper's own lexer.
func (d *Dict) Cut(s string) []string {
	rs := []rune(s)
	n := len(rs)
	if n == 0 {
		return nil
	}
	best := make([]int, n+1)
	next := make([]int, n)
	const neg = -1 << 30
	for i := n - 1; i >= 0; i-- {
		best[i] = neg
		if g, ok := d.groups[rs[i]]; ok {
			p := g.start
			for k := 0; k < g.count && p+5 <= len(d.blob); k++ {
				wlen := int(d.blob[p])
				p++
				if wlen == 0 || p+4+wlen > len(d.blob) {
					break
				}
				freq := int(binary.LittleEndian.Uint32(d.blob[p : p+4]))
				p += 4
				wb := d.blob[p : p+wlen]
				p += wlen

				pos, j, match := 0, i, true
				for pos < len(wb) && j < n {
					r, size := utf8.DecodeRune(wb[pos:])
					if size == 0 || r != rs[j] {
						match = false
						break
					}
					pos += size
					j++
				}
				if match && pos == len(wb) && best[i] < freq+best[j] {
					best[i] = freq + best[j]
					next[i] = j
				}
			}
		}
		for _, e := range d.extra[rs[i]] {
			j := i + len(e.rs)
			if j > n {
				continue
			}
			match := true
			for k, r := range e.rs {
				if rs[i+k] != r {
					match = false
					break
				}
			}
			if match && best[i] < ExternalFreq+best[j] {
				best[i] = ExternalFreq + best[j]
				next[i] = j
			}
		}
		if best[i] < 0 {
			// Unknown word: one single rune plus the best path after it.
			best[i] = 1 + best[i+1]
			next[i] = i + 1
		}
	}

	out := make([]string, 0, n)
	for i := 0; i < n; {
		j := next[i]
		out = append(out, string(rs[i:j]))
		i = j
	}
	return out
}

// Command jiebadict compiles a jieba text dictionary into the compact binary
// index read by plugins/forcewrap/dict at runtime.
//
// The generated file is deliberately stored uncompressed in the plugin's WASM
// data section: measuring under wazero showed gzip adds ~0.84 s per invocation
// while a plain embed loads in ~20 ms.
package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// maxWordBytes is the width of the on-disk word-length field. jieba words are far shorter.
const maxWordBytes = 255

type word struct {
	text string
	freq uint32
}

func main() {
	in := flag.String("in", "", "source jieba dict.txt")
	out := flag.String("out", "", "destination binary index (.bin)")
	flag.Parse()
	if *in == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "usage: jiebadict -in dict.txt -out dict.bin")
		os.Exit(2)
	}

	groups, words, err := compileFile(*in)
	if err != nil {
		fmt.Fprintf(os.Stderr, "jiebadict: %v\n", err)
		os.Exit(1)
	}
	bin, err := Encode(groups)
	if err != nil {
		fmt.Fprintf(os.Stderr, "jiebadict: %v\n", err)
		os.Exit(1)
	}
	if err := os.WriteFile(*out, bin, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "jiebadict: write %s: %v\n", *out, err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "jiebadict: %d words, %d groups, %d bytes -> %s\n", words, len(groups), len(bin), *out)
}

func compileFile(path string) (map[rune][]word, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()
	return compile(f)
}

// compile reads jieba's "word frequency pos" lines and keeps the highest
// frequency for each spelling. Sorting the spellings first makes the binary
// reproducible regardless of map iteration order.
func compile(r io.Reader) (map[rune][]word, int, error) {
	freqs := make(map[string]uint32)
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSuffix(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			return nil, 0, fmt.Errorf("line %d: want at least 2 fields, got %q", lineNo, line)
		}
		text := fields[0]
		if !utf8.ValidString(text) || len(text) == 0 || len(text) > maxWordBytes {
			return nil, 0, fmt.Errorf("line %d: invalid word %q", lineNo, text)
		}
		n, err := strconv.ParseUint(fields[1], 10, 32)
		if err != nil {
			return nil, 0, fmt.Errorf("line %d: bad frequency %q: %w", lineNo, fields[1], err)
		}
		freq := uint32(n)
		if old, ok := freqs[text]; ok && old >= freq {
			continue
		}
		freqs[text] = freq
	}
	if err := sc.Err(); err != nil {
		return nil, 0, err
	}

	spellings := make([]string, 0, len(freqs))
	for w := range freqs {
		spellings = append(spellings, w)
	}
	sort.Strings(spellings)

	groups := make(map[rune][]word)
	for _, w := range spellings {
		r, _ := utf8.DecodeRuneInString(w)
		groups[r] = append(groups[r], word{text: w, freq: freqs[w]})
	}
	return groups, len(spellings), nil
}

// Encode writes the runtime format:
//
//	uint32 groupCount
//	groupCount * (uint32 firstRune, uint32 blobStart, uint32 wordCount)
//	blob: per word (uint8 byteLen, uint32 freq, wordBytes)
//
// blobStart is relative to the start of the blob, not the file.
func Encode(groups map[rune][]word) ([]byte, error) {
	runes := make([]rune, 0, len(groups))
	for r := range groups {
		runes = append(runes, r)
	}
	sort.Slice(runes, func(i, j int) bool { return runes[i] < runes[j] })

	var blob bytes.Buffer
	index := make([]byte, 0, 4+12*len(runes))
	var scratch [4]byte
	binary.LittleEndian.PutUint32(scratch[:], uint32(len(runes)))
	index = append(index, scratch[:]...)

	for _, r := range runes {
		start := blob.Len()
		if uint64(start) > uint64(^uint32(0)) {
			return nil, errors.New("dictionary blob exceeds uint32 offsets")
		}
		for _, e := range groups[r] {
			if len(e.text) > maxWordBytes {
				return nil, fmt.Errorf("word %q exceeds %d bytes", e.text, maxWordBytes)
			}
			blob.WriteByte(byte(len(e.text)))
			binary.LittleEndian.PutUint32(scratch[:], e.freq)
			blob.Write(scratch[:])
			blob.WriteString(e.text)
		}
		binary.LittleEndian.PutUint32(scratch[:], uint32(r))
		index = append(index, scratch[:]...)
		binary.LittleEndian.PutUint32(scratch[:], uint32(start))
		index = append(index, scratch[:]...)
		binary.LittleEndian.PutUint32(scratch[:], uint32(len(groups[r])))
		index = append(index, scratch[:]...)
	}

	out := make([]byte, 0, len(index)+blob.Len())
	out = append(out, index...)
	out = append(out, blob.Bytes()...)
	return out, nil
}

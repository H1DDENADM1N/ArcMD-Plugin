// Package wm implements the zero-width text watermark of
// text_blind_watermark 0.4.2 (github.com/guofei9987/text_blind_watermark).
//
// The wire format is deliberately identical to the Python library so files
// can be exchanged: a password-seeded LCG XOR stream is expanded MSB-first
// into bits, then rendered as U+2060 (0) and U+FEFF (1). There is no salt,
// nonce or authentication tag; the password only obscures the payload.
package wm

import (
	"errors"
	"fmt"
	"math/rand"
	"unicode/utf8"
)

// The two zero-width characters used by the Python implementation.
const (
	Zero = '\u2060' // WORD JOINER
	One  = '\uFEFF' // ZERO WIDTH NO-BREAK SPACE (also a UTF-8 BOM)
)

// Position is where a newly generated watermark is inserted.
type Position string

const (
	AtEnd    Position = "end"
	AtRandom Position = "random"
	// AtStart is kept for library callers; the plugin manifest does not
	// expose it because a leading U+FEFF is ambiguous with a BOM.
	AtStart Position = "start"
)

// PositionFrom maps a setting value to a supported position. Unknown values
// fall back to AtEnd, so a bad stored setting can never corrupt a document.
func PositionFrom(s string) Position {
	switch Position(s) {
	case AtEnd, AtRandom, AtStart:
		return Position(s)
	default:
		return AtEnd
	}
}

// Run is one contiguous stretch of zero-width characters, measured in runes
// (Python str indices, not byte offsets).
type Run struct {
	Start int
	End   int
	Bits  int
}

// Finding is a run that was successfully decoded with one of the passwords.
type Finding struct {
	Run
	Plain string
}

// lcg mirrors crypt_tool's LCG: cal_state uses a 32-bit accumulator, while
// generate masks with (2<<30)-1. Go's uint32 arithmetic supplies the same
// wrap-around as Python's explicit masks.
type lcg struct{ state uint32 }

func newLCG(pwd []byte) lcg {
	var acc uint32
	for _, b := range pwd {
		acc = acc*31 + uint32(b)
	}
	return lcg{state: acc}
}

func (r *lcg) u8() byte {
	r.state = (1664525*r.state + 1013904223) & 0x7FFFFFFF
	return byte(r.state % 256)
}

// bits returns the MSB-first XOR stream for data, one byte per eight bits.
func bits(pwd []byte, data []byte) []byte {
	r := newLCG(pwd)
	out := make([]byte, len(data)*8)
	for i, b := range data {
		c := b ^ r.u8()
		for j := 0; j < 8; j++ {
			out[i*8+j] = (c >> (7 - j)) & 1
		}
	}
	return out
}

func fromBits(pwd []byte, in []byte) []byte {
	r := newLCG(pwd)
	out := make([]byte, 0, len(in)/8)
	for i := 0; i+8 <= len(in); i += 8 {
		var b byte
		for j := 0; j < 8; j++ {
			b = b<<1 | in[i+j]
		}
		out = append(out, b^r.u8())
	}
	return out
}

// Render encodes plain into the invisible character stream.
func Render(pwd []byte, plain string) string {
	bs := bits(pwd, []byte(plain))
	out := make([]rune, len(bs))
	for i, b := range bs {
		if b == 1 {
			out[i] = One
		} else {
			out[i] = Zero
		}
	}
	return string(out)
}

// Decode turns one contiguous run back into plaintext. It rejects bit
// lengths that are not whole bytes, invalid UTF-8 and control characters;
// those are the practical signals that a password is wrong.
func Decode(run string, pwd []byte) (string, error) {
	bs := make([]byte, 0, len(run))
	for _, r := range run {
		switch r {
		case Zero:
			bs = append(bs, 0)
		case One:
			bs = append(bs, 1)
		default:
			return "", errors.New("水印段含非水印字符")
		}
	}
	if len(bs) == 0 || len(bs)%8 != 0 {
		return "", fmt.Errorf("水印长度 %d 不是整字节", len(bs))
	}
	raw := fromBits(pwd, bs)
	if !utf8.Valid(raw) {
		return "", errors.New("解码结果不是有效 UTF-8（密码可能不正确）")
	}
	s := string(raw)
	for _, r := range s {
		if r < 0x20 && r != '\t' && r != '\n' && r != '\r' {
			return "", errors.New("解码结果含控制字符（密码可能不正确）")
		}
	}
	return s, nil
}

func isMark(r rune) bool { return r == Zero || r == One }

// FindRuns lists every contiguous zero-width stretch. A leading U+FEFF is
// included: it may be a BOM, but it may equally be the first bit of a
// watermark inserted at position 0. Scan resolves that ambiguity by trying
// both variants.
func FindRuns(text string) []Run {
	rs := []rune(text)
	var out []Run
	for i := 0; i < len(rs); {
		if !isMark(rs[i]) {
			i++
			continue
		}
		start := i
		for i < len(rs) && isMark(rs[i]) {
			i++
		}
		out = append(out, Run{Start: start, End: i, Bits: i - start})
	}
	return out
}

// Scan decodes runs with each password in order. When verify is non-empty,
// only a run whose plaintext matches exactly is accepted.
func Scan(text string, passwords [][]byte, verify string) []Finding {
	rs := []rune(text)
	var out []Finding
	for _, run := range FindRuns(text) {
		candidates := []struct {
			run   Run
			value string
		}{{run, string(rs[run.Start:run.End])}}
		if run.Start == 0 && run.Bits > 0 && rs[0] == One {
			candidates = append(candidates, struct {
				run   Run
				value string
			}{Run{Start: 1, End: run.End, Bits: run.Bits - 1}, string(rs[1:run.End])})
		}
		decoded := false
		for _, c := range candidates {
			for _, pwd := range passwords {
				plain, err := Decode(c.value, pwd)
				if err != nil || (verify != "" && plain != verify) {
					continue
				}
				out = append(out, Finding{Run: c.run, Plain: plain})
				decoded = true
				break
			}
			if decoded {
				break
			}
		}
	}
	return out
}

// RemoveAll deletes every zero-width character. keepBOM preserves a leading
// U+FEFF, which is usually a file's byte-order mark rather than a watermark.
func RemoveAll(text string, keepBOM bool) (string, int) {
	rs := []rune(text)
	out := make([]rune, 0, len(rs))
	for i, r := range rs {
		if i == 0 && keepBOM && r == One {
			out = append(out, r)
			continue
		}
		if isMark(r) {
			continue
		}
		out = append(out, r)
	}
	return string(out), len(rs) - len(out)
}

// Add removes any existing watermark and inserts a fresh one. Insertion uses
// rune indices to match Python's str slicing; random positions never start
// at rune 0, where a leading U+FEFF would be ambiguous with a BOM.
func Add(text, plain string, pwd []byte, pos Position) (string, error) {
	base, _ := RemoveAll(text, true)
	rs := []rune(base)
	idx := len(rs)
	switch pos {
	case AtRandom:
		if len(rs) > 1 {
			idx = 1 + rand.Intn(len(rs)) // 1..len(rs)
		}
	case AtStart:
		// Kept for callers that pass it directly; the manifest does not
		// expose it. Insert after a leading BOM when there is one.
		idx = 0
		if len(rs) > 0 && rs[0] == One {
			idx = 1
		}
	case AtEnd:
	default:
		return "", fmt.Errorf("未知的插入位置 %q", pos)
	}
	wm := []rune(Render(pwd, plain))
	out := make([]rune, 0, len(rs)+len(wm))
	out = append(out, rs[:idx]...)
	out = append(out, wm...)
	out = append(out, rs[idx:]...)
	return string(out), nil
}

// Update extracts the old watermark with any of oldPasswords, then re-embeds
// plain with newPwd. force skips extraction and simply replaces all marks.
func Update(text, plain string, oldPasswords [][]byte, newPwd []byte, pos Position, force bool) (Finding, string, error) {
	var found Finding
	if !force {
		fs := Scan(text, oldPasswords, "")
		if len(fs) == 0 {
			return found, "", errors.New("未找到可解码的旧水印；如需强行覆盖请勾选「强制操作」")
		}
		found = fs[0]
	}
	base, _ := RemoveAll(text, true)
	out, err := Add(base, plain, newPwd, pos)
	return found, out, err
}

// Delete removes decoded watermark runs, or all marks when force is set.
func Delete(text string, passwords [][]byte, verify string, force bool) (string, int, int) {
	if force {
		out, chars := RemoveAll(text, true)
		return out, 1, chars
	}
	fs := Scan(text, passwords, verify)
	if len(fs) == 0 {
		return text, 0, 0
	}
	rs := []rune(text)
	drop := make([]bool, len(rs))
	for _, f := range fs {
		for i := f.Start; i < f.End && i < len(rs); i++ {
			drop[i] = true
		}
	}
	out := make([]rune, 0, len(rs))
	chars := 0
	for i, r := range rs {
		if drop[i] {
			chars++
			continue
		}
		out = append(out, r)
	}
	return string(out), len(fs), chars
}

// Package dict parses the spellcheck word list: one Markdown document in a
// space holding a fenced ```spellcheck block with four sections.
//
// A separate .tsv/.txt pair was the first design, and ArcMD's own sandbox
// rules killed it: space.read_file only accepts sync-eligible paths, which
// means Markdown documents and images — never .tsv or .txt. Keeping the list
// in a document also means the user edits it in the editor, and git tracks it
// with the notes.
package dict

import (
	"bufio"
	"fmt"
	"io"
	"io/fs"
	"path"
	"sort"
	"strings"
)

// Contractual names.
const (
	// DefaultDoc is the document the plugin reads when the setting is empty.
	DefaultDoc = "拼写检查词表.md"
	// BlockLang tags the fenced block the parser looks for.
	BlockLang = "spellcheck"
)

// Set is everything the list says.
type Set struct {
	// Terms maps a lowercase wrong form to its canonical spelling.
	Terms map[string]string
	// Glossary maps a wrong word to the right one, word level, any length.
	Glossary map[string]string
	// Allow lists words no rule may report.
	Allow []string
	// Deny lists words that are always worth a look.
	Deny []string
	// Warnings are recoverable problems: an override, a no-op variant.
	Warnings []string
}

// NewSet returns an empty set.
func NewSet() *Set {
	return &Set{Terms: map[string]string{}, Glossary: map[string]string{}}
}

// Merge layers other on top of s: terms and fixes from other win; allow and
// deny are unioned. A space's list is the more specific one, so this is how it
// overrides what the plugin ships with.
func (s *Set) Merge(other *Set) {
	if other == nil {
		return
	}
	for k, v := range other.Terms {
		if old, ok := s.Terms[k]; ok && old != v {
			s.Warnings = append(s.Warnings, fmt.Sprintf("术语 %q 的规范写法由 %q 改为 %q", k, old, v))
		}
		s.Terms[k] = v
	}
	for k, v := range other.Glossary {
		s.Glossary[k] = v
	}
	s.Allow = union(s.Allow, other.Allow)
	s.Deny = union(s.Deny, other.Deny)
	s.Warnings = append(s.Warnings, other.Warnings...)
}

func union(a, b []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(a)+len(b))
	for _, list := range [][]string{a, b} {
		for _, w := range list {
			k := strings.ToLower(w)
			if w == "" || seen[k] {
				continue
			}
			seen[k] = true
			out = append(out, w)
		}
	}
	return out
}

// Counts reports how many entries each part holds.
func (s *Set) Counts() (terms, glossary, allow, deny int) {
	return len(s.Terms), len(s.Glossary), len(s.Allow), len(s.Deny)
}

// LineError is one bad line, kept together so a validator can report them all.
type LineError struct {
	File string
	Line int
	Msg  string
}

func (e LineError) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("%s:%d: %s", e.File, e.Line, e.Msg)
	}
	return fmt.Sprintf("%s: %s", e.File, e.Msg)
}

// Errors is every problem found in one pass.
type Errors []LineError

func (e Errors) Error() string {
	parts := make([]string, 0, len(e))
	for i, le := range e {
		if i == 20 {
			parts = append(parts, fmt.Sprintf("…另有 %d 个问题", len(e)-20))
			break
		}
		parts = append(parts, le.Error())
	}
	return strings.Join(parts, "\n")
}

func (e *Errors) add(file string, line int, format string, args ...any) {
	*e = append(*e, LineError{File: file, Line: line, Msg: fmt.Sprintf(format, args...)})
}

// Parse reads the list from a Markdown document (the fenced block is
// extracted) or from a bare list body used by tests and the validator. Line
// numbers in errors always refer to the input, document lines included.
func Parse(name string, r io.Reader) (*Set, error) {
	src, err := io.ReadAll(r)
	if err != nil {
		return NewSet(), err
	}
	ext := strings.ToLower(path.Ext(name))
	if ext == ".md" || ext == ".markdown" {
		body, offset, err := extractBlock(name, string(src))
		if err != nil {
			return NewSet(), err
		}
		return parseSections(name, strings.NewReader(body), offset)
	}
	return parseSections(name, strings.NewReader(string(src)), 0)
}

// extractBlock returns the body of the first ```spellcheck block and the line
// offset to add, so an error points at the document line, not the block line.
func extractBlock(name, src string) (string, int, error) {
	lines := strings.Split(src, "\n")
	start := -1
	var body []string
	for i, raw := range lines {
		line := strings.TrimSuffix(raw, "\r")
		trimmed := strings.TrimSpace(line)
		if start < 0 {
			if !strings.HasPrefix(trimmed, "```") {
				continue
			}
			if lang := strings.TrimSpace(strings.TrimPrefix(trimmed, "```")); strings.EqualFold(lang, BlockLang) {
				start = i + 1 // the body starts on the next line
			}
			continue
		}
		if strings.HasPrefix(trimmed, "```") {
			return strings.Join(body, "\n"), start, nil
		}
		body = append(body, line)
	}
	if start < 0 {
		return "", 0, fmt.Errorf("dict: %s: 没有找到 ```%s 代码块", name, BlockLang)
	}
	return "", 0, fmt.Errorf("dict: %s: ```%s 代码块没有闭合", name, BlockLang)
}

// parseSections reads the sectioned body. offset is added to every line number
// so a document-embedded list reports document lines.
func parseSections(name string, r io.Reader, offset int) (*Set, error) {
	s := NewSet()
	var errs Errors

	section := ""
	allowSeen := map[string]int{}
	denySeen := map[string]int{}

	eachLine(name, r, func(n int, line string) {
		where := n + offset
		if strings.HasPrefix(line, "[") {
			if !strings.HasSuffix(line, "]") {
				errs.add(name, where, "段名缺少右方括号")
				return
			}
			section = strings.ToLower(strings.TrimSpace(line[1 : len(line)-1]))
			switch section {
			case "terms", "allow", "deny", "fix":
			default:
				errs.add(name, where, "未知段名 [%s]（只认 terms / allow / deny / fix）", section)
			}
			return
		}
		if section == "" {
			errs.add(name, where, "内容必须写在 [terms] / [allow] / [deny] / [fix] 段里")
			return
		}

		switch section {
		case "terms":
			fields := strings.Split(line, "\t")
			if len(fields) < 2 {
				errs.add(name, where, "需要两列：规范写法<TAB>变体（逗号或竖线分隔）")
				return
			}
			canon := strings.TrimSpace(fields[0])
			if canon == "" {
				errs.add(name, where, "规范写法为空")
				return
			}
			variants := strings.FieldsFunc(fields[1], func(r rune) bool { return r == ',' || r == '|' })
			if len(variants) == 0 {
				errs.add(name, where, "%q 没有变体", canon)
				return
			}
			for _, v := range variants {
				v = strings.TrimSpace(v)
				if v == "" {
					continue
				}
				if v == canon {
					s.Warnings = append(s.Warnings, fmt.Sprintf("%s:%d: 变体 %q 与规范写法相同，已忽略", name, where, v))
					continue
				}
				// Keyed by lowercase on purpose: the rule compares the actual
				// token with the canonical spelling, so "arcmd", "ARCMD" and
				// "Arcmd" all normalise through one entry.
				key := strings.ToLower(v)
				if old, ok := s.Terms[key]; ok && old != canon {
					errs.add(name, where, "变体 %q 已指向 %q，不能再指向 %q", v, old, canon)
					continue
				}
				s.Terms[key] = canon
			}

		case "fix":
			fields := strings.Split(line, "\t")
			if len(fields) != 2 {
				errs.add(name, where, "[fix] 需要两列：错词<TAB>正确写法")
				return
			}
			wrong := strings.TrimSpace(fields[0])
			right := strings.TrimSpace(fields[1])
			if wrong == "" || right == "" {
				errs.add(name, where, "[fix] 的空列")
				return
			}
			if wrong == right {
				errs.add(name, where, "[fix] 两列相同（%q）", wrong)
				return
			}
			if old, ok := s.Glossary[wrong]; ok && old != right {
				errs.add(name, where, "%q 已修正为 %q，不能再修正为 %q", wrong, old, right)
				return
			}
			s.Glossary[wrong] = right

		default:
			word := strings.TrimSpace(line)
			if strings.Contains(word, "\t") {
				errs.add(name, where, "[%s] 只接受单个词，不要用制表符分列", section)
				return
			}
			key := strings.ToLower(word)
			if section == "allow" {
				if prev, ok := denySeen[key]; ok {
					errs.add(name, where, "%q 同时出现在 [deny]（第 %d 行）与 [allow]", word, prev)
					return
				}
				allowSeen[key] = where
				s.Allow = append(s.Allow, word)
				return
			}
			if prev, ok := allowSeen[key]; ok {
				errs.add(name, where, "%q 同时出现在 [allow]（第 %d 行）与 [deny]", word, prev)
				return
			}
			denySeen[key] = where
			s.Deny = append(s.Deny, word)
		}
	})

	sort.Strings(s.Allow)
	sort.Strings(s.Deny)
	if len(errs) > 0 {
		return s, errs
	}
	return s, nil
}

// eachLine feeds comment-free, BOM-free lines to fn, keeping the line's own
// spaces: a [terms] row is tab-delimited and a leading tab means an empty
// first column, which must survive to be reported as an error.
func eachLine(name string, r io.Reader, fn func(n int, line string)) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimSuffix(strings.TrimPrefix(sc.Text(), "\ufeff"), "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "//") {
			continue
		}
		fn(n, line)
	}
}

// Load reads the list document from fsys. A missing document is not an error:
// a space may simply keep the shipped defaults.
func Load(fsys fs.FS, name string) (*Set, error) {
	f, err := fsys.Open(name)
	if err != nil {
		return NewSet(), err
	}
	defer func() { _ = f.Close() }()
	return Parse(name, f)
}

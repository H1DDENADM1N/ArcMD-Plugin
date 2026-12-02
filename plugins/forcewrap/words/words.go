// Package words parses force-wrap's optional space-side word list.
//
// Like spellcheck, the list lives in a Markdown document: space.read_file only
// accepts sync-eligible paths, so a .txt or .tsv beside the notes is unreachable.
// A fenced ```force-wrap block keeps the document readable as a normal note.
package words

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
	// DefaultDoc is the document read when the setting is empty.
	DefaultDoc = "强制换行词表.md"
	// BlockLang tags the fenced block the parser looks for.
	BlockLang = "force-wrap"
)

// Set is what one list says. Every word is added to the runtime dictionary
// with a weight high enough to beat the stock jieba path.
type Set struct {
	Words    []string
	Warnings []string
}

// LineError is one bad line, with the document line number intact.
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

// Errors collects every bad line in one pass.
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

// Parse reads a list document, or a bare list body for tests and validators.
func Parse(name string, r io.Reader) (*Set, error) {
	src, err := io.ReadAll(r)
	if err != nil {
		return &Set{}, err
	}
	if ext := strings.ToLower(path.Ext(name)); ext == ".md" || ext == ".markdown" {
		body, offset, err := extractBlock(name, string(src))
		if err != nil {
			return &Set{}, err
		}
		return parseWords(name, strings.NewReader(body), offset)
	}
	return parseWords(name, strings.NewReader(string(src)), 0)
}

// extractBlock returns the body of the first ```force-wrap block and the line
// offset to add to parse errors, so they point at the document, not the block.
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
			lang := strings.TrimSpace(strings.TrimPrefix(trimmed, "```"))
			if strings.EqualFold(lang, BlockLang) {
				start = i + 1
			}
			continue
		}
		if strings.HasPrefix(trimmed, "```") {
			return strings.Join(body, "\n"), start, nil
		}
		body = append(body, line)
	}
	if start < 0 {
		return "", 0, fmt.Errorf("words: %s: 没有找到 ```%s 代码块", name, BlockLang)
	}
	return "", 0, fmt.Errorf("words: %s: ```%s 代码块没有闭合", name, BlockLang)
}

func parseWords(name string, r io.Reader, offset int) (*Set, error) {
	s := &Set{}
	var errs Errors
	section := ""
	seen := map[string]int{}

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
		where := n + offset

		if strings.HasPrefix(trimmed, "[") {
			if !strings.HasSuffix(trimmed, "]") {
				errs.add(name, where, "段名缺少右方括号")
				continue
			}
			section = strings.ToLower(strings.TrimSpace(trimmed[1 : len(trimmed)-1]))
			if section != "words" {
				errs.add(name, where, "未知段名 [%s]（只认 [words]）", section)
			}
			continue
		}
		if section != "words" {
			errs.add(name, where, "内容必须写在 [words] 段里")
			continue
		}

		word := strings.TrimSpace(line)
		rs := []rune(word)
		switch {
		case len(rs) < 2:
			errs.add(name, where, "词 %q 至少要有两个字", word)
		case len(rs) > 64:
			errs.add(name, where, "词 %q 太长（最多 64 字）", word)
		case strings.ContainsAny(word, " \t\r\n"):
			errs.add(name, where, "词 %q 里不能有空格或制表符", word)
		default:
			if prev, ok := seen[word]; ok {
				s.Warnings = append(s.Warnings, fmt.Sprintf("%s:%d: 词 %q 与第 %d 行重复，已忽略", name, where, word, prev))
				continue
			}
			seen[word] = where
			s.Words = append(s.Words, word)
		}
	}
	if err := sc.Err(); err != nil {
		return s, err
	}
	sort.Strings(s.Words)
	if len(errs) > 0 {
		return s, errs
	}
	return s, nil
}

// Load reads the list document from fsys. A missing document is not an error:
// most spaces never keep one, and the embedded dictionary is still usable.
func Load(fsys fs.FS, name string) (*Set, error) {
	f, err := fsys.Open(name)
	if err != nil {
		return &Set{}, err
	}
	defer func() { _ = f.Close() }()
	return Parse(name, f)
}

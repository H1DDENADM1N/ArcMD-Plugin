package lint

import (
	"fmt"
	"sort"
	"strings"
)

// Apply applies the fixes carried by ds to text, returning the new text and how
// many fixes it applied. Fixes are applied bottom-up so the line numbers of the
// diagnostics still describe the text they came from.
//
// One pass is not always enough — removing a blank line can make another rule
// fire — so callers run lint, apply, lint again.
func Apply(text string, ds []Diag) (string, int) {
	lines, trailing := splitForFix(text)

	var trailingFix *Fix
	type op struct {
		line int
		kind FixKind
		text string
	}
	var ops []op
	seen := map[string]bool{}
	for _, d := range ds {
		if d.Fix == nil {
			continue
		}
		f := d.Fix
		if f.Kind == FixTrailingNewline {
			trailingFix = f
			continue
		}
		key := fmt.Sprintf("%d|%d|%s", f.Line, f.Kind, f.Text)
		if seen[key] {
			continue
		}
		seen[key] = true
		ops = append(ops, op{f.Line, f.Kind, f.Text})
	}

	sort.SliceStable(ops, func(i, j int) bool {
		if ops[i].line != ops[j].line {
			return ops[i].line > ops[j].line
		}
		// On one line, rewrite it before inserting around it.
		return ops[i].kind < ops[j].kind
	})

	applied := 0
	for _, o := range ops {
		switch o.kind {
		case FixReplace:
			idx := o.line - 1
			if idx < 0 || idx >= len(lines) || lines[idx] == o.text {
				continue
			}
			lines[idx] = o.text
			applied++
		case FixInsertBlankBefore:
			idx := o.line - 1
			if idx < 0 {
				idx = 0
			}
			if idx > len(lines) {
				idx = len(lines)
			}
			if idx > 0 && lines[idx-1] == "" {
				continue // already blank
			}
			lines = append(lines, "")
			copy(lines[idx+1:], lines[idx:])
			lines[idx] = ""
			applied++
		case FixDeleteLine:
			idx := o.line - 1
			if idx < 0 || idx >= len(lines) || strings.TrimSpace(lines[idx]) != "" {
				continue
			}
			lines = append(lines[:idx], lines[idx+1:]...)
			applied++
		}
	}

	var out string
	if len(lines) > 0 {
		out = strings.Join(lines, "\n") + strings.Repeat("\n", trailing)
	} else {
		out = strings.Repeat("\n", trailing)
	}
	if trailingFix != nil {
		want := trailingFix.Text
		out = strings.TrimRight(out, "\n") + want
		if out != text {
			applied++
		}
	}
	return out, applied
}

// splitForFix splits text the way Parse does — no phantom final line — and
// reports how many newlines ended it.
func splitForFix(text string) (lines []string, trailing int) {
	s := strings.ReplaceAll(text, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	for strings.HasSuffix(s, "\n") {
		s = s[:len(s)-1]
		trailing++
	}
	if s == "" {
		return nil, trailing
	}
	return strings.Split(s, "\n"), trailing
}

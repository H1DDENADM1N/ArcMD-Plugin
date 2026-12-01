package sdk

import (
	"strings"
)

// Report builds the Markdown a command returns. ArcMD renders it in a sheet,
// so the builder only produces constructs that render without images or
// interaction: headings, paragraphs, tables, lists and fenced code.

// Table renders a Markdown table, escaping pipes and newlines in cells.
// The first row is the header.
func Table(header []string, rows [][]string) string {
	if len(header) == 0 {
		return ""
	}
	var b strings.Builder
	writeRow := func(cells []string) {
		b.WriteString("|")
		for _, c := range cells {
			b.WriteString(" ")
			b.WriteString(EscapeCell(c))
			b.WriteString(" |")
		}
		b.WriteString("\n")
	}
	writeRow(header)
	b.WriteString("|")
	for range header {
		b.WriteString(" --- |")
	}
	b.WriteString("\n")
	for _, r := range rows {
		writeRow(r)
	}
	return b.String()
}

// EscapeCell makes s safe inside a table cell.
func EscapeCell(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "|", `\|`)
	s = strings.ReplaceAll(s, "\t", " ")
	if len(s) > 200 {
		s = s[:200] + "…"
	}
	return s
}

// Code renders a fenced code block.
func Code(lang, body string) string {
	if lang == "" {
		lang = "text"
	}
	return "```" + lang + "\n" + strings.TrimRight(body, "\n") + "\n```\n"
}

// Plural is a tiny helper for counts in messages.
func Plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

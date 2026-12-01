// Command markdownlint checks the open document against the Markdown rules
// ArcMD does not enforce itself.
//
// The "lint" command is read-only. The "lint-fix" command repairs what can be
// repaired mechanically and writes the file back through the space API, because
// ArcMD does not apply Response.Edits; it refuses to run on a document with
// unsaved changes.
package main

import (
	"fmt"
	"strconv"
	"strings"

	"arcmdplugin/plugins/markdownlint/lint"
	"arcmdplugin/sdk"
)

const maxRows = 300

func main() { sdk.Main(handle) }

func handle(req sdk.Request) (sdk.Response, error) {
	doc, err := req.OpenDocument()
	if err != nil {
		return sdk.Response{}, err
	}
	cfg := configFrom(sdkConfig())
	if req.Command == "lint-fix" || req.Command == "fix" {
		return runFix(req, cfg)
	}
	return runLint(doc.Path, doc.Text, cfg), nil
}

func runLint(path, text string, cfg lint.Config) sdk.Response {
	diags := lint.Run(text, cfg)
	return sdk.Response{
		Markdown: report(path, diags),
		Status:   status(len(diags)),
		Data: map[string]any{
			"problems": len(diags),
			"fixable":  lint.Fixable(diags),
			"rules":    lint.CountByRule(diags),
		},
	}
}

// runFix repairs the file in up to five passes and writes it back. Each pass
// re-lints, because a fix can expose another problem.
func runFix(req sdk.Request, cfg lint.Config) (sdk.Response, error) {
	if req.ActiveSpace == "" {
		return sdk.Response{}, fmt.Errorf("无法确定文档所属的空间")
	}
	doc, _ := req.OpenDocument()
	if doc.Path == "" {
		return sdk.Response{}, fmt.Errorf("文档尚未保存到空间，无法写回")
	}

	data, meta, err := sdk.SpaceRead(req.ActiveSpace, doc.Path)
	if err != nil {
		return sdk.Response{}, fmt.Errorf("读取 %s 失败：%v", doc.Path, err)
	}
	if meta.Dirty {
		return sdk.Response{}, fmt.Errorf("文档有未保存的修改，请先保存再修复")
	}

	original := string(data)
	text := original
	applied := 0
	for pass := 0; pass < 5; pass++ {
		diags := lint.Run(text, cfg)
		next, n := lint.Apply(text, diags)
		if n == 0 || next == text {
			break
		}
		applied += n
		text = next
	}

	if text == original {
		return sdk.Response{
			Markdown: "## Markdown 修复\n\n没有可以自动修复的问题。\n",
			Toast:    "没有可自动修复的问题",
			Status:   "无需修复",
		}, nil
	}

	if _, err := sdk.SpaceWrite(req.ActiveSpace, doc.Path, []byte(text), meta.SHA256, meta.ModTimeUnixNano); err != nil {
		switch {
		case sdk.Is(err, sdk.CodeDirty):
			return sdk.Response{}, fmt.Errorf("文档有未保存的修改，请先保存再修复")
		case sdk.Is(err, sdk.CodeConflict):
			return sdk.Response{}, fmt.Errorf("文档已被其他地方修改，已放弃写回")
		}
		return sdk.Response{}, fmt.Errorf("写回失败：%v", err)
	}

	left := lint.Run(text, cfg)
	var b strings.Builder
	b.WriteString("## Markdown 修复\n\n")
	fmt.Fprintf(&b, "`%s` · 自动修复 %d 处，剩余 %d 处需要手工处理。\n", doc.Path, applied, len(left))
	if len(left) > 0 {
		rows := make([][]string, 0, len(left))
		for i, d := range left {
			if i == maxRows {
				break
			}
			rows = append(rows, []string{strconv.Itoa(d.Line), d.Rule, d.Message})
		}
		b.WriteString("\n")
		b.WriteString(sdk.Table([]string{"行", "规则", "说明"}, rows))
		b.WriteString("\n")
	}
	return sdk.Response{
		Markdown: b.String(),
		Toast:    fmt.Sprintf("已自动修复 %d 处", applied),
		Status:   fmt.Sprintf("修复 %d 处，剩余 %d 处", applied, len(left)),
		Data:     map[string]any{"fixed": applied, "remaining": len(left)},
	}, nil
}

func sdkConfig() map[string]any {
	m, err := sdk.Config()
	if err != nil {
		// Settings are a nicety; a plugin that cannot read them still works.
		return nil
	}
	return m
}

func configFrom(m map[string]any) lint.Config {
	var c lint.Config
	c.Disabled = splitList(text(m["disabled"]))
	if n, err := strconv.Atoi(strings.TrimSpace(text(m["maxLineLength"]))); err == nil {
		c.MaxLineLength = n
	}
	c.ProperNames = splitList(text(m["properNames"]))
	switch v := m["allowHTML"].(type) {
	case bool:
		c.AllowHTML = v
	case string:
		c.AllowHTML = v == "true" || v == "1"
	}
	c.HeadingStyle = strings.TrimSpace(text(m["headingStyle"]))
	c.TablePipeStyle = strings.TrimSpace(text(m["tablePipeStyle"]))
	return c
}

func text(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(t)
	default:
		return fmt.Sprint(t)
	}
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func status(n int) string {
	switch n {
	case 0:
		return "通过"
	case 1:
		return "1 个问题"
	}
	return fmt.Sprintf("%d 个问题", n)
}

func report(path string, diags []lint.Diag) string {
	var b strings.Builder
	b.WriteString("## Markdown 检查\n\n")
	where := path
	if where == "" {
		where = "未保存的文档"
	}
	if len(diags) == 0 {
		fmt.Fprintf(&b, "`%s` · 未发现问题。\n", where)
		return b.String()
	}

	counts := lint.CountByRule(diags)
	fmt.Fprintf(&b, "`%s` · 共 %d 个问题，涉及 %d 条规则。\n\n", where, len(diags), len(counts))

	rows := make([][]string, 0, len(diags))
	for i, d := range diags {
		if i == maxRows {
			break
		}
		rows = append(rows, []string{strconv.Itoa(d.Line), d.Rule, d.Message})
	}
	b.WriteString(sdk.Table([]string{"行", "规则", "说明"}, rows))
	if len(diags) > maxRows {
		fmt.Fprintf(&b, "\n> 另有 %d 个问题未列出。\n", len(diags)-maxRows)
	}
	if n := lint.Fixable(diags); n > 0 {
		fmt.Fprintf(&b, "\n> 其中 %d 处可以自动修复：执行「检查并修复 Markdown」命令。\n", n)
	}

	// A legend for the rules that actually fired, so the report explains itself.
	var legend []string
	for _, r := range lint.Rules() {
		if counts[r.ID] > 0 {
			legend = append(legend, fmt.Sprintf("- `%s`（%d）%s", r.ID, counts[r.ID], r.Desc))
		}
	}
	if len(legend) > 0 {
		b.WriteString("\n### 本次命中的规则\n\n")
		b.WriteString(strings.Join(legend, "\n"))
		b.WriteString("\n")
	}
	return b.String()
}

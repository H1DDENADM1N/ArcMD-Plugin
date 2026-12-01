package checker

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// The block's fixed identity, as docs/spellcheck-spec.md §3 defines it.
const (
	BlockFormat  = "arcmd.spellcheck.patch"
	BlockVersion = 1
	BlockHeading = "## 可应用补丁（spellcheck/v1）"
	NoIssues     = "未发现可确定修复的问题。"
)

// PatchBlock is the JSON a caller copies to an agent or feeds to doc_edit.
type PatchBlock struct {
	Format    string  `json:"format"`
	Version   int     `json:"version"`
	Space     string  `json:"space"`
	Path      string  `json:"path"`
	SHA256    string  `json:"sha256"`
	CheckedAt string  `json:"checkedAt"`
	Total     int     `json:"total"`
	Truncated bool    `json:"truncated"`
	Patches   []Patch `json:"patches"`
}

// Patch is one applicable edit.
type Patch struct {
	ID          string `json:"id"`
	Rule        Rule   `json:"rule"`
	Line        int    `json:"line"`
	Col         int    `json:"col"`
	Old         string `json:"old"`
	New         string `json:"new"`
	Unique      bool   `json:"unique"`
	Occurrences int    `json:"occurrences"`
	Confidence  string `json:"confidence"`
	Note        string `json:"note"`
}

// Block builds the block for the applicable part of the report.
func (r Report) Block() PatchBlock {
	b := PatchBlock{
		Format:    BlockFormat,
		Version:   BlockVersion,
		Space:     r.Space,
		Path:      r.Path,
		SHA256:    r.SHA256,
		CheckedAt: r.CheckedAt,
		Total:     r.Total,
		Truncated: r.Truncated,
		Patches:   []Patch{},
	}
	for _, it := range r.Patches() {
		b.Patches = append(b.Patches, Patch{
			ID:          it.ID,
			Rule:        it.Rule,
			Line:        it.Line,
			Col:         it.Col,
			Old:         it.Old,
			New:         it.New,
			Unique:      it.Unique,
			Occurrences: it.Occurrences,
			Confidence:  it.Confidence,
			Note:        it.Note,
		})
	}
	return b
}

// JSON renders the block the way the sheet shows it.
func (b PatchBlock) JSON() string {
	raw, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(raw)
}

// Stale reports whether the document changed since the check.
func (b PatchBlock) Stale(text string) bool { return Sum(text) != b.SHA256 }

// Markdown renders the report sheet: counts, table, and the patch block when
// there is anything to apply.
func (r Report) Markdown() string {
	var b strings.Builder

	title := r.Path
	if title == "" {
		title = "（未保存的文档）"
	}
	if r.Scope != "" {
		title += "（" + r.Scope + "）"
	}
	fmt.Fprintf(&b, "## 拼写检查：%s\n\n", title)

	if len(r.Items) == 0 {
		b.WriteString(NoIssues + "\n")
		return b.String()
	}

	cjk, latin, pending := 0, 0, 0
	for _, it := range r.Items {
		if hasHan(it.Old) {
			cjk++
		} else {
			latin++
		}
		if !it.Applicable {
			pending++
		}
	}
	fmt.Fprintf(&b, "`中文 %d 处 · 英文 %d 处 · 需确认 %d 处`\n\n", cjk, latin, pending)

	rows := make([][]string, 0, len(r.Items))
	for _, it := range r.Items {
		id := it.ID
		if id == "" {
			id = "—"
		}
		sugg := it.New
		if sugg == "" {
			// Report-only rows have no replacement, but a spelling row usually
			// carries candidates in its note; surface them where people look.
			sugg = suggestionOf(it)
		}
		rows = append(rows, []string{id, fmt.Sprint(it.Line), it.Old, sugg, ruleLabel(it.Rule), statusText(it)})
	}
	b.WriteString(Table([]string{"编号", "行", "现状", "建议", "规则", "置信"}, rows))
	b.WriteString("\n> 代码块、行内代码、链接与 HTML 已跳过；行号仅供定位，补丁按原文匹配。\n")

	if len(r.Patches()) == 0 {
		b.WriteString("\n以上均需人工确认，未生成可应用补丁。\n")
		return b.String()
	}
	fmt.Fprintf(&b, "\n%s\n```json\n%s\n```\n", BlockHeading, r.Block().JSON())
	return b.String()
}

// suggestionOf extracts the candidates a report-only note carries.
func suggestionOf(it Item) string {
	const marker = "建议："
	if i := strings.Index(it.Note, marker); i >= 0 {
		return it.Note[i+len(marker):]
	}
	return "—"
}

func statusText(it Item) string {
	if it.Applicable {
		if it.Confidence == Likely {
			return "需确认后应用"
		}
		return "确定"
	}
	return it.Reason
}

func hasHan(s string) bool {
	for _, r := range s {
		if r >= 0x4E00 && r <= 0x9FFF {
			return true
		}
	}
	return false
}

// Table renders a Markdown table, escaping pipes and newlines.
func Table(header []string, rows [][]string) string {
	var b strings.Builder
	write := func(cells []string) {
		b.WriteString("|")
		for _, c := range cells {
			c = strings.ReplaceAll(c, "\r\n", " ")
			c = strings.ReplaceAll(c, "\n", " ")
			c = strings.ReplaceAll(c, "|", `\|`)
			b.WriteString(" " + c + " |")
		}
		b.WriteString("\n")
	}
	write(header)
	b.WriteString("|")
	for range header {
		b.WriteString(" --- |")
	}
	b.WriteString("\n")
	for _, r := range rows {
		write(r)
	}
	return b.String()
}

// ApplyResult reports what happened to one patch.
type ApplyResult struct {
	ID     string
	OK     bool
	Reason string
}

// Apply is the reference applier: it replaces each patch's old with new from
// the end of the document backwards, exactly as §4 of the spec tells an agent
// to. It exists so C11, C12 and C17 can be tested without a running ArcMD.
func Apply(text string, b PatchBlock) (string, []ApplyResult) {
	type job struct {
		p   Patch
		idx int
	}
	results := make([]ApplyResult, 0, len(b.Patches))
	jobs := make([]job, 0, len(b.Patches))

	for _, p := range b.Patches {
		switch {
		case countOcc(text, p.Old) == 0:
			results = append(results, ApplyResult{ID: p.ID, Reason: "not-found"})
		case countOcc(text, p.Old) > 1:
			results = append(results, ApplyResult{ID: p.ID, Reason: "ambiguous"})
		default:
			jobs = append(jobs, job{p: p, idx: strings.Index(text, p.Old)})
		}
	}

	sort.Slice(jobs, func(i, j int) bool { return jobs[i].idx > jobs[j].idx })
	for _, j := range jobs {
		text = text[:j.idx] + j.p.New + text[j.idx+len(j.p.Old):]
		results = append(results, ApplyResult{ID: j.p.ID, OK: true})
	}
	return text, results
}

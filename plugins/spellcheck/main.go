// Command spellcheck reports term-case, repeated-character, repeated-word and
// full-width findings for the open document, and hands back a patch block the
// user can copy to an agent or feed to `arcmd mcp` doc_edit.
//
// It never edits the document. Response.Edits is dropped by the host today,
// and the spec (docs/spellcheck-spec.md) argues that a spell checker should
// not write anyway: the measured hit rate on real notes is near zero while the
// cost of a wrong rewrite is high.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strconv"
	"strings"
	"time"

	"arcmdplugin/plugins/spellcheck/checker"
	"arcmdplugin/plugins/spellcheck/config"
	"arcmdplugin/plugins/spellcheck/dict"
	"arcmdplugin/plugins/spellcheck/encheck"
	endata "arcmdplugin/plugins/spellcheck/encheck/data"
	"arcmdplugin/sdk"
)

func main() { sdk.Main(handle) }

func handle(req sdk.Request) (sdk.Response, error) {
	doc, err := req.OpenDocument()
	if err != nil {
		return sdk.Response{}, err
	}

	opt := checker.DefaultOptions()
	opt.MaxRows = settingInt("maxRows", 200)
	opt.Words = encheck.New(endata.Aff, endata.Dic)

	// Only the named document is reachable: the host refuses to read paths that
	// are not sync-eligible, so a whole fs.FS over the space is impossible.
	listPath := setting("dictionary", dict.DefaultDoc)
	var layout fs.FS
	if req.ActiveSpace != "" && doc.Path != "" {
		layout = spaceDoc{spaceID: req.ActiveSpace, path: listPath}
	}

	opt, warnings, listErr := config.Load(opt, layout, listPath)

	rep := checker.Check(doc.Text, doc.Path, req.ActiveSpace, opt)
	if req.Command == "check-selection" {
		rep = restrictToSelection(rep, doc)
	}

	resp := sdk.Response{
		Markdown: rep.Markdown(),
		Status:   summary(rep),
		Data: map[string]any{
			"total":    rep.Total,
			"patches":  len(rep.Patches()),
			"findings": len(rep.Items),
		},
	}
	if len(rep.Items) == 0 {
		resp.Toast = "未发现问题"
	} else {
		resp.Toast = summary(rep)
	}
	if notes := notices(warnings, listErr); notes != "" {
		resp.Markdown += notes
	}
	return resp, nil
}

// restrictToSelection narrows the report to what the user selected.
//
// The host reports positions in UTF-16 code units (document.Len), not bytes, so
// they are converted before filtering. A collapsed selection is not treated as
// an error: clicking into the plugin UI loses the highlight, and checking the
// whole document with a note beats reporting nothing.
func restrictToSelection(rep checker.Report, doc *sdk.Document) checker.Report {
	start := checker.UTF16ToByte(doc.Text, doc.Selection.Start)
	end := checker.UTF16ToByte(doc.Text, doc.Selection.End)
	if start >= end {
		rep.Scope = "未取到选区，已检查整篇"
		return rep
	}
	first, last := checker.ScopeLines(doc.Text, start, end)
	rep = rep.Restrict(doc.Text, start, end)
	rep.Scope = fmt.Sprintf("选区 第 %d–%d 行", first, last)
	return rep
}

func setting(name, fallback string) string {
	cfg, err := sdk.Config()
	if err != nil {
		return fallback
	}
	if s, ok := cfg[name].(string); ok && strings.TrimSpace(s) != "" {
		return strings.TrimSpace(s)
	}
	return fallback
}

func settingInt(name string, fallback int) int {
	n, err := strconv.Atoi(setting(name, ""))
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func summary(rep checker.Report) string {
	if len(rep.Items) == 0 {
		return "未发现问题"
	}
	certain, likely := 0, 0
	for _, p := range rep.Patches() {
		if p.Confidence == checker.Likely {
			likely++
			continue
		}
		certain++
	}
	pending := rep.Total - certain - likely

	switch {
	case likely == 0 && pending == 0:
		return fmt.Sprintf("%d 处可应用", certain)
	case pending == 0:
		return fmt.Sprintf("%d 处可应用 · %d 处需确认", certain, likely)
	case certain+likely == 0:
		return fmt.Sprintf("%d 处需人工", pending)
	default:
		return fmt.Sprintf("%d 处可应用 · %d 处需确认 · %d 处需人工", certain, likely, pending)
	}
}

// notices renders word-list problems under the report. Silently checking
// against a stale list would be worse than saying what is broken.
func notices(warnings []string, err error) string {
	if len(warnings) == 0 && err == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n---\n\n### 词表\n\n")
	for _, w := range warnings {
		fmt.Fprintf(&b, "- %s\n", w)
	}
	if err != nil {
		fmt.Fprintf(&b, "- **读取词表失败**：%v\n", err)
		b.WriteString("\n> 报告仍然基于内嵌默认词表；修好词表后重新运行即可。\n")
	}
	return b.String()
}

// spaceDoc is an fs.FS exposing exactly one file read through space.read_file.
// The host will not list .arcmd or read non-document paths, so the plugin asks
// for the one path it knows instead of walking a tree.
type spaceDoc struct {
	spaceID string
	path    string
}

func (s spaceDoc) Open(name string) (fs.File, error) {
	if name != s.path {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	data, _, err := sdk.SpaceRead(s.spaceID, name)
	if err != nil {
		if sdk.Is(err, sdk.CodeNotFound) {
			return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
		}
		if sdk.Is(err, sdk.CodePermissionDenied) {
			return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrPermission}
		}
		return nil, &fs.PathError{Op: "open", Path: name, Err: err}
	}
	return &memFile{name: name, r: bytes.NewReader(data), size: int64(len(data))}, nil
}

// memFile is the minimal fs.File over a byte slice.
type memFile struct {
	name string
	r    *bytes.Reader
	size int64
}

func (f *memFile) Read(p []byte) (int, error) {
	n, err := f.r.Read(p)
	if errors.Is(err, io.EOF) && n > 0 {
		return n, nil
	}
	return n, err
}

func (f *memFile) Close() error { return nil }

func (f *memFile) Stat() (fs.FileInfo, error) { return fileInfo{f}, nil }

type fileInfo struct{ f *memFile }

func (i fileInfo) Name() string       { return i.f.name }
func (i fileInfo) Size() int64        { return i.f.size }
func (i fileInfo) Mode() fs.FileMode  { return 0o444 }
func (i fileInfo) ModTime() time.Time { return time.Time{} }
func (i fileInfo) IsDir() bool        { return false }
func (i fileInfo) Sys() any           { return nil }

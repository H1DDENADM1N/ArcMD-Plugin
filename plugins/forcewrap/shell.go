package main

import (
	"fmt"
	"io/fs"
	"strconv"
	"strings"

	"arcmdplugin/plugins/forcewrap/config"
	"arcmdplugin/plugins/forcewrap/dict"
	"arcmdplugin/plugins/forcewrap/words"
	"arcmdplugin/plugins/forcewrap/wrap"
	"arcmdplugin/sdk"
)

// previewRows caps the diff shown in a preview response.
const previewRows = 10

// deps is the seam that lets the shell be tested natively: sdk's host calls
// only work inside a wasm plugin, while run itself is ordinary Go.
type deps struct {
	config     func() (map[string]any, error)
	read       func(spaceID, path string) ([]byte, sdk.SpaceFileMeta, error)
	write      func(spaceID, path string, data []byte, sha string, modTime int64) (sdk.SpaceFileMeta, error)
	dictionary func(spaceID, path string) (*dict.Dict, []string, error)
	transform  func(string, wrap.Options) wrap.Result
}

func realDeps() deps {
	return deps{
		config:     sdk.Config,
		read:       sdk.SpaceRead,
		write:      sdk.SpaceWrite,
		dictionary: loadDictionary,
		transform:  wrap.Transform,
	}
}

func loadDictionary(spaceID, path string) (*dict.Dict, []string, error) {
	var layout fs.FS
	if spaceID != "" {
		layout = spaceDoc{spaceID: spaceID, path: path}
	}
	return config.Load(layout, path)
}

func run(req sdk.Request, d deps) (sdk.Response, error) {
	doc, err := req.OpenDocument()
	if err != nil {
		return sdk.Response{}, err
	}
	if req.ActiveSpace == "" {
		return sdk.Response{}, fmt.Errorf("无法确定文档所属的空间")
	}
	if doc.Path == "" {
		return sdk.Response{}, fmt.Errorf("文档尚未保存到空间，无法写回")
	}

	preview := req.Command == "preview" || req.ArgBool("dryRun")

	// req.Document.Text is ExportMarkdown(Committed()) — normalized, not the
	// bytes on disk. All wrapping starts from the file read below so the
	// write-back cannot silently reformat the rest of the document.
	src, meta, err := d.read(req.ActiveSpace, doc.Path)
	if err != nil {
		return sdk.Response{}, fmt.Errorf("读取 %s 失败：%v", doc.Path, err)
	}
	if !preview && meta.Dirty {
		return sdk.Response{}, fmt.Errorf("文档有未保存的修改，请先保存再强制换行")
	}

	cfg, _ := d.config()
	opt := optionsFrom(cfg)
	dictPath := settingString(cfg, "dictionary")
	if dictPath == "" {
		dictPath = words.DefaultDoc
	}
	seg, warnings, dictErr := d.dictionary(req.ActiveSpace, dictPath)
	if seg == nil {
		return sdk.Response{}, fmt.Errorf("词典未能加载：%v", dictErr)
	}
	if dictErr != nil {
		warnings = append(warnings, fmt.Sprintf("词表读取失败：%v", dictErr))
	}
	opt.Dict = seg
	finish := func(resp sdk.Response) sdk.Response { return withWarnings(resp, warnings) }

	res := d.transform(string(src), opt)
	if preview {
		return finish(previewResponse(doc.Path, opt, res)), nil
	}

	if res.BreaksInserted == 0 {
		toast := "没有需要换行的正文行，无需调整"
		if res.OverlongTokens > 0 {
			toast = fmt.Sprintf("没有可断行的位置；%d 个超长词未被拆开", res.OverlongTokens)
		}
		return finish(sdk.Response{
			Toast:  toast,
			Status: "无需调整",
			Data:   reportData(doc.Path, opt, res),
		}), nil
	}
	if res.Text == string(src) {
		return sdk.Response{}, fmt.Errorf("断行结果不一致：报告了换行但未改动文本")
	}

	if _, err := d.write(req.ActiveSpace, doc.Path, []byte(res.Text), meta.SHA256, meta.ModTimeUnixNano); err != nil {
		switch {
		case sdk.Is(err, sdk.CodeDirty):
			return sdk.Response{}, fmt.Errorf("文档有未保存的修改，请先保存再强制换行")
		case sdk.Is(err, sdk.CodeConflict):
			return sdk.Response{}, fmt.Errorf("文档已被其他地方修改，已放弃写回")
		}
		return sdk.Response{}, fmt.Errorf("写回失败：%v", err)
	}

	return finish(sdk.Response{
		Toast:  changeSummary(res),
		Status: changeSummary(res),
		Data:   reportData(doc.Path, opt, res),
	}), nil
}

func changeSummary(res wrap.Result) string {
	s := fmt.Sprintf("已为 %d 行插入 %d 个换行", len(res.Changes), res.BreaksInserted)
	if res.OverlongTokens > 0 {
		s += fmt.Sprintf("；%d 个超长词未拆开", res.OverlongTokens)
	}
	return s
}

func reportData(path string, opt wrap.Options, res wrap.Result) map[string]any {
	extra := 0
	if opt.Dict != nil {
		extra = opt.Dict.ExtraWords()
	}
	return map[string]any{
		"path":            path,
		"dictionaryWords": extra,
		"maxChars":        opt.MaxChars,
		"countBy":         opt.CountBy,
		"breakMode":       opt.BreakMode,
		"skipStructural":  opt.SkipStructural,
		"linesChanged":    len(res.Changes),
		"breaksInserted":  res.BreaksInserted,
		"overlongTokens":  res.OverlongTokens,
	}
}

func previewResponse(path string, opt wrap.Options, res wrap.Result) sdk.Response {
	var b strings.Builder
	b.WriteString("## 强制换行预览\n\n")
	if res.BreaksInserted == 0 {
		fmt.Fprintf(&b, "`%s` · 每行上限 %d（%s），没有需要换行的正文行。\n", path, opt.MaxChars, countLabel(opt.CountBy))
		if res.OverlongTokens > 0 {
			fmt.Fprintf(&b, "\n> 有 %d 个超长词无法在不拆词的前提下断行。\n", res.OverlongTokens)
		}
		return sdk.Response{
			Markdown: b.String(),
			Status:   "无需调整",
			Data:     reportData(path, opt, res),
		}
	}

	fmt.Fprintf(&b, "`%s` · 每行上限 %d（%s），%d 行将插入 %d 个换行（未写入文件）。\n\n",
		path, opt.MaxChars, countLabel(opt.CountBy), len(res.Changes), res.BreaksInserted)
	rows := make([][]string, 0, previewRows)
	for i, ch := range res.Changes {
		if i >= previewRows {
			break
		}
		rows = append(rows, []string{strconv.Itoa(ch.Line), ch.Before, ch.After})
	}
	b.WriteString(sdk.Table([]string{"行", "现在", "调整后"}, rows))
	if len(res.Changes) > len(rows) {
		fmt.Fprintf(&b, "\n… 另有 %d 行未展示\n", len(res.Changes)-len(rows))
	}
	if res.OverlongTokens > 0 {
		fmt.Fprintf(&b, "\n> 有 %d 个超长词无法在不拆词的前提下断行。\n", res.OverlongTokens)
	}
	b.WriteString("\n> 执行「强制换行」命令才会写回文件。\n")

	return sdk.Response{
		Markdown: b.String(),
		Status:   fmt.Sprintf("预览 %d 行", len(res.Changes)),
		Data:     reportData(path, opt, res),
	}
}

func countLabel(countBy string) string {
	if countBy == wrap.CountCodePoints {
		return "Unicode 码点"
	}
	return "显示宽度"
}

// optionsFrom falls back to the manifest defaults when a setting is missing or
// invalid, so a bad stored value can never turn into an empty line limit.
func optionsFrom(cfg map[string]any) wrap.Options {
	opt := wrap.DefaultOptions()
	if cfg == nil {
		return opt
	}

	if s := settingString(cfg, "maxChars"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 && n <= 10000 {
			opt.MaxChars = n
		}
	}
	switch s := settingString(cfg, "countBy"); s {
	case wrap.CountDisplayWidth, wrap.CountCodePoints:
		opt.CountBy = s
	}
	switch s := settingString(cfg, "breakMode"); s {
	case wrap.BreakHard, wrap.BreakBackslash, wrap.BreakSoft:
		opt.BreakMode = s
	}
	switch v := cfg["skipStructural"].(type) {
	case bool:
		opt.SkipStructural = v
	case string:
		if b, err := strconv.ParseBool(strings.TrimSpace(v)); err == nil {
			opt.SkipStructural = b
		}
	}
	return opt
}

func settingString(cfg map[string]any, key string) string {
	s, _ := cfg[key].(string)
	return strings.TrimSpace(s)
}

// withWarnings appends word-list problems to the response. The command still
// runs: a broken list must never be an excuse to skip wrapping silently.
func withWarnings(resp sdk.Response, warnings []string) sdk.Response {
	if len(warnings) == 0 {
		return resp
	}
	var b strings.Builder
	if resp.Markdown != "" {
		b.WriteString(resp.Markdown)
		if !strings.HasSuffix(resp.Markdown, "\n") {
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	b.WriteString("### 词表\n\n")
	for _, w := range warnings {
		fmt.Fprintf(&b, "- %s\n", w)
	}
	resp.Markdown = b.String()
	return resp
}

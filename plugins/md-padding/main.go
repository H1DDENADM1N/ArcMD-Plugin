// Command md-padding inserts the spaces Chinese typography wants between CJK
// and Latin text. It edits the whole file through the space API, because
// ArcMD does not yet apply Response.Edits: it refuses to run on a document
// with unsaved changes, and writes with the sha256 it read so a concurrent
// edit is a conflict rather than a lost change.
package main

import (
	"fmt"
	"strconv"
	"strings"

	"arcmdplugin/plugins/md-padding/pangu"
	"arcmdplugin/sdk"
)

func main() { sdk.Main(handle) }

func handle(req sdk.Request) (sdk.Response, error) {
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

	data, meta, err := sdk.SpaceRead(req.ActiveSpace, doc.Path)
	if err != nil {
		return sdk.Response{}, fmt.Errorf("读取 %s 失败：%v", doc.Path, err)
	}
	if meta.Dirty {
		return sdk.Response{}, fmt.Errorf("文档有未保存的修改，请先保存再排版")
	}

	opts := pangu.Options{IgnoreWords: ignoreWords()}
	padded, added := pangu.Pad(string(data), opts)

	if req.Command == "preview" || req.ArgBool("dryRun") {
		return preview(doc.Path, string(data), padded, added), nil
	}
	if added == 0 {
		return sdk.Response{Toast: "中英文之间已有空格，无需调整", Status: "无需调整"}, nil
	}

	if _, err := sdk.SpaceWrite(req.ActiveSpace, doc.Path, []byte(padded), meta.SHA256, meta.ModTimeUnixNano); err != nil {
		switch {
		case sdk.Is(err, sdk.CodeDirty):
			return sdk.Response{}, fmt.Errorf("文档有未保存的修改，请先保存再排版")
		case sdk.Is(err, sdk.CodeConflict):
			return sdk.Response{}, fmt.Errorf("文档已被其他地方修改，已放弃写回")
		}
		return sdk.Response{}, fmt.Errorf("写回失败：%v", err)
	}

	return sdk.Response{
		Toast:  fmt.Sprintf("已在 %d 处补上空格", added),
		Status: fmt.Sprintf("已排版 %d 处", added),
		Data:   map[string]any{"inserted": added},
	}, nil
}

func ignoreWords() []string {
	m, err := sdk.Config()
	if err != nil {
		return nil
	}
	raw, _ := m["ignoreWords"].(string)
	var out []string
	for _, w := range strings.Split(raw, ",") {
		if w = strings.TrimSpace(w); w != "" {
			out = append(out, w)
		}
	}
	return out
}

// preview shows what would change without writing anything: the counts, and
// the first few lines whose spacing differs.
func preview(path, before, after string, added int) sdk.Response {
	var b strings.Builder
	b.WriteString("## 中英文排版预览\n\n")
	if added == 0 {
		fmt.Fprintf(&b, "`%s` · 中英文之间已有空格，无需调整。\n", path)
		return sdk.Response{Markdown: b.String(), Status: "无需调整"}
	}
	fmt.Fprintf(&b, "`%s` · 将补上 %d 个空格（未写入文件）。\n\n", path, added)

	oldLines := strings.Split(before, "\n")
	newLines := strings.Split(after, "\n")
	rows := make([][]string, 0, 10)
	for i := 0; i < len(oldLines) && i < len(newLines) && len(rows) < 10; i++ {
		if oldLines[i] == newLines[i] {
			continue
		}
		rows = append(rows, []string{strconv.Itoa(i + 1), oldLines[i], newLines[i]})
	}
	if len(rows) > 0 {
		b.WriteString(sdk.Table([]string{"行", "现在", "调整后"}, rows))
	}
	b.WriteString("\n> 执行「中英文排版」命令才会写回文件。\n")
	return sdk.Response{Markdown: b.String(), Status: fmt.Sprintf("预览 %d 处", added)}
}

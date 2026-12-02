package main

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"arcmdplugin/plugins/blind_watermark/wm"
	"arcmdplugin/sdk"
)

type writeCall struct {
	spaceID string
	path    string
	data    string
	sha     string
	modTime int64
}

type fakeDeps struct {
	cfg     map[string]any
	secrets map[string]string
	src     string
	meta    sdk.SpaceFileMeta
	writeFn func(string, string, []byte, string, int64) (sdk.SpaceFileMeta, error)
	writes  []writeCall
}

func newFake(src string) *fakeDeps {
	return &fakeDeps{
		cfg:     map[string]any{},
		secrets: map[string]string{},
		src:     src,
		meta:    sdk.SpaceFileMeta{Path: "notes/a.md", SHA256: "sha-1", ModTimeUnixNano: 7},
	}
}

func (f *fakeDeps) deps() deps {
	return deps{
		config: func() (map[string]any, error) { return f.cfg, nil },
		secret: func(key string) (string, error) { return f.secrets[key], nil },
		read: func(string, string) ([]byte, sdk.SpaceFileMeta, error) {
			b := []byte(f.src)
			m := f.meta
			m.Size = int64(len(b))
			return b, m, nil
		},
		write: func(spaceID, path string, data []byte, sha string, modTime int64) (sdk.SpaceFileMeta, error) {
			f.writes = append(f.writes, writeCall{spaceID, path, string(data), sha, modTime})
			if f.writeFn != nil {
				return f.writeFn(spaceID, path, data, sha, modTime)
			}
			f.src = string(data)
			return f.meta, nil
		},
	}
}

func reqFor(cmd, text string) sdk.Request {
	return sdk.Request{
		Command:     cmd,
		ActiveSpace: "main",
		Document:    &sdk.Document{Path: "notes/a.md", Text: text},
	}
}

func TestLoadOptionsFallsBackToDefaults(t *testing.T) {
	f := newFake("")
	f.secrets["password"] = "pw"
	opt, err := loadOptions(nil, f.deps().secret)
	if err != nil {
		t.Fatalf("loadOptions: %v", err)
	}
	if opt.Password != "pw" || opt.OldPassword != "" || opt.ParsePassword != "" || opt.Position != wm.AtEnd {
		t.Fatalf("options = %+v", opt)
	}
	if resolvedOldPassword(opt) != "pw" {
		t.Fatalf("resolved old password = %q", resolvedOldPassword(opt))
	}
	if opt.Verify || opt.Force || opt.Plain != "" {
		t.Fatalf("unexpected options = %+v", opt)
	}
}

func TestLoadOptionsUsesOldPasswordAndSelect(t *testing.T) {
	f := newFake("")
	f.cfg = map[string]any{
		"watermark":   "水印值",
		"position":    "random",
		"verifyPlain": true,
		"force":       "true",
	}
	f.secrets["password"] = "new"
	f.secrets["oldPassword"] = "old"
	f.secrets["parsePassword"] = "sender"
	opt, err := loadOptions(f.cfg, f.deps().secret)
	if err != nil {
		t.Fatalf("loadOptions: %v", err)
	}
	if opt.Plain != "水印值" || opt.Position != wm.AtRandom || !opt.Verify || !opt.Force {
		t.Fatalf("options = %+v", opt)
	}
	if opt.Password != "new" || opt.OldPassword != "old" || opt.ParsePassword != "sender" {
		t.Fatalf("passwords = %q / %q / %q", opt.Password, opt.OldPassword, opt.ParsePassword)
	}
}

func TestParseUsesDedicatedPassword(t *testing.T) {
	src, err := wm.Add("原文", "对方水印", []byte("sender"), wm.AtEnd)
	if err != nil {
		t.Fatalf("fixture: %v", err)
	}
	f := newFake(src)
	f.secrets["password"] = "mine"
	f.secrets["parsePassword"] = "sender"
	res, err := run(reqFor("parse", src), f.deps())
	if err != nil {
		t.Fatalf("parse with dedicated password: %v", err)
	}
	if !strings.Contains(res.Markdown, "对方水印") {
		t.Fatalf("parse markdown = %q", res.Markdown)
	}
	if res.Data["parsePasswordSet"] != true {
		t.Fatalf("data = %v", res.Data)
	}
	raw, _ := json.Marshal(res)
	if strings.Contains(string(raw), "sender") {
		t.Fatalf("response leaked the parse password: %s", raw)
	}

	delete(f.secrets, "parsePassword")
	res, err = run(reqFor("parse", src), f.deps())
	if err != nil {
		t.Fatalf("parse with stored password: %v", err)
	}
	if !strings.Contains(res.Markdown, "未找到可解码的水印") {
		t.Fatalf("stored password decoded someone else's watermark: %q", res.Markdown)
	}
	if !strings.Contains(res.Markdown, "解析密码") {
		t.Fatalf("failure did not explain the input flow: %q", res.Markdown)
	}
}

func TestAddRequiresNonEmptyPasswordAndPlaintext(t *testing.T) {
	f := newFake("正文\n")
	f.cfg = map[string]any{"watermark": "值"}
	if _, err := run(reqFor("add", "正文\n"), f.deps()); err == nil || !strings.Contains(err.Error(), "密码") {
		t.Fatalf("missing password: err = %v", err)
	}
	f.secrets["password"] = "pw"
	f.cfg["watermark"] = ""
	if _, err := run(reqFor("add", "正文\n"), f.deps()); err == nil || !strings.Contains(err.Error(), "明文") {
		t.Fatalf("missing plaintext: err = %v", err)
	}
	if len(f.writes) != 0 {
		t.Fatalf("wrote %d files on invalid input", len(f.writes))
	}
}

func TestParseAndDeleteAcceptEmptyPassword(t *testing.T) {
	f := newFake("正文\n")
	f.cfg = map[string]any{"watermark": "值"}
	res, err := run(reqFor("parse", "正文\n"), f.deps())
	if err != nil || !strings.Contains(res.Markdown, "未找到可解码的水印") {
		t.Fatalf("parse: res=%+v err=%v", res, err)
	}
	res, err = run(reqFor("delete", "正文\n"), f.deps())
	if err != nil || res.Toast != "未发现可删除的水印" {
		t.Fatalf("delete: res=%+v err=%v", res, err)
	}
	if len(f.writes) != 0 {
		t.Fatalf("wrote %d files on no-op commands", len(f.writes))
	}
}

func TestAddWritesWholeFileWithShaGuard(t *testing.T) {
	f := newFake("原文\n")
	f.cfg = map[string]any{"watermark": "版权所有", "position": "end"}
	f.secrets["password"] = "pw"
	res, err := run(reqFor("add", "原文\n"), f.deps())
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(f.writes) != 1 {
		t.Fatalf("writes = %d", len(f.writes))
	}
	w := f.writes[0]
	if w.sha != "sha-1" || w.modTime != 7 || w.spaceID != "main" || w.path != "notes/a.md" {
		t.Fatalf("write guard = %+v", w)
	}
	if !strings.HasPrefix(w.data, "原文\n") || w.data == "原文\n" {
		t.Fatalf("written data = %q", w.data)
	}
	data := res.Data
	if data["passwordSet"] != true || data["plainBytes"] != len([]byte("版权所有")) {
		t.Fatalf("data = %v", res.Data)
	}
	raw, _ := json.Marshal(res)
	if strings.Contains(string(raw), "版权所有") || strings.Contains(string(raw), "pw") {
		t.Fatalf("response leaked password or plaintext: %s", raw)
	}
}

func TestAddRefusesDirtyDocument(t *testing.T) {
	f := newFake("原文\n")
	f.meta.Dirty = true
	f.cfg = map[string]any{"watermark": "值"}
	f.secrets["password"] = "pw"
	if _, err := run(reqFor("add", "原文\n"), f.deps()); err == nil || !strings.Contains(err.Error(), "请先保存") {
		t.Fatalf("dirty add: err = %v", err)
	}
	if len(f.writes) != 0 {
		t.Fatalf("wrote %d files on a dirty document", len(f.writes))
	}
}

func TestParseWorksOnDirtyDocumentWithoutWriting(t *testing.T) {
	f := newFake("正文\n")
	f.meta.Dirty = true
	f.cfg = map[string]any{"watermark": "值"}
	f.secrets["password"] = "pw"
	if _, err := run(reqFor("parse", "正文\n"), f.deps()); err != nil {
		t.Fatalf("parse on dirty document: %v", err)
	}
	if len(f.writes) != 0 {
		t.Fatalf("parse wrote %d files", len(f.writes))
	}
}

func TestDryRunDoesNotWrite(t *testing.T) {
	f := newFake("原文\n")
	f.cfg = map[string]any{"watermark": "值"}
	f.secrets["password"] = "pw"
	req := reqFor("add", "原文\n")
	req.Args = map[string]any{"dryRun": true}
	if _, err := run(req, f.deps()); err != nil {
		t.Fatalf("dry run: %v", err)
	}
	if len(f.writes) != 0 {
		t.Fatalf("dry run wrote %d files", len(f.writes))
	}
}

func TestWriteErrorsAreExplained(t *testing.T) {
	for _, tc := range []struct {
		code string
		want string
	}{
		{sdk.CodeDirty, "请先保存"},
		{sdk.CodeConflict, "其他地方修改"},
	} {
		f := newFake("原文\n")
		f.cfg = map[string]any{"watermark": "值"}
		f.secrets["password"] = "pw"
		f.writeFn = func(string, string, []byte, string, int64) (sdk.SpaceFileMeta, error) {
			return sdk.SpaceFileMeta{}, &sdk.Error{Op: "space.write_file", Code: tc.code, Message: "nope"}
		}
		_, err := run(reqFor("add", "原文\n"), f.deps())
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("code %s: err = %v", tc.code, err)
		}
	}
}

func TestUpdateNeedsOldPasswordUnlessForced(t *testing.T) {
	src, err := wm.Add("原文", "旧值", []byte("old"), wm.AtEnd)
	if err != nil {
		t.Fatalf("fixture: %v", err)
	}
	f := newFake(src)
	f.cfg = map[string]any{"watermark": "新值"}
	f.secrets["password"] = "new"
	f.secrets["oldPassword"] = "wrong"
	if _, err := run(reqFor("update", src), f.deps()); err == nil || !strings.Contains(err.Error(), "旧水印") {
		t.Fatalf("update without a valid old password: err = %v", err)
	}
	f.cfg["force"] = true
	if _, err := run(reqFor("update", src), f.deps()); err != nil {
		t.Fatalf("forced update: %v", err)
	}
	if got := wm.Scan(f.src, [][]byte{[]byte("new")}, ""); len(got) != 1 || got[0].Plain != "新值" {
		t.Fatalf("updated watermark = %+v", got)
	}
}

func TestDeleteOnlyRemovesDecodableRuns(t *testing.T) {
	good := wm.Render([]byte("pw"), "正确")
	bad := wm.Render([]byte("other"), "无关")
	f := newFake("甲" + good + "乙" + bad + "丙")
	f.secrets["password"] = "pw"
	res, err := run(reqFor("delete", "甲"+good+"乙"+bad+"丙"), f.deps())
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(f.src, bad) || strings.Contains(f.src, good) {
		t.Fatalf("delete result = %q", f.src)
	}
	if res.Data["chars"] != len([]rune(good)) {
		t.Fatalf("data = %v", res.Data)
	}
}

func TestMutatingCommandNeedsSavedDocument(t *testing.T) {
	f := newFake("原文")
	f.cfg = map[string]any{"watermark": "值"}
	f.secrets["password"] = "pw"
	req := sdk.Request{Command: "add", Document: &sdk.Document{Path: "notes/a.md", Text: "原文"}}
	if _, err := run(req, f.deps()); err == nil || !strings.Contains(err.Error(), "空间") {
		t.Fatalf("missing space: err = %v", err)
	}
}

func TestParseWithoutSpaceUsesRequestText(t *testing.T) {
	f := newFake("")
	f.cfg = map[string]any{"watermark": "值"}
	f.secrets["password"] = "pw"
	text := "外部文档" + wm.Render([]byte("pw"), "值")
	req := sdk.Request{Command: "parse", Document: &sdk.Document{Text: text}}
	res, err := run(req, f.deps())
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if !strings.Contains(res.Markdown, "解出 1 段水印") {
		t.Fatalf("markdown = %q", res.Markdown)
	}
	if len(f.writes) != 0 {
		t.Fatalf("parse wrote %d files", len(f.writes))
	}
}

func TestSecretReadErrorIsReported(t *testing.T) {
	f := newFake("原文")
	d := f.deps()
	d.secret = func(string) (string, error) { return "", errors.New("locked") }
	if _, err := run(reqFor("parse", "原文"), d); err == nil || !strings.Contains(err.Error(), "密码") {
		t.Fatalf("secret error: %v", err)
	}
}

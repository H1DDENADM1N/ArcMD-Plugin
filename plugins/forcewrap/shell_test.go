package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"arcmdplugin/plugins/forcewrap/config"
	"arcmdplugin/plugins/forcewrap/dict"
	"arcmdplugin/plugins/forcewrap/wrap"
	"arcmdplugin/sdk"
)

func testDeps() deps {
	seg, _, err := config.Load(nil, "")
	if err != nil {
		panic(err)
	}
	return deps{
		config: func() (map[string]any, error) { return map[string]any{}, nil },
		read: func(spaceID, path string) ([]byte, sdk.SpaceFileMeta, error) {
			return []byte("source line\n"), sdk.SpaceFileMeta{Path: path, SHA256: "sha-1", ModTimeUnixNano: 42}, nil
		},
		write: func(spaceID, path string, data []byte, sha string, modTime int64) (sdk.SpaceFileMeta, error) {
			return sdk.SpaceFileMeta{Path: path}, nil
		},
		dictionary: func(spaceID, path string) (*dict.Dict, []string, error) {
			return seg, nil, nil
		},
		transform: wrap.Transform,
	}
}

func testRequest(command string) sdk.Request {
	return sdk.Request{
		Command:     command,
		ActiveSpace: "main",
		Document: &sdk.Document{
			Path: "notes/a.md",
			Text: "normalized line\n",
		},
	}
}

func changedResult() wrap.Result {
	return wrap.Result{
		Text:           "first line  \nsecond line\n",
		Changes:        []wrap.Change{{Line: 1, Before: "first line second line", After: "first line  \nsecond line"}},
		BreaksInserted: 1,
	}
}

func TestLoadOptionsDefaults(t *testing.T) {
	got := optionsFrom(map[string]any{})
	if want := wrap.DefaultOptions(); got != want {
		t.Fatalf("options = %+v, want %+v", got, want)
	}
}

func TestLoadOptionsOverrides(t *testing.T) {
	cfg := map[string]any{
		"maxChars":       "120",
		"countBy":        "codePoints",
		"breakMode":      "backslash",
		"skipStructural": false,
	}
	got := optionsFrom(cfg)
	want := wrap.Options{MaxChars: 120, CountBy: wrap.CountCodePoints, BreakMode: wrap.BreakBackslash, SkipStructural: false}
	if got != want {
		t.Fatalf("options = %+v, want %+v", got, want)
	}
}

func TestLoadOptionsIgnoresBadValues(t *testing.T) {
	cfg := map[string]any{
		"maxChars":       "0",
		"countBy":        "bytes",
		"breakMode":      "magic",
		"skipStructural": "maybe",
	}
	got := optionsFrom(cfg)
	if want := wrap.DefaultOptions(); got != want {
		t.Fatalf("options = %+v, want %+v", got, want)
	}
}

func TestRunWritesWithReadSHA(t *testing.T) {
	d := testDeps()
	d.transform = func(string, wrap.Options) wrap.Result { return changedResult() }
	var gotPath, gotSpace, gotSHA, gotData string
	var gotMod int64
	calls := 0
	d.write = func(spaceID, path string, data []byte, sha string, modTime int64) (sdk.SpaceFileMeta, error) {
		calls++
		gotSpace, gotPath, gotData, gotSHA, gotMod = spaceID, path, string(data), sha, modTime
		return sdk.SpaceFileMeta{}, nil
	}

	resp, err := run(testRequest("wrap"), d)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if calls != 1 || gotSpace != "main" || gotPath != "notes/a.md" || gotSHA != "sha-1" || gotMod != 42 {
		t.Fatalf("write = (%q, %q, %q, %d), calls=%d", gotSpace, gotPath, gotSHA, gotMod, calls)
	}
	if gotData != changedResult().Text {
		t.Errorf("written data = %q, want %q", gotData, changedResult().Text)
	}
	if !strings.Contains(resp.Toast, "1 行") || !strings.Contains(resp.Toast, "1 个换行") {
		t.Errorf("toast = %q, want line and break counts", resp.Toast)
	}
	if got := resp.Data["breaksInserted"]; got != 1 {
		t.Errorf("data.breaksInserted = %v, want 1", got)
	}
}

func TestRunPassesSettingsToEngine(t *testing.T) {
	d := testDeps()
	d.config = func() (map[string]any, error) {
		return map[string]any{"maxChars": "60", "breakMode": "soft"}, nil
	}
	var got wrap.Options
	d.transform = func(_ string, opt wrap.Options) wrap.Result {
		got = opt
		return wrap.Result{Text: "source line\n"}
	}
	if _, err := run(testRequest("wrap"), d); err != nil {
		t.Fatalf("run: %v", err)
	}
	if got.Dict == nil || got.MaxChars != 60 || got.BreakMode != wrap.BreakSoft || got.CountBy != wrap.CountDisplayWidth || !got.SkipStructural {
		t.Fatalf("engine options = %+v", got)
	}
}

func TestRunPreviewDoesNotWrite(t *testing.T) {
	for _, tc := range []struct {
		name string
		req  sdk.Request
	}{
		{name: "preview command", req: testRequest("preview")},
		{name: "dryRun arg", req: func() sdk.Request {
			r := testRequest("wrap")
			r.Args = map[string]any{"dryRun": true}
			return r
		}()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := testDeps()
			d.transform = func(string, wrap.Options) wrap.Result { return changedResult() }
			wrote := false
			d.write = func(string, string, []byte, string, int64) (sdk.SpaceFileMeta, error) {
				wrote = true
				return sdk.SpaceFileMeta{}, nil
			}
			resp, err := run(tc.req, d)
			if err != nil {
				t.Fatalf("run: %v", err)
			}
			if wrote {
				t.Fatal("preview wrote to the file")
			}
			md := resp.Markdown
			if !strings.Contains(md, "强制换行预览") || !strings.Contains(md, "notes/a.md") ||
				!strings.Contains(md, "未写入文件") || !strings.Contains(md, "first line") {
				t.Errorf("preview markdown:\n%s", md)
			}
		})
	}
}

func TestRunNoChange(t *testing.T) {
	d := testDeps()
	d.transform = func(src string, _ wrap.Options) wrap.Result {
		return wrap.Result{Text: src, OverlongTokens: 2}
	}
	wrote := false
	d.write = func(string, string, []byte, string, int64) (sdk.SpaceFileMeta, error) {
		wrote = true
		return sdk.SpaceFileMeta{}, nil
	}
	resp, err := run(testRequest("wrap"), d)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if wrote {
		t.Fatal("wrote a file with no changes")
	}
	if !strings.Contains(resp.Toast, "未被拆开") || resp.Data["overlongTokens"] != 2 {
		t.Errorf("toast = %q, data = %v", resp.Toast, resp.Data)
	}
}

func TestRunRefusesDirtyDocument(t *testing.T) {
	d := testDeps()
	d.read = func(spaceID, path string) ([]byte, sdk.SpaceFileMeta, error) {
		return []byte("source line\n"), sdk.SpaceFileMeta{Path: path, Dirty: true}, nil
	}
	d.transform = func(string, wrap.Options) wrap.Result { return changedResult() }
	wrote := false
	d.write = func(string, string, []byte, string, int64) (sdk.SpaceFileMeta, error) {
		wrote = true
		return sdk.SpaceFileMeta{}, nil
	}
	_, err := run(testRequest("wrap"), d)
	if err == nil || !strings.Contains(err.Error(), "请先保存") {
		t.Fatalf("err = %v, want a save-first hint", err)
	}
	if wrote {
		t.Fatal("wrote a dirty document")
	}
}

func TestRunWriteFailures(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{name: "dirty", err: &sdk.Error{Op: "space.write_file", Code: sdk.CodeDirty, Message: "dirty"}, want: "请先保存"},
		{name: "conflict", err: &sdk.Error{Op: "space.write_file", Code: sdk.CodeConflict, Message: "conflict"}, want: "其他地方修改"},
		{name: "other", err: &sdk.Error{Op: "space.write_file", Code: sdk.CodeInternal, Message: "boom"}, want: "写回失败"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := testDeps()
			d.transform = func(string, wrap.Options) wrap.Result { return changedResult() }
			d.write = func(string, string, []byte, string, int64) (sdk.SpaceFileMeta, error) {
				return sdk.SpaceFileMeta{}, tc.err
			}
			_, err := run(testRequest("wrap"), d)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestRunGuards(t *testing.T) {
	t.Run("missing document", func(t *testing.T) {
		req := testRequest("wrap")
		req.Document = nil
		if _, err := run(req, testDeps()); err == nil || !strings.Contains(err.Error(), "打开一个文档") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("missing space", func(t *testing.T) {
		req := testRequest("wrap")
		req.ActiveSpace = ""
		if _, err := run(req, testDeps()); err == nil || !strings.Contains(err.Error(), "空间") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("unsaved path", func(t *testing.T) {
		req := testRequest("wrap")
		req.Document.Path = ""
		if _, err := run(req, testDeps()); err == nil || !strings.Contains(err.Error(), "尚未保存") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("read failure", func(t *testing.T) {
		d := testDeps()
		d.read = func(string, string) ([]byte, sdk.SpaceFileMeta, error) {
			return nil, sdk.SpaceFileMeta{}, &sdk.Error{Op: "space.read_file", Code: sdk.CodeNotFound, Message: "missing"}
		}
		if _, err := run(testRequest("wrap"), d); err == nil || !strings.Contains(err.Error(), "读取") {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("inconsistent result", func(t *testing.T) {
		d := testDeps()
		d.transform = func(string, wrap.Options) wrap.Result {
			return wrap.Result{Text: "source line\n", BreaksInserted: 1}
		}
		if _, err := run(testRequest("wrap"), d); err == nil || !strings.Contains(err.Error(), "不一致") {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestRunUsesDictionarySettingPath(t *testing.T) {
	d := testDeps()
	d.config = func() (map[string]any, error) {
		return map[string]any{"dictionary": "配置/分词.md"}, nil
	}
	var gotPath string
	d.dictionary = func(spaceID, path string) (*dict.Dict, []string, error) {
		gotPath = path
		seg, _, err := config.Load(nil, "")
		return seg, nil, err
	}
	if _, err := run(testRequest("wrap"), d); err != nil {
		t.Fatalf("run: %v", err)
	}
	if gotPath != "配置/分词.md" {
		t.Fatalf("dictionary path = %q", gotPath)
	}
}

func TestRunShowsWordListWarnings(t *testing.T) {
	d := testDeps()
	d.dictionary = func(spaceID, path string) (*dict.Dict, []string, error) {
		seg, _, err := config.Load(nil, "")
		return seg, []string{"词表.md:3: 词 \"单\" 至少要有两个字"}, err
	}
	req := testRequest("preview")
	resp, err := run(req, d)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(resp.Markdown, "### 词表") || !strings.Contains(resp.Markdown, "至少要有两个字") {
		t.Errorf("markdown = %q", resp.Markdown)
	}
}

func TestRunNeedsDictionary(t *testing.T) {
	d := testDeps()
	d.dictionary = func(spaceID, path string) (*dict.Dict, []string, error) {
		return nil, nil, fmt.Errorf("boom")
	}
	if _, err := run(testRequest("wrap"), d); err == nil || !strings.Contains(err.Error(), "词典未能加载") {
		t.Fatalf("err = %v", err)
	}
}

func TestReportDataKeys(t *testing.T) {
	res := changedResult()
	got := reportData("notes/a.md", wrap.DefaultOptions(), res)
	want := map[string]any{
		"path": "notes/a.md", "maxChars": 80, "countBy": "displayWidth", "breakMode": "hard",
		"skipStructural": true, "linesChanged": 1, "breaksInserted": 1, "overlongTokens": 0,
		"dictionaryWords": 0,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("data = %v, want %v", got, want)
	}
}

package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"arcmdplugin/plugins/blind_watermark/wm"
	"arcmdplugin/tools/harness"
	"arcmdplugin/tools/manifestcheck"
)

func buildPlugin(t *testing.T) []byte {
	t.Helper()
	wasm, err := harness.BuildCached(".")
	if err != nil {
		t.Fatalf("build plugin: %v", err)
	}
	return wasm
}

func loadManifest(t *testing.T) harness.Manifest {
	t.Helper()
	raw, err := os.ReadFile("arcmd-plugin.json")
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	man, err := manifestcheck.Parse(raw)
	if err != nil {
		t.Fatalf("parse manifest: %v", err)
	}
	if problems := manifestcheck.Check(man); len(problems) > 0 {
		t.Fatalf("manifest problems: %v", problems)
	}
	var hm harness.Manifest
	if err := json.Unmarshal(raw, &hm); err != nil {
		t.Fatalf("decode manifest for harness: %v", err)
	}
	return hm
}

func request(command, path, text string) map[string]any {
	return map[string]any{
		"command":     command,
		"activeSpace": "main",
		"document": map[string]any{
			"path":      path,
			"text":      text,
			"selection": map[string]any{"start": 0, "end": 0},
		},
	}
}

func newHost(content string) *harness.Host {
	h := &harness.Host{Space: harness.NewSpace(), Secrets: map[string]string{}}
	h.Space.Files["notes/a.md"] = content
	return h
}

func runWithConfig(t *testing.T, wasm []byte, man harness.Manifest, h *harness.Host, req map[string]any, cfg map[string]any) *harness.Result {
	t.Helper()
	h.Config = cfg
	res, err := harness.Run(wasm, man, h, req)
	if err != nil {
		t.Fatalf("harness run: %v", err)
	}
	return res
}

func TestManifestDeclaresCommandsAndSecrets(t *testing.T) {
	raw, err := os.ReadFile("arcmd-plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	man, err := manifestcheck.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if problems := manifestcheck.Check(man); len(problems) > 0 {
		t.Fatalf("manifest problems: %v", problems)
	}
	if man.ID != "dev.arcmd.blind-watermark" {
		t.Errorf("id = %q", man.ID)
	}
	for _, want := range []string{"document:read", "space:read", "space:write", "secrets"} {
		if !hasString(man.Permissions, want) {
			t.Errorf("missing permission %q", want)
		}
	}
	var ids []string
	for _, c := range man.Contributes.Commands {
		ids = append(ids, c.ID)
	}
	for _, want := range []string{"add", "parse", "update", "delete"} {
		if !hasString(ids, want) {
			t.Errorf("missing command %q", want)
		}
	}
	secretOK := false
	parseSecret := false
	for _, s := range man.Contributes.Settings {
		if s.ID == "password" && s.Type == "secret" {
			secretOK = true
		}
		if s.ID == "parsePassword" && s.Type == "secret" {
			parseSecret = true
		}
	}
	if !secretOK {
		t.Error("password must be a secret setting")
	}
	if !parseSecret {
		t.Error("parsePassword must be a secret setting")
	}
	var ui struct {
		Contributes struct {
			Commands []struct {
				ID         string `json:"id"`
				InSettings bool   `json:"inSettings"`
			} `json:"commands"`
		} `json:"contributes"`
	}
	if err := json.Unmarshal(raw, &ui); err != nil {
		t.Fatal(err)
	}
	for _, c := range ui.Contributes.Commands {
		if c.ID == "parse" && !c.InSettings {
			t.Error("parse must be available in the settings panel for the password-input flow")
		}
	}
}

func TestParseUsesDedicatedPasswordE2E(t *testing.T) {
	wasm, man := buildPlugin(t), loadManifest(t)
	src, err := wm.Add("正文", "对方水印", []byte("sender"), wm.AtEnd)
	if err != nil {
		t.Fatalf("fixture: %v", err)
	}
	h := newHost(src)
	h.Secrets["password"] = "mine"
	h.Secrets["parsePassword"] = "sender"
	cfg := map[string]any{"watermark": "对方水印"}
	res := runWithConfig(t, wasm, man, h, request("parse", "notes/a.md", src), cfg)
	if !strings.Contains(res.Markdown(), "对方水印") {
		t.Fatalf("parse markdown = %q", res.Markdown())
	}
	if len(res.Writes) != 0 {
		t.Fatalf("parse wrote %d files", len(res.Writes))
	}
}

func TestAddParseDeleteRoundtrip(t *testing.T) {
	wasm, man := buildPlugin(t), loadManifest(t)
	h := newHost("# 标题\n\n正文。\n")
	cfg := map[string]any{"watermark": "版权信息", "position": "end"}
	h.Secrets["password"] = "pw"

	add := runWithConfig(t, wasm, man, h, request("add", "notes/a.md", "# 标题\n\n正文。\n"), cfg)
	if len(add.Writes) != 1 || !hasString(add.Calls, "secrets.get") {
		t.Fatalf("add: writes=%d calls=%v", len(add.Writes), add.Calls)
	}
	withWM := h.Space.Files["notes/a.md"]
	if withWM == "# 标题\n\n正文。\n" {
		t.Fatal("add did not change the file")
	}

	parsed := runWithConfig(t, wasm, man, h, request("parse", "notes/a.md", "normalized"), cfg)
	if !strings.Contains(parsed.Markdown(), "版权信息") || len(parsed.Writes) != 0 {
		t.Fatalf("parse: markdown=%q writes=%d", parsed.Markdown(), len(parsed.Writes))
	}

	deleted := runWithConfig(t, wasm, man, h, request("delete", "notes/a.md", "normalized"), cfg)
	if len(deleted.Writes) != 1 {
		t.Fatalf("delete wrote %d files", len(deleted.Writes))
	}
	if clean := h.Space.Files["notes/a.md"]; clean != "# 标题\n\n正文。\n" {
		t.Fatalf("clean = %q", clean)
	}
}

func TestParseWithWrongPasswordFails(t *testing.T) {
	wasm, man := buildPlugin(t), loadManifest(t)
	h := newHost("正文")
	cfg := map[string]any{"watermark": "值"}
	h.Secrets["password"] = "correct"
	runWithConfig(t, wasm, man, h, request("add", "notes/a.md", "正文"), cfg)

	h.Secrets["password"] = "wrong"
	res := runWithConfig(t, wasm, man, h, request("parse", "notes/a.md", "正文"), cfg)
	if !strings.Contains(res.Markdown(), "未找到可解码的水印") {
		t.Fatalf("wrong password parse: %q", res.Markdown())
	}
}

func TestEmptyPasswordCanParseLegacyWatermark(t *testing.T) {
	wasm, man := buildPlugin(t), loadManifest(t)
	text := "正文" + wm.Render([]byte(""), "空密码")
	h := newHost(text)
	cfg := map[string]any{"watermark": "空密码"}
	res := runWithConfig(t, wasm, man, h, request("parse", "notes/a.md", text), cfg)
	if !strings.Contains(res.Markdown(), "空密码") {
		t.Fatalf("parse with empty password: %q", res.Markdown())
	}
	del := runWithConfig(t, wasm, man, h, request("delete", "notes/a.md", text), cfg)
	if len(del.Writes) != 1 || h.Space.Files["notes/a.md"] != "正文" {
		t.Fatalf("delete with empty password: writes=%d file=%q", len(del.Writes), h.Space.Files["notes/a.md"])
	}
}

func TestUpdateChangesPlaintextAndPassword(t *testing.T) {
	wasm, man := buildPlugin(t), loadManifest(t)
	h := newHost("原文")
	cfg := map[string]any{"watermark": "旧值"}
	h.Secrets["password"] = "old"
	runWithConfig(t, wasm, man, h, request("add", "notes/a.md", "原文"), cfg)

	cfg["watermark"] = "新值"
	h.Secrets["password"] = "new"
	h.Secrets["oldPassword"] = "old"
	upd := runWithConfig(t, wasm, man, h, request("update", "notes/a.md", "原文"), cfg)
	if len(upd.Writes) != 1 {
		t.Fatalf("update wrote %d files", len(upd.Writes))
	}
	res := runWithConfig(t, wasm, man, h, request("parse", "notes/a.md", "原文"), cfg)
	if !strings.Contains(res.Markdown(), "新值") {
		t.Fatalf("parse after update: %q", res.Markdown())
	}
	h.Secrets["password"] = "old"
	res = runWithConfig(t, wasm, man, h, request("parse", "notes/a.md", "原文"), cfg)
	if !strings.Contains(res.Markdown(), "未找到可解码的水印") {
		t.Fatalf("old password still parses: %q", res.Markdown())
	}
}

func TestE2EAddRefusesDirtyDocument(t *testing.T) {
	wasm, man := buildPlugin(t), loadManifest(t)
	h := newHost("原文")
	h.Space.Dirty["notes/a.md"] = true
	cfg := map[string]any{"watermark": "值"}
	h.Secrets["password"] = "pw"
	res := runWithConfig(t, wasm, man, h, request("add", "notes/a.md", "原文"), cfg)
	if len(res.Writes) != 0 || !strings.Contains(res.Toast(), "请先保存") {
		t.Fatalf("dirty add: toast=%q writes=%d", res.Toast(), len(res.Writes))
	}
}

func TestE2EDryRunDoesNotWrite(t *testing.T) {
	wasm, man := buildPlugin(t), loadManifest(t)
	h := newHost("原文")
	cfg := map[string]any{"watermark": "值"}
	h.Secrets["password"] = "pw"
	req := request("add", "notes/a.md", "原文")
	req["args"] = map[string]any{"dryRun": true}
	res := runWithConfig(t, wasm, man, h, req, cfg)
	if len(res.Writes) != 0 || h.Space.Files["notes/a.md"] != "原文" {
		t.Fatalf("dry run wrote: %+v", res.Writes)
	}
}

func hasString(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

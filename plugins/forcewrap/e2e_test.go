package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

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
	h := &harness.Host{Space: harness.NewSpace()}
	h.Space.Files["notes/a.md"] = content
	return h
}

func TestManifestDeclaresWrapCommands(t *testing.T) {
	man := loadManifest(t)
	if man.ID != "dev.arcmd.force-wrap" {
		t.Errorf("id = %q", man.ID)
	}
	for _, want := range []string{"document:read", "space:read", "space:write"} {
		if !hasString(man.Permissions, want) {
			t.Errorf("missing permission %q", want)
		}
	}
}

func TestWrapShellReadsDiskFile(t *testing.T) {
	wasm := buildPlugin(t)
	man := loadManifest(t)
	h := newHost("source line\n")

	res, err := harness.Run(wasm, man, h, request("wrap", "notes/a.md", "different normalized text\n"))
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !hasString(res.Calls, "config.get") || !hasString(res.Calls, "space.read_file") {
		t.Errorf("calls = %v, want config and disk read", res.Calls)
	}
	if len(res.Writes) != 0 {
		t.Fatalf("no-op engine wrote %d files", len(res.Writes))
	}
	if !strings.Contains(res.Toast(), "无需调整") {
		t.Errorf("toast = %q", res.Toast())
	}
	data, _ := res.Response["data"].(map[string]any)
	if data == nil {
		t.Fatalf("response has no data: %v", res.Response)
	}
	if data["maxChars"] != float64(80) || data["countBy"] != "displayWidth" || data["breakMode"] != "hard" {
		t.Errorf("manifest defaults were not passed to the plugin: %v", data)
	}
}

func TestWrapReadsSpaceWordList(t *testing.T) {
	wasm := buildPlugin(t)
	man := loadManifest(t)
	h := newHost("source line\n")
	h.Space.Files["强制换行词表.md"] = "```force-wrap\n[words]\n断行\n```\n"

	res, err := harness.Run(wasm, man, h, request("wrap", "notes/a.md", "source line\n"))
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	reads := 0
	for _, c := range res.Calls {
		if c == "space.read_file" {
			reads++
		}
	}
	if reads != 2 {
		t.Errorf("space.read_file called %d times, want 2 (source + word list): %v", reads, res.Calls)
	}
	data, _ := res.Response["data"].(map[string]any)
	if data == nil || data["dictionaryWords"] != float64(1) {
		t.Errorf("word list not applied: %v", data)
	}
}

func TestPreviewShellDoesNotWrite(t *testing.T) {
	wasm := buildPlugin(t)
	man := loadManifest(t)
	h := newHost("source line\n")

	res, err := harness.Run(wasm, man, h, request("preview", "notes/a.md", "source line\n"))
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(res.Writes) != 0 {
		t.Fatalf("preview wrote %d files", len(res.Writes))
	}
	md := res.Markdown()
	if !strings.Contains(md, "强制换行预览") || !strings.Contains(md, "notes/a.md") {
		t.Errorf("preview markdown:\n%s", md)
	}
}

func TestWrapShellRefusesDirtyDocument(t *testing.T) {
	wasm := buildPlugin(t)
	man := loadManifest(t)
	h := newHost("source line\n")
	h.Space.Dirty["notes/a.md"] = true

	res, err := harness.Run(wasm, man, h, request("wrap", "notes/a.md", "source line\n"))
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(res.Writes) != 0 {
		t.Fatalf("wrote %d files despite unsaved changes", len(res.Writes))
	}
	if !strings.Contains(res.Toast(), "请先保存") {
		t.Errorf("toast = %q, want a save-first hint", res.Toast())
	}
}

func TestPreviewWorksOnDirtyDocument(t *testing.T) {
	wasm := buildPlugin(t)
	man := loadManifest(t)
	h := newHost("source line\n")
	h.Space.Dirty["notes/a.md"] = true

	res, err := harness.Run(wasm, man, h, request("preview", "notes/a.md", "source line\n"))
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(res.Writes) != 0 || !strings.Contains(res.Markdown(), "强制换行预览") {
		t.Errorf("preview failed on a dirty document: %+v", res)
	}
}

func TestWrapShellWithoutSpace(t *testing.T) {
	wasm := buildPlugin(t)
	man := loadManifest(t)

	res, err := harness.Run(wasm, man, newHost("x\n"), map[string]any{
		"command":  "wrap",
		"document": map[string]any{"path": "notes/a.md", "text": "x"},
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(res.Toast(), "空间") {
		t.Errorf("toast = %q, want a hint about the missing space", res.Toast())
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

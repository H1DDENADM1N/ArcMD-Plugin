package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"arcmdplugin/tools/harness"
)

// These tests run the real plugin.wasm through the same ABI ArcMD uses: one
// JSON request in, one JSON response out, host calls over the arcmd imports.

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
	b, err := os.ReadFile("arcmd-plugin.json")
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	var m harness.Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("parse manifest: %v", err)
	}
	return m
}

func lintRequest(path, text string) map[string]any {
	return map[string]any{
		"command": "lint",
		"document": map[string]any{
			"path":      path,
			"text":      text,
			"selection": map[string]any{"start": 0, "end": 0},
		},
	}
}

func TestLintFindsProblems(t *testing.T) {
	wasm := buildPlugin(t)
	man := loadManifest(t)

	src := "# 标题\n\n正文 \n\n\n第二段\n"
	res, err := harness.Run(wasm, man, &harness.Host{}, lintRequest("notes/a.md", src))
	if err != nil {
		t.Fatalf("run: %v", err)
	}

	if got, want := res.Status(), "2 个问题"; got != want {
		t.Errorf("status = %q, want %q", got, want)
	}
	md := res.Markdown()
	for _, want := range []string{"MD009", "MD012", "notes/a.md", "行尾有 1 个多余空格"} {
		if !strings.Contains(md, want) {
			t.Errorf("report missing %q:\n%s", want, md)
		}
	}
	if res.Response["data"] == nil {
		t.Error("response has no data payload")
	}
	if !contains(res.Calls, "config.get") {
		t.Errorf("plugin never read its settings: %v", res.Calls)
	}
}

func TestLintCleanDocument(t *testing.T) {
	wasm := buildPlugin(t)
	man := loadManifest(t)

	src := "# 标题\n\n正文。\n\n- 一\n- 二\n"
	res, err := harness.Run(wasm, man, &harness.Host{}, lintRequest("clean.md", src))
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if got := res.Status(); got != "通过" {
		t.Fatalf("status = %q, want 通过 (markdown: %s)", got, res.Markdown())
	}
	if !strings.Contains(res.Markdown(), "未发现问题") {
		t.Errorf("report should say it found nothing:\n%s", res.Markdown())
	}
}

func TestLintHonoursDisabledRules(t *testing.T) {
	wasm := buildPlugin(t)
	man := loadManifest(t)

	h := &harness.Host{Config: map[string]any{"disabled": "MD009"}}
	res, err := harness.Run(wasm, man, h, lintRequest("a.md", "# 标题\n\n正文 \n"))
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if got := res.Status(); got != "通过" {
		t.Fatalf("status = %q, want 通过", got)
	}
}

func TestLintWithoutDocument(t *testing.T) {
	wasm := buildPlugin(t)
	man := loadManifest(t)

	res, err := harness.Run(wasm, man, &harness.Host{}, map[string]any{"command": "lint"})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(res.Toast(), "请先打开一个文档") {
		t.Errorf("toast = %q, want a hint about opening a document", res.Toast())
	}
	if res.Markdown() != "" {
		t.Errorf("no document should produce no report, got %q", res.Markdown())
	}
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

func fixRequest(path, text string) map[string]any {
	return map[string]any{
		"command":     "lint-fix",
		"activeSpace": "main",
		"document": map[string]any{
			"path":      path,
			"text":      text,
			"selection": map[string]any{"start": 0, "end": 0},
		},
	}
}

func TestLintFixWritesRepairedFile(t *testing.T) {
	wasm := buildPlugin(t)
	man := loadManifest(t)

	src := "# 标题\n\n正文 \n\n\n1. 一\n3. 三\n"
	h := &harness.Host{Space: harness.NewSpace()}
	h.Space.Files["notes/a.md"] = src

	res, err := harness.Run(wasm, man, h, fixRequest("notes/a.md", src))
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(res.Writes) != 1 {
		t.Fatalf("writes = %d, want 1 (toast: %s)", len(res.Writes), res.Toast())
	}
	got := res.Writes[0].Data
	for _, bad := range []string{"正文 \n", "\n\n\n", "3. 三"} {
		if strings.Contains(got, bad) {
			t.Errorf("fix left %q in place:\n%s", bad, got)
		}
	}
	if !strings.Contains(got, "2. 三") {
		t.Errorf("ordered list was not renumbered:\n%s", got)
	}
	if !strings.Contains(res.Toast(), "已自动修复") {
		t.Errorf("toast = %q", res.Toast())
	}
}

func TestLintFixRefusesDirtyDocument(t *testing.T) {
	wasm := buildPlugin(t)
	man := loadManifest(t)

	h := &harness.Host{Space: harness.NewSpace()}
	h.Space.Files["notes/a.md"] = "# A\n\n正文 \n"
	h.Space.Dirty["notes/a.md"] = true

	res, err := harness.Run(wasm, man, h, fixRequest("notes/a.md", "# A\n\n正文 \n"))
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

func TestLintReportMentionsFixable(t *testing.T) {
	wasm := buildPlugin(t)
	man := loadManifest(t)

	res, err := harness.Run(wasm, man, &harness.Host{}, lintRequest("a.md", "# A\n\n正文 \n"))
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(res.Markdown(), "可以自动修复") {
		t.Errorf("report should point at the fix command:\n%s", res.Markdown())
	}
}

package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"arcmdplugin/tools/harness"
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

func TestPadWritesSpacedFile(t *testing.T) {
	wasm := buildPlugin(t)
	man := loadManifest(t)
	h := newHost("使用Go语言写文档\n")

	res, err := harness.Run(wasm, man, h, request("pad", "notes/a.md", "使用Go语言写文档\n"))
	if err != nil {
		t.Fatalf("run: %v", err)
	}

	if len(res.Writes) != 1 {
		t.Fatalf("writes = %d, want 1 (toast: %s)", len(res.Writes), res.Toast())
	}
	if got, want := res.Writes[0].Data, "使用 Go 语言写文档\n"; got != want {
		t.Errorf("written file = %q, want %q", got, want)
	}
	if got := h.Space.Files["notes/a.md"]; got != "使用 Go 语言写文档\n" {
		t.Errorf("space file = %q", got)
	}
	if !strings.Contains(res.Toast(), "2") {
		t.Errorf("toast = %q, want the insertion count", res.Toast())
	}
	if !contains(res.Calls, "space.read_file") || !contains(res.Calls, "space.write_file") {
		t.Errorf("calls = %v, want a read then a write", res.Calls)
	}
}

func TestPadRefusesDirtyDocument(t *testing.T) {
	wasm := buildPlugin(t)
	man := loadManifest(t)
	h := newHost("使用Go语言\n")
	h.Space.Dirty["notes/a.md"] = true

	res, err := harness.Run(wasm, man, h, request("pad", "notes/a.md", "使用Go语言"))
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

func TestPadPreviewDoesNotWrite(t *testing.T) {
	wasm := buildPlugin(t)
	man := loadManifest(t)
	h := newHost("使用Go语言\n")

	res, err := harness.Run(wasm, man, h, request("preview", "notes/a.md", "使用Go语言\n"))
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(res.Writes) != 0 {
		t.Fatalf("preview wrote %d files", len(res.Writes))
	}
	md := res.Markdown()
	if !strings.Contains(md, "将补上") || !strings.Contains(md, "使用 Go 语言") {
		t.Errorf("preview should show the pending change:\n%s", md)
	}
}

func TestPadWithoutSpace(t *testing.T) {
	wasm := buildPlugin(t)
	man := loadManifest(t)

	res, err := harness.Run(wasm, man, newHost("x\n"), map[string]any{
		"command":  "pad",
		"document": map[string]any{"path": "notes/a.md", "text": "x"},
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(res.Toast(), "空间") {
		t.Errorf("toast = %q, want a hint about the missing space", res.Toast())
	}
}

func TestPadRespectsMissingPermission(t *testing.T) {
	wasm := buildPlugin(t)
	man := loadManifest(t)
	// Strip space:write, as if the user granted read-only access.
	var kept []string
	for _, p := range man.Permissions {
		if p != "space:write" {
			kept = append(kept, p)
		}
	}
	man.Permissions = kept
	h := newHost("使用Go语言\n")

	res, err := harness.Run(wasm, man, h, request("pad", "notes/a.md", "使用Go语言\n"))
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(res.Writes) != 0 {
		t.Fatalf("wrote without space:write")
	}
	if !strings.Contains(res.Toast(), "写回失败") {
		t.Errorf("toast = %q, want a write failure", res.Toast())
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

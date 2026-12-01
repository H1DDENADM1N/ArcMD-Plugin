package manifestcheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPluginManifestsAreValid(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("..", "..", "plugins", "*", "arcmd-plugin.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("no plugin manifests found")
	}
	for _, p := range paths {
		t.Run(filepath.Base(filepath.Dir(p)), func(t *testing.T) {
			b, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			m, err := Parse(b)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			if errs := Check(m); len(errs) > 0 {
				t.Fatalf("invalid manifest %s:\n  %s", p, strings.Join(errs, "\n  "))
			}
			// A read-only plugin must not ask to edit the document.
			if m.ID == "dev.arcmd.markdownlint" {
				for _, perm := range m.Permissions {
					if perm == "document:write" {
						t.Error("markdownlint must stay read-only")
					}
				}
			}
		})
	}
}

func TestCheckRejectsBadManifest(t *testing.T) {
	m := &Manifest{
		ID:      "NotReverseDNS",
		Name:    "",
		Version: "1.0",
		Runtime: "wasm",
		Main:    "/abs/plugin.wasm",
		Permissions: []string{
			"document:read", "nonsense",
		},
	}
	errs := Check(m)
	if len(errs) < 5 {
		t.Fatalf("expected several errors, got %d: %v", len(errs), errs)
	}
}

package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestPackLayout checks the archive against what ArcMD's installer requires:
// the manifest at the root, a plain relative path per entry, and a digest that
// matches the bytes on disk.
func TestPackLayout(t *testing.T) {
	out := t.TempDir()
	pluginDir := filepath.Join("..", "..", "plugins", "markdownlint")
	p, size, sum, err := Pack(pluginDir, out)
	if err != nil {
		t.Fatalf("pack: %v", err)
	}
	manBytes, err := os.ReadFile(filepath.Join(pluginDir, "arcmd-plugin.json"))
	if err != nil {
		t.Fatal(err)
	}
	var source Manifest
	if err := json.Unmarshal(manBytes, &source); err != nil {
		t.Fatalf("source manifest: %v", err)
	}
	if want := fmt.Sprintf("dev.arcmd.markdownlint-%s.zip", source.Version); filepath.Base(p) != want {
		t.Errorf("archive name = %q, want %q", filepath.Base(p), want)
	}
	st, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if st.Size() != size {
		t.Errorf("reported size %d, on disk %d", size, st.Size())
	}
	all, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(all)
	if hex.EncodeToString(h[:]) != sum {
		t.Error("reported sha256 does not match the file")
	}

	zr, err := zip.OpenReader(p)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer zr.Close()

	var names []string
	for _, f := range zr.File {
		if strings.Contains(f.Name, `\`) || strings.HasPrefix(f.Name, "/") || strings.HasPrefix(f.Name, "../") {
			t.Errorf("unsafe entry %q", f.Name)
		}
		names = append(names, f.Name)
	}
	want := []string{"arcmd-plugin.json", "plugin.wasm"}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Fatalf("entries = %v, want %v", names, want)
	}

	rc, err := zr.Open("arcmd-plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	var man Manifest
	if err := json.NewDecoder(rc).Decode(&man); err != nil {
		t.Fatalf("manifest in archive: %v", err)
	}
	if man.ID != source.ID || man.Version != source.Version {
		t.Errorf("manifest = %+v, source = %+v", man, source)
	}
}

func TestPackIsDeterministic(t *testing.T) {
	dir := filepath.Join("..", "..", "plugins", "md-padding")
	_, _, sum1, err := Pack(dir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	_, _, sum2, err := Pack(dir, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if sum1 != sum2 {
		t.Errorf("digest changed between builds: %s vs %s", sum1, sum2)
	}
}

func TestPackRejectsMissingWasm(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "arcmd-plugin.json"),
		[]byte(`{"id":"dev.arcmd.x","version":"1.0.0","main":"plugin.wasm"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := Pack(dir, t.TempDir()); err == nil {
		t.Fatal("expected an error when plugin.wasm is missing")
	}
}

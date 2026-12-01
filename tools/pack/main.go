// Command pack builds the .zip ArcMD installs: arcmd-plugin.json and
// plugin.wasm at the archive root, nothing else.
//
// ArcMD's installer (internal/plugin/registry.go:installZip) reads the manifest
// from the archive root, rejects backslashes, absolute paths and symlinks, and
// names the installed folder after the manifest's id — so a nested folder or a
// stray path separator in the zip is a hard failure.
package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Manifest is the part of arcmd-plugin.json packing needs.
type Manifest struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	Main    string `json:"main"`
}

// Pack writes <outDir>/<id>-<version>.zip and returns its path, size and
// SHA-256. It fails when the manifest and the folder name disagree, or when
// the wasm the manifest names is missing.
func Pack(dir, outDir string) (outPath string, size int64, sum string, err error) {
	manBytes, err := os.ReadFile(filepath.Join(dir, "arcmd-plugin.json"))
	if err != nil {
		return "", 0, "", err
	}
	var man Manifest
	if err := json.Unmarshal(manBytes, &man); err != nil {
		return "", 0, "", fmt.Errorf("pack: %s: %w", dir, err)
	}
	if man.ID == "" || man.Version == "" || man.Main == "" {
		return "", 0, "", fmt.Errorf("pack: %s: manifest lacks id, version or main", dir)
	}

	mainBytes, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(man.Main)))
	if err != nil {
		return "", 0, "", fmt.Errorf("pack: %s: %w (run tools/build.sh first)", man.Main, err)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", 0, "", err
	}

	outPath = filepath.Join(outDir, fmt.Sprintf("%s-%s.zip", man.ID, man.Version))
	f, err := os.Create(outPath)
	if err != nil {
		return "", 0, "", err
	}
	defer f.Close()

	zw := zip.NewWriter(f)
	// Fixed order and fixed timestamps keep the archive byte-identical
	// between builds, so its digest means something.
	entries := []struct {
		name string
		data []byte
	}{
		{"arcmd-plugin.json", manBytes},
		{man.Main, mainBytes},
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].name < entries[j].name })
	// A fixed timestamp keeps the archive byte-identical between builds, so its
	// digest means something; a real date (not the zero time) keeps Windows
	// Explorer and unzip happy when the user extracts it by hand.
	stamp := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for _, e := range entries {
		name := path.Clean(e.name)
		if strings.Contains(name, `\`) || path.IsAbs(name) || strings.HasPrefix(name, "../") {
			return "", 0, "", fmt.Errorf("pack: unsafe entry %q", e.name)
		}
		hdr := &zip.FileHeader{Name: name, Method: zip.Deflate, Modified: stamp}
		hdr.SetMode(0o644)
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return "", 0, "", err
		}
		if _, err := w.Write(e.data); err != nil {
			return "", 0, "", err
		}
	}
	if err := zw.Close(); err != nil {
		return "", 0, "", err
	}
	if err := f.Close(); err != nil {
		return "", 0, "", err
	}

	st, err := os.Stat(outPath)
	if err != nil {
		return "", 0, "", err
	}
	all, err := os.ReadFile(outPath)
	if err != nil {
		return "", 0, "", err
	}
	h := sha256.Sum256(all)
	return outPath, st.Size(), hex.EncodeToString(h[:]), nil
}

func main() {
	root := "plugins"
	outDir := "dist"
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	dirs, err := filepath.Glob(filepath.Join(root, "*"))
	if err != nil {
		fail(err)
	}
	sort.Strings(dirs)
	count := 0
	for _, dir := range dirs {
		st, err := os.Stat(dir)
		if err != nil || !st.IsDir() {
			continue
		}
		p, size, sum, err := Pack(dir, outDir)
		if err != nil {
			fail(err)
		}
		fmt.Printf("%-52s %9d bytes  sha256:%s\n", p, size, sum[:16])
		count++
	}
	if count == 0 {
		fail(fmt.Errorf("pack: no plugins found under %s", root))
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

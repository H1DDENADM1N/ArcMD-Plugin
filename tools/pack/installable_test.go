package main

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// maxPackageSize mirrors plugin.MaxPackageSize in ArcMD.
const maxPackageSize = 64 << 20

// checkInstallable applies the checks ArcMD's installZip makes before it
// unpacks a package, so a broken archive fails here instead of in the app.
func checkInstallable(p string) error {
	zr, err := zip.OpenReader(p)
	if err != nil {
		return err
	}
	defer zr.Close()

	var total int64
	var manifestBytes []byte
	for _, f := range zr.File {
		name := path.Clean(f.Name)
		if strings.Contains(f.Name, `\`) || path.IsAbs(name) || name == ".." ||
			strings.HasPrefix(name, "../") || (name == "." && !f.FileInfo().IsDir()) {
			return fmt.Errorf("unsafe path %q", f.Name)
		}
		if f.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("symbolic link %q", f.Name)
		}
		if f.FileInfo().IsDir() {
			continue
		}
		total += int64(f.UncompressedSize64)
		if total > maxPackageSize {
			return fmt.Errorf("unpacks to more than %d bytes", maxPackageSize)
		}
		if name == "arcmd-plugin.json" {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			manifestBytes, err = io.ReadAll(io.LimitReader(rc, 1<<20+1))
			rc.Close()
			if err != nil {
				return err
			}
			if len(manifestBytes) > 1<<20 {
				return fmt.Errorf("arcmd-plugin.json is too large")
			}
		}
	}
	if len(manifestBytes) == 0 {
		return fmt.Errorf("no arcmd-plugin.json at the archive root")
	}
	var man Manifest
	if err := json.Unmarshal(manifestBytes, &man); err != nil {
		return fmt.Errorf("manifest: %w", err)
	}
	if man.ID == "" || man.Version == "" {
		return fmt.Errorf("manifest lacks id or version")
	}
	// The installer names the folder after the manifest's id, so the archive
	// name must agree with it.
	if want := man.ID + "-" + man.Version + ".zip"; filepath.Base(p) != want {
		return fmt.Errorf("archive is %q, manifest says %q", filepath.Base(p), want)
	}
	return nil
}

func TestDistArchivesInstallable(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("..", "..", "dist", "*.zip"))
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Skip("no archives in dist/ (run: go run ./tools/pack)")
	}
	for _, p := range paths {
		t.Run(filepath.Base(p), func(t *testing.T) {
			if err := checkInstallable(p); err != nil {
				t.Fatalf("%s is not installable: %v", p, err)
			}
		})
	}
}

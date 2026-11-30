package fs

import (
	"archive/zip"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"
)

func TestZipArchiveIsWatched(t *testing.T) {
	dir, err := ioutil.TempDir("", "esbuild-fs-audit-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	zipPath := filepath.Join(dir, "package.zip")
	writeArchive := func(contents string) {
		t.Helper()
		file, err := os.Create(zipPath)
		if err != nil {
			t.Fatal(err)
		}
		writer := zip.NewWriter(file)
		entry, err := writer.Create("package/index.js")
		if err != nil {
			file.Close()
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(contents)); err != nil {
			file.Close()
			t.Fatal(err)
		}
		if err := writer.Close(); err != nil {
			file.Close()
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
	}

	writeArchive("before")
	filesystem, err := RealFS(RealFSOptions{AbsWorkingDir: dir, WantWatchData: true})
	if err != nil {
		t.Fatal(err)
	}
	contents, canonicalError, _ := filesystem.ReadFile(zipPath + "/package/index.js")
	if canonicalError != nil || contents != "before" {
		t.Fatalf("Unexpected ZIP file read: contents %q, error %v", contents, canonicalError)
	}

	watchData := filesystem.WatchData()
	checkArchive, ok := watchData.Paths[zipPath]
	if !ok {
		t.Fatalf("ZIP archive %q is missing from WatchData", zipPath)
	}
	if changed := checkArchive(); changed != "" {
		t.Fatalf("Unchanged ZIP archive was reported as changed: %q", changed)
	}

	writeArchive("after the archive contents changed")
	if changed := checkArchive(); changed != zipPath {
		t.Fatalf("Changed ZIP archive was not reported: got %q, want %q", changed, zipPath)
	}
}

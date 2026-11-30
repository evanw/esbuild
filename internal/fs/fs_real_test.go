package fs

import (
	"os"
	"path/filepath"
	"testing"
)

// A symlink used during resolution must be watched itself, so that replacing
// it with a link to a different file triggers a rebuild even when the original
// target file is unchanged.
func TestWatchDataSymlinkRetarget(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.js")
	b := filepath.Join(dir, "b.js")
	link := filepath.Join(dir, "link.js")

	if err := os.WriteFile(a, []byte("a"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, []byte("b"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("a.js", link); err != nil {
		t.Skipf("cannot create symbolic links: %s", err)
	}

	fs, err := RealFS(RealFSOptions{AbsWorkingDir: dir, WantWatchData: true})
	if err != nil {
		t.Fatal(err)
	}

	// Simulate what the resolver does when it looks up an imported path: read
	// the directory, get the entry, and ask for its symlink target.
	entries, err, _ := fs.ReadDirectory(dir)
	if err != nil {
		t.Fatal(err)
	}
	entry, _ := entries.Get("link.js")
	if entry == nil || entry.Symlink(fs) == "" {
		t.Fatal("expected the entry to be a symlink")
	}

	check := fs.WatchData().Paths[link]
	if check == nil {
		t.Fatal("expected the symlink to be watched")
	}
	if dirty := check(); dirty != "" {
		t.Fatalf("expected no change before retargeting, got %q", dirty)
	}

	// Atomically replace the symlink with one that points to the other file.
	tmp := filepath.Join(dir, "link.tmp")
	if err := os.Symlink("b.js", tmp); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, link); err != nil {
		t.Fatal(err)
	}

	if dirty := check(); dirty != link {
		t.Fatalf("expected a change after retargeting, got %q", dirty)
	}
}

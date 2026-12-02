package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReplaceRelativeReleaseLink(t *testing.T) {
	root := t.TempDir()
	old, next := filepath.Join("releases", "old"), filepath.Join("releases", "next")
	for _, name := range []string{old, next, ".incoming"} {
		if err := os.MkdirAll(filepath.Join(root, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	dest, src := filepath.Join(root, "current"), filepath.Join(root, ".incoming", "link")
	if err := os.Symlink(old, dest); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(next, src); err != nil {
		t.Fatal(err)
	}
	if err := replaceLink(src, dest); err != nil {
		t.Fatal(err)
	}
	expected, err := filepath.EvalSymlinks(filepath.Join(root, next))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := filepath.EvalSymlinks(dest); err != nil || got != expected {
		t.Fatalf("activation resolved to %q: %v", got, err)
	}
}

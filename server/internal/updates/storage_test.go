package updates

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func newTestStorage(t *testing.T) *Storage {
	t.Helper()
	storage, err := NewStorage(filepath.Join(t.TempDir(), "updates"), 1<<20, 8<<20)
	if err != nil {
		t.Fatal(err)
	}
	return storage
}

func TestStorageStreamsCommitsAndReopens(t *testing.T) {
	storage := newTestStorage(t)
	upload, err := storage.NewUpload(storage.MaxBytes())
	if err != nil {
		t.Fatal(err)
	}
	payload := []byte("disposable apk bytes")
	if _, err := upload.Write(payload); err != nil {
		t.Fatal(err)
	}
	sealed, err := upload.Seal()
	if err != nil {
		t.Fatal(err)
	}
	name, err := storage.Commit(sealed)
	if err != nil {
		t.Fatal(err)
	}
	if name != sealed.SHA256+".apk" {
		t.Fatalf("unexpected name %q", name)
	}
	file, info, err := storage.OpenStored(name)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if info.Size() != int64(len(payload)) {
		t.Fatalf("size %d", info.Size())
	}
	got := make([]byte, len(payload))
	if _, err := file.Read(got); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatal("stored bytes differ")
	}
	if !storage.Exists(name) {
		t.Fatal("stored file not found")
	}
	if err := storage.Remove(name); err != nil {
		t.Fatal(err)
	}
	if storage.Exists(name) {
		t.Fatal("removed file still exists")
	}
}

func TestStorageRejectsTraversalSymlinksAndNonRegularFiles(t *testing.T) {
	storage := newTestStorage(t)
	for _, name := range []string{
		"../etc/passwd", "/etc/passwd", "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.apk/../x",
		"not-a-hash.apk", "",
	} {
		if _, _, err := storage.OpenStored(name); err == nil {
			t.Fatalf("OpenStored accepted %q", name)
		}
		if storage.Exists(name) {
			t.Fatalf("Exists accepted %q", name)
		}
		if err := storage.Remove(name); err == nil {
			t.Fatalf("Remove accepted %q", name)
		}
	}
	name := strings64("a") + ".apk"
	target := filepath.Join(t.TempDir(), "target.apk")
	if err := os.WriteFile(target, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(storage.Root(), name)); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, _, err := storage.OpenStored(name); err == nil {
		t.Fatal("symlink was accepted")
	}
	if storage.Exists(name) {
		t.Fatal("symlink reported as existing artifact")
	}
}

func TestStorageLimitTemporaryCleanupAndSpace(t *testing.T) {
	storage := newTestStorage(t)
	upload, err := storage.NewUpload(storage.MaxBytes())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := upload.Write(bytes.Repeat([]byte("x"), (1<<20)+1)); err == nil {
		t.Fatal("limit not enforced")
	}
	upload.Abort()

	old := filepath.Join(storage.tempDir, "upload-old.part")
	if err := os.WriteFile(old, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	oldTime := time.Now().Add(-48 * time.Hour)
	if err := os.Chtimes(old, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	removed, err := storage.CleanTemporary(24 * time.Hour)
	if err != nil || removed != 1 {
		t.Fatalf("cleanup: removed=%d err=%v", removed, err)
	}
	if _, err := os.Stat(old); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("stale temporary file survived")
	}
	tooBig, err := NewStorage(filepath.Join(t.TempDir(), "updates"), 1<<60, 1<<60)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tooBig.NewUpload(1 << 60); err == nil {
		t.Fatal("impossible disk reservation succeeded")
	}
	if entries, err := os.ReadDir(tooBig.tempDir); err != nil || len(entries) != 0 {
		t.Fatalf("failed reservation created a temporary file: %v, %v", entries, err)
	}
}

func TestStorageCommitNeverOverwritesDifferentContent(t *testing.T) {
	storage := newTestStorage(t)
	upload, err := storage.NewUpload(storage.MaxBytes())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := upload.Write([]byte("first")); err != nil {
		t.Fatal(err)
	}
	sealed, err := upload.Seal()
	if err != nil {
		t.Fatal(err)
	}
	name, err := storage.Commit(sealed)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(storage.Root(), name)
	if err := os.WriteFile(path, []byte("different-size-content"), 0o600); err != nil {
		t.Fatal(err)
	}
	second, err := storage.NewUpload(storage.MaxBytes())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := second.Write([]byte("second")); err != nil {
		t.Fatal(err)
	}
	secondSealed, err := second.Seal()
	if err != nil {
		t.Fatal(err)
	}
	secondSealed.SHA256 = sealed.SHA256
	if _, err := storage.Commit(secondSealed); err == nil {
		t.Fatal("commit silently replaced a divergent file")
	}
	if _, err := storage.Commit(SealedUpload{TempPath: filepath.Join(storage.tempDir, "missing"), SHA256: strings64("b"), Size: 1}); err == nil {
		t.Fatal("commit accepted a missing temporary file")
	}
}

func TestStorageConcurrentUploadsHaveDistinctNames(t *testing.T) {
	storage := newTestStorage(t)
	var wait sync.WaitGroup
	names := make(chan string, 8)
	for i := 0; i < 8; i++ {
		wait.Add(1)
		go func(i int) {
			defer wait.Done()
			upload, err := storage.NewUpload(storage.MaxBytes())
			if err != nil {
				t.Error(err)
				return
			}
			payload := bytes.Repeat([]byte{byte('a' + i)}, 1024+i)
			if _, err := upload.Write(payload); err != nil {
				upload.Abort()
				t.Error(err)
				return
			}
			sealed, err := upload.Seal()
			if err != nil {
				t.Error(err)
				return
			}
			name, err := storage.Commit(sealed)
			if err != nil {
				t.Error(err)
				return
			}
			names <- name
		}(i)
	}
	wait.Wait()
	close(names)
	seen := make(map[string]bool)
	for name := range names {
		if seen[name] {
			t.Fatalf("duplicate committed name %s", name)
		}
		seen[name] = true
	}
	if len(seen) != 8 {
		t.Fatalf("expected 8 names, got %d", len(seen))
	}
}

func strings64(value string) string {
	out := ""
	for len(out) < 64 {
		out += value
	}
	return out[:64]
}

func TestStorageAggregateLimit(t *testing.T) {
	storage, err := NewStorage(filepath.Join(t.TempDir(), "updates"), 4096, 3000)
	if err != nil {
		t.Fatal(err)
	}
	first, err := storage.NewUpload(2000)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Abort()
	if _, err := storage.NewUpload(1100); err == nil {
		t.Fatal("concurrent reservation exceeded aggregate limit")
	}
	if _, err := first.Write(bytes.Repeat([]byte("a"), 1500)); err != nil {
		t.Fatal(err)
	}
	sealed, err := first.Seal()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := storage.NewUpload(1100); err == nil {
		t.Fatal("sealed upload lost its reservation before commit")
	}
	if _, err := storage.Commit(sealed); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.NewUpload(1501); err == nil {
		t.Fatal("stored file not counted in aggregate limit")
	}
	second, err := storage.NewUpload(1500)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Abort()
	if _, err := second.Write(bytes.Repeat([]byte("b"), 1501)); err == nil {
		t.Fatal("stream exceeded its reservation")
	}
	second.Abort()
	if err := os.WriteFile(filepath.Join(storage.tempDir, "abandoned.part"), []byte("x"), fileMode); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.NewUpload(1500); err == nil {
		t.Fatal("abandoned temporary file not counted in aggregate limit")
	}
}

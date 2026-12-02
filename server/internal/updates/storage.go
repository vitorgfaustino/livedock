package updates

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"

	"golang.org/x/sys/unix"
)

const (
	fileMode      = 0o600
	directoryMode = 0o700
	minFreeSpace  = 64 << 20
)

var storedNamePattern = regexp.MustCompile(`^[a-f0-9]{64}\.apk$`)

// Storage owns the private APK directory. File names are always derived by the
// Server from the validated SHA-256; client-supplied names are never used as
// paths.
type Storage struct {
	root     string
	tempDir  string
	maxBytes int64
	maxTotal int64
	mu       sync.Mutex
	active   map[string]*Upload
}

func NewStorage(root string, maxBytes, maxTotal int64) (*Storage, error) {
	if root == "" {
		return nil, errors.New("updates directory is empty")
	}
	if maxBytes <= 0 {
		maxBytes = DefaultMaxBytes
	}
	if maxTotal <= 0 {
		maxTotal = 2 << 30
	}
	if err := ensurePrivateDirectory(root); err != nil {
		return nil, err
	}
	tempDir := filepath.Join(root, ".upload")
	if err := ensurePrivateDirectory(tempDir); err != nil {
		return nil, err
	}
	return &Storage{root: root, tempDir: tempDir, maxBytes: maxBytes, maxTotal: maxTotal, active: make(map[string]*Upload)}, nil
}

func ensurePrivateDirectory(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		if err := os.MkdirAll(path, directoryMode); err != nil {
			return fmt.Errorf("create updates directory: %w", err)
		}
		info, err = os.Lstat(path)
	}
	if err != nil {
		return fmt.Errorf("stat updates directory: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return errors.New("updates directory must be a real directory, not a symlink")
	}
	if err := os.Chmod(path, directoryMode); err != nil {
		return fmt.Errorf("protect updates directory: %w", err)
	}
	return nil
}

func (s *Storage) Root() string { return s.root }

func (s *Storage) MaxBytes() int64 { return s.maxBytes }

func (s *Storage) MaxTotalBytes() int64 { return s.maxTotal }

func availableDiskBytes(path string) (int64, error) {
	var stat unix.Statfs_t
	if err := unix.Statfs(path, &stat); err != nil {
		return 0, fmt.Errorf("stat filesystem: %w", err)
	}
	return int64(stat.Bavail) * int64(stat.Bsize), nil
}

func (s *Storage) reserveLocked(incoming int64) error {
	available, err := availableDiskBytes(s.tempDir)
	if err != nil {
		return err
	}
	remaining := s.maxTotal
	for _, upload := range s.active {
		remaining -= upload.limit
		available -= upload.limit - upload.size
	}
	if available-minFreeSpace < incoming {
		return invalid(CodeStorage, "espaço livre insuficiente para o APK")
	}
	for _, dir := range []string{s.root, s.tempDir} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return fmt.Errorf("read updates directory: %w", err)
		}
		for _, entry := range entries {
			if !entry.Type().IsRegular() {
				continue
			}
			if dir == s.root && !storedNamePattern.MatchString(entry.Name()) ||
				dir == s.tempDir && s.active[filepath.Join(dir, entry.Name())] != nil {
				continue
			}
			info, err := entry.Info()
			if err != nil {
				return err
			}
			if info.Size() > remaining-incoming {
				return invalid(CodeStorage, "limite agregado de APKs atingido")
			}
			remaining -= info.Size()
		}
	}
	if incoming > remaining {
		return invalid(CodeStorage, "limite agregado de APKs atingido")
	}
	return nil
}

type Upload struct {
	storage *Storage
	file    *os.File
	hasher  interface {
		io.Writer
		Sum([]byte) []byte
	}
	size   int64
	limit  int64
	closed bool
}

// NewUpload reserves an enforced upper bound until Commit or Abort. The caller
// must defer Abort even after Seal; the sealed file still occupies the budget.
func (s *Storage) NewUpload(limit int64) (*Upload, error) {
	if limit <= 0 || limit > s.maxBytes {
		return nil, invalid(CodeSize, "limite de upload inválido")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.reserveLocked(limit); err != nil {
		return nil, err
	}
	file, err := os.CreateTemp(s.tempDir, "upload-*.part")
	if err != nil {
		return nil, fmt.Errorf("create temporary upload: %w", err)
	}
	if err := file.Chmod(fileMode); err != nil {
		file.Close()
		os.Remove(file.Name())
		return nil, fmt.Errorf("protect temporary upload: %w", err)
	}
	upload := &Upload{storage: s, file: file, hasher: sha256.New(), limit: limit}
	s.active[file.Name()] = upload
	return upload, nil
}

func (u *Upload) Write(data []byte) (int, error) {
	if u.closed {
		return 0, errors.New("upload is closed")
	}
	if int64(len(data)) > u.limit-u.size {
		return 0, invalid(CodeSize, "APK excede o limite de %d bytes", u.limit)
	}
	n, err := u.file.Write(data)
	if n > 0 {
		u.storage.mu.Lock()
		u.size += int64(n)
		u.storage.mu.Unlock()
		_, _ = u.hasher.Write(data[:n])
	}
	return n, err
}

type SealedUpload struct {
	TempPath string
	SHA256   string
	Size     int64
}

func (u *Upload) Seal() (SealedUpload, error) {
	if u.closed {
		return SealedUpload{}, errors.New("upload is closed")
	}
	u.closed = true
	if err := u.file.Sync(); err != nil {
		u.file.Close()
		os.Remove(u.file.Name())
		return SealedUpload{}, fmt.Errorf("sync temporary upload: %w", err)
	}
	if err := u.file.Close(); err != nil {
		os.Remove(u.file.Name())
		return SealedUpload{}, fmt.Errorf("close temporary upload: %w", err)
	}
	return SealedUpload{
		TempPath: u.file.Name(),
		SHA256:   hex.EncodeToString(u.hasher.Sum(nil)),
		Size:     u.size,
	}, nil
}

func (u *Upload) Abort() {
	if !u.closed {
		u.closed = true
		_ = u.file.Close()
	}
	s := u.storage
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active[u.file.Name()] == u {
		_ = os.Remove(u.file.Name())
		delete(s.active, u.file.Name())
	}
}

// Commit moves a sealed upload into the private store atomically. The final
// name is the SHA-256, so an existing identical artifact is reused and a
// different artifact can never overwrite it.
func (s *Storage) Commit(sealed SealedUpload) (string, error) {
	if !storedNamePattern.MatchString(sealed.SHA256 + ".apk") {
		return "", invalid(CodeCorrupt, "nome de arquivo derivado inválido")
	}
	name := sealed.SHA256 + ".apk"
	finalPath := filepath.Join(s.root, name)
	s.mu.Lock()
	defer s.mu.Unlock()
	upload := s.active[sealed.TempPath]
	if upload == nil || !upload.closed || upload.size != sealed.Size {
		return "", invalid(CodeStorage, "upload temporário não reservado")
	}
	if info, err := os.Lstat(finalPath); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return "", invalid(CodeStorage, "destino de APK inválido")
		}
		if info.Size() == sealed.Size {
			if err := os.Remove(sealed.TempPath); err != nil {
				return "", err
			}
			delete(s.active, sealed.TempPath)
			return name, nil
		}
		return "", invalid(CodeConflict, "arquivo com o mesmo nome e conteúdo divergente")
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("stat final artifact: %w", err)
	}
	available, err := availableDiskBytes(s.tempDir)
	if err != nil {
		return "", err
	}
	if available < minFreeSpace {
		return "", invalid(CodeStorage, "espaço livre insuficiente para o APK")
	}
	if err := os.Rename(sealed.TempPath, finalPath); err != nil {
		return "", fmt.Errorf("move artifact into place: %w", err)
	}
	if err := os.Chmod(finalPath, fileMode); err != nil {
		_ = os.Remove(finalPath)
		return "", fmt.Errorf("protect artifact: %w", err)
	}
	delete(s.active, sealed.TempPath)
	if dir, err := os.Open(s.root); err == nil {
		_ = dir.Sync()
		_ = dir.Close()
	}
	return name, nil
}

// OpenStored opens a validated artifact by its server-generated name. The caller
// must close it. Symlinks and non-regular files are rejected.
func (s *Storage) OpenStored(name string) (*os.File, os.FileInfo, error) {
	if !storedNamePattern.MatchString(name) {
		return nil, nil, invalid(CodeFile, "nome de APK inválido")
	}
	path := filepath.Join(s.root, name)
	info, err := os.Lstat(path)
	if err != nil {
		return nil, nil, invalid(CodeFile, "APK ausente no armazenamento")
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return nil, nil, invalid(CodeFile, "APK armazenado inválido")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, nil, invalid(CodeFile, "não foi possível abrir o APK")
	}
	opened, err := file.Stat()
	if err != nil || !opened.Mode().IsRegular() || opened.Size() != info.Size() {
		file.Close()
		return nil, nil, invalid(CodeFile, "APK armazenado inconsistente")
	}
	return file, opened, nil
}

func (s *Storage) Exists(name string) bool {
	if !storedNamePattern.MatchString(name) {
		return false
	}
	info, err := os.Lstat(filepath.Join(s.root, name))
	return err == nil && info.Mode().IsRegular() && info.Mode()&os.ModeSymlink == 0
}

func (s *Storage) Remove(name string) error {
	if !storedNamePattern.MatchString(name) {
		return invalid(CodeFile, "nome de APK inválido")
	}
	path := filepath.Join(s.root, name)
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return invalid(CodeStorage, "recusa de remoção de arquivo não regular")
	}
	return os.Remove(path)
}

// CleanTemporary removes stale partial uploads left by an interrupted request
// or process. It never follows symlinks and only touches the private temporary
// directory.
func (s *Storage) CleanTemporary(maxAge time.Duration) (int, error) {
	entries, err := os.ReadDir(s.tempDir)
	if err != nil {
		return 0, err
	}
	removed := 0
	now := time.Now()
	for _, entry := range entries {
		if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		info, err := entry.Info()
		if err != nil || now.Sub(info.ModTime()) < maxAge {
			continue
		}
		if err := os.Remove(filepath.Join(s.tempDir, entry.Name())); err == nil {
			removed++
		}
	}
	return removed, nil
}

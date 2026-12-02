package releaseauth

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"debug/elf"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

const (
	maxArchive      = 128 << 20
	maxExpanded     = 256 << 20
	maxMetadata     = 1 << 20
	nativeSchema    = 9
	nativeMediaMTX  = "1.21.4"
	nativeManifest  = "release-manifest.json"
	nativeSignature = nativeManifest + ".ed25519.sig"
)

// The release packer emits regular files only. Adding a privileged payload
// requires updating this list and distributing a compatible bootstrap.
var nativeFiles = []string{
	".dockerignore", "BUNDLE_ARCH", "BUNDLE_VERSION", "Dockerfile", "README.md",
	"RELEASE-NOTES.md", "SBOM.cdx.json", "compose.yml", "mediamtx.yml", "server.env.example",
	"init-compose.sh", "install-release.sh", "migrate-legacy.sh", "native.sh", "release-verify.sh",
	"rollback-release.sh", "uninstall-release.sh", "update-release.sh", "version-order.sh",
	"bin/livedock-admin", "bin/livedock-server", "bin/livedock-verify-release", "bin/livedock-watchdog",
	"bin/mediamtx", "licenses/HLS-LICENSE.txt", "licenses/HTMX-LICENSE.txt", "licenses/LICENSE",
	"licenses/MediaMTX.txt", "licenses/NOTICE", "rotate/livedock", "rotate/mediamtx",
	"trust/README.md", "trust/revoked-keys.txt", "trust/server-release-key.sha256.example",
	"units/livedock-server-db.conf", "units/livedock-server.service", "units/livedock-watchdog-apply.path",
	"units/livedock-watchdog-apply.service", "units/livedock-watchdog.service",
	"units/livedock-watchdog.tmpfiles.conf", "units/mediamtx-watchdog.conf", "units/mediamtx.service",
	"units/mediamtx-gate.conf", "units/mediamtx-lifecycle.conf", "units/server-lifecycle.conf",
}

type NativeFile struct {
	Size int64  `json:"size_bytes"`
	Hash string `json:"sha256"`
}

type NativeMetadata struct {
	Format   int                   `json:"format"`
	Arch     string                `json:"architecture"`
	Version  string                `json:"version"`
	Commit   string                `json:"commit"`
	Server   string                `json:"server"`
	Watchdog string                `json:"watchdog"`
	MediaMTX string                `json:"mediamtx"`
	Schema   int                   `json:"schema"`
	Files    map[string]NativeFile `json:"files"`
}

// StageNative verifies a snapshot of the selected native payload, not the
// Android or Docker artifacts. dst must be private and have a trusted parent.
func StageNative(src, dst, arch, bundle string, opts VerifyOptions) (NativeMetadata, Result, error) {
	var meta NativeMetadata
	var result Result
	if arch != "amd64" && arch != "arm64" {
		return meta, result, errors.New("unsupported native architecture")
	}
	if st, err := os.Lstat(dst); err != nil || !st.IsDir() || st.Mode().Perm() != 0o700 {
		return meta, result, errors.New("native staging must be a private directory")
	}
	source, err := os.OpenRoot(src)
	if err != nil {
		return meta, result, err
	}
	defer source.Close()
	set := filepath.Join(dst, "set")
	if err := os.Mkdir(set, 0o700); err != nil {
		return meta, result, err
	}
	for _, name := range []string{nativeManifest, nativeSignature} {
		if err := copyBounded(source, set, name, maxMetadata); err != nil {
			return meta, result, err
		}
	}
	manifest, sig, err := authenticateNative(set, opts)
	if err != nil {
		return meta, result, err
	}
	files, err := nativeMembers(manifest, arch)
	if err != nil {
		return meta, result, err
	}
	if bundle != "" && bundle != files[0].Path {
		return meta, result, errors.New("native bundle does not match signed release and host architecture")
	}
	for _, file := range files {
		if err := copyBounded(source, set, file.Path, file.SizeBytes); err != nil {
			return meta, result, err
		}
		if err := verifyNativeFile(filepath.Join(set, file.Path), NativeFile{Size: file.SizeBytes, Hash: file.SHA256}); err != nil {
			return meta, result, err
		}
	}

	// This is an attestation covered by the Server signature, not verification of
	// an Android APK. The APK verifier still requires its independent cert pin.
	if !hashPattern.MatchString(manifest.Android.CertificateSHA256) {
		return meta, result, errors.New("missing signed Android certificate identity")
	}
	if err := manifest.VerifyAndroid(set, manifest.Android.CertificateSHA256, ""); err != nil {
		return meta, result, err
	}
	meta, err = InspectNative(filepath.Join(set, files[0].Path), filepath.Join(set, files[1].Path),
		filepath.Join(dst, "payload"), arch, manifest.Version, manifest.Commit)
	if err != nil {
		return meta, result, err
	}
	result = Result{Version: manifest.Version, State: manifest.State, Commit: manifest.Commit, Signed: true,
		KeyID: sig.KeyID, KeySHA256: sig.PublicKeySHA256, Files: len(files)}
	return meta, result, nil
}

func authenticateNative(set string, opts VerifyOptions) (*Manifest, *Signature, error) {
	if !hashPattern.MatchString(opts.ExpectedKeySHA256) || opts.TrustedKeysDir == "" || opts.RevokedKeysFile == "" {
		return nil, nil, errors.New("independent native key pin, trust directory and revocation list are required")
	}
	if st, err := os.Lstat(opts.RevokedKeysFile); err != nil || !st.Mode().IsRegular() || st.Size() > maxMetadata {
		return nil, nil, errors.New("native key revocation list is missing or invalid")
	}
	manifest, data, err := LoadManifest(filepath.Join(set, nativeManifest))
	if err != nil {
		return nil, nil, err
	}
	if manifest.Authentication.SignatureFile != nativeSignature {
		return nil, nil, errors.New("unexpected signature name")
	}
	sig, err := LoadSignature(filepath.Join(set, nativeSignature))
	if err != nil {
		return nil, nil, err
	}
	if err := VerifySignature(data, sig, opts.TrustedKeysDir, opts.RevokedKeysFile, opts.ExpectedKeySHA256); err != nil {
		return nil, nil, err
	}
	if err := RequireState(manifest.State, "homologated-artifact"); err != nil {
		return nil, nil, err
	}
	return manifest, sig, nil
}

func nativeMembers(manifest *Manifest, arch string) ([]File, error) {
	base := "livedock-bundle-" + arch + "-" + manifest.Version
	wantBundle := "server/" + base + ".tar.gz"
	wantMeta := "server/NATIVE-" + arch + ".json"
	record := manifest.Homologation.Record
	if !strings.HasPrefix(record, "homologation/") || path.Clean(record) != record || strings.Count(record, "/") != 1 {
		return nil, errors.New("invalid signed homologation record path")
	}
	var files []File
	for _, item := range []struct {
		name, kind, arch string
		limit            int64
	}{
		{wantBundle, "native-bundle", arch, maxArchive},
		{wantMeta, "native-metadata", arch, maxMetadata},
		{record, "homologation-record", "noarch", maxMetadata},
	} {
		i := slices.IndexFunc(manifest.Files, func(f File) bool { return f.Path == item.name })
		if i < 0 || manifest.Files[i].Kind != item.kind || manifest.Files[i].Architecture != item.arch ||
			!manifest.Files[i].Distribution || manifest.Files[i].SizeBytes <= 0 || manifest.Files[i].SizeBytes > item.limit {
			return nil, fmt.Errorf("missing or invalid native release member %s", item.name)
		}
		files = append(files, manifest.Files[i])
	}
	return files, nil
}

// InspectNative is a structural build check. It does not establish trust or
// authorize installation. StageNative calls it only after Ed25519 verification.
func InspectNative(archive, inventory, dest, arch, version, commit string) (NativeMetadata, error) {
	var meta NativeMetadata
	if st, err := os.Lstat(inventory); err != nil || !st.Mode().IsRegular() || st.Size() > maxMetadata {
		return meta, errors.New("missing or oversized native inventory")
	}
	if st, err := os.Lstat(archive); err != nil || !st.Mode().IsRegular() || st.Size() > maxArchive {
		return meta, errors.New("missing or oversized native archive")
	}
	data, err := os.ReadFile(inventory)
	if err != nil {
		return meta, err
	}
	if err := json.Unmarshal(data, &meta); err != nil {
		return meta, err
	}
	if err := meta.validate(arch, version, commit); err != nil {
		return meta, err
	}
	base := "livedock-bundle-" + arch + "-" + version
	return meta, extractNative(archive, dest, base, data, meta)
}

func copyBounded(source *os.Root, dest, name string, limit int64) error {
	in, err := source.OpenFile(name, os.O_RDONLY|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer in.Close()
	st, err := in.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() <= 0 || st.Size() > limit || st.Sys().(*syscall.Stat_t).Nlink != 1 {
		return fmt.Errorf("not a bounded regular file: %s", name)
	}
	var fs unix.Statfs_t
	if err := unix.Statfs(dest, &fs); err != nil || uint64(fs.Bavail)*uint64(fs.Bsize) < uint64(st.Size()+(32<<20)) {
		return errors.New("insufficient space for the native release snapshot")
	}
	target := filepath.Join(dest, name)
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return err
	}
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	n, copyErr := io.Copy(out, io.LimitReader(in, limit+1))
	closeErr := out.Close()
	if err := errors.Join(copyErr, closeErr); err != nil {
		return err
	}
	if n != st.Size() || n > limit {
		return fmt.Errorf("file size changed while staging %s", name)
	}
	return nil
}

func (m NativeMetadata) validate(arch, version, commit string) error {
	if (arch != "amd64" && arch != "arm64") || !versionPattern.MatchString(version) || !commitPattern.MatchString(commit) ||
		m.Format != 1 || m.Arch != arch || m.Version != version || m.Commit != commit ||
		m.Server != version || m.Watchdog != version || m.MediaMTX != nativeMediaMTX || m.Schema != nativeSchema {
		return errors.New("incompatible native release metadata")
	}
	var size int64
	if len(m.Files) != len(nativeFiles) {
		return errors.New("missing or unexpected native component")
	}
	for _, name := range nativeFiles {
		file, ok := m.Files[name]
		if !ok || file.Size < 0 || file.Size > maxExpanded || !hashPattern.MatchString(file.Hash) {
			return fmt.Errorf("invalid native inventory for %s", name)
		}
		size += file.Size
		if size > maxExpanded {
			return errors.New("native payload exceeds size limit")
		}
	}
	return nil
}

func extractNative(src, dst, base string, metadata []byte, m NativeMetadata) error {
	var fs unix.Statfs_t
	if err := unix.Statfs(filepath.Dir(dst), &fs); err != nil {
		return err
	}
	need := int64(maxMetadata + len(metadata))
	for _, file := range m.Files {
		need += file.Size + 4096
	}
	if uint64(fs.Bavail)*uint64(fs.Bsize) < uint64(need) {
		return errors.New("insufficient space to stage native payload")
	}
	if err := os.Mkdir(dst, 0o700); err != nil {
		return err
	}
	archive, err := os.Open(src)
	if err != nil {
		return err
	}
	defer archive.Close()
	z, err := gzip.NewReader(archive)
	if err != nil {
		return err
	}
	defer z.Close()
	stream := &io.LimitedReader{R: z, N: maxExpanded + 2*maxMetadata}
	reader := tar.NewReader(stream)
	seen := make(map[string]bool)
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		name, inside := strings.CutPrefix(header.Name, base+"/")
		if !inside || header.Typeflag != tar.TypeReg || seen[name] || header.Linkname != "" ||
			len(header.PAXRecords) != 0 || header.Uid != 0 || header.Gid != 0 {
			return errors.New("unexpected native archive entry")
		}
		entry, ok := m.Files[name]
		switch name {
		case "NATIVE.json":
			entry, ok = NativeFile{Size: int64(len(metadata)), Hash: sha256Hex(metadata)}, true
		case "SHA256SUMS":
			entry, ok = NativeFile{Size: header.Size}, header.Size > 0 && header.Size <= maxMetadata
		}
		mode := int64(0o644)
		if strings.HasPrefix(name, "bin/") || strings.HasSuffix(name, ".sh") {
			mode = 0o755
		}
		if !ok || entry.Size != header.Size || mode != header.Mode {
			return errors.New("native archive entry does not match required inventory or permissions")
		}
		seen[name] = true
		target := filepath.Join(dst, name)
		dir := filepath.Dir(target)
		if dir != dst {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
			if err := os.Chmod(dir, 0o755); err != nil {
				return err
			}
		}
		if err := extractNativeFile(target, os.FileMode(mode), reader, entry); err != nil {
			return err
		}
	}
	padding, err := io.ReadAll(io.LimitReader(stream, 10240))
	if err != nil || stream.N == 0 || len(padding) >= 10240 || len(seen) != len(nativeFiles)+2 ||
		slices.ContainsFunc(padding, func(b byte) bool { return b != 0 }) {
		return errors.New("truncated, incomplete or oversized native archive")
	}
	for _, name := range nativeFiles {
		if strings.HasPrefix(name, "bin/") {
			if err := checkELF(filepath.Join(dst, name), m.Arch); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
	}
	for name, want := range map[string]string{"BUNDLE_ARCH": m.Arch, "BUNDLE_VERSION": m.Version} {
		data, err := os.ReadFile(filepath.Join(dst, name))
		if err != nil || string(data) != want+"\n" {
			return errors.New("bundle identity disagrees with the signed native metadata")
		}
	}
	return nil
}

func extractNativeFile(target string, mode os.FileMode, reader io.Reader, entry NativeFile) error {
	f, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	h := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(f, h), reader)
	if err := errors.Join(copyErr, f.Chmod(mode), f.Close()); err != nil {
		return err
	}
	if n != entry.Size || (entry.Hash != "" && hex.EncodeToString(h.Sum(nil)) != entry.Hash) {
		return errors.New("native member bytes do not match signed inventory")
	}
	return nil
}

func verifyNativeFile(filename string, entry NativeFile) error {
	st, err := os.Lstat(filename)
	if err != nil || !st.Mode().IsRegular() || st.Size() != entry.Size {
		return fmt.Errorf("native member size or type mismatch: %s", filepath.Base(filename))
	}
	digest, err := hashFile(filename)
	if err != nil || digest != entry.Hash {
		return fmt.Errorf("native member hash mismatch: %s", filepath.Base(filename))
	}
	return nil
}

func checkELF(filename, arch string) error {
	f, err := elf.Open(filename)
	if err != nil {
		return errors.New("not a Linux ELF executable")
	}
	defer f.Close()
	machine := elf.EM_X86_64
	if arch == "arm64" {
		machine = elf.EM_AARCH64
	}
	if f.Class != elf.ELFCLASS64 || f.Data != elf.ELFDATA2LSB || f.Machine != machine ||
		(f.Type != elf.ET_EXEC && f.Type != elf.ET_DYN) || f.Entry == 0 {
		return errors.New("ELF architecture or type mismatch")
	}
	var entryLoaded bool
	for _, prog := range f.Progs {
		if prog.Type == elf.PT_INTERP {
			return errors.New("native executable requires a dynamic interpreter")
		}
		if prog.Type == elf.PT_LOAD && prog.Flags&elf.PF_X != 0 && f.Entry >= prog.Vaddr && f.Entry-prog.Vaddr < prog.Filesz {
			entryLoaded = true
		}
	}
	if !entryLoaded {
		return errors.New("native ELF has no executable entry segment")
	}
	return nil
}

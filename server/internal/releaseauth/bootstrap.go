package releaseauth

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

const PublicRepository = "vitorgfaustino/livedock"

var officialVersion = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-beta\.[1-9][0-9]*)?$`)
var candidateAttempt = regexp.MustCompile(`^[0-9]{2,}$`)

func IsOfficialVersion(version string) bool {
	return len(version) <= 64 && officialVersion.MatchString(version)
}

// FetchNative populates a private release-set directory with the assets
// required by StageNative. The transport provides only flat asset names.
func FetchNative(dst, arch, version string, opts VerifyOptions, openAsset func(string) (io.ReadCloser, error)) error {
	if !IsOfficialVersion(version) || (arch != "amd64" && arch != "arm64") {
		return errors.New("explicit stable or numbered Beta version and native architecture required")
	}
	for _, name := range []string{nativeManifest, nativeSignature} {
		if err := fetchAsset(dst, name, maxMetadata, openAsset); err != nil {
			return err
		}
	}
	manifest, _, err := authenticateNative(dst, opts)
	if err != nil {
		return fmt.Errorf("authenticate downloaded release: %w", err)
	}
	if err := authorizeDownload(manifest, version); err != nil {
		return err
	}
	files, err := nativeMembers(manifest, arch)
	if err != nil {
		return err
	}
	archive, inventory, record := files[0], files[1], files[2]
	for _, file := range []File{archive, record} {
		if err := fetchAsset(dst, file.Path, file.SizeBytes, openAsset); err != nil {
			return err
		}
		if err := verifyNativeFile(filepath.Join(dst, file.Path), NativeFile{Size: file.SizeBytes, Hash: file.SHA256}); err != nil {
			return err
		}
	}
	// The publication workflow ships the archive, with NATIVE.json inside.
	// Verify that member against its own signed entry as well as the archive.
	return recoverInventory(dst, archive.Path, inventory)
}

func authorizeDownload(manifest *Manifest, version string) error {
	channel := "stable"
	if strings.Contains(version, "-beta.") {
		channel = "beta"
	}
	tag := "v" + version
	publication := manifest.Publication
	if publication == nil {
		return errors.New("signed release lacks publication authorization")
	}
	_, dateErr := time.Parse(time.RFC3339, publication.AuthorizedAt)
	if manifest.State != "official-release" || manifest.Version != version || manifest.Channel != channel ||
		manifest.Source.Repository != PublicRepository || manifest.Source.Ref != "refs/heads/main" ||
		publication.Tag != tag || publication.Channel != channel || strings.TrimSpace(publication.AuthorizedBy) == "" ||
		dateErr != nil || publication.ReleaseURL != "https://github.com/"+PublicRepository+"/releases/tag/"+tag {
		return errors.New("signed release does not authorize this published version, channel and tag")
	}
	if ref := manifest.Source.BuildRef; ref != "" && ref != "refs/heads/main" {
		attempt, candidate := strings.CutPrefix(ref, "refs/heads/release/candidates/"+version+"/attempt-")
		if !candidate || !candidateAttempt.MatchString(attempt) {
			return errors.New("signed release has an invalid build reference for this version")
		}
	}
	return nil
}

func fetchAsset(dst, name string, limit int64, openAsset func(string) (io.ReadCloser, error)) error {
	var fs unix.Statfs_t
	if err := unix.Statfs(dst, &fs); err != nil || uint64(fs.Bavail)*uint64(fs.Bsize) < uint64(limit+(32<<20)) {
		return errors.New("insufficient space for the native download")
	}
	filename := filepath.Join(dst, name)
	if err := os.MkdirAll(filepath.Dir(filename), 0o700); err != nil {
		return err
	}
	src, err := openAsset(filepath.Base(name))
	if err != nil {
		return fmt.Errorf("download %q: %w", name, err)
	}
	defer src.Close()
	out, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	n, copyErr := io.Copy(out, io.LimitReader(src, limit+1))
	if err := errors.Join(copyErr, out.Close()); err != nil || n == 0 || n > limit {
		return fmt.Errorf("incomplete or oversized download of %q", name)
	}
	return nil
}

func recoverInventory(dst, archive string, inventory File) error {
	f, err := os.Open(filepath.Join(dst, archive))
	if err != nil {
		return err
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer z.Close()
	reader := tar.NewReader(io.LimitReader(z, maxExpanded+2*maxMetadata))
	want := strings.TrimSuffix(filepath.Base(archive), ".tar.gz") + "/NATIVE.json"
	for {
		header, err := reader.Next()
		if err != nil {
			return errors.New("missing inventory in authenticated native bundle")
		}
		if header.Name != want {
			continue
		}
		if header.Typeflag != tar.TypeReg || header.Size != inventory.SizeBytes {
			return errors.New("invalid inventory in authenticated native bundle")
		}
		entry := NativeFile{Size: inventory.SizeBytes, Hash: inventory.SHA256}
		return extractNativeFile(filepath.Join(dst, inventory.Path), 0o600, reader, entry)
	}
}

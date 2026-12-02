package releaseauth

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"debug/elf"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func nativeFixture(t *testing.T, arch string, edit func(NativeMetadata, *tar.Header) bool) (*fixture, string) {
	t.Helper()
	return nativeFixtureVersion(t, arch, "0.1.0-alpha.2", edit)
}

func nativeFixtureVersion(t *testing.T, arch, version string, edit func(NativeMetadata, *tar.Header) bool) (*fixture, string) {
	t.Helper()
	f := newFixture(t, "homologated-artifact")
	f.manifest.Version = version
	f.manifest.Files[3].Architecture = "noarch"
	contents := map[string][]byte{}
	bundleBase := "livedock-bundle-" + arch + "-" + f.manifest.Version
	meta := NativeMetadata{Format: 1, Arch: arch, Version: f.manifest.Version, Commit: f.manifest.Commit,
		Server: f.manifest.Version, Watchdog: f.manifest.Version, MediaMTX: nativeMediaMTX, Schema: nativeSchema,
		Files: map[string]NativeFile{}}
	for _, name := range nativeFiles {
		content := []byte("native test fixture\n")
		switch {
		case strings.HasPrefix(name, "bin/"):
			content = testELF(arch)
		case name == "BUNDLE_ARCH":
			content = []byte(arch + "\n")
		case name == "BUNDLE_VERSION":
			content = []byte(f.manifest.Version + "\n")
		}
		contents[name] = content
		meta.Files[name] = NativeFile{Size: int64(len(content)), Hash: sha256Hex(content)}
	}
	metaBytes, err := json.Marshal(meta)
	if err != nil {
		t.Fatal(err)
	}
	contents["NATIVE.json"] = metaBytes
	contents["SHA256SUMS"] = []byte("fixture\n")
	var buffer bytes.Buffer
	compressed := gzip.NewWriter(&buffer)
	archive := tar.NewWriter(compressed)
	for name, content := range contents {
		mode := int64(0o644)
		if strings.HasPrefix(name, "bin/") || strings.HasSuffix(name, ".sh") {
			mode = 0o755
		}
		header := &tar.Header{Name: bundleBase + "/" + name, Mode: mode, Size: int64(len(content)), Typeflag: tar.TypeReg}
		if edit != nil && !edit(meta, header) {
			continue
		}
		if err := archive.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if header.Size != 0 {
			if _, err := archive.Write(content); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	if err := compressed.Close(); err != nil {
		t.Fatal(err)
	}
	bundle := "server/" + bundleBase + ".tar.gz"
	for _, item := range []struct {
		name, kind string
		data       []byte
	}{
		{bundle, "native-bundle", buffer.Bytes()},
		{"server/NATIVE-" + arch + ".json", "native-metadata", metaBytes},
	} {
		file := writeFile(t, filepath.Join(f.root, item.name), string(item.data))
		file.Path, file.Kind, file.Architecture = item.name, item.kind, arch
		f.manifest.Files = append(f.manifest.Files, file)
	}
	signNative(t, f)
	return f, bundle
}

func signNative(t *testing.T, f *fixture) {
	t.Helper()
	data, err := json.Marshal(f.manifest)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(f.root, "release-manifest.json"), string(data))
	sig := Signature{Schema: SignatureSchema, Algorithm: "Ed25519", KeyID: f.keyID, SignedFile: "release-manifest.json",
		PublicKeySHA256: sha256Hex(f.key.Public().(ed25519.PublicKey)), SignedFileSHA256: sha256Hex(data),
		SignatureBase64: base64.StdEncoding.EncodeToString(ed25519.Sign(f.key, data))}
	envelope, err := json.Marshal(sig)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, f.signature, string(envelope))
}

func testELF(arch string) []byte {
	data := make([]byte, 121)
	copy(data, "\x7fELF\x02\x01\x01")
	machine := uint16(elf.EM_X86_64)
	if arch == "arm64" {
		machine = uint16(elf.EM_AARCH64)
	}
	le := binary.LittleEndian
	le.PutUint16(data[16:], uint16(elf.ET_EXEC))
	le.PutUint16(data[18:], machine)
	le.PutUint32(data[20:], 1)
	le.PutUint64(data[24:], 0x400078)
	le.PutUint64(data[32:], 64)
	le.PutUint16(data[52:], 64)
	le.PutUint16(data[54:], 56)
	le.PutUint16(data[56:], 1)
	le.PutUint32(data[64:], uint32(elf.PT_LOAD))
	le.PutUint32(data[68:], uint32(elf.PF_R|elf.PF_X))
	le.PutUint64(data[80:], 0x400000)
	le.PutUint64(data[96:], uint64(len(data)))
	le.PutUint64(data[104:], uint64(len(data)))
	return data
}

func nativeOptions(f *fixture) VerifyOptions {
	options := f.options("")
	options.ExpectedKeySHA256 = sha256Hex(f.key.Public().(ed25519.PublicKey))
	return options
}

func privateStage(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "stage")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestStageNativeSignedAMD64AndARM64(t *testing.T) {
	for _, arch := range []string{"amd64", "arm64"} {
		t.Run(arch, func(t *testing.T) {
			f, bundle := nativeFixture(t, arch, nil)
			target := privateStage(t)
			m, result, err := StageNative(f.root, target, arch, bundle, nativeOptions(f))
			if err != nil || !result.Signed || m.Arch != arch || m.Schema != nativeSchema {
				t.Fatalf("stage native: %v (%+v)", err, result)
			}
			// Activation consumes this protected snapshot, not the original.
			writeFile(t, filepath.Join(f.root, bundle), "changed after verification")
			bin := filepath.Join(target, "payload", "bin", "livedock-watchdog")
			info, err := os.Stat(bin)
			if err != nil || info.Mode().Perm() != 0o755 {
				t.Fatalf("missing executable watchdog in staging: %v", err)
			}
		})
	}
}

func TestStageNativeRejectsRelease(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*testing.T, *fixture, string, *VerifyOptions)
	}{
		{"bad signature", func(t *testing.T, f *fixture, _ string, _ *VerifyOptions) {
			s, err := LoadSignature(f.signature)
			if err != nil {
				t.Fatal(err)
			}
			s.SignatureBase64 = base64.StdEncoding.EncodeToString(make([]byte, 64))
			data, _ := json.Marshal(s)
			writeFile(t, f.signature, string(data))
		}},
		{"unsigned", func(t *testing.T, f *fixture, _ string, _ *VerifyOptions) {
			if err := os.Remove(f.signature); err != nil {
				t.Fatal(err)
			}
		}},
		{"unknown key", func(t *testing.T, f *fixture, _ string, o *VerifyOptions) { o.TrustedKeysDir = t.TempDir() }},
		{"wrong pin", func(_ *testing.T, _ *fixture, _ string, o *VerifyOptions) {
			o.ExpectedKeySHA256 = strings.Repeat("0", 64)
		}},
		{"revoked key", func(t *testing.T, f *fixture, _ string, _ *VerifyOptions) { writeFile(t, f.revoked, f.keyID+"\n") }},
		{"modified manifest", func(t *testing.T, f *fixture, _ string, _ *VerifyOptions) {
			p := filepath.Join(f.root, "release-manifest.json")
			data, _ := os.ReadFile(p)
			writeFile(t, p, string(data)+" ")
		}},
		{"modified archive", func(t *testing.T, f *fixture, bundle string, _ *VerifyOptions) {
			path := filepath.Join(f.root, bundle)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			data[len(data)/2] ^= 1
			writeFile(t, path, string(data))
		}},
		{"missing metadata", func(t *testing.T, f *fixture, _ string, _ *VerifyOptions) {
			if err := os.Remove(filepath.Join(f.root, "server/NATIVE-amd64.json")); err != nil {
				t.Fatal(err)
			}
		}},
		{"signed but not promoted", func(t *testing.T, f *fixture, _ string, _ *VerifyOptions) {
			f.manifest.State = "signed-artifact"
			signNative(t, f)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, bundle := nativeFixture(t, "amd64", nil)
			opts := nativeOptions(f)
			tc.mutate(t, f, bundle, &opts)
			target := privateStage(t)
			if _, _, err := StageNative(f.root, target, "amd64", bundle, opts); err == nil {
				t.Fatal("accepted invalid release")
			}
			if _, err := os.Stat(filepath.Join(target, "payload")); !os.IsNotExist(err) {
				t.Fatal("extracted payload before authenticity was established")
			}
		})
	}
}

func TestStageNativeRejectsInvalidInventory(t *testing.T) {
	for _, name := range []string{"nonexecuting", "unexpected path", "escaping path", "absolute path", "symlink", "hardlink", "missing watchdog unit"} {
		t.Run(name, func(t *testing.T) {
			f, bundle := nativeFixture(t, "amd64", func(_ NativeMetadata, h *tar.Header) bool {
				if strings.HasSuffix(h.Name, "/bin/livedock-server") {
					switch name {
					case "nonexecuting":
						h.Mode = 0o644
					case "unexpected path":
						h.Name = "unapproved/file"
					case "escaping path":
						h.Name = strings.TrimSuffix(h.Name, "bin/livedock-server") + "../unapproved"
					case "absolute path":
						h.Name = "/unapproved"
					case "symlink":
						h.Typeflag, h.Size, h.Linkname = tar.TypeSymlink, 0, "unapproved"
					case "hardlink":
						h.Typeflag, h.Size, h.Linkname = tar.TypeLink, 0, "unapproved"
					}
				}
				return name != "missing watchdog unit" || !strings.HasSuffix(h.Name, "/units/livedock-watchdog.service")
			})
			if _, _, err := StageNative(f.root, privateStage(t), "amd64", bundle, nativeOptions(f)); err == nil {
				t.Fatal("accepted invalid archive")
			}
		})
	}
	f, bundle := nativeFixture(t, "arm64", nil)
	if _, _, err := StageNative(f.root, privateStage(t), "amd64", bundle, nativeOptions(f)); err == nil {
		t.Fatal("accepted ARM64 bundle for AMD64 activation")
	}
}

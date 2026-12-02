package updates

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/livedock/livedock/server/internal/updates/updatestest"
)

func fixture(t *testing.T, manifest, payload string) []byte {
	t.Helper()
	raw, err := updatestest.Manifest(manifest)
	if err != nil {
		t.Fatal(err)
	}
	apk, err := updatestest.Build(raw, payload)
	if err != nil {
		t.Fatal(err)
	}
	return apk
}

func writeTempAPK(t *testing.T, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.apk")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func testPolicy() Policy {
	return Policy{
		PackageName:  "app.livedock.test",
		MinSDK:       31,
		MaxTargetSDK: 35,
		MaxBytes:     4 << 20,
	}
}

func TestVerifyBasicAPK(t *testing.T) {
	apk := fixture(t, "version3", "")
	path := writeTempAPK(t, apk)
	artifact, err := VerifyFile(path, testPolicy())
	if err != nil {
		t.Fatal(err)
	}
	if artifact.PackageName != "app.livedock.test" || artifact.VersionCode != 3 ||
		artifact.VersionName != "1.3.0" || artifact.MinSDK != 31 || artifact.TargetSDK != 34 {
		t.Fatalf("unexpected artifact: %+v", artifact)
	}
	sum := sha256.Sum256(apk)
	if artifact.SHA256 != hex.EncodeToString(sum[:]) || artifact.Size != int64(len(apk)) {
		t.Fatalf("integrity metadata mismatch: %+v", artifact)
	}
}

func TestVerifyRejectsWrongPackage(t *testing.T) {
	path := writeTempAPK(t, fixture(t, "wrong-package", ""))
	_, err := VerifyFile(path, testPolicy())
	if err == nil || !strings.Contains(err.Error(), "package") {
		t.Fatalf("expected package rejection, got %v", err)
	}
}

func TestVerifyRejectsDebuggableAPK(t *testing.T) {
	path := writeTempAPK(t, fixture(t, "debug", ""))
	_, err := VerifyFile(path, testPolicy())
	if err == nil || !strings.Contains(err.Error(), "debuggable") {
		t.Fatalf("expected debug rejection, got %v", err)
	}
}

func TestVerifyRejectsSplitAPK(t *testing.T) {
	path := writeTempAPK(t, fixture(t, "split", ""))
	_, err := VerifyFile(path, testPolicy())
	if err == nil || !strings.Contains(err.Error(), "split") {
		t.Fatalf("expected split rejection, got %v", err)
	}
}

func TestVerifyRejectsNonAPK(t *testing.T) {
	path := writeTempAPK(t, []byte("this is not a zip file"))
	_, err := VerifyFile(path, testPolicy())
	if err == nil {
		t.Fatal("expected rejection")
	}
}

func TestVerifyRejectsTruncatedAPK(t *testing.T) {
	apk := fixture(t, "version3", "")
	path := writeTempAPK(t, apk[:len(apk)/3])
	_, err := VerifyFile(path, testPolicy())
	if err == nil {
		t.Fatal("expected rejection")
	}
}

func TestZIPPreflightChecksDirectoryBounds(t *testing.T) {
	apk := fixture(t, "version3", "")
	if !checkZIPDirectory(bytes.NewReader(apk), int64(len(apk))) {
		t.Fatal("fixture must pass preflight")
	}
	for name, change := range map[string]func([]byte, []byte){
		"entry count": func(end, _ []byte) {
			le.PutUint16(end[8:], le.Uint16(end[8:])+1)
			le.PutUint16(end[10:], le.Uint16(end[10:])+1)
		},
		"ZIP64 marker": func(end, _ []byte) {
			le.PutUint16(end[8:], 65535)
			le.PutUint16(end[10:], 65535)
		},
		"directory size": func(end, _ []byte) {
			le.PutUint32(end[12:], maxZIPDirectoryBytes+1)
		},
		"directory offset": func(end, _ []byte) {
			le.PutUint32(end[16:], le.Uint32(end[16:])+1)
		},
		"entry offset": func(_ []byte, directory []byte) {
			le.PutUint32(directory[42:], 0x7fffffff)
		},
		"entry length": func(_ []byte, directory []byte) {
			le.PutUint16(directory[30:], 65535)
		},
	} {
		t.Run(name, func(t *testing.T) {
			data := bytes.Clone(apk)
			end := data[len(data)-22:]
			change(end, data[le.Uint32(end[16:]):])
			if checkZIPDirectory(bytes.NewReader(data), int64(len(data))) {
				t.Fatal("malformed directory passed preflight")
			}
		})
	}
}

func TestManifestPreflightChecksFieldBounds(t *testing.T) {
	raw, err := updatestest.Manifest("version3")
	if err != nil {
		t.Fatal(err)
	}
	if !checkBinaryManifest(raw) {
		t.Fatal("fixture must pass preflight")
	}
	for name, change := range map[string]func([]byte){
		"string count": func(data []byte) { le.PutUint32(data[16:], 8193) },
		"style count":  func(data []byte) { le.PutUint32(data[20:], 8193) },
		"chunk length": func(data []byte) { le.PutUint32(data[12:], uint32(len(data))) },
		"string offset": func(data []byte) {
			le.PutUint32(data[8+28:], uint32(len(data)))
		},
		"attribute count": func(data []byte) {
			for offset := 8; offset < len(data); offset += int(le.Uint32(data[offset+4:])) {
				chunk := data[offset:]
				if le.Uint16(chunk) == 0x0102 {
					le.PutUint16(chunk[int(le.Uint16(chunk[2:]))+12:], 257)
					return
				}
			}
			t.Fatal("fixture has no element")
		},
	} {
		t.Run(name, func(t *testing.T) {
			data := bytes.Clone(raw)
			change(data)
			if checkBinaryManifest(data) {
				t.Fatal("malformed manifest passed preflight")
			}
		})
	}
}

func TestVerifyRejectsInvalidManifest(t *testing.T) {
	invalid, err := updatestest.Build([]byte("not a binary AndroidManifest.xml"), "")
	if err != nil {
		t.Fatal(err)
	}
	path := writeTempAPK(t, invalid)
	_, err = VerifyFile(path, testPolicy())
	if err == nil {
		t.Fatal("expected manifest rejection")
	}
}

func TestVerifyRejectsDivergentDigest(t *testing.T) {
	apk := fixture(t, "version3", "")
	path := writeTempAPK(t, apk)
	_, err := VerifyFileWithDigest(path, int64(len(apk)), strings.Repeat("0", 64), testPolicy())
	if err == nil || !strings.Contains(err.Error(), "SHA-256") {
		t.Fatalf("expected digest rejection, got %v", err)
	}
}

func TestVerifyRejectsOversizePolicy(t *testing.T) {
	path := writeTempAPK(t, fixture(t, "version3", ""))
	policy := testPolicy()
	policy.MaxBytes = 1024
	_, err := VerifyFile(path, policy)
	if err == nil || !strings.Contains(err.Error(), "limite") {
		t.Fatalf("expected size rejection, got %v", err)
	}
}

func TestVerifyRejectsAABLayout(t *testing.T) {
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, name := range []string{"BundleConfig.pb", "base/manifest/AndroidManifest.xml"} {
		entry, err := writer.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		entry.Write([]byte("fixture"))
	}
	writer.Close()
	path := writeTempAPK(t, buffer.Bytes())
	_, err := VerifyFile(path, testPolicy())
	if err == nil {
		t.Fatal("expected AAB rejection")
	}
}

func TestVerifyDoesNotRequireAnySignature(t *testing.T) {
	// The server only verifies structure and metadata. This unsigned fixture must
	// be accepted; Android owns signature validation.
	path := writeTempAPK(t, fixture(t, "version3", "unsigned-but-structurally-valid"))
	if _, err := VerifyFile(path, testPolicy()); err != nil {
		t.Fatalf("structural fixture rejected: %v", err)
	}
}

func TestOfficialAPKWhenProvided(t *testing.T) {
	path := os.Getenv("LIVEDOCK_OFFICIAL_APK")
	if path == "" {
		t.Skip("set LIVEDOCK_OFFICIAL_APK to inspect a real artifact")
	}
	artifact, err := VerifyFile(path, DefaultPolicy())
	if err != nil {
		t.Fatal(err)
	}
	if artifact.PackageName != OfficialPackage || artifact.VersionCode <= 0 {
		t.Fatalf("unexpected official artifact: %+v", artifact)
	}
}

func BenchmarkVerifyOfficialAPK(b *testing.B) {
	path := os.Getenv("LIVEDOCK_OFFICIAL_APK")
	if path == "" {
		b.Skip("set LIVEDOCK_OFFICIAL_APK to benchmark a real artifact")
	}
	policy := DefaultPolicy()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := VerifyFile(path, policy); err != nil {
			b.Fatal(err)
		}
	}
}

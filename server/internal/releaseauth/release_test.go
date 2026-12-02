package releaseauth

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const testCert = "ce48ca3574bc1aee866d6016c4915afde8fe53dbc659150817d766bfac36a17b"

type fixture struct {
	root      string
	manifest  *Manifest
	data      []byte
	key       ed25519.PrivateKey
	keyID     string
	keysDir   string
	revoked   string
	signature string
	record    string
}

func writeFile(t *testing.T, path, content string) File {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(content))
	return File{
		Name:         filepath.Base(path),
		Path:         path,
		Kind:         kindFor(path),
		SizeBytes:    int64(len(content)),
		SHA256:       hex.EncodeToString(sum[:]),
		Distribution: true,
	}
}

func kindFor(path string) string {
	switch {
	case filepath.Ext(path) == ".apk":
		return "android-apk"
	case filepath.Base(path) == "homologation.json":
		return "homologation-record"
	default:
		return "artifact"
	}
}

func newFixture(t *testing.T, state string) *fixture {
	t.Helper()
	root := t.TempDir()
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	keyID := "test-release-key"
	keysDir := filepath.Join(root, "trust")
	if err := os.MkdirAll(keysDir, 0o755); err != nil {
		t.Fatal(err)
	}
	publicDER, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		t.Fatal(err)
	}
	publicPEM := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicDER})
	if err := os.WriteFile(filepath.Join(keysDir, keyID+".pub"), publicPEM, 0o644); err != nil {
		t.Fatal(err)
	}
	revoked := filepath.Join(root, "revoked.txt")
	if err := os.WriteFile(revoked, []byte("# revoked keys\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	serverFile := writeFile(t, filepath.Join(root, "server/artifact.bin"), "server-binary")
	serverFile.Path = "server/artifact.bin"
	unsigned := writeFile(t, filepath.Join(root, "android/unsigned.apk"), "unsigned-apk")
	unsigned.Path = "android/unsigned.apk"
	signed := writeFile(t, filepath.Join(root, "android/signed.apk"), "signed-apk")
	signed.Path = "android/signed.apk"
	recordPath := filepath.Join(root, "homologation/homologation.json")
	record := HomologationRecord{
		Schema: "livedock.android.homologation/v1",
		Status: "approved-with-caveats",
	}
	record.Artifact.File = signed.Name
	record.Artifact.SizeBytes = signed.SizeBytes
	record.Artifact.SHA256 = signed.SHA256
	record.Identity.ApplicationID = "app.livedock.android"
	record.Identity.VersionName = "0.1.0-alpha.2"
	record.Identity.VersionCode = 2
	record.Signing.CertificateSHA256 = testCert
	recordData, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	recordFile := writeFile(t, recordPath, string(recordData)+"\n")
	recordFile.Path = "homologation/homologation.json"

	manifest := &Manifest{
		Schema:      ManifestSchema,
		Product:     "LiveDock",
		Version:     "0.1.0-alpha.2",
		Channel:     "alpha-internal",
		State:       state,
		Commit:      "4b04c0e9433ce1a1b2c3d4e5f60718293a4b5c6d",
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
		Source:      Source{Repository: "your-org/livedock", Ref: "refs/heads/develop"},
		Files:       []File{serverFile, unsigned, signed, recordFile},
		Android: Android{
			ApplicationID:     "app.livedock.android",
			VersionName:       "0.1.0-alpha.2",
			VersionCode:       2,
			UnsignedAPK:       "android/unsigned.apk",
			UnsignedAPKSHA256: unsigned.SHA256,
			DebugAPK:          "android/debug.apk",
			DebugAPKSHA256:    unsigned.SHA256,
		},
		Homologation: Homologation{Status: "not-homologated"},
		Authentication: Authentication{
			Scheme:        "ed25519",
			SignatureFile: "release-manifest.json.ed25519.sig",
		},
	}
	if states[state] >= states["signed-artifact"] {
		manifest.Android.Signed = true
		manifest.Android.CertificateSHA256 = testCert
		manifest.Android.SignedAPK = "android/signed.apk"
		manifest.Android.SignedAPKSHA256 = signed.SHA256
		manifest.Homologation = Homologation{Status: "approved-with-caveats", Record: "homologation/homologation.json"}
		if states[state] >= states["homologated-artifact"] {
			manifest.Android.Homologated = true
		}
	}
	manifestData, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	manifestData = append(manifestData, '\n')
	manifestPath := filepath.Join(root, "release-manifest.json")
	if err := os.WriteFile(manifestPath, manifestData, 0o644); err != nil {
		t.Fatal(err)
	}
	signature := ed25519.Sign(privateKey, manifestData)
	sum := sha256.Sum256(manifestData)
	envelope := Signature{
		Schema:           SignatureSchema,
		Algorithm:        "Ed25519",
		KeyID:            keyID,
		PublicKeySHA256:  hex.EncodeToString(sha256Sum(publicKey)),
		SignedFile:       "release-manifest.json",
		SignedFileSHA256: hex.EncodeToString(sum[:]),
		SignatureBase64:  base64.StdEncoding.EncodeToString(signature),
		SignedAt:         time.Now().UTC().Format(time.RFC3339),
	}
	envelopeData, err := json.MarshalIndent(envelope, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	signaturePath := manifestPath + ".ed25519.sig"
	if err := os.WriteFile(signaturePath, envelopeData, 0o644); err != nil {
		t.Fatal(err)
	}
	return &fixture{
		root:      root,
		manifest:  manifest,
		data:      manifestData,
		key:       privateKey,
		keyID:     keyID,
		keysDir:   keysDir,
		revoked:   revoked,
		signature: signaturePath,
		record:    "homologation/homologation.json",
	}
}

func sha256Sum(data []byte) []byte {
	sum := sha256.Sum256(data)
	return sum[:]
}

func (f *fixture) options(state string) VerifyOptions {
	return VerifyOptions{
		Root:               f.root,
		ManifestPath:       filepath.Join(f.root, "release-manifest.json"),
		SignaturePath:      f.signature,
		TrustedKeysDir:     f.keysDir,
		RevokedKeysFile:    f.revoked,
		ExpectedCertSHA256: testCert,
		HomologationRecord: f.record,
		RequireState:       state,
		AllowUnsigned:      true,
		Subset:             "all",
	}
}

func TestVerifyUnsignedCandidate(t *testing.T) {
	f := newFixture(t, "release-candidate")
	result, err := Verify(f.options("release-candidate"))
	if err != nil {
		t.Fatal(err)
	}
	if !result.Signed || result.KeyID != f.keyID || result.Files != 4 {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestUnsignedCandidateRequiresExplicitAllow(t *testing.T) {
	f := newFixture(t, "release-candidate")
	if err := os.Remove(f.signature); err != nil {
		t.Fatal(err)
	}
	options := f.options("release-candidate")
	options.SignaturePath = ""
	options.AllowUnsigned = false
	if _, err := Verify(options); err == nil {
		t.Fatal("unsigned manifest was accepted without --allow-unsigned")
	}
}

func TestTamperedArtifactFails(t *testing.T) {
	f := newFixture(t, "release-candidate")
	if err := os.WriteFile(filepath.Join(f.root, "server/artifact.bin"), []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(f.options("release-candidate")); err == nil {
		t.Fatal("tampered artifact was accepted")
	}
}

func TestTamperedManifestFails(t *testing.T) {
	f := newFixture(t, "release-candidate")
	if err := os.WriteFile(filepath.Join(f.root, "release-manifest.json"), append(f.data, ' '), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(f.options("release-candidate")); err == nil {
		t.Fatal("tampered manifest was accepted")
	}
}

func TestWrongKeyFails(t *testing.T) {
	f := newFixture(t, "release-candidate")
	otherPublic, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(otherPublic)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.keysDir, f.keyID+".pub"), pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(f.options("release-candidate")); err == nil {
		t.Fatal("manifest signed by a different key was accepted")
	}
}

func TestRevokedKeyFails(t *testing.T) {
	f := newFixture(t, "release-candidate")
	if err := os.WriteFile(f.revoked, []byte(f.keyID+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(f.options("release-candidate")); err == nil {
		t.Fatal("revoked key was accepted")
	}
}

func TestSignedStateNeedsSignature(t *testing.T) {
	f := newFixture(t, "signed-artifact")
	if err := os.Remove(f.signature); err != nil {
		t.Fatal(err)
	}
	options := f.options("signed-artifact")
	options.SignaturePath = ""
	options.AllowUnsigned = true
	if _, err := Verify(options); err == nil {
		t.Fatal("signed-artifact manifest without a signature was accepted")
	}
}

func TestHomologatedArtifactMatchesRecord(t *testing.T) {
	f := newFixture(t, "homologated-artifact")
	result, err := Verify(f.options("homologated-artifact"))
	if err != nil {
		t.Fatal(err)
	}
	if !result.Signed || result.Files != 4 {
		t.Fatalf("unexpected result: %+v", result)
	}

	recordPath := filepath.Join(f.root, f.record)
	data, err := os.ReadFile(recordPath)
	if err != nil {
		t.Fatal(err)
	}
	var record HomologationRecord
	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatal(err)
	}
	record.Artifact.SHA256 = "0000000000000000000000000000000000000000000000000000000000000000"
	updated, _ := json.Marshal(record)
	if err := os.WriteFile(recordPath, updated, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(f.options("homologated-artifact")); err == nil {
		t.Fatal("homologation record with a different APK hash was accepted")
	}
}

func TestServerSubsetSkipsAndroid(t *testing.T) {
	f := newFixture(t, "release-candidate")
	options := f.options("release-candidate")
	options.Subset = "server"
	result, err := Verify(options)
	if err != nil {
		t.Fatal(err)
	}
	if result.Files != 2 {
		t.Fatalf("server subset verified %d files, expected 2", result.Files)
	}
}

func TestDistributionProfileValidation(t *testing.T) {
	f := newFixture(t, "release-candidate")
	f.manifest.Distribution = Distribution{
		Profile:         "native",
		IncludesServer:  true,
		IncludesAndroid: true,
		IncludesDocker:  false,
	}
	if err := f.manifest.Validate(); err != nil {
		t.Fatalf("valid native profile was rejected: %v", err)
	}

	docker := writeFile(t, filepath.Join(f.root, "docker/image.docker.tar"), "docker-image")
	docker.Path = "docker/image.docker.tar"
	f.manifest.Files = append(f.manifest.Files, docker)
	f.manifest.Distribution.IncludesDocker = true
	if err := f.manifest.Validate(); err == nil {
		t.Fatal("native profile with a Docker artifact was accepted")
	}

	f.manifest.Distribution = Distribution{
		Profile:         "full",
		IncludesServer:  true,
		IncludesAndroid: true,
		IncludesDocker:  true,
	}
	if err := f.manifest.Validate(); err != nil {
		t.Fatalf("valid full profile was rejected: %v", err)
	}

	f.manifest.Distribution.IncludesDocker = false
	if err := f.manifest.Validate(); err == nil {
		t.Fatal("full profile without includes_docker was accepted")
	}
}

func TestNativeSubsetExcludesDocker(t *testing.T) {
	cases := []struct {
		path string
		kind string
		want bool
	}{
		{"server/livedock-server-linux-amd64", "server-binary", true},
		{"server/livedock-bundle-amd64-0.1.0-alpha.2.tar.gz", "native-bundle", true},
		{"android/app-release-unsigned.apk", "android-unsigned-apk", true},
		{"docker/server.docker.tar", "container-image-archive", false},
		{"docker/docker-images.json", "container-image-metadata", false},
	}
	for _, tc := range cases {
		if got := subsetIncludes("native", tc.path, tc.kind); got != tc.want {
			t.Fatalf("subsetIncludes(native, %q, %q) = %v, want %v", tc.path, tc.kind, got, tc.want)
		}
	}
}

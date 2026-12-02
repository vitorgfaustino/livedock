// Package releaseauth verifies detached Ed25519 release manifests and their
// artifact hashes without trusting filenames, HTTPS or SHA-256 alone.
package releaseauth

import (
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const ManifestSchema = "livedock.release-manifest/v1"
const SignatureSchema = "livedock.release-signature/v1"

var (
	versionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+([.-][A-Za-z0-9.-]+)?$`)
	commitPattern  = regexp.MustCompile(`^[0-9a-f]{40}$`)
	hashPattern    = regexp.MustCompile(`^[0-9a-f]{64}$`)
	keyIDPattern   = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
	states         = map[string]int{
		"development-build":    0,
		"release-candidate":    1,
		"signed-artifact":      2,
		"homologated-artifact": 3,
		"official-release":     4,
	}
)

type Source struct {
	Repository string `json:"repository"`
	Ref        string `json:"ref"`
	BuildRef   string `json:"build_ref,omitempty"`
	Dirty      bool   `json:"dirty"`
}

type File struct {
	Name         string `json:"name"`
	Path         string `json:"path"`
	Kind         string `json:"kind"`
	Architecture string `json:"architecture,omitempty"`
	SizeBytes    int64  `json:"size_bytes"`
	SHA256       string `json:"sha256"`
	Distribution bool   `json:"distribution"`
}

type Android struct {
	ApplicationID     string `json:"application_id,omitempty"`
	VersionName       string `json:"version_name,omitempty"`
	VersionCode       int    `json:"version_code,omitempty"`
	CertificateSHA256 string `json:"certificate_sha256,omitempty"`
	Signed            bool   `json:"signed"`
	Homologated       bool   `json:"homologated"`
	UnsignedAPK       string `json:"unsigned_apk,omitempty"`
	UnsignedAPKSHA256 string `json:"unsigned_apk_sha256,omitempty"`
	SignedAPK         string `json:"signed_apk,omitempty"`
	SignedAPKSHA256   string `json:"signed_apk_sha256,omitempty"`
	Metadata          string `json:"metadata,omitempty"`
	SBOM              string `json:"sbom,omitempty"`
	DebugAPK          string `json:"debug_apk,omitempty"`
	DebugAPKSHA256    string `json:"debug_apk_sha256,omitempty"`
}

type Homologation struct {
	Status string `json:"status"`
	Record string `json:"record,omitempty"`
}

type Authentication struct {
	Scheme        string `json:"scheme"`
	SignatureFile string `json:"signature_file"`
}

type Distribution struct {
	Profile         string `json:"profile"`
	IncludesServer  bool   `json:"includes_server"`
	IncludesAndroid bool   `json:"includes_android"`
	IncludesDocker  bool   `json:"includes_docker"`
}

type History struct {
	State          string `json:"state"`
	ManifestSHA256 string `json:"manifest_sha256"`
	At             string `json:"at"`
}

type Publication struct {
	Tag          string `json:"tag"`
	ReleaseURL   string `json:"release_url"`
	Channel      string `json:"channel"`
	AuthorizedBy string `json:"authorized_by"`
	AuthorizedAt string `json:"authorized_at"`
}

type Manifest struct {
	Schema         string         `json:"schema"`
	Product        string         `json:"product"`
	Version        string         `json:"version"`
	Channel        string         `json:"channel"`
	State          string         `json:"state"`
	Commit         string         `json:"commit"`
	Source         Source         `json:"source"`
	GeneratedAt    string         `json:"generated_at"`
	Distribution   Distribution   `json:"distribution"`
	Files          []File         `json:"files"`
	Android        Android        `json:"android"`
	Homologation   Homologation   `json:"homologation"`
	Authentication Authentication `json:"authentication"`
	History        []History      `json:"history,omitempty"`
	Publication    *Publication   `json:"publication,omitempty"`
}

type Signature struct {
	Schema           string `json:"schema"`
	Algorithm        string `json:"algorithm"`
	KeyID            string `json:"key_id"`
	PublicKeySHA256  string `json:"public_key_sha256"`
	SignedFile       string `json:"signed_file"`
	SignedFileSHA256 string `json:"signed_file_sha256"`
	SignatureBase64  string `json:"signature_base64"`
	SignedAt         string `json:"signed_at"`
}

type HomologationRecord struct {
	Schema   string `json:"schema"`
	Status   string `json:"status"`
	Artifact struct {
		File      string `json:"file"`
		SizeBytes int64  `json:"size_bytes"`
		SHA256    string `json:"sha256"`
	} `json:"artifact"`
	Identity struct {
		ApplicationID string `json:"application_id"`
		VersionName   string `json:"version_name"`
		VersionCode   int    `json:"version_code"`
	} `json:"identity"`
	Signing struct {
		CertificateSHA256 string `json:"certificate_sha256"`
	} `json:"signing"`
}

type VerifyOptions struct {
	Root               string
	ManifestPath       string
	SignaturePath      string
	TrustedKeysDir     string
	RevokedKeysFile    string
	ExpectedKeySHA256  string
	ExpectedCertSHA256 string
	HomologationRecord string
	RequireState       string
	AllowUnsigned      bool
	Subset             string
}

type Result struct {
	Version   string
	State     string
	Commit    string
	Signed    bool
	KeyID     string
	KeySHA256 string
	Files     int
}

func LoadManifest(path string) (*Manifest, []byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("read manifest: %w", err)
	}
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, nil, fmt.Errorf("parse manifest: %w", err)
	}
	if err := manifest.Validate(); err != nil {
		return nil, nil, err
	}
	return &manifest, data, nil
}

func (m *Manifest) Validate() error {
	if m.Schema != ManifestSchema {
		return fmt.Errorf("unsupported manifest schema %q", m.Schema)
	}
	if m.Product != "LiveDock" {
		return fmt.Errorf("unexpected product %q", m.Product)
	}
	if !versionPattern.MatchString(m.Version) {
		return fmt.Errorf("invalid version %q", m.Version)
	}
	switch m.Channel {
	case "alpha-internal", "beta", "stable":
	default:
		return fmt.Errorf("invalid channel %q", m.Channel)
	}
	if _, ok := states[m.State]; !ok {
		return fmt.Errorf("invalid release state %q", m.State)
	}
	if !commitPattern.MatchString(m.Commit) {
		return fmt.Errorf("invalid commit %q", m.Commit)
	}
	if m.Source.Repository == "" || m.Source.Ref == "" {
		return errors.New("source repository and ref are required")
	}
	if m.Source.Dirty {
		return errors.New("release manifests must be generated from a clean worktree")
	}
	if m.Authentication.Scheme != "ed25519" {
		return fmt.Errorf("unsupported authentication scheme %q", m.Authentication.Scheme)
	}
	if m.Authentication.SignatureFile == "" {
		return errors.New("authentication.signature_file is required")
	}
	seen := map[string]bool{}
	for _, file := range m.Files {
		if file.Name == "" || file.Kind == "" {
			return fmt.Errorf("artifact is missing name or kind: %+v", file)
		}
		if err := ValidateRelativePath(file.Path); err != nil {
			return err
		}
		if file.SizeBytes < 0 || !hashPattern.MatchString(file.SHA256) {
			return fmt.Errorf("invalid size or hash for %s", file.Path)
		}
		if seen[file.Path] {
			return fmt.Errorf("duplicate artifact path %s", file.Path)
		}
		seen[file.Path] = true
	}
	if len(m.Files) == 0 {
		return errors.New("manifest has no artifacts")
	}
	if err := m.validateDistribution(); err != nil {
		return err
	}
	return nil
}

func (m *Manifest) validateDistribution() error {
	if m.Distribution.Profile == "" {
		return nil // legacy manifests without an explicit distribution profile
	}
	switch m.Distribution.Profile {
	case "native", "full":
	default:
		return fmt.Errorf("invalid distribution profile %q", m.Distribution.Profile)
	}
	hasServer, hasAndroid, hasDocker := false, false, false
	for _, file := range m.Files {
		path := filepath.ToSlash(file.Path)
		switch {
		case strings.HasPrefix(path, "server/"):
			hasServer = true
		case strings.HasPrefix(path, "android/"):
			hasAndroid = true
		case strings.HasPrefix(path, "docker/"):
			hasDocker = true
		}
	}
	if !hasServer || !hasAndroid {
		return errors.New("distribution profile requires both server and android artifacts")
	}
	if m.Distribution.IncludesServer != hasServer {
		return errors.New("distribution.includes_server does not match the manifest")
	}
	if m.Distribution.IncludesAndroid != hasAndroid {
		return errors.New("distribution.includes_android does not match the manifest")
	}
	if m.Distribution.IncludesDocker != hasDocker {
		return errors.New("distribution.includes_docker does not match the manifest")
	}
	if m.Distribution.Profile == "native" && hasDocker {
		return errors.New("native distribution profile must not contain Docker artifacts")
	}
	if m.Distribution.Profile == "full" && !hasDocker {
		return errors.New("full distribution profile requires Docker artifacts")
	}
	return nil
}

func ValidateRelativePath(path string) error {
	if path == "" || strings.ContainsRune(path, '\\') {
		return fmt.Errorf("invalid artifact path %q", path)
	}
	if filepath.IsAbs(path) {
		return fmt.Errorf("absolute artifact path %q", path)
	}
	clean := filepath.Clean(path)
	if clean == "." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) || strings.Contains(clean, string(os.PathSeparator)+".."+string(os.PathSeparator)) {
		return fmt.Errorf("artifact path escapes the release root: %q", path)
	}
	return nil
}

func RequireState(actual, minimum string) error {
	actualRank, ok := states[actual]
	if !ok {
		return fmt.Errorf("invalid state %q", actual)
	}
	minimumRank, ok := states[minimum]
	if !ok {
		return fmt.Errorf("invalid required state %q", minimum)
	}
	if actualRank < minimumRank {
		return fmt.Errorf("release state %s is below the required %s", actual, minimum)
	}
	return nil
}

func LoadSignature(path string) (*Signature, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read signature: %w", err)
	}
	var signature Signature
	if err := json.Unmarshal(data, &signature); err != nil {
		return nil, fmt.Errorf("parse signature: %w", err)
	}
	if signature.Schema != SignatureSchema || signature.Algorithm != "Ed25519" {
		return nil, errors.New("unsupported signature envelope")
	}
	if !keyIDPattern.MatchString(signature.KeyID) {
		return nil, fmt.Errorf("invalid key id %q", signature.KeyID)
	}
	if !hashPattern.MatchString(signature.PublicKeySHA256) || !hashPattern.MatchString(signature.SignedFileSHA256) {
		return nil, errors.New("invalid signature fingerprint or manifest hash")
	}
	return &signature, nil
}

func VerifySignature(manifestData []byte, signature *Signature, trustedKeysDir, revokedFile, expectedKeySHA256 string) error {
	revoked, err := loadRevoked(revokedFile)
	if err != nil {
		return err
	}
	if revoked[signature.KeyID] {
		return fmt.Errorf("release key %s is revoked", signature.KeyID)
	}
	keyPath := filepath.Join(trustedKeysDir, signature.KeyID+".pub")
	keyData, err := os.ReadFile(keyPath)
	if err != nil {
		return fmt.Errorf("trusted public key %s is unavailable: %w", signature.KeyID, err)
	}
	block, _ := pem.Decode(keyData)
	if block == nil {
		return errors.New("trusted public key is not PEM")
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return fmt.Errorf("parse public key: %w", err)
	}
	publicKey, ok := parsed.(ed25519.PublicKey)
	if !ok {
		return errors.New("trusted key is not Ed25519")
	}
	fingerprint := sha256.Sum256(publicKey)
	fingerprintHex := hex.EncodeToString(fingerprint[:])
	if fingerprintHex != signature.PublicKeySHA256 {
		return errors.New("signature key fingerprint does not match the trusted key")
	}
	if expectedKeySHA256 != "" && strings.ToLower(expectedKeySHA256) != fingerprintHex {
		return errors.New("signature key does not match the pinned server release key")
	}
	if signature.SignedFileSHA256 != sha256Hex(manifestData) {
		return errors.New("signature does not cover this manifest")
	}
	raw, err := base64.StdEncoding.DecodeString(signature.SignatureBase64)
	if err != nil {
		return fmt.Errorf("decode signature: %w", err)
	}
	if !ed25519.Verify(publicKey, manifestData, raw) {
		return errors.New("Ed25519 signature verification failed")
	}
	return nil
}

func loadRevoked(path string) (map[string]bool, error) {
	revoked := map[string]bool{}
	if path == "" {
		return revoked, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return revoked, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read revoked keys: %w", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		revoked[line] = true
	}
	return revoked, nil
}

func (m *Manifest) VerifyFiles(root, subset string) (int, error) {
	count := 0
	for _, file := range m.Files {
		if !subsetIncludes(subset, file.Path, file.Kind) {
			continue
		}
		path := filepath.Join(root, file.Path)
		info, err := os.Lstat(path)
		if err != nil {
			return count, fmt.Errorf("missing artifact %s: %w", file.Path, err)
		}
		if !info.Mode().IsRegular() {
			return count, fmt.Errorf("artifact %s is not a regular file", file.Path)
		}
		if info.Size() != file.SizeBytes {
			return count, fmt.Errorf("size mismatch for %s", file.Path)
		}
		hash, err := hashFile(path)
		if err != nil {
			return count, err
		}
		if hash != file.SHA256 {
			return count, fmt.Errorf("SHA-256 mismatch for %s", file.Path)
		}
		count++
	}
	if count == 0 {
		return 0, errors.New("no artifacts matched the requested subset")
	}
	if err := verifyChecksums(root); err != nil {
		return count, err
	}
	return count, nil
}

func subsetIncludes(subset, path, kind string) bool {
	switch subset {
	case "", "all":
		return true
	case "native":
		return !strings.HasPrefix(filepath.ToSlash(path), "docker/") && !strings.HasPrefix(kind, "container-")
	case "server":
		return !strings.HasPrefix(filepath.ToSlash(path), "android/") && kind != "android-apk" && kind != "android-metadata"
	case "android":
		return strings.HasPrefix(filepath.ToSlash(path), "android/") || kind == "android-apk" || kind == "android-metadata"
	default:
		return false
	}
}

func verifyChecksums(root string) error {
	path := filepath.Join(root, "SHA256SUMS")
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read SHA256SUMS: %w", err)
	}
	for lineNumber, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 2 || !hashPattern.MatchString(fields[0]) {
			return fmt.Errorf("invalid SHA256SUMS line %d", lineNumber+1)
		}
		relative := strings.TrimPrefix(fields[1], "*")
		if err := ValidateRelativePath(relative); err != nil {
			return err
		}
		hash, err := hashFile(filepath.Join(root, relative))
		if err != nil {
			return fmt.Errorf("checksum target %s: %w", relative, err)
		}
		if hash != fields[0] {
			return fmt.Errorf("SHA256SUMS mismatch for %s", relative)
		}
	}
	return nil
}

func (m *Manifest) VerifyAndroid(root, expectedCert, homologationPath string) error {
	if m.State == "release-candidate" || m.State == "development-build" {
		if m.Android.Signed {
			return errors.New("candidate manifest must not claim a signed APK")
		}
		if m.Android.UnsignedAPKSHA256 == "" || !hashPattern.MatchString(m.Android.UnsignedAPKSHA256) {
			return errors.New("candidate manifest lacks the unsigned APK hash")
		}
		return nil
	}
	if !m.Android.Signed {
		return errors.New("signed or official manifest requires a signed APK")
	}
	if m.Android.CertificateSHA256 == "" || m.Android.CertificateSHA256 != expectedCert {
		return errors.New("Android CERT_SHA256 does not match the official pin")
	}
	if m.Android.SignedAPKSHA256 == "" || !hashPattern.MatchString(m.Android.SignedAPKSHA256) {
		return errors.New("signed APK hash is missing")
	}
	if m.State == "signed-artifact" {
		return nil
	}
	if m.State != "homologated-artifact" && m.State != "official-release" {
		return fmt.Errorf("unsupported Android state %s", m.State)
	}
	if !m.Android.Homologated {
		return errors.New("manifest is not marked homologated")
	}
	recordPath := homologationPath
	if recordPath == "" {
		recordPath = m.Homologation.Record
	}
	if recordPath == "" {
		return errors.New("homologation record is required")
	}
	if !filepath.IsAbs(recordPath) {
		recordPath = filepath.Join(root, recordPath)
	}
	data, err := os.ReadFile(recordPath)
	if err != nil {
		return fmt.Errorf("read homologation record: %w", err)
	}
	var record HomologationRecord
	if err := json.Unmarshal(data, &record); err != nil {
		return fmt.Errorf("parse homologation record: %w", err)
	}
	if record.Schema != "livedock.android.homologation/v1" {
		return errors.New("unsupported homologation record schema")
	}
	if record.Status != "approved" && record.Status != "approved-with-caveats" {
		return errors.New("homologation record is not approved")
	}
	if record.Artifact.SHA256 != m.Android.SignedAPKSHA256 {
		return errors.New("homologation record APK hash differs from the signed APK")
	}
	if record.Signing.CertificateSHA256 != expectedCert {
		return errors.New("homologation record certificate differs from the official pin")
	}
	if record.Identity.ApplicationID != m.Android.ApplicationID ||
		record.Identity.VersionName != m.Android.VersionName ||
		record.Identity.VersionCode != m.Android.VersionCode {
		return errors.New("homologation record identity differs from the manifest")
	}
	return nil
}

func Verify(options VerifyOptions) (Result, error) {
	if options.Subset == "" {
		options.Subset = "all"
	}
	if options.Subset != "all" && options.Subset != "native" && options.Subset != "server" && options.Subset != "android" {
		return Result{}, fmt.Errorf("invalid subset %q", options.Subset)
	}
	manifest, data, err := LoadManifest(options.ManifestPath)
	if err != nil {
		return Result{}, err
	}
	if options.RequireState != "" {
		if err := RequireState(manifest.State, options.RequireState); err != nil {
			return Result{}, err
		}
	}
	result := Result{Version: manifest.Version, State: manifest.State, Commit: manifest.Commit}
	requiresSignature := states[manifest.State] >= states["signed-artifact"]
	signaturePath := options.SignaturePath
	if signaturePath == "" {
		signaturePath = filepath.Join(filepath.Dir(options.ManifestPath), manifest.Authentication.SignatureFile)
	}
	_, signatureErr := os.Stat(signaturePath)
	signatureExists := signatureErr == nil
	if !signatureExists && !os.IsNotExist(signatureErr) {
		return Result{}, fmt.Errorf("inspect signature: %w", signatureErr)
	}
	if requiresSignature && !signatureExists {
		return Result{}, errors.New("signed release manifest requires a signature")
	}
	if signatureExists {
		if options.TrustedKeysDir == "" {
			return Result{}, errors.New("--trusted-keys-dir is required when a signature is present")
		}
		signature, err := LoadSignature(signaturePath)
		if err != nil {
			return Result{}, err
		}
		if err := VerifySignature(data, signature, options.TrustedKeysDir, options.RevokedKeysFile, options.ExpectedKeySHA256); err != nil {
			return Result{}, err
		}
		result.Signed = true
		result.KeyID = signature.KeyID
		result.KeySHA256 = signature.PublicKeySHA256
	} else if !options.AllowUnsigned {
		return Result{}, errors.New("unsigned manifest requires --allow-unsigned")
	}
	if err := manifest.VerifyAndroid(options.Root, options.ExpectedCertSHA256, options.HomologationRecord); err != nil {
		return Result{}, err
	}
	count, err := manifest.VerifyFiles(options.Root, options.Subset)
	if err != nil {
		return Result{}, err
	}
	result.Files = count
	return result, nil
}

func hashFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open %s: %w", path, err)
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("hash %s: %w", path, err)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (m *Manifest) SortedFileNames() []string {
	names := make([]string, 0, len(m.Files))
	for _, file := range m.Files {
		names = append(names, file.Path)
	}
	sort.Strings(names)
	return names
}

func (m *Manifest) GeneratedTime() (time.Time, error) {
	return time.Parse(time.RFC3339, m.GeneratedAt)
}

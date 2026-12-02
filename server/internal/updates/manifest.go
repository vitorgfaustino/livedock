package updates

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/shogo82148/androidbinary"
)

const (
	// OfficialPackage is the default package for the LiveDock project. Forks
	// can set their own package in LIVEDOCK_ANDROID_PACKAGE.
	OfficialPackage = "app.livedock.android"

	DefaultMaxBytes = 128 << 20

	// AuditSDK is the minimum platform covered by the distribution policy.
	AuditSDK = 31

	maxArchiveEntries    = 65534
	maxUncompressedTotal = 2 << 30
	maxUncompressedEntry = 1 << 30
	maxCompressionRatio  = 250
	maxManifestBytes     = 2 << 20
)

var (
	versionNamePattern = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z._+~-]{0,127}$`)
	packagePattern     = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z][A-Za-z0-9_]*)+$`)
)

type Policy struct {
	PackageName  string
	MinSDK       int
	MaxTargetSDK int
	MaxBytes     int64
}

func DefaultPolicy() Policy {
	return Policy{
		PackageName:  OfficialPackage,
		MinSDK:       AuditSDK,
		MaxTargetSDK: 35,
		MaxBytes:     DefaultMaxBytes,
	}
}

// Artifact contains only structural and declared manifest metadata. The Server
// does not claim that the APK signature is valid.
type Artifact struct {
	PackageName string `json:"package"`
	VersionName string `json:"version_name"`
	VersionCode int64  `json:"version_code"`
	MinSDK      int    `json:"min_sdk"`
	TargetSDK   int    `json:"target_sdk"`
	SHA256      string `json:"sha256"`
	Size        int64  `json:"size"`
}

type manifestInfo struct {
	PackageName string
	VersionName string
	VersionCode int64
	MinSDK      int
	TargetSDK   int
	Debuggable  bool
	TestOnly    bool
	Split       string
}

type binaryManifest struct {
	Package     string `xml:"package,attr"`
	Split       string `xml:"split,attr"`
	VersionCode int64  `xml:"http://schemas.android.com/apk/res/android versionCode,attr"`
	VersionName string `xml:"http://schemas.android.com/apk/res/android versionName,attr"`
	SDK         struct {
		Min    int `xml:"http://schemas.android.com/apk/res/android minSdkVersion,attr"`
		Target int `xml:"http://schemas.android.com/apk/res/android targetSdkVersion,attr"`
	} `xml:"uses-sdk"`
	Application struct {
		Debuggable bool `xml:"http://schemas.android.com/apk/res/android debuggable,attr"`
		TestOnly   bool `xml:"http://schemas.android.com/apk/res/android testOnly,attr"`
	} `xml:"application"`
}

// VerifyFile validates ZIP structure and declared manifest metadata, then
// computes the SHA-256. It deliberately does not verify APK signatures.
func VerifyFile(path string, policy Policy) (Artifact, error) {
	file, err := os.Open(path)
	if err != nil {
		return Artifact{}, invalid(CodeFile, "não foi possível abrir o APK")
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil || !stat.Mode().IsRegular() {
		return Artifact{}, invalid(CodeFile, "arquivo de APK inválido")
	}
	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return Artifact{}, invalid(CodeFile, "não foi possível calcular o SHA-256")
	}
	return VerifyFileWithDigest(path, stat.Size(), hex.EncodeToString(hasher.Sum(nil)), policy)
}

// VerifyFileWithDigest validates an artifact whose SHA-256 was computed while
// receiving the upload. The digest is rechecked against the file on disk and is
// never trusted solely because the caller supplied it. The signature is not
// evaluated here; the Android client and the platform installer own that check.
func VerifyFileWithDigest(path string, size int64, digest string, policy Policy) (Artifact, error) {
	if policy.PackageName == "" {
		policy.PackageName = OfficialPackage
	}
	if !packagePattern.MatchString(policy.PackageName) {
		return Artifact{}, invalid(CodePackage, "package esperado inválido")
	}
	if policy.MaxBytes <= 0 {
		policy.MaxBytes = DefaultMaxBytes
	}
	if len(digest) != 64 || strings.Trim(digest, "0123456789abcdef") != "" {
		return Artifact{}, invalid(CodeCorrupt, "SHA-256 inválido")
	}
	if size <= 0 {
		return Artifact{}, invalid(CodeInvalidAPK, "APK vazio")
	}
	if size > policy.MaxBytes {
		return Artifact{}, invalid(CodeSize, "APK excede o limite de %d bytes", policy.MaxBytes)
	}
	file, err := os.Open(path)
	if err != nil {
		return Artifact{}, invalid(CodeFile, "não foi possível abrir o APK")
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil || !stat.Mode().IsRegular() || stat.Size() != size {
		return Artifact{}, invalid(CodeCorrupt, "tamanho do APK divergente")
	}
	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return Artifact{}, invalid(CodeFile, "não foi possível recalcular o SHA-256")
	}
	if hex.EncodeToString(hasher.Sum(nil)) != digest {
		return Artifact{}, invalid(CodeCorrupt, "SHA-256 do arquivo divergente")
	}

	if !checkZIPDirectory(file, size) {
		return Artifact{}, invalid(CodeInvalidZIP, "diretório ZIP malformado ou acima dos limites")
	}
	zipReader, err := zip.NewReader(file, size)
	if err != nil {
		return Artifact{}, invalid(CodeInvalidZIP, "ZIP malformado")
	}
	manifest, err := readManifest(zipReader)
	if err != nil {
		return Artifact{}, err
	}
	if manifest.Split != "" {
		return Artifact{}, invalid(CodeSplit, "APK split não é aceito")
	}
	if manifest.PackageName != policy.PackageName {
		return Artifact{}, invalid(CodePackage, "package %q não é o package esperado", manifest.PackageName)
	}
	if manifest.Debuggable {
		return Artifact{}, invalid(CodeDebug, "APK de distribuição não pode ser debuggable")
	}
	if manifest.TestOnly {
		return Artifact{}, invalid(CodeInvalidAPK, "APK de teste não é aceito")
	}
	if manifest.VersionCode <= 0 {
		return Artifact{}, invalid(CodeVersion, "versionCode inválido")
	}
	if !versionNamePattern.MatchString(manifest.VersionName) {
		return Artifact{}, invalid(CodeVersion, "versionName inválido")
	}
	if manifest.MinSDK < policy.MinSDK {
		return Artifact{}, invalid(CodeSDK, "minSdk %d é menor que o mínimo suportado %d", manifest.MinSDK, policy.MinSDK)
	}
	if manifest.TargetSDK < manifest.MinSDK {
		return Artifact{}, invalid(CodeSDK, "targetSdk inválido")
	}
	if policy.MaxTargetSDK > 0 && manifest.TargetSDK > policy.MaxTargetSDK {
		return Artifact{}, invalid(CodeSDK, "targetSdk %d ainda não é aceito pela política", manifest.TargetSDK)
	}

	return Artifact{
		PackageName: manifest.PackageName,
		VersionName: manifest.VersionName,
		VersionCode: manifest.VersionCode,
		MinSDK:      manifest.MinSDK,
		TargetSDK:   manifest.TargetSDK,
		SHA256:      digest,
		Size:        size,
	}, nil
}

func readManifest(reader *zip.Reader) (manifestInfo, error) {
	var info manifestInfo
	if len(reader.File) == 0 || len(reader.File) > maxArchiveEntries {
		return info, invalid(CodeInvalidZIP, "quantidade de entradas ZIP inválida")
	}
	names := make(map[string]bool, len(reader.File))
	var manifestFile *zip.File
	var totalUncompressed uint64
	for _, entry := range reader.File {
		name := entry.Name
		if name == "" || strings.Contains(name, `\`) || strings.HasPrefix(name, "/") ||
			strings.Contains(name, "../") || strings.Contains(name, `..\`) ||
			(len(name) >= 2 && name[1] == ':') {
			return info, invalid(CodeInvalidZIP, "caminho de entrada inválido")
		}
		if names[name] {
			return info, invalid(CodeInvalidZIP, "entrada ZIP duplicada")
		}
		names[name] = true
		if entry.Flags&0x1 != 0 {
			return info, invalid(CodeInvalidZIP, "entrada ZIP criptografada")
		}
		if entry.Method != zip.Store && entry.Method != zip.Deflate {
			return info, invalid(CodeInvalidZIP, "método de compressão não suportado")
		}
		if entry.UncompressedSize64 > maxUncompressedEntry {
			return info, invalid(CodeInvalidZIP, "entrada ZIP grande demais")
		}
		totalUncompressed += entry.UncompressedSize64
		if totalUncompressed > maxUncompressedTotal {
			return info, invalid(CodeInvalidZIP, "conteúdo ZIP grande demais")
		}
		if entry.UncompressedSize64 > 64<<20 && entry.CompressedSize64 > 0 &&
			entry.UncompressedSize64/entry.CompressedSize64 > maxCompressionRatio {
			return info, invalid(CodeInvalidZIP, "possível ZIP bomb")
		}
		if name == "AndroidManifest.xml" {
			manifestFile = entry
		}
		if name == "BundleConfig.pb" || strings.HasPrefix(name, "base/") ||
			strings.HasSuffix(strings.ToLower(name), ".apk") {
			return info, invalid(CodeInvalidAPK, "o arquivo não é um APK completo")
		}
	}
	if manifestFile == nil {
		return info, invalid(CodeInvalidAPK, "AndroidManifest.xml ausente")
	}
	if manifestFile.UncompressedSize64 > maxManifestBytes {
		return info, invalid(CodeManifest, "AndroidManifest.xml grande demais")
	}
	stream, err := manifestFile.Open()
	if err != nil {
		return info, invalid(CodeInvalidZIP, "não foi possível ler AndroidManifest.xml")
	}
	defer stream.Close()
	data, err := io.ReadAll(io.LimitReader(stream, maxManifestBytes+1))
	if err != nil || len(data) > maxManifestBytes || !checkBinaryManifest(data) {
		return info, invalid(CodeManifest, "AndroidManifest.xml inválido")
	}
	xmlFile, err := androidbinary.NewXMLFile(bytes.NewReader(data))
	if err != nil {
		return info, invalid(CodeManifest, "AndroidManifest.xml binário inválido")
	}
	var decoded binaryManifest
	if err := xmlFile.Decode(&decoded, nil, nil); err != nil {
		return info, invalid(CodeManifest, "AndroidManifest.xml não pôde ser interpretado")
	}
	info = manifestInfo{
		PackageName: decoded.Package,
		VersionName: decoded.VersionName,
		VersionCode: decoded.VersionCode,
		MinSDK:      decoded.SDK.Min,
		TargetSDK:   decoded.SDK.Target,
		Debuggable:  decoded.Application.Debuggable,
		TestOnly:    decoded.Application.TestOnly,
		Split:       decoded.Split,
	}
	if info.MinSDK == 0 {
		info.MinSDK = 1
	}
	if info.TargetSDK == 0 {
		info.TargetSDK = info.MinSDK
	}
	if info.PackageName == "" || len(info.PackageName) > 255 || !packagePattern.MatchString(info.PackageName) {
		return info, invalid(CodeManifest, "package ausente ou inválido no manifesto")
	}
	return info, nil
}

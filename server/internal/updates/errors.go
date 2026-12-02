package updates

import "fmt"

// ValidationError is a safe, typed verification failure. The code is stable and
// may be shown to an administrator; the message must not contain artifact
// contents, credentials or private paths.
type ValidationError struct {
	Code    string
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

func invalid(code, format string, args ...any) error {
	return &ValidationError{Code: code, Message: fmt.Sprintf(format, args...)}
}

// Stable structural/metadata validation codes used by the HTTP API and the
// administrative panel. They never imply cryptographic authentication.
const (
	CodeInvalidAPK       = "invalid_apk"
	CodeInvalidZIP       = "invalid_zip"
	CodeManifest         = "invalid_manifest"
	CodePackage          = "package_mismatch"
	CodeDebug            = "debug_not_allowed"
	CodeSplit            = "split_not_allowed"
	CodeSDK              = "sdk_incompatible"
	CodeSize             = "size_limit"
	CodeVersion          = "invalid_version"
	CodeFile             = "file_unavailable"
	CodeCorrupt          = "corrupt_file"
	CodeDowngrade        = "downgrade"
	CodeDuplicate        = "duplicate_version"
	CodeConflict         = "conflict"
	CodeStorage          = "storage_failure"
	CodeUnsupportedRange = "unsupported_range"
)

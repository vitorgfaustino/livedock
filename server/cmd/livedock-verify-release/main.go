// Command livedock-verify-release verifies a detached Ed25519 release manifest
// and every artifact it references. It is static and has no network access.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/livedock/livedock/server/internal/releaseauth"
)

func main() {
	manifestPath := flag.String("manifest", "", "path to release-manifest.json")
	root := flag.String("root", "", "release root (default: directory of the manifest)")
	signaturePath := flag.String("signature", "", "detached signature envelope")
	trustedKeysDir := flag.String("trusted-keys-dir", "", "directory containing <key-id>.pub")
	revokedKeys := flag.String("revoked-keys", "", "optional revoked key id list")
	expectedKey := flag.String("expected-key-sha256", "", "pinned server release public key SHA-256")
	expectedCert := flag.String("expected-cert-sha256", "", "pinned Android certificate SHA-256")
	certPinFile := flag.String("cert-pin-file", "", "optional file containing the Android certificate pin")
	homologation := flag.String("homologation-record", "", "homologation record path")
	requireState := flag.String("require-state", "", "minimum release state")
	allowUnsigned := flag.Bool("allow-unsigned", false, "allow an unsigned candidate manifest")
	subset := flag.String("subset", "all", "artifact subset: all, native, server or android")
	stage := flag.String("stage-native", "", "verify and unpack a native release into an empty mode-0700 directory")
	bundle := flag.String("bundle", "", "optional release-relative bundle path expected by the operator")
	inspect := flag.Bool("inspect-native-build", false, "inspect a native archive without trusting or executing it")
	flag.Parse()

	if *inspect {
		if flag.NArg() != 6 || *stage != "" {
			fail("usage: --inspect-native-build ARCHIVE INVENTORY DEST ARCH VERSION COMMIT", nil)
		}
		_, err := releaseauth.InspectNative(flag.Arg(0), flag.Arg(1), flag.Arg(2), flag.Arg(3), flag.Arg(4), flag.Arg(5))
		if err != nil {
			fail("native build check failed", err)
		}
		fmt.Printf("NATIVE_BUILD_INSPECTED=%s (not authenticated)\n", flag.Arg(3))
		return
	}
	if *stage != "" {
		if *root == "" || *allowUnsigned || flag.NArg() != 0 {
			fail("native staging requires --root and never accepts unsigned candidates", nil)
		}
		metadata, result, err := releaseauth.StageNative(*root, *stage, runtime.GOARCH, *bundle, releaseauth.VerifyOptions{
			TrustedKeysDir: *trustedKeysDir, RevokedKeysFile: *revokedKeys, ExpectedKeySHA256: *expectedKey,
		})
		if err != nil {
			fail("native staging failed", err)
		}
		fmt.Printf("VERSION=%s\nCOMMIT=%s\nSTATE=%s\nARCH=%s\nSCHEMA=%d\nSERVER=%s\nWATCHDOG=%s\nMEDIAMTX=%s\nSIGNED=yes\nKEY_ID=%s\n",
			result.Version, result.Commit, result.State, metadata.Arch, metadata.Schema, metadata.Server, metadata.Watchdog, metadata.MediaMTX, result.KeyID)
		return
	}

	if *manifestPath == "" {
		fmt.Fprintln(os.Stderr, "usage: livedock-verify-release -manifest release-manifest.json [options]")
		os.Exit(2)
	}
	if *root == "" {
		*root = filepath.Dir(*manifestPath)
	}
	if *expectedCert == "" && *certPinFile != "" {
		data, err := os.ReadFile(*certPinFile)
		if err != nil {
			fail("read certificate pin", err)
		}
		*expectedCert = strings.TrimSpace(string(data))
	}
	if *expectedCert != "" {
		*expectedCert = strings.ToLower(*expectedCert)
	}

	result, err := releaseauth.Verify(releaseauth.VerifyOptions{
		Root:               *root,
		ManifestPath:       *manifestPath,
		SignaturePath:      *signaturePath,
		TrustedKeysDir:     *trustedKeysDir,
		RevokedKeysFile:    *revokedKeys,
		ExpectedKeySHA256:  *expectedKey,
		ExpectedCertSHA256: *expectedCert,
		HomologationRecord: *homologation,
		RequireState:       *requireState,
		AllowUnsigned:      *allowUnsigned,
		Subset:             *subset,
	})
	if err != nil {
		fail("verification failed", err)
	}

	fmt.Println("VERIFIED=yes")
	fmt.Printf("VERSION=%s\n", result.Version)
	fmt.Printf("STATE=%s\n", result.State)
	fmt.Printf("COMMIT=%s\n", result.Commit)
	fmt.Printf("SIGNED=%t\n", result.Signed)
	if result.Signed {
		fmt.Printf("KEY_ID=%s\n", result.KeyID)
		fmt.Printf("KEY_SHA256=%s\n", result.KeySHA256)
	}
	fmt.Printf("FILES_VERIFIED=%d\n", result.Files)
	fmt.Printf("SUBSET=%s\n", *subset)
}

func fail(message string, err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "ERROR: %s: %v\n", message, err)
	} else {
		fmt.Fprintf(os.Stderr, "ERROR: %s\n", message)
	}
	os.Exit(1)
}

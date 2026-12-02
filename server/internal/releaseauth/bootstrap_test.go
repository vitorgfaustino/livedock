package releaseauth

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFetchNativePublishedRelease(t *testing.T) {
	const version = "0.2.0-beta.1"
	for _, c := range []struct {
		name string
		edit func(*testing.T, *fixture, string, *VerifyOptions)
		want string
	}{
		{name: "official Beta"},
		{name: "signed candidate", edit: func(t *testing.T, f *fixture, _ string, _ *VerifyOptions) {
			f.manifest.State = "homologated-artifact"
			signNative(t, f)
		}, want: "does not authorize"},
		{name: "wrong tag", edit: func(t *testing.T, f *fixture, _ string, _ *VerifyOptions) {
			f.manifest.Publication.Tag = "v0.2.0-beta.2"
			signNative(t, f)
		}, want: "does not authorize"},
		{name: "date-only authorization", edit: func(t *testing.T, f *fixture, _ string, _ *VerifyOptions) {
			f.manifest.Publication.AuthorizedAt = "2026-01-01"
			signNative(t, f)
		}, want: "does not authorize"},
		{name: "wrong candidate build ref", edit: func(t *testing.T, f *fixture, _ string, _ *VerifyOptions) {
			f.manifest.Source.BuildRef = "refs/heads/release/candidates/0.2.0-beta.2/attempt-01"
			signNative(t, f)
		}, want: "invalid build reference"},
		{name: "wrong architecture", edit: func(t *testing.T, f *fixture, _ string, _ *VerifyOptions) {
			f.manifest.Files[len(f.manifest.Files)-1].Architecture = "arm64"
			signNative(t, f)
		}, want: "invalid native release member"},
		{name: "invalid manifest", edit: func(t *testing.T, f *fixture, _ string, _ *VerifyOptions) {
			writeFile(t, filepath.Join(f.root, nativeManifest), "{}")
		}, want: "authenticate downloaded release"},
		{name: "wrong key pin", edit: func(_ *testing.T, _ *fixture, _ string, o *VerifyOptions) {
			o.ExpectedKeySHA256 = strings.Repeat("0", 64)
		}, want: "authenticate downloaded release"},
		{name: "revoked key", edit: func(t *testing.T, f *fixture, _ string, _ *VerifyOptions) {
			writeFile(t, f.revoked, f.keyID+"\n")
		}, want: "revoked"},
		{name: "modified artifact", edit: func(t *testing.T, f *fixture, archive string, _ *VerifyOptions) {
			p := filepath.Join(f.root, archive)
			b, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			b[0] ^= 1
			writeFile(t, p, string(b))
		}, want: "hash mismatch"},
		{name: "partial artifact", edit: func(t *testing.T, f *fixture, archive string, _ *VerifyOptions) {
			writeFile(t, filepath.Join(f.root, archive), "partial")
		}, want: "size or type mismatch"},
		{name: "inventory disagreement", edit: func(t *testing.T, f *fixture, _ string, _ *VerifyOptions) {
			f.manifest.Files[len(f.manifest.Files)-1].SHA256 = strings.Repeat("0", 64)
			signNative(t, f)
		}, want: "do not match signed inventory"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, archive := nativeFixtureVersion(t, "amd64", version, nil)
			f.manifest.State, f.manifest.Channel = "official-release", "beta"
			f.manifest.Source = Source{
				Repository: PublicRepository, Ref: "refs/heads/main",
				BuildRef: "refs/heads/release/candidates/" + version + "/attempt-01",
			}
			f.manifest.Publication = &Publication{
				Tag: "v" + version, Channel: "beta", AuthorizedBy: "fixture",
				ReleaseURL:   "https://github.com/" + PublicRepository + "/releases/tag/v" + version,
				AuthorizedAt: "2026-01-01T00:00:00Z",
			}
			signNative(t, f)
			opts := nativeOptions(f)
			if c.edit != nil {
				c.edit(t, f, archive, &opts)
			}
			assets := map[string]string{
				nativeManifest: nativeManifest, nativeSignature: nativeSignature,
				filepath.Base(archive): archive, filepath.Base(f.record): f.manifest.Homologation.Record,
			}
			var fetches []string
			dst := privateStage(t)
			err := FetchNative(dst, "amd64", version, opts, func(name string) (io.ReadCloser, error) {
				fetches = append(fetches, name)
				asset, ok := assets[name]
				if !ok {
					return nil, errors.New("asset is not part of the publication layout")
				}
				return os.Open(filepath.Join(f.root, asset))
			})
			if c.want != "" {
				if err == nil || !strings.Contains(err.Error(), c.want) {
					t.Fatalf("wanted %q, got %v", c.want, err)
				}
				if (c.want == "does not authorize" || c.want == "authenticate downloaded release" || c.want == "revoked") && len(fetches) != 2 {
					t.Fatalf("downloaded artifacts before authorizing the manifest: %v", fetches)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			meta, result, err := StageNative(dst, privateStage(t), "amd64", "", opts)
			if err != nil || meta.Version != version || result.State != "official-release" || len(fetches) != 4 {
				t.Fatalf("unexpected staging result: %+v, %v, fetches=%v", result, err, fetches)
			}
		})
	}
}

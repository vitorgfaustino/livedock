package web

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/livedock/livedock/server/internal/model"
)

var playlistURIAttribute = regexp.MustCompile(`(?:^|[:,])([A-Z0-9-]*URI)="([^"]*)"`)

// MediaMTX receives a credential derived for this path. The device bearer never
// leaves the HTTP control plane and RTSP authentication keeps its own secret.
func deviceHLSPassword(device model.Device, path string) string {
	mac := hmac.New(sha256.New, []byte(device.APITokenHash))
	_, _ = mac.Write([]byte("livedock:hls:v1:" + path))
	return hex.EncodeToString(mac.Sum(nil))
}

func validDeviceMediaFile(name string) bool {
	// MediaMTX playlists reference sibling files. Restricting names to that
	// grammar also rules out absolute URLs, query credentials and traversal.
	if strings.Contains(name, "/") {
		return false
	}
	if _, ok := safeHLSRest(name); !ok {
		return false
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".m3u8", ".mp4", ".m4s", ".ts", ".aac":
		return true
	default:
		return false
	}
}

func validDevicePlaylist(body []byte) bool {
	lines := strings.Split(string(body), "\n")
	if strings.TrimSuffix(lines[0], "\r") != "#EXTM3U" {
		return false
	}
	for _, raw := range lines[1:] {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "#") {
			if !validDeviceMediaFile(line) {
				return false
			}
			continue
		}
		if !strings.HasPrefix(line, "#EXT") || !strings.Contains(line, "URI=") {
			continue
		}
		matches := playlistURIAttribute.FindAllStringSubmatch(line, -1)
		if len(matches) != strings.Count(line, "URI=") {
			return false
		}
		for _, match := range matches {
			if !validDeviceMediaFile(match[2]) {
				return false
			}
		}
	}
	return true
}

func (s *Server) handleDeviceHLS(w http.ResponseWriter, r *http.Request) {
	if s.playbackRequestScheme(r) != "https" || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		writeMediaError(w, http.StatusForbidden)
		return
	}
	device, user, ok := s.authenticateDeviceRequest(w, r, false)
	if !ok {
		return
	}
	path, rest := r.PathValue("path"), r.PathValue("rest")
	if !validDeviceMediaFile(rest) {
		writeMediaError(w, http.StatusNotFound)
		return
	}
	camera, ok := s.authorizedCamera(r, user, path)
	if !ok {
		writeMediaError(w, http.StatusForbidden)
		return
	}
	allowed := func() bool {
		admitted, err := s.store.AdmitProtocolRead(r.Context(), "", user, &device, camera, path, "hlssessions")
		return err == nil && admitted
	}
	if !allowed() {
		writeMediaError(w, http.StatusForbidden)
		return
	}
	s.proxyHLS(w, r, hlsAccess{
		cameraID: camera.ID, path: path, rest: rest, cookieScope: "device:" + device.ID + ":" + device.APITokenHash,
		username: device.PlaybackUser, secret: deviceHLSPassword(device, path), strictPlaylist: true, allowed: allowed,
	})
}

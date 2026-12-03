package web

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/livedock/livedock/server/internal/database"
	"github.com/livedock/livedock/server/internal/model"
	"github.com/livedock/livedock/server/internal/security"
)

const (
	playbackUserPrefix = "pb_"
	maxPlaybackGrants  = 4096
	maxWHEPSessions    = 2048
	maxPlaylistBytes   = 8 << 20
	maxWHEPBytes       = 1 << 20
)

var hlsSegmentPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)

type playbackGrant struct {
	ID          string
	Secret      string
	UserID      string
	SessionHash string
	CameraID    string
	CameraPath  string
	ExpiresAt   time.Time
}

type whepSession struct {
	PlayID       string
	GrantID      string
	SessionHash  string
	GrantUser    string
	GrantSecret  string
	CameraPath   string
	UpstreamPath string
	ExpiresAt    time.Time
}

type hlsCookieState struct {
	values    map[string]string
	expiresAt time.Time
}

type playbackManager struct {
	hlsBase  string
	whepBase string
	ttl      time.Duration
	now      func() time.Time
	logger   *slog.Logger
	client   *http.Client
	store    *database.Store

	mu        sync.Mutex
	grants    map[string]*playbackGrant
	grantKeys map[string]string
	whep      map[string]*whepSession
	hlsState  map[string]*hlsCookieState
}

func newPlaybackManager(hlsBase, whepBase string, ttl time.Duration) *playbackManager {
	return &playbackManager{
		hlsBase:   strings.TrimRight(hlsBase, "/"),
		whepBase:  strings.TrimRight(whepBase, "/"),
		ttl:       ttl,
		now:       time.Now,
		logger:    slog.Default(),
		grants:    make(map[string]*playbackGrant),
		grantKeys: make(map[string]string),
		whep:      make(map[string]*whepSession),
		hlsState:  make(map[string]*hlsCookieState),
		client: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				Proxy:                 nil,
				MaxIdleConns:          32,
				IdleConnTimeout:       60 * time.Second,
				ResponseHeaderTimeout: 15 * time.Second,
			},
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (m *playbackManager) cleanupLocked(now time.Time) {
	for id, grant := range m.grants {
		if !grant.ExpiresAt.After(now) {
			delete(m.grants, id)
			delete(m.grantKeys, grant.SessionHash+"|"+grant.CameraPath)
		}
	}
	for id, session := range m.whep {
		if !session.ExpiresAt.After(now) {
			delete(m.whep, id)
		}
	}
	for key, state := range m.hlsState {
		if !state.expiresAt.After(now) {
			delete(m.hlsState, key)
		}
	}
}

func (m *playbackManager) ensureGrant(ctx context.Context, userID, sessionHash, cameraID, cameraPath string) (string, string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	m.cleanupLocked(now)
	key := sessionHash + "|" + cameraPath
	if id, ok := m.grantKeys[key]; ok {
		if grant := m.grants[id]; grant != nil {
			active, err := m.store.MediaGrantActive(ctx, id)
			if err != nil {
				return "", "", err
			}
			if active {
				grant.ExpiresAt = now.Add(m.ttl)
				return grant.ID, grant.Secret, nil
			}
			delete(m.grants, id)
			delete(m.hlsState, key)
		}
		delete(m.grantKeys, key)
	}
	if len(m.grants) >= maxPlaybackGrants {
		return "", "", errors.New("playback capacity reached")
	}
	id, err := security.RandomToken(18)
	if err != nil {
		return "", "", err
	}
	secret, err := security.RandomToken(32)
	if err != nil {
		return "", "", err
	}
	id = playbackUserPrefix + id
	registered, err := m.store.RegisterMediaGrant(ctx, id, sessionHash, userID, cameraID, cameraPath)
	if err != nil {
		return "", "", err
	}
	if !registered {
		return "", "", errMediaGrantRevoked
	}
	grant := &playbackGrant{
		ID: id, Secret: secret, UserID: userID, SessionHash: sessionHash,
		CameraID: cameraID, CameraPath: cameraPath, ExpiresAt: now.Add(m.ttl),
	}
	m.grants[id] = grant
	m.grantKeys[key] = id
	delete(m.hlsState, key)
	return id, secret, nil
}

func (m *playbackManager) validateGrant(username, secret, path string) bool {
	if !strings.HasPrefix(username, playbackUserPrefix) {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	grant := m.grants[username]
	if grant == nil || !grant.ExpiresAt.After(m.now()) || grant.CameraPath != path {
		return false
	}
	return security.ConstantTimeEqual(grant.Secret, secret)
}

func (m *playbackManager) addWHEPSession(grantID, grantUser, grantSecret, sessionHash, cameraPath, upstreamPath string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.now()
	m.cleanupLocked(now)
	if len(m.whep) >= maxWHEPSessions {
		return "", errors.New("playback session capacity reached")
	}
	playID, err := security.RandomToken(18)
	if err != nil {
		return "", err
	}
	m.whep[playID] = &whepSession{
		PlayID: playID, GrantID: grantID, GrantUser: grantUser, GrantSecret: grantSecret,
		SessionHash: sessionHash, CameraPath: cameraPath, UpstreamPath: upstreamPath,
		ExpiresAt: now.Add(12 * time.Hour),
	}
	return playID, nil
}

func (m *playbackManager) whepSession(playID, cameraPath, sessionHash string) (whepSession, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	session := m.whep[playID]
	if session == nil || session.CameraPath != cameraPath || session.SessionHash != sessionHash || !session.ExpiresAt.After(m.now()) {
		return whepSession{}, false
	}
	return *session, true
}

func (m *playbackManager) removeWHEPSession(playID string) {
	m.mu.Lock()
	delete(m.whep, playID)
	m.mu.Unlock()
}

func (m *playbackManager) hlsCookies(sessionHash, cameraPath string) (string, *hlsCookieState) {
	key := sessionHash + "|" + cameraPath
	m.mu.Lock()
	defer m.mu.Unlock()
	state := m.hlsState[key]
	if state == nil {
		if len(m.hlsState) >= maxPlaybackGrants {
			return "", nil
		}
		state = &hlsCookieState{values: map[string]string{}, expiresAt: m.now().Add(2 * time.Hour)}
		m.hlsState[key] = state
	}
	state.expiresAt = m.now().Add(2 * time.Hour)
	return key, state
}

func (m *playbackManager) captureHLSCookies(state *hlsCookieState, resp *http.Response) {
	if state == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, header := range resp.Header.Values("Set-Cookie") {
		nameValue := header
		if index := strings.Index(nameValue, ";"); index >= 0 {
			nameValue = nameValue[:index]
		}
		name, value, ok := strings.Cut(strings.TrimSpace(nameValue), "=")
		if !ok || name == "" {
			continue
		}
		state.values[name] = value
	}
}

func (m *playbackManager) clearHLSCookies(sessionHash, cameraPath string) {
	m.mu.Lock()
	delete(m.hlsState, sessionHash+"|"+cameraPath)
	m.mu.Unlock()
}

func (m *playbackManager) cookieHeader(state *hlsCookieState) string {
	if state == nil {
		return ""
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(state.values) == 0 {
		return ""
	}
	parts := make([]string, 0, len(state.values))
	for name, value := range state.values {
		parts = append(parts, name+"="+value)
	}
	return strings.Join(parts, "; ")
}

func (m *playbackManager) hlsRequest(ctx context.Context, rawURL, cameraPath, username, secret string, state *hlsCookieState) (*http.Response, error) {
	build := func(target string) (*http.Request, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			return nil, err
		}
		req.SetBasicAuth(username, secret)
		req.Header.Set("Accept", "*/*")
		if cookie := m.cookieHeader(state); cookie != "" {
			req.Header.Set("Cookie", cookie)
		}
		return req, nil
	}
	req, err := build(rawURL)
	if err != nil {
		return nil, err
	}
	resp, err := m.client.Do(req)
	if err != nil {
		return nil, err
	}
	m.captureHLSCookies(state, resp)
	if resp.StatusCode != http.StatusFound && resp.StatusCode != http.StatusTemporaryRedirect {
		return resp, nil
	}
	location := resp.Header.Get("Location")
	resp.Body.Close()
	if location == "" {
		return nil, errors.New("upstream redirect without location")
	}
	base, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	target, err := base.Parse(location)
	if err != nil {
		return nil, err
	}
	baseURL, _ := url.Parse(m.hlsBase)
	if baseURL == nil || !strings.EqualFold(target.Scheme, baseURL.Scheme) || !strings.EqualFold(target.Host, baseURL.Host) {
		return nil, errors.New("upstream redirect outside MediaMTX")
	}
	if !strings.HasPrefix(target.Path, "/"+cameraPath+"/") {
		return nil, errors.New("upstream redirect outside camera")
	}
	req, err = build(target.String())
	if err != nil {
		return nil, err
	}
	resp, err = m.client.Do(req)
	if err != nil {
		return nil, err
	}
	m.captureHLSCookies(state, resp)
	return resp, nil
}

var errMediaGrantRevoked = errors.New("playback authorization no longer exists")

func (s *Server) authorizedCamera(r *http.Request, user model.User, path string) (model.Camera, bool) {
	camera, _, err := s.store.GetCameraByStreamPath(r.Context(), path)
	if err != nil || !camera.Enabled {
		return model.Camera{}, false
	}
	if user.Role != "admin" {
		allowed, err := s.store.UserCanRead(r.Context(), user.ID, camera.ID)
		if err != nil || !allowed {
			return model.Camera{}, false
		}
	}
	return camera, true
}

func (s *Server) handleHLS(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Sec-Fetch-Site") == "cross-site" || !s.mediaAllowed(r, "hls") {
		writeMediaError(w, http.StatusForbidden)
		return
	}
	user, session, ok := s.currentSession(r)
	if !ok {
		writeMediaError(w, http.StatusUnauthorized)
		return
	}
	path := r.PathValue("path")
	camera, ok := s.authorizedCamera(r, user, path)
	if !ok {
		writeMediaError(w, http.StatusForbidden)
		return
	}
	rest, ok := safeHLSRest(r.PathValue("rest"))
	if !ok {
		writeMediaError(w, http.StatusNotFound)
		return
	}
	username, secret, err := s.playback.ensureGrant(r.Context(), user.ID, session.TokenHash, camera.ID, path)
	if errors.Is(err, errMediaGrantRevoked) {
		writeMediaError(w, http.StatusForbidden)
		return
	}
	if err != nil {
		s.logger.Error("create playback grant", "camera", camera.ID, "error", err)
		writeMediaError(w, http.StatusServiceUnavailable)
		return
	}
	s.proxyHLS(w, r, hlsAccess{
		cameraID: camera.ID, path: path, rest: rest, cookieScope: session.TokenHash,
		username: username, secret: secret, allowed: func() bool { return s.mediaAllowed(r, "hls") },
	})
}

type hlsAccess struct {
	cameraID, path, rest, cookieScope, username, secret string
	strictPlaylist                                      bool
	allowed                                             func() bool
}

func (s *Server) proxyHLS(w http.ResponseWriter, r *http.Request, access hlsAccess) {
	upstream := s.playback.hlsBase + "/" + access.path + "/" + access.rest
	_, cookies := s.playback.hlsCookies(access.cookieScope, access.path)
	resp, err := s.playback.hlsRequest(r.Context(), upstream, access.path, access.username, access.secret, cookies)
	if err != nil {
		s.logger.Warn("hls upstream failed", "camera", access.cameraID)
		writeMediaError(w, http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK, http.StatusPartialContent:
	default:
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			s.playback.clearHLSCookies(access.cookieScope, access.path)
		}
		if resp.StatusCode == http.StatusNotFound {
			writeMediaError(w, http.StatusNotFound)
			return
		}
		s.logger.Warn("hls upstream status", "camera", access.cameraID, "status", resp.StatusCode)
		writeMediaError(w, http.StatusBadGateway)
		return
	}
	reader := io.Reader(resp.Body)
	if strings.HasSuffix(strings.ToLower(access.rest), ".m3u8") {
		body, err := io.ReadAll(io.LimitReader(resp.Body, maxPlaylistBytes+1))
		if err != nil || len(body) > maxPlaylistBytes || (access.strictPlaylist && !validDevicePlaylist(body)) {
			writeMediaError(w, http.StatusBadGateway)
			return
		}
		if !access.strictPlaylist {
			body = rewritePlaylist(body, s.playback.hlsBase)
		}
		reader = bytes.NewReader(body)
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(body)))
	}
	if !access.allowed() {
		w.Header().Del("Content-Length")
		writeMediaError(w, http.StatusForbidden)
		return
	}
	w.Header().Set("Cache-Control", "no-store, private, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
	if contentType := resp.Header.Get("Content-Type"); contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, reader)
}

func safeHLSRest(rest string) (string, bool) {
	if rest == "" || strings.Contains(rest, "\\") || strings.Contains(rest, "..") {
		return "", false
	}
	parts := strings.Split(rest, "/")
	for _, part := range parts {
		if !hlsSegmentPattern.MatchString(part) || part == "." || part == ".." {
			return "", false
		}
	}
	return strings.Join(parts, "/"), true
}

func rewritePlaylist(body []byte, base string) []byte {
	text := string(body)
	if base != "" {
		text = strings.ReplaceAll(text, strings.TrimRight(base, "/"), "/media/hls")
	}
	return []byte(text)
}

func (s *Server) handleWHEPStart(w http.ResponseWriter, r *http.Request) {
	user, session, camera, ok := s.authorizeWHEP(w, r)
	if !ok {
		return
	}
	path := r.PathValue("path")
	username, secret, err := s.playback.ensureGrant(r.Context(), user.ID, session.TokenHash, camera.ID, path)
	if errors.Is(err, errMediaGrantRevoked) {
		writeMediaError(w, http.StatusForbidden)
		return
	}
	if err != nil {
		writeMediaError(w, http.StatusServiceUnavailable)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxWHEPBytes))
	if err != nil || len(body) == 0 {
		writeMediaError(w, http.StatusBadRequest)
		return
	}
	upstream := s.playback.whepBase + "/" + path + "/whep"
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, upstream, strings.NewReader(string(body)))
	if err != nil {
		writeMediaError(w, http.StatusBadGateway)
		return
	}
	req.SetBasicAuth(username, secret)
	req.Header.Set("Content-Type", "application/sdp")
	req.Header.Set("Accept", "application/sdp")
	resp, err := s.playback.client.Do(req)
	if err != nil {
		s.logger.Warn("whep upstream failed", "camera", camera.ID, "error", err)
		writeMediaError(w, http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		s.logger.Warn("whep upstream status", "camera", camera.ID, "status", resp.StatusCode)
		writeMediaError(w, http.StatusBadGateway)
		return
	}
	answer, err := io.ReadAll(io.LimitReader(resp.Body, maxWHEPBytes))
	if err != nil {
		writeMediaError(w, http.StatusBadGateway)
		return
	}
	location, err := url.Parse(resp.Header.Get("Location"))
	if err != nil || location.Path == "" {
		writeMediaError(w, http.StatusBadGateway)
		return
	}
	prefix := "/" + path + "/whep/"
	if !strings.HasPrefix(location.Path, prefix) || strings.TrimPrefix(location.Path, prefix) == "" {
		writeMediaError(w, http.StatusBadGateway)
		return
	}
	if !s.mediaAllowed(r, "webrtc") {
		writeMediaError(w, http.StatusForbidden)
		return
	}
	playID, err := s.playback.addWHEPSession(username, username, secret, session.TokenHash, path, location.Path)
	if err != nil {
		writeMediaError(w, http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/sdp")
	w.Header().Set("Location", "/media/whep/"+path+"/"+playID)
	w.Header().Set("Cache-Control", "no-store, private, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusCreated)
	_, _ = w.Write(answer)
}

func (s *Server) handleWHEPUpdate(w http.ResponseWriter, r *http.Request) {
	_, session, camera, ok := s.authorizeWHEP(w, r)
	if !ok {
		return
	}
	play, ok := s.playback.whepSession(r.PathValue("session"), r.PathValue("path"), session.TokenHash)
	if ok {
		ok, _ = s.store.MediaGrantActive(r.Context(), play.GrantID)
	}
	if !ok {
		writeMediaError(w, http.StatusNotFound)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxWHEPBytes))
	if err != nil {
		writeMediaError(w, http.StatusBadRequest)
		return
	}
	upstream := s.playback.whepBase + play.UpstreamPath
	req, err := http.NewRequestWithContext(r.Context(), http.MethodPatch, upstream, strings.NewReader(string(body)))
	if err != nil {
		writeMediaError(w, http.StatusBadGateway)
		return
	}
	req.SetBasicAuth(play.GrantUser, play.GrantSecret)
	req.Header.Set("Content-Type", "application/sdp")
	resp, err := s.playback.client.Do(req)
	if err != nil {
		s.logger.Warn("whep patch failed", "camera", camera.ID, "error", err)
		writeMediaError(w, http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		writeMediaError(w, http.StatusBadGateway)
		return
	}
	w.Header().Set("Cache-Control", "no-store, private, max-age=0")
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleWHEPDelete(w http.ResponseWriter, r *http.Request) {
	_, session, _, ok := s.authorizeWHEP(w, r)
	if !ok {
		return
	}
	play, exists := s.playback.whepSession(r.PathValue("session"), r.PathValue("path"), session.TokenHash)
	if exists {
		upstream := s.playback.whepBase + play.UpstreamPath
		req, err := http.NewRequestWithContext(r.Context(), http.MethodDelete, upstream, nil)
		if err == nil {
			req.SetBasicAuth(play.GrantUser, play.GrantSecret)
			resp, err := s.playback.client.Do(req)
			if err == nil {
				resp.Body.Close()
			}
		}
		s.playback.removeWHEPSession(play.PlayID)
	}
	w.Header().Set("Cache-Control", "no-store, private, max-age=0")
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleWHEPOptions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Allow", "OPTIONS, POST, PATCH, DELETE")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) authorizeWHEP(w http.ResponseWriter, r *http.Request) (model.User, model.Session, model.Camera, bool) {
	user, session, ok := s.currentSession(r)
	if !ok {
		writeMediaError(w, http.StatusUnauthorized)
		return model.User{}, model.Session{}, model.Camera{}, false
	}
	if !s.playbackRequestAllowed(r, session) || (r.Method != http.MethodDelete && !s.mediaAllowed(r, "webrtc")) {
		writeMediaError(w, http.StatusForbidden)
		return model.User{}, model.Session{}, model.Camera{}, false
	}
	camera, ok := s.authorizedCamera(r, user, r.PathValue("path"))
	if !ok {
		writeMediaError(w, http.StatusForbidden)
		return model.User{}, model.Session{}, model.Camera{}, false
	}
	return user, session, camera, true
}

func (s *Server) playbackRequestScheme(r *http.Request) string {
	if r.TLS != nil {
		return "https"
	}
	if s.isTrustedProxy(remoteIP(r)) {
		scheme := strings.ToLower(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")))
		if scheme == "" {
			scheme = strings.ToLower(strings.TrimSpace(r.Header.Get("X-Forwarded-Scheme")))
		}
		if scheme == "http" || scheme == "https" {
			return scheme
		}
	}
	// The SSH tunnel terminates outside the Server; its local hop is HTTP.
	return "http"
}

func normalizedOriginHost(host, scheme string) string {
	host = strings.ToLower(strings.TrimSpace(host))
	if scheme == "https" && strings.HasSuffix(host, ":443") {
		return strings.TrimSuffix(host, ":443")
	}
	if scheme == "http" && strings.HasSuffix(host, ":80") {
		return strings.TrimSuffix(host, ":80")
	}
	return host
}

func (s *Server) playbackRequestAllowed(r *http.Request, session model.Session) bool {
	if !security.ConstantTimeEqual(session.CSRFToken, r.Header.Get("X-CSRF-Token")) {
		return false
	}
	if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Host == "" || parsed.Scheme == "" {
		return false
	}
	scheme := s.playbackRequestScheme(r)
	if !strings.EqualFold(parsed.Scheme, scheme) {
		return false
	}
	return normalizedOriginHost(parsed.Host, scheme) == normalizedOriginHost(r.Host, scheme)
}

func (s *Server) validatePlaybackGrant(r *http.Request, grant *playbackGrant) bool {
	session, err := s.store.GetSession(r.Context(), grant.SessionHash)
	if err != nil || !session.ExpiresAt.After(s.now()) {
		return false
	}
	user, err := s.store.GetUserByID(r.Context(), session.UserID)
	if err != nil || user.Disabled || user.ID != grant.UserID {
		return false
	}
	camera, _, err := s.store.GetCameraByStreamPath(r.Context(), grant.CameraPath)
	if err != nil || !camera.Enabled || camera.ID != grant.CameraID {
		return false
	}
	if user.Role != "admin" {
		allowed, err := s.store.UserCanRead(r.Context(), user.ID, camera.ID)
		if err != nil || !allowed {
			return false
		}
	}
	// Recheck the durable grant last: a removed grant does not become valid
	// again if the camera or permission was restored during these reads.
	active, err := s.store.MediaGrantActive(r.Context(), grant.ID)
	return err == nil && active
}

func (s *Server) lookupPlaybackGrant(username string) *playbackGrant {
	s.playback.mu.Lock()
	defer s.playback.mu.Unlock()
	grant := s.playback.grants[username]
	if grant == nil || !grant.ExpiresAt.After(s.playback.now()) {
		return nil
	}
	copy := *grant
	return &copy
}

func writeMediaError(w http.ResponseWriter, status int) {
	w.Header().Set("Cache-Control", "no-store, private, max-age=0")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, "media unavailable\n")
}

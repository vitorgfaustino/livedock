package web

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/livedock/livedock/server/internal/security"
)

type mediaMTXAuthRequest struct {
	IP        string `json:"ip"`
	User      string `json:"user"`
	Password  string `json:"password"`
	Token     string `json:"token"`
	Action    string `json:"action"`
	Path      string `json:"path"`
	Protocol  string `json:"protocol"`
	ID        string `json:"id"`
	Query     string `json:"query"`
	UserAgent string `json:"userAgent"`
}

func (s *Server) handleMediaMTXAuth(w http.ResponseWriter, r *http.Request) {
	if !isDirectMediaMTXRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	var req mediaMTXAuthRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 64*1024)).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	action := strings.ToLower(strings.TrimSpace(req.Action))
	ip := req.IP
	if ip == "" {
		ip = remoteIP(r)
	}
	switch action {
	case "api":
		if req.User == s.cfg.MediaMTXAPIUser &&
			security.ConstantTimeEqual(req.Password, s.cfg.MediaMTXAPIPass) &&
			isLoopbackIP(ip) {
			w.WriteHeader(http.StatusOK)
			return
		}
		s.logger.Warn("gateway api auth denied", "ip", ip)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	case "read":
		if !s.mediaAllowed(r, req.Protocol) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if strings.HasPrefix(req.User, playbackUserPrefix) {
			s.authorizePlaybackRead(w, r, req)
			return
		}
		if strings.HasPrefix(req.User, devicePlaybackPrefix) {
			s.authorizeDeviceRead(w, r, req)
			return
		}
		s.authorizeGatewayRead(w, r, req, ip)
		return
	default:
		s.logger.Warn("gateway auth denied", "action", action, "path", req.Path, "ip", ip)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	}
}

func (s *Server) authorizeGatewayRead(w http.ResponseWriter, r *http.Request, req mediaMTXAuthRequest, ip string) {
	userName := strings.TrimSpace(req.User)
	key := "auth|" + ip + "|" + strings.ToLower(userName)
	ipKey := "auth-ip|" + ip
	if !s.authLimit.Allow(key) || !s.authIPLimit.Allow(ipKey) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	user, err := s.store.GetUserByUsername(r.Context(), userName)
	if err != nil {
		_ = security.VerifyPassword(s.dummyHash, req.Password)
		s.authLimit.Fail(key)
		s.authIPLimit.Fail(ipKey)
		s.logger.Warn("gateway read auth denied", "path", req.Path, "protocol", req.Protocol, "ip", ip)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if !security.VerifyPassword(user.PasswordHash, req.Password) || user.Disabled {
		s.authLimit.Fail(key)
		s.authIPLimit.Fail(ipKey)
		s.logger.Warn("gateway read auth denied", "path", req.Path, "protocol", req.Protocol, "ip", ip)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	camera, _, err := s.store.GetCameraByStreamPath(r.Context(), req.Path)
	if err != nil || !camera.Enabled {
		s.authLimit.Fail(key)
		s.authIPLimit.Fail(ipKey)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if user.Role != "admin" {
		allowed, err := s.store.UserCanRead(r.Context(), user.ID, camera.ID)
		if err != nil || !allowed {
			s.authLimit.Fail(key)
			s.authIPLimit.Fail(ipKey)
			s.logger.Warn("gateway read auth denied", "path", req.Path, "protocol", req.Protocol, "ip", ip)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
	}
	if allowed, err := s.store.AdmitProtocolRead(r.Context(), mediaCallbackID(req.ID), user, nil, camera, req.Path, mediaProtocolGroup(req.Protocol)); err != nil || !allowed {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	s.authLimit.Success(key)
	s.authIPLimit.Success(ipKey)
	if s.cfg.AuthExpire > 0 {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"expireAt": time.Now().Add(s.cfg.AuthExpire).UTC(),
		})
		return
	}
	w.WriteHeader(http.StatusOK)
}

func mediaCallbackID(id string) string {
	if len(id) != 36 {
		return ""
	}
	for i, c := range id {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if c != '-' {
				return ""
			}
		} else if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return ""
		}
	}
	return id
}

func (s *Server) authorizePlaybackRead(w http.ResponseWriter, r *http.Request, req mediaMTXAuthRequest) {
	grant := s.lookupPlaybackGrant(req.User)
	if grant == nil || !security.ConstantTimeEqual(grant.Secret, req.Password) || grant.CameraPath != req.Path {
		s.logger.Warn("playback auth denied", "path", req.Path, "protocol", req.Protocol)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if !s.validatePlaybackGrant(r, grant) {
		s.logger.Warn("playback auth revoked", "path", req.Path, "protocol", req.Protocol)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	session, err := s.store.GetSession(r.Context(), grant.SessionHash)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	ttl := s.cfg.PlaybackSessionTTL
	if ttl <= 0 {
		ttl = s.cfg.AuthExpire
	}
	if ttl <= 0 {
		w.WriteHeader(http.StatusOK)
		return
	}
	expireAt := s.now().Add(ttl)
	if session.ExpiresAt.Before(expireAt) {
		expireAt = session.ExpiresAt
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"expireAt": expireAt.UTC()})
}

func isDirectMediaMTXRequest(r *http.Request) bool {
	if !isLoopbackRequest(r) {
		return false
	}
	// The reverse proxy is also on loopback in the reference deployment. Internal
	// callbacks must never arrive through it, even if a proxy route is misconfigured.
	for _, header := range []string{"Forwarded", "X-Forwarded-For", "X-Forwarded-Proto", "X-Real-IP"} {
		if r.Header.Get(header) != "" {
			return false
		}
	}
	return true
}

func isLoopbackIP(value string) bool {
	if host, _, err := net.SplitHostPort(value); err == nil {
		value = host
	}
	ip := net.ParseIP(value)
	return ip != nil && ip.IsLoopback()
}

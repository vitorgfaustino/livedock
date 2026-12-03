package web

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/livedock/livedock/server/internal/config"
	"github.com/livedock/livedock/server/internal/database"
	"github.com/livedock/livedock/server/internal/gateway"
	"github.com/livedock/livedock/server/internal/model"
	"github.com/livedock/livedock/server/internal/security"
	"github.com/livedock/livedock/server/internal/updates"
)

const (
	sessionCookie = "livedock_session"
	csrfCookie    = "livedock_csrf"
)

type Server struct {
	cfg         config.Config
	store       *database.Store
	cipher      *security.Cipher
	gateway     gateway.API
	reconciler  *gateway.Reconciler
	validator   *security.OriginValidator
	logger      *slog.Logger
	templates   map[string]*template.Template
	partials    map[string]*template.Template
	static      http.Handler
	loginLimit  *rateLimiter
	authLimit   *rateLimiter
	authIPLimit *rateLimiter
	setupLimit  *rateLimiter
	now         func() time.Time
	dummyHash   string
	setupMu     sync.Mutex

	trustedProxies []*net.IPNet
	playback       *playbackManager

	artifacts    *updates.Storage
	updatePolicy updates.Policy
	updateSlots  chan struct{}
}

type pageData struct {
	Title     string
	Version   string
	User      model.User
	CSRF      string
	Flash     string
	Error     string
	BodyClass string
	Data      any
}

func New(cfg config.Config, store *database.Store, cipher *security.Cipher, gw gateway.API, rec *gateway.Reconciler, logger *slog.Logger) (*Server, error) {
	validator, err := security.NewOriginValidator(cfg.AllowedOriginCIDRs, cfg.DeniedOriginCIDRs...)
	if err != nil {
		return nil, err
	}
	dummy, err := security.HashPassword("livedock-dummy-password-value")
	if err != nil {
		return nil, err
	}
	trusted, err := parseCIDRs(cfg.TrustedProxies)
	if err != nil {
		return nil, fmt.Errorf("invalid LIVEDOCK_TRUSTED_PROXIES: %w", err)
	}
	updatesDir := cfg.UpdatesDir
	if updatesDir == "" {
		updatesDir = filepath.Join(filepath.Dir(cfg.DatabasePath), "updates")
	}
	maxUpdateBytes := cfg.UpdateMaxBytes
	if maxUpdateBytes <= 0 {
		maxUpdateBytes = updates.DefaultMaxBytes
	}
	maxTotalBytes := cfg.UpdateMaxTotalBytes
	if maxTotalBytes <= 0 {
		maxTotalBytes = 2 << 30
	}
	artifactStore, err := updates.NewStorage(updatesDir, maxUpdateBytes, maxTotalBytes)
	if err != nil {
		return nil, fmt.Errorf("initialize Android update storage: %w", err)
	}
	concurrency := cfg.UpdateConcurrency
	if concurrency <= 0 {
		concurrency = 2
	}
	updatePolicy := updates.DefaultPolicy()
	if cfg.AndroidPackage != "" {
		updatePolicy.PackageName = cfg.AndroidPackage
	}
	updatePolicy.MaxBytes = maxUpdateBytes
	s := &Server{
		cfg:            cfg,
		store:          store,
		cipher:         cipher,
		gateway:        gw,
		reconciler:     rec,
		validator:      validator,
		logger:         logger,
		loginLimit:     newRateLimiter(5, 10*time.Minute),
		authLimit:      newRateLimiter(60, 5*time.Minute),
		authIPLimit:    newRateLimiter(120, 5*time.Minute),
		setupLimit:     newRateLimiter(5, 10*time.Minute),
		now:            time.Now,
		dummyHash:      dummy,
		trustedProxies: trusted,
		playback:       newPlaybackManager(cfg.MediaMTXHLSURL, cfg.MediaMTXWHEPURL, cfg.PlaybackGrantTTL),
		artifacts:      artifactStore,
		updatePolicy:   updatePolicy,
		updateSlots:    make(chan struct{}, concurrency),
	}
	s.playback.logger = logger
	if removed, cleanupErr := artifactStore.CleanTemporary(24 * time.Hour); cleanupErr != nil {
		logger.Warn("clean stale Android update uploads", "error", cleanupErr)
	} else if removed > 0 {
		logger.Info("removed stale Android update uploads", "count", removed)
	}
	if rec != nil {
		rec.SetSessionValidator(s.sessionAuthorized)
	}
	s.playback.store = store
	if err := s.loadTemplates(); err != nil {
		return nil, err
	}
	staticFS, err := fs.Sub(Assets, "static")
	if err != nil {
		return nil, err
	}
	s.static = http.StripPrefix("/static/", http.FileServer(http.FS(staticFS)))
	return s, nil
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", s.staticHandler())
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /", s.handleIndex)
	mux.HandleFunc("GET /setup", s.handleSetupGet)
	mux.HandleFunc("POST /setup", s.handleSetupPost)
	mux.HandleFunc("GET /login", s.handleLoginGet)
	mux.HandleFunc("POST /login", s.handleLoginPost)
	mux.HandleFunc("POST /logout", s.handleLogout)
	mux.HandleFunc("GET /my-cameras", s.handleMyCameras)
	mux.HandleFunc("GET /monitor", s.handleMonitor)
	mux.HandleFunc("GET /media/hls/{path}/{rest...}", s.handleHLS)
	mux.HandleFunc("GET /api/v1/devices/media/hls/{path}/{rest...}", s.handleDeviceHLS)
	mux.HandleFunc("POST /media/whep/{path}", s.handleWHEPStart)
	mux.HandleFunc("PATCH /media/whep/{path}/{session}", s.handleWHEPUpdate)
	mux.HandleFunc("DELETE /media/whep/{path}/{session}", s.handleWHEPDelete)
	mux.HandleFunc("OPTIONS /media/whep/", s.handleWHEPOptions)

	mux.HandleFunc("GET /cameras", s.handleCameras)
	mux.HandleFunc("GET /cameras/new", s.handleCameraNew)
	mux.HandleFunc("POST /cameras", s.handleCameraCreate)
	mux.HandleFunc("GET /cameras/{id}/edit", s.handleCameraEdit)
	mux.HandleFunc("POST /cameras/{id}", s.handleCameraUpdate)
	mux.HandleFunc("POST /cameras/{id}/toggle", s.handleCameraToggle)
	mux.HandleFunc("GET /cameras/{id}/delete", s.handleCameraDeleteConfirm)
	mux.HandleFunc("POST /cameras/{id}/delete", s.handleCameraDelete)

	mux.HandleFunc("GET /devices", s.handleDevices)
	mux.HandleFunc("POST /devices/{id}/revoke", s.handleDeviceRevoke)

	mux.HandleFunc("GET /users", s.handleUsers)
	mux.HandleFunc("GET /users/new", s.handleUserNew)
	mux.HandleFunc("POST /users", s.handleUserCreate)
	mux.HandleFunc("GET /users/{id}/edit", s.handleUserEdit)
	mux.HandleFunc("POST /users/{id}", s.handleUserUpdate)
	mux.HandleFunc("POST /users/{id}/toggle", s.handleUserToggle)
	mux.HandleFunc("GET /users/{id}/delete", s.handleUserDeleteConfirm)
	mux.HandleFunc("POST /users/{id}/delete", s.handleUserDelete)

	mux.HandleFunc("GET /gateway", s.handleGateway)
	mux.HandleFunc("GET /gateway/status", s.handleGatewayStatus)
	mux.HandleFunc("POST /gateway/protocols", s.handleMediaProtocols)
	mux.HandleFunc("GET /logs", s.handleLogs)

	mux.HandleFunc("GET /updates", s.handleUpdates)
	mux.HandleFunc("POST /updates", s.handleUpdateUpload)
	mux.HandleFunc("POST /updates/{id}/notes", s.handleUpdateNotes)
	mux.HandleFunc("POST /updates/{id}/publish", s.handleUpdatePublish)
	mux.HandleFunc("POST /updates/{id}/withdraw", s.handleUpdateWithdraw)
	mux.HandleFunc("POST /updates/{id}/archive", s.handleUpdateArchive)
	mux.HandleFunc("POST /updates/{id}/delete", s.handleUpdateDelete)

	mux.HandleFunc("POST /internal/mediamtx/auth", s.handleMediaMTXAuth)

	mux.HandleFunc("GET /api/v1/health", s.apiHealth)
	mux.HandleFunc("GET /api/v1/setup", s.apiSetupStatus)
	mux.HandleFunc("POST /api/v1/setup", s.apiSetup)
	mux.HandleFunc("GET /api/v1/auth/csrf", s.apiCSRF)
	mux.HandleFunc("POST /api/v1/auth/login", s.apiLogin)
	mux.HandleFunc("POST /api/v1/auth/logout", s.apiLogout)
	mux.HandleFunc("GET /api/v1/me", s.apiMe)
	mux.HandleFunc("GET /api/v1/monitor/cameras", s.apiMonitorCameras)
	mux.HandleFunc("GET /api/v1/cameras", s.apiCamerasList)
	mux.HandleFunc("POST /api/v1/cameras", s.apiCameraCreate)
	mux.HandleFunc("GET /api/v1/cameras/{id}", s.apiCameraGet)
	mux.HandleFunc("PATCH /api/v1/cameras/{id}", s.apiCameraUpdate)
	mux.HandleFunc("DELETE /api/v1/cameras/{id}", s.apiCameraDelete)
	mux.HandleFunc("GET /api/v1/users", s.apiUsersList)
	mux.HandleFunc("POST /api/v1/users", s.apiUserCreate)
	mux.HandleFunc("PATCH /api/v1/users/{id}", s.apiUserUpdate)
	mux.HandleFunc("DELETE /api/v1/users/{id}", s.apiUserDelete)
	mux.HandleFunc("GET /api/v1/users/{id}/permissions", s.apiUserPermissions)
	mux.HandleFunc("PUT /api/v1/users/{id}/permissions", s.apiUserPermissionsUpdate)
	mux.HandleFunc("GET /api/v1/gateway/status", s.apiGatewayStatus)
	mux.HandleFunc("POST /api/v1/devices/register", s.apiDeviceRegister)
	mux.HandleFunc("POST /api/v1/devices/token", s.apiDeviceRefresh)
	mux.HandleFunc("GET /api/v1/devices/me", s.apiDeviceMe)
	mux.HandleFunc("GET /api/v1/devices/catalog", s.apiDeviceCatalog)
	mux.HandleFunc("POST /api/v1/devices/playback-credential", s.apiDevicePlaybackCredential)
	mux.HandleFunc("POST /api/v1/devices/disconnect", s.apiDeviceDisconnect)
	mux.HandleFunc("GET /api/v1/devices", s.apiAdminDevices)
	mux.HandleFunc("POST /api/v1/devices/{id}/revoke", s.apiAdminDeviceRevoke)
	mux.HandleFunc("GET /api/v1/devices/updates", s.apiDeviceUpdates)
	mux.HandleFunc("GET /api/v1/devices/updates/{id}/download", s.apiDeviceUpdateDownload)
	mux.HandleFunc("POST /api/v1/devices/update-status", s.apiDeviceUpdateStatus)
	mux.HandleFunc("GET /api/v1/admin/updates", s.apiAdminUpdates)
	mux.HandleFunc("POST /api/v1/admin/updates", s.apiAdminUpdateUpload)
	mux.HandleFunc("PATCH /api/v1/admin/updates/{id}", s.apiAdminUpdateNotes)
	mux.HandleFunc("POST /api/v1/admin/updates/{id}/publish", s.apiAdminUpdatePublish)
	mux.HandleFunc("POST /api/v1/admin/updates/{id}/withdraw", s.apiAdminUpdateWithdraw)
	mux.HandleFunc("POST /api/v1/admin/updates/{id}/archive", s.apiAdminUpdateArchive)
	mux.HandleFunc("DELETE /api/v1/admin/updates/{id}", s.apiAdminUpdateDelete)
	return s.baseMiddleware(mux)
}

func (s *Server) loadTemplates() error {
	funcs := template.FuncMap{
		"eq":  func(a, b string) bool { return a == b },
		"ne":  func(a, b string) bool { return a != b },
		"not": func(v bool) bool { return !v },
	}
	pages := []string{"login", "setup", "cameras", "camera_form", "camera_delete", "users", "user_form", "user_delete", "devices", "my_cameras", "monitor", "gateway", "logs", "updates", "error"}
	s.templates = make(map[string]*template.Template, len(pages))
	for _, page := range pages {
		files := []string{"templates/base.html", "templates/" + page + ".html"}
		if page == "gateway" || page == "cameras" {
			files = append(files, "templates/gateway_status.html")
		}
		t, err := template.New("base").Funcs(funcs).ParseFS(Assets, files...)
		if err != nil {
			return fmt.Errorf("parse %s template: %w", page, err)
		}
		s.templates[page] = t
	}
	partial, err := template.New("partial").Funcs(funcs).ParseFS(Assets, "templates/gateway_status.html")
	if err != nil {
		return fmt.Errorf("parse gateway status partial: %w", err)
	}
	s.partials = map[string]*template.Template{"gateway_status": partial}
	return nil
}

func (s *Server) staticHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=3600")
		if r.URL.Path == "/static/livedock.webmanifest" {
			w.Header().Set("Content-Type", "application/manifest+json")
		}
		s.static.ServeHTTP(w, r)
	})
}

func (s *Server) render(w http.ResponseWriter, page string, data pageData) {
	s.renderWithStatus(w, page, data, http.StatusOK)
}

func (s *Server) renderWithStatus(w http.ResponseWriter, page string, data pageData, status int) {
	t, ok := s.templates[page]
	if !ok {
		s.logger.Error("missing template", "page", page)
		http.Error(w, "template unavailable", http.StatusInternalServerError)
		return
	}
	data.Version = s.cfg.Version
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := t.ExecuteTemplate(w, "base.html", data); err != nil {
		s.logger.Error("render template", "page", page, "error", err)
	}
}

func (s *Server) renderPartial(w http.ResponseWriter, name string, data any) {
	t, ok := s.partials[name]
	if !ok {
		http.Error(w, "template unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := t.ExecuteTemplate(w, name, data); err != nil {
		s.logger.Error("render partial", "name", name, "error", err)
	}
}

func (s *Server) page(r *http.Request, title string, data any) (pageData, model.User, model.Session, bool) {
	user, session, ok := s.currentSession(r)
	return pageData{
		Title: title,
		User:  user,
		CSRF:  session.CSRFToken,
		Data:  data,
	}, user, session, ok
}

func (s *Server) clientIP(r *http.Request) string {
	peer := remoteIP(r)
	if !s.isTrustedProxy(peer) {
		return peer
	}
	values := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
	for i := len(values) - 1; i >= 0; i-- {
		candidate := strings.TrimSpace(values[i])
		ip := net.ParseIP(candidate)
		if ip == nil {
			continue
		}
		if s.isTrustedProxy(candidate) {
			continue
		}
		return candidate
	}
	return peer
}

func (s *Server) isTrustedProxy(value string) bool {
	ip := net.ParseIP(value)
	if ip == nil {
		return false
	}
	for _, network := range s.trustedProxies {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

func parseCIDRs(values []string) ([]*net.IPNet, error) {
	out := make([]*net.IPNet, 0, len(values))
	for _, value := range values {
		if strings.Contains(value, "/") {
			_, network, err := net.ParseCIDR(value)
			if err != nil {
				return nil, err
			}
			out = append(out, network)
			continue
		}
		ip := net.ParseIP(value)
		if ip == nil {
			return nil, fmt.Errorf("invalid IP %q", value)
		}
		bits := 32
		if ip.To4() == nil {
			bits = 128
		}
		out = append(out, &net.IPNet{IP: ip, Mask: net.CIDRMask(bits, bits)})
	}
	return out, nil
}

func (s *Server) currentSession(r *http.Request) (model.User, model.Session, bool) {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil || cookie.Value == "" {
		return model.User{}, model.Session{}, false
	}
	hash := security.HashToken(cookie.Value)
	session, err := s.store.GetSession(r.Context(), hash)
	if err != nil {
		if errors.Is(err, database.ErrNotFound) {
			return model.User{}, model.Session{}, false
		}
		s.logger.Error("read session", "error", err)
		return model.User{}, model.Session{}, false
	}
	now := s.now()
	if !session.ExpiresAt.After(now) {
		_ = s.store.DeleteSession(r.Context(), hash)
		return model.User{}, model.Session{}, false
	}
	user, err := s.store.GetUserByID(r.Context(), session.UserID)
	if err != nil {
		_ = s.store.DeleteSession(r.Context(), hash)
		return model.User{}, model.Session{}, false
	}
	if user.Disabled {
		_ = s.store.DeleteSession(r.Context(), hash)
		return model.User{}, model.Session{}, false
	}
	if now.Sub(session.LastSeenAt) > time.Minute {
		_ = s.store.TouchSession(r.Context(), hash, now)
	}
	return user, session, true
}

func (s *Server) createSession(ctx context.Context, w http.ResponseWriter, r *http.Request, user model.User) (string, string, error) {
	token, err := security.RandomToken(32)
	if err != nil {
		return "", "", err
	}
	csrf, err := security.RandomToken(32)
	if err != nil {
		return "", "", err
	}
	now := s.now()
	session := model.Session{
		TokenHash:  security.HashToken(token),
		UserID:     user.ID,
		CSRFToken:  csrf,
		CreatedAt:  now,
		ExpiresAt:  now.Add(s.cfg.SessionTTL),
		LastSeenAt: now,
		RemoteIP:   s.clientIP(r),
		UserAgent:  truncate(r.UserAgent(), 256),
	}
	if err := s.store.CreateSession(ctx, session); err != nil {
		return "", "", err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.cfg.SecureCookies,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(s.cfg.SessionTTL.Seconds()),
	})
	return token, csrf, nil
}

func (s *Server) sessionActive(ctx context.Context, session model.Session) bool {
	_, err := s.store.GetSession(ctx, session.TokenHash)
	return err == nil
}

func (s *Server) clearSession(ctx context.Context, w http.ResponseWriter, r *http.Request) error {
	if cookie, err := r.Cookie(sessionCookie); err == nil && cookie.Value != "" {
		hash := security.HashToken(cookie.Value)
		if err := s.store.DeleteSession(ctx, hash); err != nil {
			s.logger.Warn("could not persist web session revocation")
			return err
		}
	}
	for _, name := range []string{sessionCookie, csrfCookie} {
		http.SetCookie(w, &http.Cookie{
			Name:     name,
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			Secure:   s.cfg.SecureCookies,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   -1,
			Expires:  time.Unix(0, 0),
		})
	}
	return nil
}

func (s *Server) ensureAnonCSRF(w http.ResponseWriter, r *http.Request) string {
	if cookie, err := r.Cookie(csrfCookie); err == nil && cookie.Value != "" {
		return cookie.Value
	}
	token, err := security.RandomToken(32)
	if err != nil {
		s.logger.Error("generate csrf", "error", err)
		return ""
	}
	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.cfg.SecureCookies,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   3600,
	})
	return token
}

func (s *Server) checkAnonCSRF(r *http.Request) bool {
	cookie, err := r.Cookie(csrfCookie)
	if err != nil || cookie.Value == "" {
		return false
	}
	value := r.FormValue("csrf_token")
	if value == "" {
		value = r.Header.Get("X-CSRF-Token")
	}
	return security.ConstantTimeEqual(cookie.Value, value)
}

func (s *Server) checkSessionCSRF(r *http.Request, session model.Session, api bool) bool {
	value := r.Header.Get("X-CSRF-Token")
	if !api {
		value = r.FormValue("csrf_token")
		if value == "" {
			value = r.Header.Get("X-CSRF-Token")
		}
	}
	return security.ConstantTimeEqual(session.CSRFToken, value)
}

func (s *Server) requireAdminHTML(w http.ResponseWriter, r *http.Request) (model.User, model.Session, bool) {
	user, session, ok := s.currentSession(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return model.User{}, model.Session{}, false
	}
	if user.Role != "admin" {
		s.renderError(w, r, http.StatusForbidden, "Acesso restrito", "Esta área é exclusiva de administradores.", "/my-cameras")
		return model.User{}, model.Session{}, false
	}
	return user, session, true
}

func (s *Server) renderError(w http.ResponseWriter, r *http.Request, status int, title, message, back string) {
	data, _, _, _ := s.page(r, title, map[string]string{"Title": title, "Message": message, "Back": back})
	s.renderWithStatus(w, "error", data, status)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	user, _, ok := s.currentSession(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if user.Role == "admin" {
		http.Redirect(w, r, "/cameras", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/monitor", http.StatusSeeOther)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DB().PingContext(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "error"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "version": s.cfg.Version})
}

func (s *Server) setupTokenPath() string {
	return filepath.Join(filepath.Dir(s.cfg.DatabasePath), "setup-token")
}

func (s *Server) EnsureBootstrap(ctx context.Context) error {
	return s.ensureBootstrap(ctx)
}

func (s *Server) ensureBootstrap(ctx context.Context) error {
	count, err := s.store.CountUsers(ctx)
	if err != nil {
		return err
	}
	tokenPath := s.setupTokenPath()
	if count > 0 {
		_ = os.Remove(tokenPath)
		_ = s.store.DeleteSetting(ctx, "setup_token_hash")
		return nil
	}
	if _, err := s.store.GetSetting(ctx, "setup_token_hash"); err == nil {
		if _, statErr := os.Stat(tokenPath); statErr == nil {
			return nil
		}
	} else if !errors.Is(err, database.ErrNotFound) {
		return err
	}
	token, err := security.RandomToken(32)
	if err != nil {
		return err
	}
	if err := s.store.SetSetting(ctx, "setup_token_hash", security.HashToken(token)); err != nil {
		return err
	}
	if err := os.WriteFile(tokenPath, []byte(token+"\n"), 0o600); err != nil {
		return fmt.Errorf("write setup token: %w", err)
	}
	if err := os.Chmod(tokenPath, 0o600); err != nil {
		return fmt.Errorf("protect setup token: %w", err)
	}
	s.logger.Warn("administrator setup required", "token_file", tokenPath)
	return nil
}

func (s *Server) setupRequired(ctx context.Context) (bool, error) {
	count, err := s.store.CountUsers(ctx)
	return count == 0, err
}

func remoteIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func isLoopbackRequest(r *http.Request) bool {
	ip := net.ParseIP(remoteIP(r))
	return ip != nil && ip.IsLoopback()
}

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max]
}

package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/livedock/livedock/server/internal/model"
	"github.com/livedock/livedock/server/internal/security"
)

type apiUser struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	Disabled bool   `json:"disabled"`
}

type apiStream struct {
	Path     string `json:"path"`
	Endpoint string `json:"endpoint"`
}

type apiStreamInput struct {
	URL               string `json:"url"`
	Username          string `json:"username"`
	Password          string `json:"password"`
	RemoveCredentials bool   `json:"remove_credentials"`
	Remove            bool   `json:"remove"`
}

func streamFromAPI(value *apiStreamInput, legacyURL, legacyUser, legacyPass string, legacyRemove bool) streamInput {
	if value == nil {
		return streamInput{
			URL: strings.TrimSpace(legacyURL), Username: strings.TrimSpace(legacyUser),
			Password: legacyPass, RemoveCredentials: legacyRemove,
		}
	}
	return streamInput{
		URL: strings.TrimSpace(value.URL), Username: strings.TrimSpace(value.Username),
		Password: value.Password, RemoveCredentials: value.RemoveCredentials, Remove: value.Remove,
	}
}

type apiCamera struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	Path           string     `json:"path"`
	Enabled        bool       `json:"enabled"`
	Endpoint       string     `json:"endpoint"`
	OriginURL      string     `json:"origin_url,omitempty"`
	HasCredentials bool       `json:"has_credentials"`
	HasMain        bool       `json:"has_main"`
	HasSub         bool       `json:"has_sub"`
	Main           *apiStream `json:"main,omitempty"`
	Sub            *apiStream `json:"sub,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type apiGateway struct {
	LastAttempt           time.Time  `json:"last_attempt"`
	LastSuccess           time.Time  `json:"last_success"`
	LastError             string     `json:"last_error"`
	LastDuration          string     `json:"last_duration"`
	Desired               int        `json:"desired"`
	Active                int        `json:"active"`
	APIURL                string     `json:"api_url"`
	Ping                  string     `json:"ping"`
	ControlCheckedAt      *time.Time `json:"control_checked_at,omitempty"`
	ControlUnavailable    *time.Time `json:"control_unavailable_since,omitempty"`
	Pending               *int       `json:"pending_revocations"`
	CriticalPending       *int       `json:"critical_pending_revocations,omitempty"`
	RoutinePending        *int       `json:"routine_pending_revocations,omitempty"`
	Oldest                *time.Time `json:"oldest_pending_revocation,omitempty"`
	WatchdogState         string     `json:"watchdog_state"`
	WatchdogAvailable     bool       `json:"watchdog_available"`
	WatchdogTolerance     string     `json:"watchdog_tolerance,omitempty"`
	WatchdogCheckedAt     string     `json:"watchdog_checked_at,omitempty"`
	WatchdogContained     bool       `json:"watchdog_contained"`
	WatchdogStopConfirmed bool       `json:"watchdog_stop_confirmed"`
	WatchdogManualResume  bool       `json:"watchdog_manual_resume"`
	WatchdogMessage       string     `json:"watchdog_message,omitempty"`
}

func (s *Server) apiHealth(w http.ResponseWriter, r *http.Request) {
	if err := s.store.DB().PingContext(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "error"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "version": s.cfg.Version})
}

func (s *Server) apiSetupStatus(w http.ResponseWriter, r *http.Request) {
	required, err := s.setupRequired(r.Context())
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "internal_error", "Não foi possível consultar a configuração.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"required": required})
}

func (s *Server) apiSetup(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Token    string `json:"token"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	key := "setup-api|" + s.clientIP(r)
	if !s.setupLimit.Allow(key) {
		writeAPIError(w, http.StatusTooManyRequests, "rate_limited", "Muitas tentativas.")
		return
	}
	user, err := s.createInitialAdmin(r.Context(), strings.TrimSpace(input.Token), strings.TrimSpace(input.Username), input.Password)
	if err != nil {
		s.setupLimit.Fail(key)
		writeAPIError(w, http.StatusBadRequest, "setup_failed", err.Error())
		return
	}
	s.setupLimit.Success(key)
	_, csrf, err := s.createSession(r.Context(), w, r, user)
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "session_failed", "Não foi possível iniciar a sessão.")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"user": toAPIUser(user), "csrfToken": csrf})
}

func (s *Server) apiCSRF(w http.ResponseWriter, r *http.Request) {
	token := s.ensureAnonCSRF(w, r)
	writeJSON(w, http.StatusOK, map[string]any{"csrfToken": token})
}

func (s *Server) apiLogin(w http.ResponseWriter, r *http.Request) {
	if !s.checkAPICSRF(r) {
		writeAPIError(w, http.StatusForbidden, "csrf_failed", "Token CSRF inválido.")
		return
	}
	var input struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	username := strings.TrimSpace(input.Username)
	key := "login-api|" + s.clientIP(r) + "|" + strings.ToLower(username)
	if !s.loginLimit.Allow(key) {
		writeAPIError(w, http.StatusTooManyRequests, "rate_limited", "Muitas tentativas.")
		return
	}
	user, err := s.store.GetUserByUsername(r.Context(), username)
	if err != nil {
		_ = security.VerifyPassword(s.dummyHash, input.Password)
		s.loginLimit.Fail(key)
		writeAPIError(w, http.StatusUnauthorized, "invalid_credentials", "Usuário ou senha inválidos.")
		return
	}
	if !security.VerifyPassword(user.PasswordHash, input.Password) || user.Disabled {
		s.loginLimit.Fail(key)
		writeAPIError(w, http.StatusUnauthorized, "invalid_credentials", "Usuário ou senha inválidos.")
		return
	}
	s.loginLimit.Success(key)
	_ = s.store.DeleteExpiredSessions(r.Context(), s.now())
	_, csrf, err := s.createSession(r.Context(), w, r, user)
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "session_failed", "Não foi possível iniciar a sessão.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": toAPIUser(user), "csrfToken": csrf})
}

func (s *Server) apiLogout(w http.ResponseWriter, r *http.Request) {
	_, session, ok := s.apiSession(w, r)
	if !ok {
		return
	}
	if !s.checkSessionCSRF(r, session, true) {
		writeAPIError(w, http.StatusForbidden, "csrf_failed", "Token CSRF inválido.")
		return
	}
	if err := s.clearSession(r.Context(), w, r); err != nil {
		writeAPIError(w, http.StatusServiceUnavailable, "logout_unavailable", "Não foi possível encerrar a sessão. Tente novamente.")
		return
	}
	w.Header().Set("Clear-Site-Data", `"cache"`)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) apiMe(w http.ResponseWriter, r *http.Request) {
	user, _, ok := s.apiSession(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": toAPIUser(user)})
}

func (s *Server) apiCamerasList(w http.ResponseWriter, r *http.Request) {
	user, _, ok := s.apiSession(w, r)
	if !ok {
		return
	}
	var cameras []model.Camera
	var err error
	if user.Role == "admin" {
		cameras, err = s.store.ListCameras(r.Context())
	} else {
		cameras, err = s.store.ListPermittedCameras(r.Context(), user.ID)
	}
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "internal_error", "Não foi possível listar as câmeras.")
		return
	}
	out := make([]apiCamera, 0, len(cameras))
	for _, camera := range cameras {
		out = append(out, s.toAPICamera(r.Context(), camera, user.Role == "admin"))
	}
	writeJSON(w, http.StatusOK, map[string]any{"cameras": out})
}

func (s *Server) apiCameraGet(w http.ResponseWriter, r *http.Request) {
	user, _, ok := s.apiSession(w, r)
	if !ok {
		return
	}
	camera, err := s.store.GetCameraByID(r.Context(), r.PathValue("id"))
	if err != nil {
		writeAPIError(w, http.StatusNotFound, "not_found", "Câmera não encontrada.")
		return
	}
	if user.Role != "admin" {
		allowed, err := s.store.UserCanRead(r.Context(), user.ID, camera.ID)
		if err != nil || !allowed {
			writeAPIError(w, http.StatusForbidden, "forbidden", "Acesso negado.")
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"camera": s.toAPICamera(r.Context(), camera, user.Role == "admin")})
}

func (s *Server) apiCameraCreate(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.apiSession(w, r)
	if !ok {
		return
	}
	if user.Role != "admin" {
		writeAPIError(w, http.StatusForbidden, "forbidden", "Somente administradores podem cadastrar câmeras.")
		return
	}
	if !s.checkSessionCSRF(r, session, true) {
		writeAPIError(w, http.StatusForbidden, "csrf_failed", "Token CSRF inválido.")
		return
	}
	var input struct {
		Name     string          `json:"name"`
		URL      string          `json:"url"`
		Username string          `json:"username"`
		Password string          `json:"password"`
		Main     *apiStreamInput `json:"main"`
		Sub      *apiStreamInput `json:"sub"`
		Enabled  *bool           `json:"enabled"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	enabled := true
	if input.Enabled != nil {
		enabled = *input.Enabled
	}
	camera, err := s.createCamera(r.Context(), cameraInput{
		Name:    strings.TrimSpace(input.Name),
		Main:    streamFromAPI(input.Main, input.URL, input.Username, input.Password, false),
		Sub:     streamFromAPI(input.Sub, "", "", "", false),
		Enabled: enabled,
	})
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_camera", err.Error())
		return
	}
	s.reconciler.Trigger()
	writeJSON(w, http.StatusCreated, map[string]any{"camera": s.toAPICamera(r.Context(), camera, true)})
}

func (s *Server) apiCameraUpdate(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.apiSession(w, r)
	if !ok {
		return
	}
	if user.Role != "admin" {
		writeAPIError(w, http.StatusForbidden, "forbidden", "Somente administradores podem editar câmeras.")
		return
	}
	if !s.checkSessionCSRF(r, session, true) {
		writeAPIError(w, http.StatusForbidden, "csrf_failed", "Token CSRF inválido.")
		return
	}
	camera, err := s.store.GetCameraByID(r.Context(), r.PathValue("id"))
	if err != nil {
		writeAPIError(w, http.StatusNotFound, "not_found", "Câmera não encontrada.")
		return
	}
	var input struct {
		Name              *string         `json:"name"`
		URL               *string         `json:"url"`
		Username          *string         `json:"username"`
		Password          *string         `json:"password"`
		RemoveCredentials *bool           `json:"remove_credentials"`
		Main              *apiStreamInput `json:"main"`
		Sub               *apiStreamInput `json:"sub"`
		Enabled           *bool           `json:"enabled"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	full := cameraInput{Name: camera.Name, Enabled: camera.Enabled}
	main, sub, _ := s.store.GetCameraStreams(r.Context(), camera.ID)
	for _, item := range []struct {
		stream *model.EncryptedStream
		target *streamInput
	}{{main, &full.Main}, {sub, &full.Sub}} {
		if item.stream == nil {
			continue
		}
		if origin, username, _, decErr := s.decryptStream(camera.ID, item.stream); decErr == nil {
			item.target.URL = security.SanitizeOrigin(origin)
			item.target.Username = username
		}
	}
	if input.Name != nil {
		full.Name = strings.TrimSpace(*input.Name)
	}
	if input.URL != nil {
		full.Main.URL = strings.TrimSpace(*input.URL)
	}
	if input.Username != nil {
		full.Main.Username = strings.TrimSpace(*input.Username)
	}
	if input.Password != nil {
		full.Main.Password = *input.Password
	}
	if input.RemoveCredentials != nil {
		full.Main.RemoveCredentials = *input.RemoveCredentials
	}
	if input.Main != nil {
		full.Main = streamFromAPI(input.Main, full.Main.URL, full.Main.Username, full.Main.Password, full.Main.RemoveCredentials)
	}
	if input.Sub != nil {
		full.Sub = streamFromAPI(input.Sub, full.Sub.URL, full.Sub.Username, full.Sub.Password, full.Sub.RemoveCredentials)
	}
	if input.Enabled != nil {
		full.Enabled = *input.Enabled
	}
	updated, _, err := s.updateCamera(r.Context(), camera.ID, full)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_camera", err.Error())
		return
	}
	s.reconciler.Trigger()
	writeJSON(w, http.StatusOK, map[string]any{"camera": s.toAPICamera(r.Context(), updated, true)})
}

func (s *Server) apiCameraDelete(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.apiSession(w, r)
	if !ok {
		return
	}
	if user.Role != "admin" {
		writeAPIError(w, http.StatusForbidden, "forbidden", "Somente administradores podem excluir câmeras.")
		return
	}
	if !s.checkSessionCSRF(r, session, true) {
		writeAPIError(w, http.StatusForbidden, "csrf_failed", "Token CSRF inválido.")
		return
	}
	camera, err := s.store.GetCameraByID(r.Context(), r.PathValue("id"))
	if err != nil {
		writeAPIError(w, http.StatusNotFound, "not_found", "Câmera não encontrada.")
		return
	}
	if err := s.store.DeleteCamera(r.Context(), camera.ID); err != nil {
		writeAPIError(w, http.StatusInternalServerError, "internal_error", "Não foi possível excluir a câmera.")
		return
	}
	_ = s.store.DeleteGatewayPath(r.Context(), camera.Path)
	s.reconciler.Trigger()
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) apiUsersList(w http.ResponseWriter, r *http.Request) {
	user, _, ok := s.apiSession(w, r)
	if !ok {
		return
	}
	if user.Role != "admin" {
		writeAPIError(w, http.StatusForbidden, "forbidden", "Acesso restrito.")
		return
	}
	users, err := s.store.ListUsers(r.Context())
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "internal_error", "Não foi possível listar usuários.")
		return
	}
	out := make([]apiUser, 0, len(users))
	for _, item := range users {
		out = append(out, toAPIUser(item.User))
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": out})
}

func (s *Server) apiUserCreate(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.apiSession(w, r)
	if !ok {
		return
	}
	if user.Role != "admin" {
		writeAPIError(w, http.StatusForbidden, "forbidden", "Acesso restrito.")
		return
	}
	if !s.checkSessionCSRF(r, session, true) {
		writeAPIError(w, http.StatusForbidden, "csrf_failed", "Token CSRF inválido.")
		return
	}
	var input struct {
		Username  string   `json:"username"`
		Password  string   `json:"password"`
		Role      string   `json:"role"`
		CameraIDs []string `json:"camera_ids"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	created, err := s.createUser(r.Context(), strings.TrimSpace(input.Username), input.Role, input.Password, input.CameraIDs)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_user", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"user": toAPIUser(created)})
}

func (s *Server) apiUserUpdate(w http.ResponseWriter, r *http.Request) {
	current, session, ok := s.apiSession(w, r)
	if !ok {
		return
	}
	if current.Role != "admin" {
		writeAPIError(w, http.StatusForbidden, "forbidden", "Acesso restrito.")
		return
	}
	if !s.checkSessionCSRF(r, session, true) {
		writeAPIError(w, http.StatusForbidden, "csrf_failed", "Token CSRF inválido.")
		return
	}
	targetID := r.PathValue("id")
	_, err := s.store.GetUserByID(r.Context(), targetID)
	if err != nil {
		writeAPIError(w, http.StatusNotFound, "not_found", "Usuário não encontrado.")
		return
	}
	var input struct {
		Role      *string   `json:"role"`
		Password  *string   `json:"password"`
		CameraIDs *[]string `json:"camera_ids"`
		Disabled  *bool     `json:"disabled"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	if input.Disabled != nil && *input.Disabled && targetID == current.ID {
		writeAPIError(w, http.StatusBadRequest, "invalid_user", "Não é possível desativar o próprio usuário.")
		return
	}
	password := ""
	if input.Password != nil {
		password = *input.Password
	}
	updated, err := s.updateUser(r.Context(), targetID, input.Role, password, input.CameraIDs, input.Disabled)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_user", err.Error())
		return
	}
	if targetID == current.ID && !s.sessionActive(r.Context(), session) {
		s.clearSession(r.Context(), w, r)
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": toAPIUser(updated)})
}

func (s *Server) apiUserDelete(w http.ResponseWriter, r *http.Request) {
	current, session, ok := s.apiSession(w, r)
	if !ok {
		return
	}
	if current.Role != "admin" {
		writeAPIError(w, http.StatusForbidden, "forbidden", "Acesso restrito.")
		return
	}
	if !s.checkSessionCSRF(r, session, true) {
		writeAPIError(w, http.StatusForbidden, "csrf_failed", "Token CSRF inválido.")
		return
	}
	targetID := r.PathValue("id")
	if targetID == current.ID {
		writeAPIError(w, http.StatusBadRequest, "invalid_user", "Não é possível excluir o próprio usuário.")
		return
	}
	if err := s.deleteUser(r.Context(), targetID); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_user", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) apiUserPermissions(w http.ResponseWriter, r *http.Request) {
	user, _, ok := s.apiSession(w, r)
	if !ok {
		return
	}
	if user.Role != "admin" {
		writeAPIError(w, http.StatusForbidden, "forbidden", "Acesso restrito.")
		return
	}
	targetID := r.PathValue("id")
	target, err := s.store.GetUserByID(r.Context(), targetID)
	if err != nil {
		writeAPIError(w, http.StatusNotFound, "not_found", "Usuário não encontrado.")
		return
	}
	cameraIDs, err := s.store.ListPermissions(r.Context(), targetID)
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "internal_error", "Não foi possível listar permissões.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": toAPIUser(target), "camera_ids": cameraIDs})
}

func (s *Server) apiUserPermissionsUpdate(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.apiSession(w, r)
	if !ok {
		return
	}
	if user.Role != "admin" {
		writeAPIError(w, http.StatusForbidden, "forbidden", "Acesso restrito.")
		return
	}
	if !s.checkSessionCSRF(r, session, true) {
		writeAPIError(w, http.StatusForbidden, "csrf_failed", "Token CSRF inválido.")
		return
	}
	targetID := r.PathValue("id")
	target, err := s.store.GetUserByID(r.Context(), targetID)
	if err != nil {
		writeAPIError(w, http.StatusNotFound, "not_found", "Usuário não encontrado.")
		return
	}
	if target.Role != "viewer" {
		writeAPIError(w, http.StatusBadRequest, "invalid_user", "Administradores têm acesso implícito a todas as câmeras.")
		return
	}
	var input struct {
		CameraIDs []string `json:"camera_ids"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	newPermissions := uniqueStrings(input.CameraIDs)
	if err := s.store.SetPermissions(r.Context(), targetID, newPermissions); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_permissions", "Permissões inválidas.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": toAPIUser(target), "camera_ids": newPermissions})
}

func (s *Server) apiGatewayStatus(w http.ResponseWriter, r *http.Request) {
	user, _, ok := s.apiSession(w, r)
	if !ok {
		return
	}
	if user.Role != "admin" {
		writeAPIError(w, http.StatusForbidden, "forbidden", "Acesso restrito.")
		return
	}
	view := s.gatewayView(r.Context())
	status := view.Status
	out := apiGateway{
		LastAttempt: status.LastAttempt, LastSuccess: status.LastSuccess,
		LastDuration: view.LastDuration, Desired: status.Desired, Active: status.Active,
		APIURL: view.APIURL, Ping: view.Ping,
		WatchdogState: view.Watchdog.State, WatchdogAvailable: view.Watchdog.Available,
		WatchdogTolerance: view.Watchdog.Tolerance, WatchdogCheckedAt: view.Watchdog.CheckedAt,
		WatchdogContained:     view.Watchdog.State == "Interrompido por segurança",
		WatchdogStopConfirmed: view.Watchdog.StopConfirmed, WatchdogManualResume: view.Watchdog.ManualResume,
		WatchdogMessage: view.Watchdog.Message,
	}
	if status.LastError != "" {
		out.LastError = "falha na reconciliação de caminhos"
	}
	if !view.Control.CheckedAt.IsZero() {
		out.ControlCheckedAt = &view.Control.CheckedAt
	}
	if !view.Control.UnavailableSince.IsZero() {
		out.ControlUnavailable = &view.Control.UnavailableSince
	}
	if view.PendingKnown {
		out.Pending = &view.Pending
		out.CriticalPending = &view.CriticalPending
		out.RoutinePending = &view.RoutinePending
		if !view.Oldest.IsZero() {
			out.Oldest = &view.Oldest
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"gateway": out})
}

func (s *Server) apiSession(w http.ResponseWriter, r *http.Request) (model.User, model.Session, bool) {
	user, session, ok := s.currentSession(r)
	if !ok {
		writeAPIError(w, http.StatusUnauthorized, "unauthorized", "Autenticação necessária.")
		return model.User{}, model.Session{}, false
	}
	return user, session, true
}

func (s *Server) checkAPICSRF(r *http.Request) bool {
	cookie, err := r.Cookie(csrfCookie)
	if err != nil || cookie.Value == "" {
		return false
	}
	return security.ConstantTimeEqual(cookie.Value, r.Header.Get("X-CSRF-Token"))
}

func (s *Server) toAPICamera(ctx context.Context, camera model.Camera, includeOrigin bool) apiCamera {
	out := apiCamera{
		ID: camera.ID, Name: camera.Name, Path: camera.Path, Enabled: camera.Enabled,
		Endpoint: s.cameraEndpoint(camera.Path), CreatedAt: camera.CreatedAt, UpdatedAt: camera.UpdatedAt,
	}
	main, sub, err := s.store.GetCameraStreams(ctx, camera.ID)
	if err != nil {
		return out
	}
	mainPath, subPath := model.StreamPaths(camera.Path, main != nil && main.Enabled, sub != nil && sub.Enabled)
	if mainPath != "" {
		out.HasMain = true
		out.Main = &apiStream{Path: mainPath, Endpoint: s.cameraEndpoint(mainPath)}
		out.Endpoint = out.Main.Endpoint
	}
	if subPath != "" {
		out.HasSub = true
		out.Sub = &apiStream{Path: subPath, Endpoint: s.cameraEndpoint(subPath)}
		if out.Endpoint == "" {
			out.Endpoint = out.Sub.Endpoint
		}
	}
	for _, stream := range []*model.EncryptedStream{main, sub} {
		if stream == nil {
			continue
		}
		if len(stream.Username) > 0 || len(stream.Password) > 0 {
			out.HasCredentials = true
		}
	}
	if includeOrigin {
		primary := main
		if primary == nil {
			primary = sub
		}
		if primary != nil {
			if origin, _, _, err := s.decryptStream(camera.ID, primary); err == nil {
				out.OriginURL = security.SanitizeOrigin(origin)
			}
		}
	}
	return out
}

func toAPIUser(user model.User) apiUser {
	return apiUser{ID: user.ID, Username: user.Username, Role: user.Role, Disabled: user.Disabled}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeAPIError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, value any) bool {
	if !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
		writeAPIError(w, http.StatusUnsupportedMediaType, "content_type", "Use application/json.")
		return false
	}
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_json", "JSON inválido.")
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeAPIError(w, http.StatusBadRequest, "invalid_json", "JSON deve conter um único objeto.")
		return false
	}
	return true
}

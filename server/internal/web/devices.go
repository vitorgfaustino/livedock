package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/livedock/livedock/server/internal/database"
	"github.com/livedock/livedock/server/internal/model"
	"github.com/livedock/livedock/server/internal/security"
)

const (
	// '#' cannot appear in an account username (see usernamePattern), so a
	// device playback credential can never be confused with an account login.
	deviceAPIVersion       = 1
	devicePlaybackPrefix   = "dev#"
	maxDevicesPerUser      = 12
	deviceAPIVersionHeader = "X-LiveDock-API-Version"
)

type apiDevice struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	AppVersion string     `json:"app_version,omitempty"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	LastSeenAt time.Time  `json:"last_seen_at"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
}

type apiDevicePlayback struct {
	Username  string    `json:"username"`
	RTSPBase  string    `json:"rtsp_base"`
	ExpiresAt time.Time `json:"expires_at"`
	Password  string    `json:"password,omitempty"`
}

type apiDeviceStream struct {
	Path     string `json:"path"`
	Endpoint string `json:"endpoint"`
}

type apiDeviceCamera struct {
	ID       string           `json:"id"`
	Name     string           `json:"name"`
	Enabled  bool             `json:"enabled"`
	Path     string           `json:"path"`
	Endpoint string           `json:"endpoint"`
	HasMain  bool             `json:"has_main"`
	HasSub   bool             `json:"has_sub"`
	Main     *apiDeviceStream `json:"main,omitempty"`
	Sub      *apiDeviceStream `json:"sub,omitempty"`
}

type apiAdminDevice struct {
	ID                   string     `json:"id"`
	UserID               string     `json:"user_id"`
	Username             string     `json:"username"`
	Name                 string     `json:"name"`
	AppVersion           string     `json:"app_version,omitempty"`
	InstalledVersionName string     `json:"installed_version_name,omitempty"`
	InstalledVersionCode int64      `json:"installed_version_code,omitempty"`
	AndroidVersion       string     `json:"android_version,omitempty"`
	AndroidSDK           int        `json:"android_sdk,omitempty"`
	UpdateStatus         string     `json:"update_status,omitempty"`
	UpdateReportedAt     *time.Time `json:"update_reported_at,omitempty"`
	UpdateCheckedAt      *time.Time `json:"update_checked_at,omitempty"`
	Status               string     `json:"status"`
	CreatedAt            time.Time  `json:"created_at"`
	LastSeenAt           time.Time  `json:"last_seen_at"`
	RevokedAt            *time.Time `json:"revoked_at,omitempty"`
}

type deviceUpdateView struct {
	model.DeviceSummary
	InstalledLabel    string
	AndroidLabel      string
	UpdateStatusLabel string
	UpdateBadge       string
	ReportedLabel     string
}

func (s *Server) deviceSecureTransport(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	// The Server runs on loopback behind the SSH tunnel or the reverse proxy.
	// The tunnel itself is encrypted; the proxy must assert HTTPS.
	if isLoopbackRequest(r) {
		return true
	}
	return s.isTrustedProxy(remoteIP(r)) && strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

func bearerToken(r *http.Request) string {
	value := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(value) < 8 || !strings.EqualFold(value[:7], "Bearer ") {
		return ""
	}
	token := strings.TrimSpace(value[7:])
	if len(token) == 0 || len(token) > 512 {
		return ""
	}
	return token
}

func deviceStatus(device model.Device) string {
	if device.RevokedAt != nil {
		return "revoked"
	}
	return "active"
}

func toAPIDevice(device model.Device) apiDevice {
	return apiDevice{
		ID: device.ID, Name: device.Name, AppVersion: device.AppVersion,
		Status: deviceStatus(device), CreatedAt: device.CreatedAt,
		LastSeenAt: device.LastSeenAt, RevokedAt: device.RevokedAt,
	}
}

func (s *Server) devicePlayback(device model.Device, password string) apiDevicePlayback {
	return apiDevicePlayback{
		Username: device.PlaybackUser, RTSPBase: strings.TrimRight(s.cfg.PublicRTSPBase, "/"),
		ExpiresAt: device.PlaybackExpiresAt, Password: password,
	}
}

func (s *Server) writeDeviceJSON(w http.ResponseWriter, status int, value map[string]any) {
	value["api_version"] = deviceAPIVersion
	w.Header().Set(deviceAPIVersionHeader, fmt.Sprintf("%d", deviceAPIVersion))
	writeJSON(w, status, value)
}

func (s *Server) writeDeviceError(w http.ResponseWriter, status int, code, message string) {
	s.writeDeviceJSON(w, status, map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}

func validateDeviceName(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		value = "LiveDock APP"
	}
	if len(value) > 120 {
		return "", errors.New("nome do dispositivo excede 120 caracteres")
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return "", errors.New("nome do dispositivo inválido")
		}
	}
	return value, nil
}

func sanitizeAppVersion(value string) string {
	value = strings.TrimSpace(value)
	if len(value) > 64 {
		value = value[:64]
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return ""
		}
	}
	return value
}

// registerDevice exchanges the account password for device-scoped credentials.
// The account password is never stored or forwarded.
func (s *Server) apiDeviceRegister(w http.ResponseWriter, r *http.Request) {
	if !s.deviceSecureTransport(r) {
		s.writeDeviceError(w, http.StatusForbidden, "https_required", "O modo gerenciado exige HTTPS.")
		return
	}
	var input struct {
		Username   string `json:"username"`
		Password   string `json:"password"`
		DeviceName string `json:"device_name"`
		AppVersion string `json:"app_version"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	username := strings.TrimSpace(input.Username)
	key := "device-register|" + s.clientIP(r) + "|" + strings.ToLower(username)
	if !s.loginLimit.Allow(key) {
		s.writeDeviceError(w, http.StatusTooManyRequests, "rate_limited", "Muitas tentativas.")
		return
	}
	deviceName, err := validateDeviceName(input.DeviceName)
	if err != nil {
		s.writeDeviceError(w, http.StatusBadRequest, "invalid_device", err.Error())
		return
	}
	user, err := s.store.GetUserByUsername(r.Context(), username)
	if err != nil {
		_ = security.VerifyPassword(s.dummyHash, input.Password)
		s.loginLimit.Fail(key)
		s.writeDeviceError(w, http.StatusUnauthorized, "invalid_credentials", "Usuário ou senha inválidos.")
		return
	}
	if !security.VerifyPassword(user.PasswordHash, input.Password) || user.Disabled {
		s.loginLimit.Fail(key)
		s.writeDeviceError(w, http.StatusUnauthorized, "invalid_credentials", "Usuário ou senha inválidos.")
		return
	}
	count, err := s.store.CountActiveDevicesByUser(r.Context(), user.ID)
	if err != nil {
		s.writeDeviceError(w, http.StatusInternalServerError, "internal_error", "Não foi possível registrar o dispositivo.")
		return
	}
	if count >= maxDevicesPerUser {
		s.writeDeviceError(w, http.StatusConflict, "device_limit", "Limite de dispositivos ativos atingido.")
		return
	}

	now := s.now()
	deviceID, err := security.RandomToken(9)
	if err != nil {
		s.writeDeviceError(w, http.StatusInternalServerError, "internal_error", "Não foi possível registrar o dispositivo.")
		return
	}
	accessToken, err := security.RandomToken(32)
	if err != nil {
		s.writeDeviceError(w, http.StatusInternalServerError, "internal_error", "Não foi possível registrar o dispositivo.")
		return
	}
	refreshToken, err := security.RandomToken(32)
	if err != nil {
		s.writeDeviceError(w, http.StatusInternalServerError, "internal_error", "Não foi possível registrar o dispositivo.")
		return
	}
	playbackPassword, err := security.RandomToken(24)
	if err != nil {
		s.writeDeviceError(w, http.StatusInternalServerError, "internal_error", "Não foi possível registrar o dispositivo.")
		return
	}
	device := model.Device{
		ID: deviceID, UserID: user.ID, Name: deviceName,
		AppVersion:           sanitizeAppVersion(input.AppVersion),
		APITokenHash:         security.HashToken(accessToken),
		APIExpiresAt:         now.Add(s.cfg.DeviceAccessTTL),
		RefreshTokenHash:     security.HashToken(refreshToken),
		RefreshExpiresAt:     now.Add(s.cfg.DeviceRefreshTTL),
		PlaybackUser:         devicePlaybackPrefix + deviceID,
		PlaybackPasswordHash: security.HashToken(playbackPassword),
		PlaybackExpiresAt:    now.Add(s.cfg.DevicePlaybackTTL),
		CreatedAt:            now,
		LastSeenAt:           now,
	}
	if err := s.store.CreateDevice(r.Context(), device); err != nil {
		if errors.Is(err, database.ErrConflict) {
			s.writeDeviceError(w, http.StatusConflict, "device_conflict", "Tente novamente.")
			return
		}
		s.writeDeviceError(w, http.StatusInternalServerError, "internal_error", "Não foi possível registrar o dispositivo.")
		return
	}
	s.loginLimit.Success(key)
	s.logger.Info("managed device registered", "device", device.ID, "user", user.Username)
	s.writeDeviceJSON(w, http.StatusCreated, map[string]any{
		"device": toAPIDevice(device),
		"user":   toAPIUser(user),
		"api": map[string]any{
			"access_token":       accessToken,
			"access_expires_at":  device.APIExpiresAt,
			"refresh_token":      refreshToken,
			"refresh_expires_at": device.RefreshExpiresAt,
		},
		"playback": s.devicePlayback(device, playbackPassword),
	})
}

func (s *Server) apiDeviceRefresh(w http.ResponseWriter, r *http.Request) {
	if !s.deviceSecureTransport(r) {
		s.writeDeviceError(w, http.StatusForbidden, "https_required", "O modo gerenciado exige HTTPS.")
		return
	}
	key := "device-refresh|" + s.clientIP(r)
	if !s.authLimit.Allow(key) {
		s.writeDeviceError(w, http.StatusTooManyRequests, "rate_limited", "Muitas tentativas.")
		return
	}
	var input struct {
		RefreshToken string `json:"refresh_token"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	if input.RefreshToken == "" || len(input.RefreshToken) > 512 {
		s.authLimit.Fail(key)
		s.writeDeviceError(w, http.StatusUnauthorized, "invalid_refresh", "Credencial de renovação inválida.")
		return
	}
	device, err := s.store.GetDeviceByRefreshTokenHash(r.Context(), security.HashToken(input.RefreshToken))
	if err != nil {
		s.authLimit.Fail(key)
		s.writeDeviceError(w, http.StatusUnauthorized, "invalid_refresh", "Credencial de renovação inválida.")
		return
	}
	if device.RevokedAt != nil {
		s.authLimit.Fail(key)
		s.writeDeviceError(w, http.StatusUnauthorized, "device_revoked", "Dispositivo revogado.")
		return
	}
	user, err := s.store.GetUserByID(r.Context(), device.UserID)
	if err != nil || user.Disabled {
		s.authLimit.Fail(key)
		s.writeDeviceError(w, http.StatusUnauthorized, "user_disabled", "Usuário indisponível.")
		return
	}
	now := s.now()
	if !device.RefreshExpiresAt.After(now) {
		s.authLimit.Fail(key)
		s.writeDeviceError(w, http.StatusUnauthorized, "refresh_expired", "Renovação expirada. Conecte novamente.")
		return
	}
	accessToken, err := security.RandomToken(32)
	if err != nil {
		s.writeDeviceError(w, http.StatusInternalServerError, "internal_error", "Não foi possível renovar a sessão.")
		return
	}
	refreshToken, err := security.RandomToken(32)
	if err != nil {
		s.writeDeviceError(w, http.StatusInternalServerError, "internal_error", "Não foi possível renovar a sessão.")
		return
	}
	device.APIExpiresAt = now.Add(s.cfg.DeviceAccessTTL)
	device.RefreshExpiresAt = now.Add(s.cfg.DeviceRefreshTTL)
	if err := s.store.UpdateDeviceTokens(r.Context(), device.ID,
		security.HashToken(accessToken), device.APIExpiresAt,
		security.HashToken(refreshToken), device.RefreshExpiresAt); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			s.writeDeviceError(w, http.StatusUnauthorized, "device_revoked", "Dispositivo revogado.")
			return
		}
		s.writeDeviceError(w, http.StatusInternalServerError, "internal_error", "Não foi possível renovar a sessão.")
		return
	}
	device.LastSeenAt = now
	s.authLimit.Success(key)
	s.writeDeviceJSON(w, http.StatusOK, map[string]any{
		"device": toAPIDevice(device),
		"user":   toAPIUser(user),
		"api": map[string]any{
			"access_token":       accessToken,
			"access_expires_at":  device.APIExpiresAt,
			"refresh_token":      refreshToken,
			"refresh_expires_at": device.RefreshExpiresAt,
		},
		"playback": s.devicePlayback(device, ""),
	})
}

func (s *Server) authenticateDevice(w http.ResponseWriter, r *http.Request) (model.Device, model.User, bool) {
	return s.authenticateDeviceRequest(w, r, true)
}

func (s *Server) authenticateDeviceRequest(w http.ResponseWriter, r *http.Request, touch bool) (model.Device, model.User, bool) {
	if !s.deviceSecureTransport(r) {
		s.writeDeviceError(w, http.StatusForbidden, "https_required", "O modo gerenciado exige HTTPS.")
		return model.Device{}, model.User{}, false
	}
	token := bearerToken(r)
	if token == "" {
		s.writeDeviceError(w, http.StatusUnauthorized, "unauthorized", "Autenticação necessária.")
		return model.Device{}, model.User{}, false
	}
	device, err := s.store.GetDeviceByAPITokenHash(r.Context(), security.HashToken(token))
	if err != nil {
		s.writeDeviceError(w, http.StatusUnauthorized, "invalid_token", "Credencial do dispositivo inválida.")
		return model.Device{}, model.User{}, false
	}
	if device.RevokedAt != nil {
		s.writeDeviceError(w, http.StatusUnauthorized, "device_revoked", "Dispositivo revogado.")
		return model.Device{}, model.User{}, false
	}
	user, err := s.store.GetUserByID(r.Context(), device.UserID)
	if err != nil || user.Disabled {
		s.writeDeviceError(w, http.StatusUnauthorized, "user_disabled", "Usuário indisponível.")
		return model.Device{}, model.User{}, false
	}
	now := s.now()
	if !device.APIExpiresAt.After(now) {
		s.writeDeviceError(w, http.StatusUnauthorized, "token_expired", "Renove a credencial do dispositivo.")
		return model.Device{}, model.User{}, false
	}
	if touch {
		_ = s.store.TouchDevice(r.Context(), device.ID)
		device.LastSeenAt = now
	}
	return device, user, true
}

func (s *Server) apiDeviceMe(w http.ResponseWriter, r *http.Request) {
	device, user, ok := s.authenticateDevice(w, r)
	if !ok {
		return
	}
	s.writeDeviceJSON(w, http.StatusOK, map[string]any{
		"device":   toAPIDevice(device),
		"user":     toAPIUser(user),
		"playback": s.devicePlayback(device, ""),
		"server":   map[string]any{"version": s.cfg.Version, "time": s.now().UTC()},
	})
}

func catalogVersion(cameras []model.Camera, streams map[string][2]string) string {
	var builder strings.Builder
	for _, camera := range cameras {
		paths := streams[camera.ID]
		fmt.Fprintf(&builder, "%s\x00%s\x00%s\x00%s\x00%t\n",
			camera.ID, camera.Name, camera.Path, paths[0]+"\x00"+paths[1], camera.Enabled)
	}
	return security.HashToken(builder.String())[:16]
}

func (s *Server) apiDeviceCatalog(w http.ResponseWriter, r *http.Request) {
	device, user, ok := s.authenticateDevice(w, r)
	if !ok {
		return
	}
	protocols, err := s.store.MediaProtocols(r.Context())
	if err != nil {
		s.writeDeviceError(w, http.StatusServiceUnavailable, "protocols_unavailable", "Política de reprodução indisponível.")
		return
	}
	var cameras []model.Camera
	if user.Role == "admin" {
		cameras, err = s.store.ListCameras(r.Context())
	} else {
		cameras, err = s.store.ListPermittedCameras(r.Context(), user.ID)
	}
	if err != nil {
		s.writeDeviceError(w, http.StatusInternalServerError, "internal_error", "Não foi possível consultar o catálogo.")
		return
	}
	expires := s.now().Add(s.cfg.DevicePlaybackTTL)
	if err := s.store.ExtendDevicePlayback(r.Context(), device.ID, expires); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			s.writeDeviceError(w, http.StatusUnauthorized, "device_revoked", "Dispositivo revogado.")
			return
		}
		s.writeDeviceError(w, http.StatusInternalServerError, "internal_error", "Não foi possível consultar o catálogo.")
		return
	}
	device.PlaybackExpiresAt = expires
	out := make([]apiDeviceCamera, 0, len(cameras))
	streamPaths := make(map[string][2]string, len(cameras))
	for _, camera := range cameras {
		item := apiDeviceCamera{
			ID: camera.ID, Name: camera.Name, Enabled: camera.Enabled,
			Path: camera.Path, Endpoint: s.cameraEndpoint(camera.Path),
		}
		main, sub, streamErr := s.store.GetCameraStreams(r.Context(), camera.ID)
		if streamErr != nil {
			s.writeDeviceError(w, http.StatusInternalServerError, "internal_error", "Não foi possível consultar o catálogo.")
			return
		}
		mainPath, subPath := model.StreamPaths(camera.Path, main != nil && main.Enabled, sub != nil && sub.Enabled)
		streamPaths[camera.ID] = [2]string{mainPath, subPath}
		if mainPath != "" {
			item.HasMain = true
			item.Main = &apiDeviceStream{Path: mainPath, Endpoint: s.cameraEndpoint(mainPath)}
			item.Path = mainPath
			item.Endpoint = item.Main.Endpoint
		}
		if subPath != "" {
			item.HasSub = true
			item.Sub = &apiDeviceStream{Path: subPath, Endpoint: s.cameraEndpoint(subPath)}
			if item.Path == "" {
				item.Path = subPath
				item.Endpoint = item.Sub.Endpoint
			}
		}
		out = append(out, item)
	}
	s.writeDeviceJSON(w, http.StatusOK, map[string]any{
		"device":    toAPIDevice(device),
		"user":      toAPIUser(user),
		"playback":  s.devicePlayback(device, ""),
		"server":    map[string]any{"version": s.cfg.Version, "time": s.now().UTC()},
		"protocols": protocols,
		"catalog": map[string]any{
			"version":      catalogVersion(cameras, streamPaths),
			"generated_at": s.now().UTC(),
			"cameras":      out,
		},
	})
}

func (s *Server) apiDevicePlaybackCredential(w http.ResponseWriter, r *http.Request) {
	device, _, ok := s.authenticateDevice(w, r)
	if !ok {
		return
	}
	password, err := security.RandomToken(24)
	if err != nil {
		s.writeDeviceError(w, http.StatusInternalServerError, "internal_error", "Não foi possível renovar a credencial de reprodução.")
		return
	}
	expires := s.now().Add(s.cfg.DevicePlaybackTTL)
	if err := s.store.UpdateDevicePlaybackCredential(r.Context(), device.ID,
		security.HashToken(password), expires); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			s.writeDeviceError(w, http.StatusUnauthorized, "device_revoked", "Dispositivo revogado.")
			return
		}
		s.writeDeviceError(w, http.StatusInternalServerError, "internal_error", "Não foi possível renovar a credencial de reprodução.")
		return
	}
	device.PlaybackExpiresAt = expires
	s.writeDeviceJSON(w, http.StatusOK, map[string]any{
		"device":   toAPIDevice(device),
		"playback": s.devicePlayback(device, password),
	})
}

func (s *Server) apiDeviceDisconnect(w http.ResponseWriter, r *http.Request) {
	device, _, ok := s.authenticateDevice(w, r)
	if !ok {
		return
	}
	if err := s.store.RevokeDevice(r.Context(), device.ID); err != nil && !errors.Is(err, database.ErrNotFound) {
		s.writeDeviceError(w, http.StatusInternalServerError, "internal_error", "Não foi possível desconectar o dispositivo.")
		return
	}
	s.logger.Info("managed device disconnected", "device", device.ID)
	w.Header().Set(deviceAPIVersionHeader, fmt.Sprintf("%d", deviceAPIVersion))
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) apiAdminDevices(w http.ResponseWriter, r *http.Request) {
	user, _, ok := s.apiSession(w, r)
	if !ok {
		return
	}
	if user.Role != "admin" {
		writeAPIError(w, http.StatusForbidden, "forbidden", "Acesso restrito.")
		return
	}
	devices, err := s.store.ListDevices(r.Context())
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "internal_error", "Não foi possível listar os dispositivos.")
		return
	}
	out := make([]apiAdminDevice, 0, len(devices))
	for _, item := range devices {
		out = append(out, apiAdminDevice{
			ID: item.ID, UserID: item.UserID, Username: item.Username, Name: item.Name,
			AppVersion: item.AppVersion, InstalledVersionName: item.InstalledVersionName,
			InstalledVersionCode: item.InstalledVersionCode, AndroidVersion: item.AndroidVersion,
			AndroidSDK: item.AndroidSDK, UpdateStatus: item.UpdateStatus,
			UpdateReportedAt: item.UpdateReportedAt, UpdateCheckedAt: item.UpdateCheckedAt,
			Status: deviceStatus(item.Device), CreatedAt: item.CreatedAt,
			LastSeenAt: item.LastSeenAt, RevokedAt: item.RevokedAt,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"devices": out})
}

func (s *Server) apiAdminDeviceRevoke(w http.ResponseWriter, r *http.Request) {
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
	device, err := s.store.GetDeviceByID(r.Context(), r.PathValue("id"))
	if err != nil {
		writeAPIError(w, http.StatusNotFound, "not_found", "Dispositivo não encontrado.")
		return
	}
	if err := s.store.RevokeDevice(r.Context(), device.ID); err != nil && !errors.Is(err, database.ErrNotFound) {
		writeAPIError(w, http.StatusInternalServerError, "internal_error", "Não foi possível revogar o dispositivo.")
		return
	}
	s.logger.Info("managed device revoked", "device", device.ID)
	w.WriteHeader(http.StatusNoContent)
}

// authorizeDeviceRead validates the separate RTSP credential at connection
// time. It never accepts API tokens or account passwords.
func (s *Server) authorizeDeviceRead(w http.ResponseWriter, r *http.Request, req mediaMTXAuthRequest) {
	userName := strings.TrimSpace(req.User)
	if !strings.HasPrefix(userName, devicePlaybackPrefix) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	ip := req.IP
	if ip == "" {
		ip = remoteIP(r)
	}
	key := "device-auth|" + ip + "|" + strings.ToLower(userName)
	ipKey := "auth-ip|" + ip
	if !s.authLimit.Allow(key) || !s.authIPLimit.Allow(ipKey) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	device, err := s.store.GetDeviceByPlaybackUser(r.Context(), userName)
	if err != nil {
		s.authLimit.Fail(key)
		s.authIPLimit.Fail(ipKey)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	valid := security.ConstantTimeEqual(device.PlaybackPasswordHash, security.HashToken(req.Password))
	expiry := device.PlaybackExpiresAt
	if req.Protocol == "hls" {
		valid = isLoopbackIP(ip) && security.ConstantTimeEqual(deviceHLSPassword(device, req.Path), req.Password)
		expiry = device.APIExpiresAt
	} else if req.Protocol != "" && req.Protocol != "rtsp" {
		valid = false
	}
	if device.RevokedAt != nil || !valid || !expiry.After(s.now()) {
		s.authLimit.Fail(key)
		s.authIPLimit.Fail(ipKey)
		s.logger.Warn("device playback auth denied", "device", device.ID, "path", req.Path, "protocol", req.Protocol, "ip", ip)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	user, err := s.store.GetUserByID(r.Context(), device.UserID)
	if err != nil || user.Disabled {
		s.authLimit.Fail(key)
		s.authIPLimit.Fail(ipKey)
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
			s.logger.Warn("device playback auth denied", "device", device.ID, "path", req.Path, "protocol", req.Protocol, "ip", ip)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
	}
	if allowed, err := s.store.AdmitProtocolRead(r.Context(), mediaCallbackID(req.ID), user, &device, camera, req.Path, mediaProtocolGroup(req.Protocol)); err != nil || !allowed {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	s.authLimit.Success(key)
	s.authIPLimit.Success(ipKey)
	_ = s.store.TouchDevice(r.Context(), device.ID)
	// Do not use the short web playback TTL here: it would interrupt normal
	// managed playback periodically. Revocation is enforced with kick.
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"expireAt": expiry.UTC()})
}

func toDeviceUpdateView(item model.DeviceSummary, recommended *model.AndroidUpdate) deviceUpdateView {
	view := deviceUpdateView{DeviceSummary: item}
	view.InstalledLabel = strings.TrimSpace(item.InstalledVersionName)
	if view.InstalledLabel == "" {
		view.InstalledLabel = "Versão não informada"
	}
	if item.AndroidVersion != "" || item.AndroidSDK > 0 {
		view.AndroidLabel = item.AndroidVersion
		if item.AndroidSDK > 0 {
			view.AndroidLabel = fmt.Sprintf("%s (API %d)", strings.TrimSpace(item.AndroidVersion), item.AndroidSDK)
		}
	} else {
		view.AndroidLabel = "não informado"
	}
	switch model.ClassifyDeviceUpdate(item.Device, recommended) {
	case model.DeviceClassRevoked:
		view.UpdateStatusLabel, view.UpdateBadge = "revogado", "neutral"
	case model.DeviceClassUnreported:
		view.UpdateStatusLabel, view.UpdateBadge = "Versão não informada", "neutral"
	case model.DeviceClassNoRelease:
		view.UpdateStatusLabel, view.UpdateBadge = "Sem referência", "neutral"
	case model.DeviceClassDevelopment:
		view.UpdateStatusLabel, view.UpdateBadge = "Versão de desenvolvimento", "info"
	case model.DeviceClassUpToDate:
		view.UpdateStatusLabel, view.UpdateBadge = "Atualizado", "ok"
	case model.DeviceClassSuperseded:
		view.UpdateStatusLabel, view.UpdateBadge = "Versão mais recente", "info"
	case model.DeviceClassIncompatible:
		view.UpdateStatusLabel, view.UpdateBadge = "Incompatível", "off"
	default:
		view.UpdateStatusLabel, view.UpdateBadge = "Atualização disponível", "warn"
	}
	if item.UpdateReportedAt != nil {
		view.ReportedLabel = item.UpdateReportedAt.Format("02/01/2006 15:04")
	}
	return view
}

func (s *Server) handleDevices(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	devices, err := s.store.ListDevices(r.Context())
	if err != nil {
		s.renderError(w, r, http.StatusInternalServerError, "Erro", "Não foi possível listar os dispositivos.", "/")
		return
	}
	var published *model.AndroidUpdate
	if recommended, recErr := s.store.RecommendedAndroidUpdate(r.Context(), updateChannel); recErr == nil {
		published = &recommended
	}
	views := make([]deviceUpdateView, 0, len(devices))
	for _, item := range devices {
		views = append(views, toDeviceUpdateView(item, published))
	}
	data := pageData{
		Title: "Dispositivos", User: user, CSRF: session.CSRFToken, BodyClass: "devices-page", Flash: flashMessage(r),
		Data: map[string]any{"Devices": views},
	}
	s.render(w, "devices", data)
}

func (s *Server) handleDeviceRevoke(w http.ResponseWriter, r *http.Request) {
	_, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil || !s.checkSessionCSRF(r, session, false) {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}
	device, err := s.store.GetDeviceByID(r.Context(), r.PathValue("id"))
	if err != nil {
		s.renderError(w, r, http.StatusNotFound, "Dispositivo não encontrado", "O identificador não existe.", "/devices")
		return
	}
	if device.RevokedAt == nil {
		if err := s.store.RevokeDevice(r.Context(), device.ID); err != nil && !errors.Is(err, database.ErrNotFound) {
			s.renderError(w, r, http.StatusInternalServerError, "Erro", "Não foi possível revogar o dispositivo.", "/devices")
			return
		}
		s.logger.Info("managed device revoked", "device", device.ID)
	}
	http.Redirect(w, r, "/devices?device_revoked=1", http.StatusSeeOther)
}

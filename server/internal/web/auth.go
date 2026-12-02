package web

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"

	"github.com/livedock/livedock/server/internal/model"
	"github.com/livedock/livedock/server/internal/security"
)

func (s *Server) handleSetupGet(w http.ResponseWriter, r *http.Request) {
	required, err := s.setupRequired(r.Context())
	if err != nil {
		s.renderError(w, r, http.StatusInternalServerError, "Erro", "Não foi possível consultar a configuração.", "/")
		return
	}
	if !required {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	data, _, _, _ := s.page(r, "Configuração inicial", map[string]any{})
	data.CSRF = s.ensureAnonCSRF(w, r)
	data.BodyClass = "auth-page"
	s.render(w, "setup", data)
}

func (s *Server) handleSetupPost(w http.ResponseWriter, r *http.Request) {
	required, err := s.setupRequired(r.Context())
	if err != nil || !required {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	key := "setup|" + s.clientIP(r)
	if !s.setupLimit.Allow(key) {
		s.renderSetupError(w, r, "Muitas tentativas. Aguarde alguns minutos.")
		return
	}
	if err := r.ParseForm(); err != nil {
		s.renderSetupError(w, r, "Formulário inválido.")
		return
	}
	if !s.checkAnonCSRF(r) {
		s.renderSetupError(w, r, "Sessão de formulário inválida. Recarregue a página.")
		return
	}
	token := strings.TrimSpace(r.FormValue("token"))
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")
	if password != r.FormValue("password_confirm") {
		s.renderSetupError(w, r, "As senhas não coincidem.")
		return
	}
	user, err := s.createInitialAdmin(r.Context(), token, username, password)
	if err != nil {
		s.setupLimit.Fail(key)
		s.renderSetupError(w, r, err.Error())
		return
	}
	s.setupLimit.Success(key)
	if _, _, err := s.createSession(r.Context(), w, r, user); err != nil {
		s.logger.Error("create setup session", "error", err)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/cameras", http.StatusSeeOther)
}

func (s *Server) renderSetupError(w http.ResponseWriter, r *http.Request, message string) {
	data, _, _, _ := s.page(r, "Configuração inicial", map[string]any{})
	data.CSRF = s.ensureAnonCSRF(w, r)
	data.BodyClass = "auth-page"
	data.Error = message
	s.renderWithStatus(w, "setup", data, http.StatusBadRequest)
}

func (s *Server) createInitialAdmin(ctx context.Context, token, username, password string) (model.User, error) {
	s.setupMu.Lock()
	defer s.setupMu.Unlock()
	count, err := s.store.CountUsers(ctx)
	if err != nil {
		return model.User{}, errors.New("não foi possível consultar os usuários")
	}
	if count != 0 {
		return model.User{}, errors.New("o administrador já foi configurado")
	}
	if err := validateUsername(username); err != nil {
		return model.User{}, err
	}
	if err := security.ValidatePassword(password); err != nil {
		return model.User{}, err
	}
	expected, err := s.store.GetSetting(ctx, "setup_token_hash")
	if err != nil {
		return model.User{}, errors.New("token de configuração não disponível; reinicie o serviço")
	}
	if !security.ConstantTimeEqual(expected, security.HashToken(token)) {
		return model.User{}, errors.New("token de configuração inválido")
	}
	hash, err := security.HashPassword(password)
	if err != nil {
		return model.User{}, errors.New("não foi possível processar a senha")
	}
	id, err := security.RandomID()
	if err != nil {
		return model.User{}, errors.New("não foi possível gerar o identificador")
	}
	user := model.User{ID: id, Username: username, PasswordHash: hash, Role: "admin"}
	if err := s.store.CreateUser(ctx, user); err != nil {
		return model.User{}, errors.New("não foi possível criar o administrador")
	}
	_ = s.store.DeleteSetting(ctx, "setup_token_hash")
	_ = os.Remove(s.setupTokenPath())
	return user, nil
}

func (s *Server) handleLoginGet(w http.ResponseWriter, r *http.Request) {
	if user, _, ok := s.currentSession(r); ok {
		s.redirectHome(w, r, user)
		return
	}
	required, err := s.setupRequired(r.Context())
	if err != nil {
		s.renderError(w, r, http.StatusInternalServerError, "Erro", "Não foi possível consultar a configuração.", "/")
		return
	}
	data, _, _, _ := s.page(r, "Entrar", map[string]any{"SetupRequired": required})
	data.CSRF = s.ensureAnonCSRF(w, r)
	data.BodyClass = "auth-page"
	s.render(w, "login", data)
}

func (s *Server) handleLoginPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.renderLoginError(w, r, "Formulário inválido.")
		return
	}
	if !s.checkAnonCSRF(r) {
		s.renderLoginError(w, r, "Sessão de formulário inválida. Recarregue a página.")
		return
	}
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")
	key := "login|" + s.clientIP(r) + "|" + strings.ToLower(username)
	if !s.loginLimit.Allow(key) {
		s.renderLoginError(w, r, "Muitas tentativas. Aguarde alguns minutos.")
		return
	}
	user, err := s.store.GetUserByUsername(r.Context(), username)
	if err != nil {
		_ = security.VerifyPassword(s.dummyHash, password)
		s.loginLimit.Fail(key)
		s.renderLoginError(w, r, "Usuário ou senha inválidos.")
		return
	}
	if !security.VerifyPassword(user.PasswordHash, password) || user.Disabled {
		s.loginLimit.Fail(key)
		s.renderLoginError(w, r, "Usuário ou senha inválidos.")
		return
	}
	s.loginLimit.Success(key)
	_ = s.store.DeleteExpiredSessions(r.Context(), s.now())
	if _, _, err := s.createSession(r.Context(), w, r, user); err != nil {
		s.logger.Error("create login session", "error", err)
		s.renderLoginError(w, r, "Não foi possível iniciar a sessão.")
		return
	}
	s.redirectHome(w, r, user)
}

func (s *Server) renderLoginError(w http.ResponseWriter, r *http.Request, message string) {
	required, _ := s.setupRequired(r.Context())
	data, _, _, _ := s.page(r, "Entrar", map[string]any{"SetupRequired": required})
	data.CSRF = s.ensureAnonCSRF(w, r)
	data.BodyClass = "auth-page"
	data.Error = message
	s.renderWithStatus(w, "login", data, http.StatusUnauthorized)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	_, session, ok := s.currentSession(r)
	if !ok {
		s.clearSession(r.Context(), w, r)
		w.Header().Set("Clear-Site-Data", `"cache"`)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if err := r.ParseForm(); err != nil || !s.checkSessionCSRF(r, session, false) {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}
	if err := s.clearSession(r.Context(), w, r); err != nil {
		s.renderError(w, r, http.StatusServiceUnavailable, "Não foi possível sair", "Tente encerrar a sessão novamente.", "/")
		return
	}
	w.Header().Set("Clear-Site-Data", `"cache"`)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (s *Server) redirectHome(w http.ResponseWriter, r *http.Request, user model.User) {
	if user.Role == "admin" {
		http.Redirect(w, r, "/cameras", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/monitor", http.StatusSeeOther)
}

func (s *Server) handleMyCameras(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.currentSession(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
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
		s.renderError(w, r, http.StatusInternalServerError, "Erro", "Não foi possível listar as câmeras.", "/")
		return
	}
	rows := make([]cameraRow, 0, len(cameras))
	for _, camera := range cameras {
		rows = append(rows, cameraRow{
			ID: camera.ID, Name: camera.Name, Path: camera.Path, Enabled: camera.Enabled,
			Endpoint: s.cameraEndpoint(camera.Path),
		})
	}
	data := pageData{Title: "Minhas câmeras", User: user, CSRF: session.CSRFToken, BodyClass: "my-cameras-page", Data: map[string]any{"Cameras": rows}}
	s.render(w, "my_cameras", data)
}

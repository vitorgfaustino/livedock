package web

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/livedock/livedock/server/internal/database"
	"github.com/livedock/livedock/server/internal/model"
	"github.com/livedock/livedock/server/internal/security"
)

var usernamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]{3,64}$`)

type userFormData struct {
	IsNew       bool
	Action      string
	ID          string
	Username    string
	Role        string
	Cameras     []cameraRow
	Permissions map[string]bool
}

func validateUsername(username string) error {
	if !usernamePattern.MatchString(username) {
		return errors.New("usuário deve ter 3 a 64 caracteres: letras, números, ponto, hífen ou sublinhado")
	}
	return nil
}

func validateRole(role string) error {
	if role != "admin" && role != "viewer" {
		return errors.New("papel inválido")
	}
	return nil
}

func (s *Server) handleUsers(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	users, err := s.store.ListUsers(r.Context())
	if err != nil {
		s.renderError(w, r, http.StatusInternalServerError, "Erro", "Não foi possível listar os usuários.", "/")
		return
	}
	data := pageData{
		Title: "Usuários", User: user, CSRF: session.CSRFToken, Flash: flashMessage(r),
		BodyClass: "users-page", Data: map[string]any{"Users": users},
	}
	s.render(w, "users", data)
}

func (s *Server) handleUserNew(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	cameras, _ := s.store.ListCameras(r.Context())
	data := pageData{
		Title: "Novo usuário", User: user, CSRF: session.CSRFToken, BodyClass: "users-page",
		Data: userFormData{IsNew: true, Action: "/users", Role: "viewer",
			Cameras: cameraChoices(cameras), Permissions: map[string]bool{}},
	}
	s.render(w, "user_form", data)
}

func (s *Server) handleUserCreate(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil || !s.checkSessionCSRF(r, session, false) {
		s.renderError(w, r, http.StatusForbidden, "Sessão inválida", "Recarregue a página e tente novamente.", "/users/new")
		return
	}
	username := strings.TrimSpace(r.FormValue("username"))
	role := r.FormValue("role")
	password := r.FormValue("password")
	cameraIDs := r.Form["camera_ids"]
	created, err := s.createUser(r.Context(), username, role, password, cameraIDs)
	if err != nil {
		cameras, _ := s.store.ListCameras(r.Context())
		data := pageData{
			Title: "Novo usuário", User: user, CSRF: session.CSRFToken, BodyClass: "users-page", Error: err.Error(),
			Data: userFormData{IsNew: true, Action: "/users", Username: username, Role: role,
				Cameras: cameraChoices(cameras), Permissions: permissionSet(cameraIDs)},
		}
		s.renderWithStatus(w, "user_form", data, http.StatusBadRequest)
		return
	}
	_ = created
	http.Redirect(w, r, "/users?user_created=1", http.StatusSeeOther)
}

func (s *Server) handleUserEdit(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	target, err := s.store.GetUserByID(r.Context(), r.PathValue("id"))
	if err != nil {
		s.renderError(w, r, http.StatusNotFound, "Usuário não encontrado", "O identificador não existe.", "/users")
		return
	}
	cameras, _ := s.store.ListCameras(r.Context())
	permissions, _ := s.store.ListPermissions(r.Context(), target.ID)
	data := pageData{
		Title: "Editar usuário", User: user, CSRF: session.CSRFToken, BodyClass: "users-page",
		Data: userFormData{Action: "/users/" + target.ID, ID: target.ID, Username: target.Username,
			Role: target.Role, Cameras: cameraChoices(cameras), Permissions: permissionSet(permissions)},
	}
	s.render(w, "user_form", data)
}

func (s *Server) handleUserUpdate(w http.ResponseWriter, r *http.Request) {
	current, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil || !s.checkSessionCSRF(r, session, false) {
		s.renderError(w, r, http.StatusForbidden, "Sessão inválida", "Recarregue a página e tente novamente.", "/users")
		return
	}
	targetID := r.PathValue("id")
	role := r.FormValue("role")
	password := r.FormValue("password")
	cameraIDs := r.Form["camera_ids"]
	target, err := s.updateUser(r.Context(), targetID, &role, password, &cameraIDs, nil)
	if err != nil {
		targetUser, _ := s.store.GetUserByID(r.Context(), targetID)
		cameras, _ := s.store.ListCameras(r.Context())
		permissions, _ := s.store.ListPermissions(r.Context(), targetID)
		data := pageData{
			Title: "Editar usuário", User: current, CSRF: session.CSRFToken, BodyClass: "users-page", Error: err.Error(),
			Data: userFormData{Action: "/users/" + targetID, ID: targetID, Username: targetUser.Username,
				Role: role, Cameras: cameraChoices(cameras), Permissions: permissionSet(permissions)},
		}
		s.renderWithStatus(w, "user_form", data, http.StatusBadRequest)
		return
	}
	if target.ID == current.ID && !s.sessionActive(r.Context(), session) {
		s.clearSession(r.Context(), w, r)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, "/users?user_updated=1", http.StatusSeeOther)
}

func (s *Server) handleUserDeleteConfirm(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	target, err := s.store.GetUserByID(r.Context(), r.PathValue("id"))
	if err != nil {
		s.renderError(w, r, http.StatusNotFound, "Usuário não encontrado", "O identificador não existe.", "/users")
		return
	}
	if target.ID == user.ID {
		s.renderError(w, r, http.StatusBadRequest, "Operação inválida", "Não é possível excluir o próprio usuário.", "/users")
		return
	}
	data := pageData{Title: "Excluir usuário", User: user, CSRF: session.CSRFToken, BodyClass: "users-page", Data: map[string]any{"User": target}}
	s.render(w, "user_delete", data)
}

func (s *Server) handleUserDelete(w http.ResponseWriter, r *http.Request) {
	current, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil || !s.checkSessionCSRF(r, session, false) {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}
	targetID := r.PathValue("id")
	if targetID == current.ID {
		s.renderError(w, r, http.StatusBadRequest, "Operação inválida", "Não é possível excluir o próprio usuário.", "/users")
		return
	}
	if err := s.deleteUser(r.Context(), targetID); err != nil {
		s.renderError(w, r, http.StatusBadRequest, "Não foi possível excluir", err.Error(), "/users")
		return
	}
	http.Redirect(w, r, "/users?user_deleted=1", http.StatusSeeOther)
}

func (s *Server) createUser(ctx context.Context, username, role, password string, cameraIDs []string) (model.User, error) {
	if err := validateUsername(username); err != nil {
		return model.User{}, err
	}
	if err := validateRole(role); err != nil {
		return model.User{}, err
	}
	if err := security.ValidatePassword(password); err != nil {
		return model.User{}, err
	}
	hash, err := security.HashPassword(password)
	if err != nil {
		return model.User{}, errors.New("não foi possível processar a senha")
	}
	id, err := security.RandomID()
	if err != nil {
		return model.User{}, errors.New("não foi possível gerar o identificador")
	}
	user := model.User{ID: id, Username: username, PasswordHash: hash, Role: role}
	if err := s.store.CreateUser(ctx, user); err != nil {
		if errors.Is(err, database.ErrConflict) {
			return model.User{}, errors.New("usuário já existe")
		}
		return model.User{}, errors.New("não foi possível criar o usuário")
	}
	if role == "viewer" {
		if err := s.store.SetPermissions(ctx, id, uniqueStrings(cameraIDs)); err != nil {
			_, _ = s.store.DeleteUser(ctx, id)
			return model.User{}, errors.New("permissões de câmera inválidas")
		}
	}
	return user, nil
}

func (s *Server) handleUserToggle(w http.ResponseWriter, r *http.Request) {
	current, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil || !s.checkSessionCSRF(r, session, false) {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}
	target, err := s.store.GetUserByID(r.Context(), r.PathValue("id"))
	if err != nil {
		s.renderError(w, r, http.StatusNotFound, "Usuário não encontrado", "O identificador não existe.", "/users")
		return
	}
	if target.ID == current.ID {
		s.renderError(w, r, http.StatusBadRequest, "Operação inválida", "Não é possível desativar o próprio usuário.", "/users")
		return
	}
	disabled := !target.Disabled
	if _, err := s.updateUser(r.Context(), target.ID, nil, "", nil, &disabled); err != nil {
		s.renderError(w, r, http.StatusBadRequest, "Não foi possível alterar", err.Error(), "/users")
		return
	}
	http.Redirect(w, r, "/users?user_updated=1", http.StatusSeeOther)
}

func (s *Server) updateUser(ctx context.Context, id string, role *string, password string, cameraIDs *[]string, disabled *bool) (model.User, error) {
	if role != nil {
		if err := validateRole(*role); err != nil {
			return model.User{}, err
		}
	}
	if cameraIDs != nil {
		ids := uniqueStrings(*cameraIDs)
		cameraIDs = &ids
	}
	var hash string
	if password != "" {
		if err := security.ValidatePassword(password); err != nil {
			return model.User{}, err
		}
		var err error
		hash, err = security.HashPassword(password)
		if err != nil {
			return model.User{}, errors.New("não foi possível processar a senha")
		}
	}
	target, err := s.store.UpdateUserAccess(ctx, id, role, hash, disabled, cameraIDs)
	if errors.Is(err, database.ErrLastAdmin) {
		return model.User{}, errors.New("não é possível remover o último administrador")
	}
	if err != nil {
		return model.User{}, errors.New("não foi possível atualizar o usuário e as permissões")
	}
	return target, nil
}

func (s *Server) deleteUser(ctx context.Context, id string) error {
	target, err := s.store.GetUserByID(ctx, id)
	if err != nil {
		return errors.New("usuário não encontrado")
	}
	if target.Role == "admin" {
		admins, err := s.store.CountAdmins(ctx)
		if err != nil {
			return errors.New("não foi possível validar os administradores")
		}
		if admins <= 1 {
			return errors.New("não é possível excluir o último administrador")
		}
	}
	_, err = s.store.DeleteUser(ctx, id)
	if errors.Is(err, database.ErrUserUpdateHistory) {
		return errors.New("este usuário faz parte do histórico de atualizações Android; desative a conta para preservar a auditoria")
	}
	if err != nil {
		return errors.New("não foi possível excluir o usuário")
	}
	return nil
}

func cameraChoices(cameras []model.Camera) []cameraRow {
	out := make([]cameraRow, 0, len(cameras))
	for _, camera := range cameras {
		out = append(out, cameraRow{ID: camera.ID, Name: camera.Name, Path: camera.Path, Enabled: camera.Enabled})
	}
	return out
}

func permissionSet(ids []string) map[string]bool {
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out
}

func sameStringSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	seen := make(map[string]bool, len(a))
	for _, value := range a {
		seen[value] = true
	}
	for _, value := range b {
		if !seen[value] {
			return false
		}
	}
	return true
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]bool, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}

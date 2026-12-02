package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/livedock/livedock/server/internal/database"
	"github.com/livedock/livedock/server/internal/model"
	"github.com/livedock/livedock/server/internal/security"
)

type cameraRow struct {
	ID             string
	Name           string
	Path           string
	MainPath       string
	SubPath        string
	Enabled        bool
	Endpoint       string
	MainEndpoint   string
	SubEndpoint    string
	MainDisplay    string
	SubDisplay     string
	MainConfigured bool
	SubConfigured  bool
	MainAvailable  bool
	SubAvailable   bool
	StreamCount    int
	StreamLabel    string
	HasCredentials bool
}

type cameraForm struct {
	Editing            bool
	Action             string
	ID                 string
	Name               string
	MainURL            string
	MainUsername       string
	MainHasCredentials bool
	SubURL             string
	SubUsername        string
	SubHasCredentials  bool
	MainConfigured     bool
	SubConfigured      bool
	Enabled            bool
	Endpoint           string
}

type streamInput struct {
	URL               string
	Username          string
	Password          string
	RemoveCredentials bool
	Remove            bool
}

type cameraInput struct {
	Name    string
	Main    streamInput
	Sub     streamInput
	Enabled bool
}

func (s *Server) cameraEndpoint(path string) string {
	return strings.TrimRight(s.cfg.PublicRTSPBase, "/") + "/" + path
}

func cameraPath(id string) string {
	return "livedock-" + id
}

func (s *Server) handleCameras(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	items, err := s.store.ListCamerasWithStreams(r.Context())
	if err != nil {
		s.renderError(w, r, http.StatusInternalServerError, "Erro", "Não foi possível listar as câmeras.", "/")
		return
	}
	states := make(map[string]struct{ ready, online bool })
	if s.gateway != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		paths, err := s.gateway.ListPathStates(ctx)
		cancel()
		if err == nil {
			for _, path := range paths {
				states[path.Name] = struct{ ready, online bool }{path.Ready, path.Online}
			}
		}
	}
	rows := make([]cameraRow, 0, len(items))
	for _, item := range items {
		row := cameraRow{
			ID: item.Camera.ID, Name: item.Camera.Name, Path: item.Camera.Path,
			Enabled: item.Camera.Enabled, Endpoint: s.cameraEndpoint(item.Camera.Path),
		}
		row.MainPath, row.SubPath = model.StreamPaths(item.Camera.Path,
			item.Main != nil && item.Main.Enabled, item.Sub != nil && item.Sub.Enabled)
		if row.MainPath != "" {
			row.MainEndpoint = s.cameraEndpoint(row.MainPath)
			if state, ok := states[row.MainPath]; ok {
				row.MainAvailable = state.ready || state.online
			}
		}
		if row.SubPath != "" {
			row.SubEndpoint = s.cameraEndpoint(row.SubPath)
			if state, ok := states[row.SubPath]; ok {
				row.SubAvailable = state.ready || state.online
			}
		}
		if item.Main != nil {
			row.MainConfigured = true
			row.StreamCount++
			var mainCreds bool
			row.MainDisplay, mainCreds = s.streamDisplay(item.Camera.ID, item.Main)
			row.HasCredentials = row.HasCredentials || mainCreds
		} else {
			row.MainDisplay = "não configurado"
		}
		if item.Sub != nil {
			row.SubConfigured = true
			row.StreamCount++
			var subCreds bool
			row.SubDisplay, subCreds = s.streamDisplay(item.Camera.ID, item.Sub)
			row.HasCredentials = row.HasCredentials || subCreds
		} else {
			row.SubDisplay = "não configurado"
		}
		switch row.StreamCount {
		case 0:
			row.StreamLabel = "nenhum stream"
		case 1:
			row.StreamLabel = "1 stream"
		default:
			row.StreamLabel = fmt.Sprintf("%d streams", row.StreamCount)
		}
		rows = append(rows, row)
	}
	data := pageData{
		Title: "Câmeras", User: user, CSRF: session.CSRFToken,
		Flash: flashMessage(r), BodyClass: "cameras-page",
		Data: map[string]any{"Cameras": rows, "Gateway": s.gatewayView(r.Context())},
	}
	s.render(w, "cameras", data)
}

func (s *Server) streamDisplay(cameraID string, stream *model.EncryptedStream) (string, bool) {
	origin, username, password, err := s.decryptStream(cameraID, stream)
	if err != nil {
		return "origem ilegível", false
	}
	return security.SanitizeOrigin(origin), username != "" || password != ""
}

func (s *Server) handleCameraNew(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	data := pageData{
		Title: "Nova câmera", User: user, CSRF: session.CSRFToken, BodyClass: "cameras-page",
		Data: cameraForm{Action: "/cameras", Enabled: true},
	}
	s.render(w, "camera_form", data)
}

func cameraInputFromForm(r *http.Request) cameraInput {
	return cameraInput{
		Name: strings.TrimSpace(r.FormValue("name")),
		Main: streamInput{
			URL: strings.TrimSpace(r.FormValue("main_url")), Username: strings.TrimSpace(r.FormValue("main_username")),
			Password: r.FormValue("main_password"), RemoveCredentials: r.FormValue("main_remove_credentials") != "",
			Remove: r.FormValue("main_remove") != "",
		},
		Sub: streamInput{
			URL: strings.TrimSpace(r.FormValue("sub_url")), Username: strings.TrimSpace(r.FormValue("sub_username")),
			Password: r.FormValue("sub_password"), RemoveCredentials: r.FormValue("sub_remove_credentials") != "",
			Remove: r.FormValue("sub_remove") != "",
		},
		Enabled: r.FormValue("enabled") != "",
	}
}

func cameraInputFromLegacy(name, url, username, password string, remove bool, enabled bool) cameraInput {
	return cameraInput{
		Name: name, Enabled: enabled,
		Main: streamInput{URL: url, Username: username, Password: password, RemoveCredentials: remove},
	}
}

func (s *Server) handleCameraCreate(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil || !s.checkSessionCSRF(r, session, false) {
		s.renderError(w, r, http.StatusForbidden, "Sessão inválida", "Recarregue a página e tente novamente.", "/cameras/new")
		return
	}
	input := cameraInputFromForm(r)
	camera, err := s.createCamera(r.Context(), input)
	if err != nil {
		form := cameraForm{Action: "/cameras", Name: input.Name, MainURL: input.Main.URL,
			MainUsername: input.Main.Username, SubURL: input.Sub.URL, SubUsername: input.Sub.Username,
			Enabled: input.Enabled}
		data := pageData{Title: "Nova câmera", User: user, CSRF: session.CSRFToken, BodyClass: "cameras-page", Data: form, Error: err.Error()}
		s.renderWithStatus(w, "camera_form", data, http.StatusBadRequest)
		return
	}
	s.reconciler.Trigger()
	http.Redirect(w, r, "/cameras?created=1", http.StatusSeeOther)
	_ = camera
}

func (s *Server) handleCameraEdit(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	camera, err := s.store.GetCameraByID(r.Context(), r.PathValue("id"))
	if err != nil {
		s.renderError(w, r, http.StatusNotFound, "Câmera não encontrada", "O identificador não existe.", "/cameras")
		return
	}
	form := cameraForm{
		Editing: true, Action: "/cameras/" + camera.ID, ID: camera.ID, Name: camera.Name,
		Enabled: camera.Enabled, Endpoint: s.cameraEndpoint(camera.Path),
	}
	main, sub, err := s.store.GetCameraStreams(r.Context(), camera.ID)
	if err == nil {
		if main != nil {
			if origin, username, password, decErr := s.decryptStream(camera.ID, main); decErr == nil {
				form.MainURL = security.SanitizeOrigin(origin)
				form.MainUsername = username
				form.MainHasCredentials = username != "" || password != ""
				form.MainConfigured = true
			}
		}
		if sub != nil {
			if origin, username, password, decErr := s.decryptStream(camera.ID, sub); decErr == nil {
				form.SubURL = security.SanitizeOrigin(origin)
				form.SubUsername = username
				form.SubHasCredentials = username != "" || password != ""
				form.SubConfigured = true
			}
		}
	}
	data := pageData{Title: "Editar câmera", User: user, CSRF: session.CSRFToken, BodyClass: "cameras-page", Data: form}
	s.render(w, "camera_form", data)
}

func (s *Server) handleCameraUpdate(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil || !s.checkSessionCSRF(r, session, false) {
		s.renderError(w, r, http.StatusForbidden, "Sessão inválida", "Recarregue a página e tente novamente.", "/cameras")
		return
	}
	cameraID := r.PathValue("id")
	input := cameraInputFromForm(r)
	_, _, err := s.updateCamera(r.Context(), cameraID, input)
	if err != nil {
		form := cameraForm{Editing: true, Action: "/cameras/" + cameraID, ID: cameraID, Name: input.Name,
			MainURL: input.Main.URL, MainUsername: input.Main.Username, SubURL: input.Sub.URL,
			SubUsername: input.Sub.Username, Enabled: input.Enabled}
		if current, getErr := s.store.GetCameraByID(r.Context(), cameraID); getErr == nil {
			form.Endpoint = s.cameraEndpoint(current.Path)
		}
		data := pageData{Title: "Editar câmera", User: user, CSRF: session.CSRFToken, BodyClass: "cameras-page", Data: form, Error: err.Error()}
		s.renderWithStatus(w, "camera_form", data, http.StatusBadRequest)
		return
	}
	s.reconciler.Trigger()
	http.Redirect(w, r, "/cameras?updated=1", http.StatusSeeOther)
}

func (s *Server) handleCameraToggle(w http.ResponseWriter, r *http.Request) {
	_, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil || !s.checkSessionCSRF(r, session, false) {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}
	camera, err := s.store.GetCameraByID(r.Context(), r.PathValue("id"))
	if err != nil {
		s.renderError(w, r, http.StatusNotFound, "Câmera não encontrada", "O identificador não existe.", "/cameras")
		return
	}
	if err := s.store.SetCameraEnabled(r.Context(), camera.ID, !camera.Enabled); err != nil {
		s.renderError(w, r, http.StatusInternalServerError, "Erro", "Não foi possível alterar a câmera.", "/cameras")
		return
	}
	s.reconciler.Trigger()
	http.Redirect(w, r, "/cameras?toggled=1", http.StatusSeeOther)
}

func (s *Server) handleCameraDeleteConfirm(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	camera, err := s.store.GetCameraByID(r.Context(), r.PathValue("id"))
	if err != nil {
		s.renderError(w, r, http.StatusNotFound, "Câmera não encontrada", "O identificador não existe.", "/cameras")
		return
	}
	data := pageData{Title: "Excluir câmera", User: user, CSRF: session.CSRFToken, BodyClass: "cameras-page", Data: map[string]any{"Camera": camera}}
	s.render(w, "camera_delete", data)
}

func (s *Server) handleCameraDelete(w http.ResponseWriter, r *http.Request) {
	_, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil || !s.checkSessionCSRF(r, session, false) {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}
	camera, err := s.store.GetCameraByID(r.Context(), r.PathValue("id"))
	if err != nil {
		s.renderError(w, r, http.StatusNotFound, "Câmera não encontrada", "O identificador não existe.", "/cameras")
		return
	}
	if err := s.store.DeleteCamera(r.Context(), camera.ID); err != nil {
		s.renderError(w, r, http.StatusInternalServerError, "Erro", "Não foi possível excluir a câmera.", "/cameras")
		return
	}
	_ = s.store.DeleteGatewayPath(r.Context(), camera.Path)
	s.reconciler.Trigger()
	http.Redirect(w, r, "/cameras?deleted=1", http.StatusSeeOther)
}

func (s *Server) createCamera(ctx context.Context, input cameraInput) (model.Camera, error) {
	if err := validateCameraName(input.Name); err != nil {
		return model.Camera{}, err
	}
	id, err := security.RandomID()
	if err != nil {
		return model.Camera{}, errors.New("não foi possível gerar o identificador")
	}
	camera := model.Camera{ID: id, Name: input.Name, Path: cameraPath(id), Enabled: input.Enabled}
	main, _, err := s.prepareStream(ctx, id, model.StreamMain, nil, input.Main)
	if err != nil {
		return model.Camera{}, err
	}
	sub, _, err := s.prepareStream(ctx, id, model.StreamSub, nil, input.Sub)
	if err != nil {
		return model.Camera{}, err
	}
	if main == nil && sub == nil {
		return model.Camera{}, errors.New("informe pelo menos um stream RTSP (MAIN ou SUB)")
	}
	if err := s.store.CreateCameraWithStreams(ctx, camera, main, sub); err != nil {
		if errors.Is(err, database.ErrConflict) {
			return model.Camera{}, errors.New("já existe uma câmera com esse caminho")
		}
		return model.Camera{}, errors.New("não foi possível salvar a câmera")
	}
	return camera, nil
}

func (s *Server) updateCamera(ctx context.Context, id string, input cameraInput) (model.Camera, bool, error) {
	camera, err := s.store.GetCameraByID(ctx, id)
	if err != nil {
		return model.Camera{}, false, errors.New("câmera não encontrada")
	}
	if err := validateCameraName(input.Name); err != nil {
		return model.Camera{}, false, err
	}
	currentMain, currentSub, err := s.store.GetCameraStreams(ctx, camera.ID)
	if err != nil {
		return model.Camera{}, false, errors.New("não foi possível ler os streams da câmera")
	}
	main, mainChanged, err := s.prepareStream(ctx, camera.ID, model.StreamMain, currentMain, input.Main)
	if err != nil {
		return model.Camera{}, false, err
	}
	sub, subChanged, err := s.prepareStream(ctx, camera.ID, model.StreamSub, currentSub, input.Sub)
	if err != nil {
		return model.Camera{}, false, err
	}
	if main == nil && sub == nil {
		return model.Camera{}, false, errors.New("mantenha pelo menos um stream RTSP (MAIN ou SUB)")
	}
	camera.Name = input.Name
	camera.Enabled = input.Enabled
	if err := s.store.UpdateCameraWithStreams(ctx, camera, main, sub, mainChanged, subChanged); err != nil {
		return model.Camera{}, false, errors.New("não foi possível atualizar a câmera")
	}
	return camera, mainChanged || subChanged, nil
}

func (s *Server) prepareStream(ctx context.Context, cameraID, role string, existing *model.EncryptedStream, input streamInput) (*model.EncryptedStream, bool, error) {
	if input.Remove {
		if existing == nil {
			return nil, false, nil
		}
		return nil, true, nil
	}
	input.URL = strings.TrimSpace(input.URL)
	if input.URL == "" {
		if existing == nil {
			return nil, false, nil
		}
		if input.RemoveCredentials {
			origin, _, _, err := s.decryptStream(cameraID, existing)
			if err != nil {
				return nil, false, errors.New("não foi possível ler a credencial atual")
			}
			encrypted, err := s.encryptStream(cameraID, role, origin, "", "")
			return encrypted, true, err
		}
		return existing, false, nil
	}
	origin, err := s.validator.Validate(ctx, input.URL)
	if err != nil {
		return nil, false, err
	}
	var oldURL, oldUser, oldPass string
	if existing != nil {
		if oldOrigin, username, password, decErr := s.decryptStream(cameraID, existing); decErr == nil {
			oldURL, oldUser, oldPass = oldOrigin.String(), username, password
		}
	}
	urlChanged := existing != nil && oldURL != origin.String()
	username, password := strings.TrimSpace(input.Username), input.Password
	switch {
	case input.RemoveCredentials:
		username, password = "", ""
	case input.Password != "":
		if err := validateOriginCredentials(username, password); err != nil {
			return nil, false, err
		}
	case urlChanged && (oldPass != "" || oldUser != ""):
		return nil, false, errors.New(streamLabel(role) + ": URL alterada; informe a senha da origem novamente ou remova a credencial")
	case oldPass != "":
		password = oldPass
		if username == "" {
			username = oldUser
		}
	}
	if err := validateOriginCredentials(username, password); err != nil {
		return nil, false, err
	}
	encrypted, err := s.encryptStream(cameraID, role, origin, username, password)
	if err != nil {
		return nil, false, err
	}
	changed := existing == nil || urlChanged || oldUser != username || oldPass != password
	return encrypted, changed, nil
}

func streamLabel(role string) string {
	if role == model.StreamSub {
		return "SUB"
	}
	return "MAIN"
}

func streamAADField(role, field string) string {
	if role == model.StreamSub {
		return "sub_" + field
	}
	return field
}

func (s *Server) encryptStream(cameraID, role string, origin *url.URL, username, password string) (*model.EncryptedStream, error) {
	urlBytes, err := s.cipher.Seal([]byte(origin.String()), security.SourceAAD(cameraID, streamAADField(role, "url")))
	if err != nil {
		return nil, errors.New("não foi possível cifrar a origem")
	}
	stream := &model.EncryptedStream{CameraID: cameraID, Role: role, URL: urlBytes, Enabled: true}
	if username != "" {
		value, err := s.cipher.Seal([]byte(username), security.SourceAAD(cameraID, streamAADField(role, "username")))
		if err != nil {
			return nil, errors.New("não foi possível cifrar a credencial")
		}
		stream.Username = value
	}
	if password != "" {
		value, err := s.cipher.Seal([]byte(password), security.SourceAAD(cameraID, streamAADField(role, "password")))
		if err != nil {
			return nil, errors.New("não foi possível cifrar a credencial")
		}
		stream.Password = value
	}
	return stream, nil
}

func (s *Server) decryptStream(cameraID string, stream *model.EncryptedStream) (*url.URL, string, string, error) {
	urlBytes, err := s.cipher.OpenSource(stream.URL, cameraID, streamAADField(stream.Role, "url"))
	if err != nil {
		return nil, "", "", err
	}
	parsed, err := url.Parse(string(urlBytes))
	if err != nil {
		return nil, "", "", err
	}
	username, err := s.openOptional(stream.Username, cameraID, streamAADField(stream.Role, "username"))
	if err != nil {
		return nil, "", "", err
	}
	password, err := s.openOptional(stream.Password, cameraID, streamAADField(stream.Role, "password"))
	if err != nil {
		return nil, "", "", err
	}
	return parsed, username, password, nil
}

func (s *Server) openOptional(value []byte, cameraID, field string) (string, error) {
	if len(value) == 0 {
		return "", nil
	}
	plain, err := s.cipher.OpenSource(value, cameraID, field)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func validateCameraName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 120 {
		return errors.New("nome deve ter entre 1 e 120 caracteres")
	}
	for _, r := range name {
		if unicode.IsControl(r) {
			return errors.New("nome contém caracteres inválidos")
		}
	}
	return nil
}

func validateOriginCredentials(username, password string) error {
	if len(username) > 256 || len(password) > 512 {
		return errors.New("credencial da origem excede o tamanho máximo")
	}
	if password != "" && username == "" {
		return errors.New("informe o usuário junto com a senha da origem")
	}
	if err := security.ValidateOriginCredential(username, 256); err != nil {
		return errors.New("usuário da origem inválido")
	}
	if err := security.ValidateOriginCredential(password, 512); err != nil {
		return errors.New("senha da origem inválida")
	}
	return nil
}

func flashMessage(r *http.Request) string {
	switch {
	case r.URL.Query().Get("created") != "":
		return "Câmera criada. O Gateway será reconciliado."
	case r.URL.Query().Get("updated") != "":
		return "Câmera atualizada."
	case r.URL.Query().Get("toggled") != "":
		return "Estado da câmera alterado."
	case r.URL.Query().Get("deleted") != "":
		return "Câmera excluída."
	case r.URL.Query().Get("user_created") != "":
		return "Usuário criado."
	case r.URL.Query().Get("user_updated") != "":
		return "Usuário atualizado."
	case r.URL.Query().Get("user_deleted") != "":
		return "Usuário excluído."
	case r.URL.Query().Get("device_revoked") != "":
		return "Dispositivo revogado. Novas conexões foram bloqueadas e as sessões abertas foram encerradas."
	case r.URL.Query().Get("uploaded") != "":
		return "APK recebido com estrutura e metadados básicos conferidos. Revise as notas e publique com confirmação; a assinatura será validada pelo Android."
	}
	return ""
}

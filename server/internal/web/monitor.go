package web

import (
	"net/http"

	"github.com/livedock/livedock/server/internal/database"
	"github.com/livedock/livedock/server/internal/model"
)

type monitorCamera struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Path     string `json:"path"`
	Enabled  bool   `json:"enabled"`
	MainPath string `json:"main_path,omitempty"`
	SubPath  string `json:"sub_path,omitempty"`
	HasMain  bool   `json:"has_main"`
	HasSub   bool   `json:"has_sub"`
}

type monitorData struct {
	Cameras   []monitorCamera
	IsAdmin   bool
	Protocols database.MediaProtocols
}

func (s *Server) handleMonitor(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.currentSession(r)
	if !ok {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	cameras, err := s.monitorCameras(r, user)
	if err != nil {
		s.renderError(w, r, http.StatusInternalServerError, "Erro", "Não foi possível listar as câmeras.", "/")
		return
	}
	protocols, err := s.store.MediaProtocols(r.Context())
	if err != nil {
		s.renderError(w, r, http.StatusServiceUnavailable, "Erro", "Política de reprodução indisponível.", "/")
		return
	}
	data := pageData{
		Title:     "Monitoramento",
		User:      user,
		CSRF:      session.CSRFToken,
		BodyClass: "monitor-page",
		Data: monitorData{
			Cameras: cameras, IsAdmin: user.Role == "admin", Protocols: protocols,
		},
	}
	s.render(w, "monitor", data)
}

func (s *Server) monitorCameras(r *http.Request, user model.User) ([]monitorCamera, error) {
	var cameras []model.Camera
	var err error
	if user.Role == "admin" {
		cameras, err = s.store.ListCameras(r.Context())
	} else {
		cameras, err = s.store.ListPermittedCameras(r.Context(), user.ID)
	}
	if err != nil {
		return nil, err
	}
	out := make([]monitorCamera, 0, len(cameras))
	for _, camera := range cameras {
		item := monitorCamera{
			ID: camera.ID, Name: camera.Name, Path: camera.Path, Enabled: camera.Enabled,
		}
		main, sub, err := s.store.GetCameraStreams(r.Context(), camera.ID)
		if err != nil {
			return nil, err
		}
		item.MainPath, item.SubPath = model.StreamPaths(camera.Path, main != nil && main.Enabled, sub != nil && sub.Enabled)
		item.HasMain = item.MainPath != ""
		item.HasSub = item.SubPath != ""
		if item.Path == "" {
			if item.MainPath != "" {
				item.Path = item.MainPath
			} else {
				item.Path = item.SubPath
			}
		}
		out = append(out, item)
	}
	return out, nil
}

func (s *Server) apiMonitorCameras(w http.ResponseWriter, r *http.Request) {
	user, _, ok := s.apiSession(w, r)
	if !ok {
		return
	}
	cameras, err := s.monitorCameras(r, user)
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "internal_error", "Não foi possível listar as câmeras.")
		return
	}
	protocols, err := s.store.MediaProtocols(r.Context())
	if err != nil {
		writeAPIError(w, http.StatusServiceUnavailable, "protocols_unavailable", "Política de reprodução indisponível.")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"cameras": cameras, "protocols": protocols})
}

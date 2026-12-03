package web

import (
	"errors"
	"net/http"

	"github.com/livedock/livedock/server/internal/database"
)

func mediaProtocolGroup(protocol string) string {
	switch protocol {
	case "hls", "rtsp", "webrtc":
		return protocol + "sessions"
	default:
		return ""
	}
}

func (s *Server) mediaAllowed(r *http.Request, protocol string) bool {
	allowed, err := s.store.MediaProtocolAllowed(r.Context(), mediaProtocolGroup(protocol))
	return err == nil && allowed
}

func (s *Server) handleMediaProtocols(w http.ResponseWriter, r *http.Request) {
	_, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil || !s.checkSessionCSRF(r, session, false) {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}
	err := s.store.SetMediaProtocols(r.Context(), database.MediaProtocols{
		HLS: r.FormValue("hls") == "on", RTSP: r.FormValue("rtsp") == "on", WebRTC: r.FormValue("webrtc") == "on",
	})
	switch {
	case errors.Is(err, database.ErrMediaProtocolCoverage):
		s.renderError(w, r, http.StatusBadRequest, "Protocolos de reprodução", "Mantenha HLS ativo ou permita RTSP e WebRTC para atender ao APP e ao navegador.", "/gateway")
	case errors.Is(err, database.ErrMediaProtocolPending):
		s.renderError(w, r, http.StatusConflict, "Protocolos de reprodução", "Aguarde a confirmação de encerramento das sessões antes de reativar o protocolo.", "/gateway")
	case err != nil:
		s.renderError(w, r, http.StatusServiceUnavailable, "Protocolos de reprodução", "Não foi possível salvar a política. Consulte o estado do Gateway.", "/gateway")
	default:
		http.Redirect(w, r, "/gateway", http.StatusSeeOther)
	}
}

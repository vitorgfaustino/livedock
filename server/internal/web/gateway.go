package web

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/livedock/livedock/server/internal/database"
	"github.com/livedock/livedock/server/internal/gateway"
	"github.com/livedock/livedock/server/internal/security"
)

type gatewayView struct {
	Status          gateway.Status
	Control         gateway.ControlStatus
	State           string
	Tone            string
	LastAttempt     string
	LastSuccess     string
	LastDuration    string
	CheckedAt       string
	Outage          string
	Pending         int
	CriticalPending int
	RoutinePending  int
	Oldest          time.Time
	PendingAge      string
	PendingMessage  string
	PendingKnown    bool
	APIURL          string
	Ping            string
	Watchdog        watchdogView
	Protocols       database.MediaProtocols
	ProtocolsKnown  bool
}

func (s *Server) gatewayView(ctx context.Context) gatewayView {
	status := s.reconciler.Status()
	control := s.reconciler.ControlStatus()
	readCtx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	counts, err := s.store.MediaRevocationCounts(readCtx)
	protocols, protocolsErr := s.store.MediaProtocols(readCtx)
	view := gatewayView{
		Status:          status,
		Control:         control,
		LastAttempt:     formatTime(status.LastAttempt),
		LastSuccess:     formatTime(status.LastSuccess),
		LastDuration:    formatDuration(status.LastDuration),
		CheckedAt:       formatTime(control.CheckedAt),
		Outage:          age(control.UnavailableSince),
		Pending:         counts.Total,
		CriticalPending: counts.Critical,
		RoutinePending:  counts.Routine,
		Oldest:          counts.OldestCritical,
		PendingAge:      age(counts.OldestCritical),
		PendingKnown:    err == nil,
		Watchdog:        s.watchdogView(time.Now()),
		Protocols:       protocols,
		ProtocolsKnown:  protocolsErr == nil,
	}
	if u, parseErr := url.Parse(s.cfg.MediaMTXAPIURL); parseErr == nil {
		view.APIURL = u.Scheme + "://" + u.Host
	}
	switch {
	case view.Watchdog.State == "Interrompido por segurança" || view.Watchdog.State == "Contenção não confirmada":
		view.State, view.Tone = view.Watchdog.State, "warn"
	case control.CheckedAt.IsZero():
		view.Ping, view.State, view.Tone = "aguardando verificação", "Verificando", "neutral"
	case !control.Available:
		view.Ping, view.State, view.Tone = "indisponível", "Degradado", "warn"
	case !view.Watchdog.Available:
		view.Ping, view.State, view.Tone = "ok", "Degradado", "warn"
	case err != nil || counts.Critical > 0 || status.LastError != "" || status.LastSuccess.IsZero():
		view.Ping, view.State, view.Tone = "ok", "Degradado", "warn"
	default:
		view.Ping, view.State, view.Tone = "ok", "Operacional", "ok"
	}
	if view.Ping == "" && !control.CheckedAt.IsZero() && control.Available {
		view.Ping = "ok"
	}
	if view.Ping == "" && !control.CheckedAt.IsZero() && !control.Available {
		view.Ping = "indisponível"
	}
	if counts.Critical > 0 {
		view.PendingMessage = "O encerramento das sessões ainda não foi confirmado."
		tolerance, err := time.ParseDuration(view.Watchdog.Tolerance)
		if err == nil && !counts.OldestCritical.IsZero() && view.Watchdog.Available && view.Watchdog.State != "Estado desconhecido" {
			elapsed := time.Since(counts.OldestCritical)
			if elapsed < tolerance && control.Available {
				view.PendingMessage += " A reconciliação seletiva continua dentro da tolerância do watchdog."
			} else if elapsed >= tolerance && !view.Watchdog.ManualResume {
				view.PendingMessage += " A pendência atingiu a tolerância do watchdog. Verifique o estado de contenção."
			}
		}
	}
	return view
}

func (s *Server) handleGateway(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	view := s.gatewayView(r.Context())
	pingCtx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	var paths []gateway.Path
	var pathsKnown bool
	if view.Control.Available {
		var err error
		paths, err = s.gateway.ListPaths(pingCtx)
		pathsKnown = err == nil
	}
	for i := range paths {
		paths[i].Source = sanitizePathSource(paths[i].Source)
	}
	data := pageData{
		Title: "Gateway", User: user, CSRF: session.CSRFToken, BodyClass: "gateway-page",
		Data: map[string]any{"Gateway": view, "Paths": paths, "PathsKnown": pathsKnown},
	}
	s.render(w, "gateway", data)
}

func age(since time.Time) string {
	if since.IsZero() {
		return ""
	}
	elapsed := max(0, time.Since(since)).Truncate(time.Second)
	return elapsed.String()
}

func (s *Server) handleGatewayStatus(w http.ResponseWriter, r *http.Request) {
	user, _, ok := s.currentSession(r)
	if !ok {
		w.Header().Set("HX-Redirect", "/login")
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if user.Role != "admin" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	s.renderPartial(w, "gateway_status", s.gatewayView(r.Context()))
}

func sanitizePathSource(source string) string {
	if source == "" {
		return ""
	}
	parsed, err := url.Parse(source)
	if err != nil {
		return "<origem configurada>"
	}
	return security.SanitizeOrigin(parsed)
}

func formatTime(value time.Time) string {
	if value.IsZero() {
		return "nunca"
	}
	return value.Local().Format("2006-01-02 15:04:05")
}

func formatDuration(value time.Duration) string {
	if value <= 0 {
		return "-"
	}
	return fmt.Sprintf("%.0f ms", float64(value.Milliseconds()))
}

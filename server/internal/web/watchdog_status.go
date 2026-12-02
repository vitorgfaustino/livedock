package web

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"time"
)

type watchdogStatusFile struct {
	Schema           int        `json:"schema"`
	Watchdog         string     `json:"watchdog"`
	PID              int        `json:"pid"`
	HostID           string     `json:"host_id"`
	Mode             string     `json:"mode"`
	ToleranceSeconds int        `json:"tolerance_seconds"`
	CriticalPending  int        `json:"critical_pending"`
	RoutinePending   int        `json:"routine_pending"`
	OldestCritical   *time.Time `json:"oldest_critical,omitempty"`
	OldestAgeSeconds float64    `json:"oldest_age_seconds,omitempty"`
	LastCheck        time.Time  `json:"last_check"`
	LastTrigger      *time.Time `json:"last_trigger,omitempty"`
	ContainmentSince *time.Time `json:"containment_since,omitempty"`
	StopConfirmed    bool       `json:"stop_confirmed"`
	LockPresent      bool       `json:"lock_present"`
	LockValid        bool       `json:"lock_valid"`
	ManualResume     bool       `json:"manual_resume_required"`
	StateValid       bool       `json:"state_valid"`
	LastError        string     `json:"last_error,omitempty"`
	Reason           string     `json:"reason,omitempty"`
}

type watchdogView struct {
	Available       bool
	State           string
	Tone            string
	Tolerance       string
	CriticalPending int
	RoutinePending  int
	OldestAge       string
	CheckedAt       string
	LastTrigger     string
	ContainedSince  string
	StopConfirmed   bool
	ManualResume    bool
	Message         string
}

func (s *Server) watchdogView(now time.Time) watchdogView {
	view := watchdogView{State: "Indisponível", Tone: "warn",
		Message: "O watchdog de segurança não publica estado recente. A contenção automática não pode ser confirmada."}
	path := s.cfg.WatchdogStatus
	if path == "" {
		path = "/run/livedock-watchdog/status.json"
	}
	info, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			view.Message = "O watchdog de segurança não está instalado ou ainda não publicou estado."
		}
		return view
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm()&0o022 != 0 || info.Size() > 64*1024 {
		view.Message = "O estado do watchdog não é um arquivo regular confiável."
		return view
	}
	file, err := os.Open(path)
	if err != nil {
		return view
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return view
	}
	var status watchdogStatusFile
	decoder := json.NewDecoder(io.LimitReader(file, 64*1024))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&status); err != nil {
		view.Message = "O estado do watchdog é inválido ou está corrompido."
		return view
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		view.Message = "O estado do watchdog contém dados inesperados."
		return view
	}
	if status.Schema != 1 || status.Watchdog != "running" || (status.Mode != "clear" && status.Mode != "contained") ||
		status.ToleranceSeconds < 15 || status.ToleranceSeconds > 600 || status.LastCheck.IsZero() {
		view.Message = "O estado do watchdog não é compatível ou está incompleto."
		return view
	}
	view.Available = true
	view.Tolerance = (time.Duration(status.ToleranceSeconds) * time.Second).String()
	view.CriticalPending = status.CriticalPending
	view.RoutinePending = status.RoutinePending
	view.CheckedAt = formatTime(status.LastCheck)
	view.StopConfirmed = status.StopConfirmed
	view.ManualResume = status.ManualResume
	if status.LastTrigger != nil && !status.LastTrigger.IsZero() {
		view.LastTrigger = formatTime(*status.LastTrigger)
	}
	if status.ContainmentSince != nil && !status.ContainmentSince.IsZero() {
		view.ContainedSince = formatTime(*status.ContainmentSince)
	}
	if status.OldestAgeSeconds > 0 {
		view.OldestAge = (time.Duration(status.OldestAgeSeconds * float64(time.Second))).Truncate(time.Second).String()
	}
	if status.LastCheck.After(now.Add(5*time.Second)) || status.LastCheck.Before(now.Add(-10*time.Second)) {
		view.Available = false
		view.State = "Indisponível"
		view.Tone = "warn"
		view.Message = "O watchdog de segurança não publica estado recente. A contenção automática não pode ser confirmada."
		return view
	}
	switch {
	case status.Mode == "contained" && status.StopConfirmed:
		view.State = "Interrompido por segurança"
		view.Tone = "warn"
		view.Message = "A retomada exige operação manual no host."
	case status.Mode == "contained":
		view.State = "Contenção não confirmada"
		view.Tone = "warn"
		view.Message = "O watchdog solicitou a interrupção, mas não confirmou o encerramento da distribuição de mídia. Verifique o host."
	case !status.StateValid:
		view.State = "Estado desconhecido"
		view.Tone = "warn"
		view.Message = "O estado persistido do watchdog é inválido. A contenção automática não pode ser confirmada."
	case status.CriticalPending > 0 && status.OldestAgeSeconds >= float64(status.ToleranceSeconds):
		view.State = "Tolerância excedida"
		view.Tone = "warn"
		view.Message = "Existem revogações críticas acima da tolerância. A contenção automática deve ocorrer; acompanhe o host."
	case status.CriticalPending > 0:
		view.State = "Revogações pendentes"
		view.Tone = "warn"
		view.Message = "Existem revogações críticas pendentes dentro da tolerância. A reconciliação seletiva continua."
	case status.RoutinePending > 0:
		view.State = "Operacional"
		view.Tone = "ok"
		view.Message = "Há encerramentos de sessões Web/dispositivo pendentes; eles não acionam a contenção global."
	default:
		view.State = "Operacional"
		view.Tone = "ok"
		view.Message = ""
	}
	return view
}

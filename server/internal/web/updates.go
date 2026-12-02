package web

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/livedock/livedock/server/internal/database"
	"github.com/livedock/livedock/server/internal/model"
	"github.com/livedock/livedock/server/internal/security"
	"github.com/livedock/livedock/server/internal/updates"
)

const (
	updateChannel             = model.UpdateChannelDefault
	maxReleaseNotesLength     = 4000
	updateAPIVersion          = 1
	updateDownloadContentType = "application/vnd.android.package-archive"
	maxUploadPreludeBytes     = 64 << 10
)

var errUpdateUploadCSRF = errors.New("token CSRF inválido")
var errUpdateValidationBusy = errors.New("já existem validações de APK em andamento; tente novamente")

type updateView struct {
	Update        model.AndroidUpdate
	UploadedLabel string
	PublishedDate string
	WithdrawnDate string
	ArchivedDate  string
	SizeLabel     string
	FileOK        bool
	CanPublish    bool
	CanWithdraw   bool
	CanArchive    bool
	CanDelete     bool
	StatusLabel   string
}

type updateAuditView struct {
	model.UpdateAudit
	CreatedLabel string
}

type updatePageData struct {
	Recommended   *updateView
	Updates       []updateView
	Audit         []updateAuditView
	DeviceSummary model.UpdateDeviceSummary
	MaxBytes      string
	UploadMessage string
	FileMissing   bool
}

type apiUpdate struct {
	ID           string     `json:"id"`
	Channel      string     `json:"channel"`
	PackageName  string     `json:"package"`
	VersionName  string     `json:"version_name"`
	VersionCode  int64      `json:"version_code"`
	SHA256       string     `json:"sha256"`
	SizeBytes    int64      `json:"size"`
	MinSDK       int        `json:"min_sdk"`
	TargetSDK    int        `json:"target_sdk"`
	ReleaseNotes string     `json:"release_notes"`
	Status       string     `json:"status"`
	PublishedAt  *time.Time `json:"published_at,omitempty"`
	DownloadPath string     `json:"download_path,omitempty"`
}

type apiAdminUpdate struct {
	apiUpdate
	FileName        string     `json:"file_name"`
	FileAvailable   bool       `json:"file_available"`
	MetadataSummary string     `json:"metadata_summary"`
	UploadedBy      string     `json:"uploaded_by"`
	UploadedAt      time.Time  `json:"uploaded_at"`
	WithdrawnAt     *time.Time `json:"withdrawn_at,omitempty"`
	ArchivedAt      *time.Time `json:"archived_at,omitempty"`
}

func (s *Server) handleUpdates(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	list, err := s.store.ListAndroidUpdates(r.Context())
	if err != nil {
		s.renderError(w, r, http.StatusInternalServerError, "Erro", "Não foi possível listar as atualizações.", "/")
		return
	}
	recommended, recErr := s.store.RecommendedAndroidUpdate(r.Context(), updateChannel)
	if recErr != nil && !errors.Is(recErr, database.ErrNotFound) {
		s.renderError(w, r, http.StatusInternalServerError, "Erro", "Não foi possível consultar a versão publicada.", "/")
		return
	}
	devices, err := s.store.ListDevices(r.Context())
	if err != nil {
		s.renderError(w, r, http.StatusInternalServerError, "Erro", "Não foi possível listar os dispositivos.", "/")
		return
	}
	audit, _ := s.store.ListUpdateAudit(r.Context(), 30)
	var published *model.AndroidUpdate
	if recErr == nil {
		published = &recommended
	}
	data := updatePageData{
		Updates:       make([]updateView, 0, len(list)),
		DeviceSummary: summarizeDeviceUpdates(devices, published),
		MaxBytes:      formatBytes(s.updatePolicy.MaxBytes),
		Audit:         make([]updateAuditView, 0, len(audit)),
	}
	if recErr == nil {
		view := s.toUpdateView(recommended)
		data.Recommended = &view
		data.FileMissing = !view.FileOK
	}
	for _, item := range list {
		data.Updates = append(data.Updates, s.toUpdateView(item))
	}
	for _, item := range audit {
		data.Audit = append(data.Audit, updateAuditView{UpdateAudit: item, CreatedLabel: item.CreatedAt.Format("02/01/2006 15:04")})
	}
	if r.URL.Query().Get("uploaded") != "" {
		data.UploadMessage = "APK recebido com estrutura e metadados básicos conferidos. Ele ainda não foi publicado; a assinatura será validada pelo Android."
	}
	page := pageData{
		Title: "Atualizações Android", User: user, CSRF: session.CSRFToken,
		Flash: flashMessage(r), Data: data, BodyClass: "updates-page",
	}
	s.render(w, "updates", page)
}

func (s *Server) toUpdateView(item model.AndroidUpdate) updateView {
	view := updateView{
		Update:      item,
		SizeLabel:   formatBytes(item.SizeBytes),
		FileOK:      s.artifactAvailable(item),
		StatusLabel: updateStatusLabel(item.Status),
	}
	view.UploadedLabel = item.UploadedAt.Format("02/01/2006 15:04")
	if item.PublishedAt != nil {
		view.PublishedDate = item.PublishedAt.Format("02/01/2006 15:04")
	}
	if item.WithdrawnAt != nil {
		view.WithdrawnDate = item.WithdrawnAt.Format("02/01/2006 15:04")
	}
	if item.ArchivedAt != nil {
		view.ArchivedDate = item.ArchivedAt.Format("02/01/2006 15:04")
	}
	view.CanPublish = (item.Status == model.UpdateStatusDraft || item.Status == model.UpdateStatusWithdrawn) && view.FileOK
	view.CanWithdraw = item.Status == model.UpdateStatusPublished
	view.CanArchive = item.Status == model.UpdateStatusDraft || item.Status == model.UpdateStatusWithdrawn
	view.CanDelete = item.Status != model.UpdateStatusPublished && item.PublishedAt == nil
	return view
}

func (s *Server) artifactAvailable(item model.AndroidUpdate) bool {
	if item.FileName == "" || !s.artifacts.Exists(item.FileName) {
		return false
	}
	file, info, err := s.artifacts.OpenStored(item.FileName)
	if err != nil {
		return false
	}
	file.Close()
	return info.Size() == item.SizeBytes
}

func updateStatusLabel(status string) string {
	switch status {
	case model.UpdateStatusDraft:
		return "rascunho"
	case model.UpdateStatusPublished:
		return "publicado"
	case model.UpdateStatusWithdrawn:
		return "retirado"
	case model.UpdateStatusArchived:
		return "arquivado"
	default:
		return status
	}
}

func summarizeDeviceUpdates(devices []model.DeviceSummary, recommended *model.AndroidUpdate) model.UpdateDeviceSummary {
	var summary model.UpdateDeviceSummary
	for _, device := range devices {
		if device.RevokedAt != nil {
			continue
		}
		summary.Active++
		switch model.ClassifyDeviceUpdate(device.Device, recommended) {
		case model.DeviceClassUnreported:
			summary.Unknown++
		case model.DeviceClassNoRelease:
			summary.NoRelease++
		case model.DeviceClassDevelopment:
			summary.Development++
		case model.DeviceClassUpToDate:
			summary.UpToDate++
		case model.DeviceClassSuperseded:
			summary.Superseded++
		case model.DeviceClassIncompatible:
			summary.Incompatible++
		default:
			summary.Outdated++
		}
	}
	return summary
}

func (s *Server) handleUpdateUpload(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	artifact, notes, err := s.receiveUpdateUpload(w, r, session, false)
	if err != nil {
		s.logger.Warn("Android update upload rejected", "actor", user.Username, "error", err)
		status := http.StatusBadRequest
		if errors.Is(err, errUpdateUploadCSRF) {
			status = http.StatusForbidden
		}
		s.renderError(w, r, status, "APK recusado", err.Error(), "/updates")
		return
	}
	created, err := s.persistUpdate(r, user, artifact, notes)
	if err != nil {
		s.renderError(w, r, http.StatusConflict, "APK não registrado", err.Error(), "/updates")
		return
	}
	s.logger.Info("Android update uploaded", "actor", user.Username, "update", created.ID,
		"version", created.VersionName, "version_code", created.VersionCode, "sha256", created.SHA256)
	http.Redirect(w, r, "/updates?uploaded=1", http.StatusSeeOther)
}

func (s *Server) handleUpdateNotes(w http.ResponseWriter, r *http.Request) {
	user, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil || !s.checkSessionCSRF(r, session, false) {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}
	notes, err := normalizeReleaseNotes(r.FormValue("release_notes"))
	if err != nil {
		s.renderError(w, r, http.StatusBadRequest, "Notas inválidas", err.Error(), "/updates")
		return
	}
	if err := s.store.UpdateAndroidUpdateNotes(r.Context(), r.PathValue("id"), notes); err != nil {
		s.renderError(w, r, http.StatusBadRequest, "Não foi possível salvar", "A versão não existe ou está arquivada.", "/updates")
		return
	}
	s.auditUpdate(r.Context(), user, r.PathValue("id"), "notes_updated", "Notas da versão atualizadas")
	http.Redirect(w, r, "/updates", http.StatusSeeOther)
}

func (s *Server) handleUpdatePublish(w http.ResponseWriter, r *http.Request) {
	s.handleUpdateAction(w, r, "publish")
}

func (s *Server) handleUpdateWithdraw(w http.ResponseWriter, r *http.Request) {
	s.handleUpdateAction(w, r, "withdraw")
}

func (s *Server) handleUpdateArchive(w http.ResponseWriter, r *http.Request) {
	s.handleUpdateAction(w, r, "archive")
}

func (s *Server) handleUpdateDelete(w http.ResponseWriter, r *http.Request) {
	s.handleUpdateAction(w, r, "delete")
}

func (s *Server) handleUpdateAction(w http.ResponseWriter, r *http.Request, action string) {
	user, session, ok := s.requireAdminHTML(w, r)
	if !ok {
		return
	}
	if err := r.ParseForm(); err != nil || !s.checkSessionCSRF(r, session, false) {
		http.Error(w, "invalid csrf token", http.StatusForbidden)
		return
	}
	id := r.PathValue("id")
	update, err := s.store.GetAndroidUpdate(r.Context(), id)
	if err != nil {
		s.renderError(w, r, http.StatusNotFound, "Atualização não encontrada", "A versão não existe.", "/updates")
		return
	}
	switch action {
	case "publish":
		if err := s.validateStoredUpdate(update); err != nil {
			s.renderError(w, r, http.StatusConflict, "Publicação recusada", err.Error(), "/updates")
			return
		}
		if _, err := s.store.PublishAndroidUpdate(r.Context(), id, s.now()); err != nil {
			s.renderError(w, r, http.StatusConflict, "Publicação recusada", "Somente um rascunho ou versão retirada pode ser publicado, e o VersionCode deve ser maior que o publicado. O arquivo precisa existir.", "/updates")
			return
		}
		s.auditUpdate(r.Context(), user, id, "published", "Versão publicada no canal default")
	case "withdraw":
		if _, err := s.store.WithdrawAndroidUpdate(r.Context(), id, s.now()); err != nil {
			s.renderError(w, r, http.StatusConflict, "Retirada recusada", "A versão não está publicada.", "/updates")
			return
		}
		s.auditUpdate(r.Context(), user, id, "withdrawn", "Versão retirada do canal default")
	case "archive":
		if _, err := s.store.ArchiveAndroidUpdate(r.Context(), id, s.now()); err != nil {
			s.renderError(w, r, http.StatusConflict, "Arquivamento recusado", "Somente rascunhos ou versões retiradas podem ser arquivados.", "/updates")
			return
		}
		s.auditUpdate(r.Context(), user, id, "archived", "Versão arquivada")
	case "delete":
		if err := s.store.DeleteAndroidUpdate(r.Context(), id); err != nil {
			s.renderError(w, r, http.StatusConflict, "Exclusão recusada", "Uma versão já publicada não pode ser excluída; arquive-a para preservar o histórico.", "/updates")
			return
		}
		if err := s.artifacts.Remove(update.FileName); err != nil {
			s.logger.Warn("remove Android update artifact", "update", id, "error", err)
		}
		s.auditUpdate(r.Context(), user, id, "deleted", "Metadados e arquivo não publicado excluídos")
	}
	http.Redirect(w, r, "/updates", http.StatusSeeOther)
}

func (s *Server) validateStoredUpdate(update model.AndroidUpdate) error {
	select {
	case s.updateSlots <- struct{}{}:
		defer func() { <-s.updateSlots }()
	default:
		return errUpdateValidationBusy
	}
	file, info, err := s.artifacts.OpenStored(update.FileName)
	if err != nil {
		return fmt.Errorf("o arquivo validado não está disponível: %w", err)
	}
	defer file.Close()
	if info.Size() != update.SizeBytes {
		return errors.New("o arquivo no armazenamento tem tamanho divergente")
	}
	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return errors.New("não foi possível verificar o arquivo armazenado")
	}
	if hex.EncodeToString(hasher.Sum(nil)) != update.SHA256 {
		return errors.New("o arquivo armazenado não corresponde ao SHA-256 validado")
	}
	if _, err := updates.VerifyFileWithDigest(s.artifactPathForVerify(update.FileName), update.SizeBytes, update.SHA256, s.updatePolicy); err != nil {
		return fmt.Errorf("a validação da estrutura ou integridade do arquivo armazenado falhou: %w", err)
	}
	return nil
}

// artifactPathForVerify returns the absolute path of a stored artifact. The
// name has already passed Storage's server-generated-name validation.
func (s *Server) artifactPathForVerify(name string) string {
	return filepath.Join(s.artifacts.Root(), name)
}

func (s *Server) persistUpdate(r *http.Request, user model.User, artifact updates.Artifact, notes string) (model.AndroidUpdate, error) {
	id, err := security.RandomID()
	if err != nil {
		return model.AndroidUpdate{}, errors.New("não foi possível gerar o identificador")
	}
	summary := fmt.Sprintf("estrutura e metadados básicos conferidos · minSdk %d · targetSdk %d · %s · assinatura não verificada pelo Server",
		artifact.MinSDK, artifact.TargetSDK, formatBytes(artifact.Size))
	update := model.AndroidUpdate{
		ID: id, Channel: updateChannel, PackageName: artifact.PackageName,
		VersionName: artifact.VersionName, VersionCode: artifact.VersionCode,
		SHA256:    artifact.SHA256,
		SizeBytes: artifact.Size, MinSDK: artifact.MinSDK, TargetSDK: artifact.TargetSDK,
		FileName: artifact.SHA256 + ".apk", ReleaseNotes: notes,
		Status: model.UpdateStatusDraft, MetadataSummary: summary,
		UploadedBy: user.ID, UploadedAt: s.now(),
	}
	if err := s.store.CreateAndroidUpdate(r.Context(), update); err != nil {
		if errors.Is(err, database.ErrConflict) {
			// The file is content-addressed. Keep it only when another update
			// already references the same SHA-256; otherwise remove the orphan
			// created by a duplicate VersionCode with different content.
			if _, lookupErr := s.store.GetAndroidUpdateBySHA(r.Context(), artifact.SHA256); errors.Is(lookupErr, database.ErrNotFound) {
				_ = s.artifacts.Remove(artifact.SHA256 + ".apk")
			}
			return model.AndroidUpdate{}, errors.New("já existe uma versão com este VersionCode ou um APK idêntico. Uploads idênticos não criam duplicatas.")
		}
		s.logger.Error("register Android update metadata", "error", err)
		return model.AndroidUpdate{}, errors.New("não foi possível registrar os metadados do APK")
	}
	s.auditUpdate(r.Context(), user, id, "uploaded", fmt.Sprintf("Rascunho %s (%d) com estrutura/metadados conferidos; origem confirmada pelo administrador", artifact.VersionName, artifact.VersionCode))
	return update, nil
}

func (s *Server) auditUpdate(ctx context.Context, user model.User, updateID, action, detail string) {
	_ = s.store.RecordUpdateAudit(ctx, model.UpdateAudit{
		UpdateID: updateID, ActorID: user.ID, ActorName: user.Username,
		Action: action, Detail: detail, CreatedAt: s.now(),
	})
}

type updateUploadBody struct {
	io.ReadCloser
	prelude        io.LimitedReader
	fileAuthorized bool
}

func (b *updateUploadBody) Read(p []byte) (int, error) {
	if b.fileAuthorized {
		return b.ReadCloser.Read(p)
	}
	return b.prelude.Read(p)
}

func (s *Server) receiveUpdateUpload(w http.ResponseWriter, r *http.Request, session model.Session, api bool) (updates.Artifact, string, error) {
	maxBytes := s.updatePolicy.MaxBytes
	bodyLimit := maxBytes + (1 << 20)
	if r.ContentLength > bodyLimit {
		return updates.Artifact{}, "", errors.New("o upload excede o limite configurado")
	}
	bounded := http.MaxBytesReader(w, r.Body, bodyLimit)
	body := &updateUploadBody{
		ReadCloser: bounded,
		prelude:    io.LimitedReader{R: bounded, N: maxUploadPreludeBytes},
	}
	r.Body = body
	reader, err := r.MultipartReader()
	if err != nil {
		return updates.Artifact{}, "", errors.New("envie o APK como multipart/form-data")
	}
	var token, notes string
	trustConfirmed := api && strings.EqualFold(strings.TrimSpace(r.Header.Get("X-LiveDock-Trust-Confirmed")), "true")
	seen := make(map[string]bool, 3)
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			return updates.Artifact{}, "", errors.New("selecione um APK")
		}
		if err != nil {
			return updates.Artifact{}, "", errors.New("upload interrompido")
		}
		field := part.FormName()
		if seen[field] || (field != "file" && part.FileName() != "") {
			return updates.Artifact{}, "", errors.New("campo de formulário inválido")
		}
		seen[field] = true
		switch field {
		case "csrf_token":
			value, readErr := io.ReadAll(io.LimitReader(part, 1025))
			if readErr != nil || len(value) > 1024 {
				return updates.Artifact{}, "", errUpdateUploadCSRF
			}
			token = string(value)
		case "release_notes":
			value, readErr := io.ReadAll(io.LimitReader(part, maxReleaseNotesLength*4+1))
			if readErr != nil || len(value) > maxReleaseNotesLength*4 {
				return updates.Artifact{}, "", errors.New("notas da versão grandes demais")
			}
			notes, err = normalizeReleaseNotes(string(value))
			if err != nil {
				return updates.Artifact{}, "", err
			}
		case "trust_confirmed":
			value, readErr := io.ReadAll(io.LimitReader(part, 17))
			if readErr != nil || len(value) > 16 {
				return updates.Artifact{}, "", errors.New("confirmação de origem inválida")
			}
			switch strings.ToLower(strings.TrimSpace(string(value))) {
			case "true", "on", "1", "yes":
				trustConfirmed = true
			}
		case "file":
			if !api && !security.ConstantTimeEqual(session.CSRFToken, token) {
				return updates.Artifact{}, "", errUpdateUploadCSRF
			}
			if !trustConfirmed {
				return updates.Artifact{}, "", errors.New("confirme que o APK possui origem confiável antes do arquivo")
			}
			select {
			case s.updateSlots <- struct{}{}:
				defer func() { <-s.updateSlots }()
			default:
				return updates.Artifact{}, "", errUpdateValidationBusy
			}
			reservation := maxBytes
			if r.ContentLength > 0 {
				reservation = min(reservation, r.ContentLength)
			}
			upload, err := s.artifacts.NewUpload(reservation)
			if err != nil {
				return updates.Artifact{}, "", err
			}
			defer upload.Abort()
			body.fileAuthorized = true
			if _, err := io.Copy(upload, part); err != nil {
				return updates.Artifact{}, "", fmt.Errorf("falha ao receber o APK: %w", err)
			}
			if _, err := reader.NextPart(); !errors.Is(err, io.EOF) {
				return updates.Artifact{}, "", errors.New("envie somente um APK e coloque os demais campos antes do arquivo")
			}
			sealed, err := upload.Seal()
			if err != nil {
				return updates.Artifact{}, "", errors.New("falha ao finalizar o arquivo temporário")
			}
			artifact, err := updates.VerifyFileWithDigest(sealed.TempPath, sealed.Size, sealed.SHA256, s.updatePolicy)
			if err != nil {
				return updates.Artifact{}, "", err
			}
			if _, err := s.artifacts.Commit(sealed); err != nil {
				return updates.Artifact{}, "", errors.New("não foi possível mover o APK validado para o armazenamento")
			}
			return artifact, notes, nil
		default:
			return updates.Artifact{}, "", errors.New("campo de formulário desconhecido")
		}
	}
}

func normalizeReleaseNotes(value string) (string, error) {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	value = strings.ReplaceAll(value, "\r", "\n")
	value = strings.TrimSpace(value)
	if len(value) > maxReleaseNotesLength {
		return "", fmt.Errorf("as notas da versão excedem %d caracteres", maxReleaseNotesLength)
	}
	for _, r := range value {
		if r == '\n' || r == '\t' {
			continue
		}
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return "", errors.New("as notas da versão contêm caracteres inválidos")
		}
	}
	return value, nil
}

func formatBytes(value int64) string {
	const (
		kib = 1024
		mib = 1024 * kib
	)
	if value >= mib {
		return fmt.Sprintf("%.1f MiB", float64(value)/mib)
	}
	if value >= kib {
		return fmt.Sprintf("%.1f KiB", float64(value)/kib)
	}
	return fmt.Sprintf("%d bytes", value)
}

func sanitizeDownloadName(update model.AndroidUpdate) string {
	version := strings.Map(func(r rune) rune {
		switch {
		case r >= '0' && r <= '9', r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r == '.', r == '-', r == '_':
			return r
		default:
			return '-'
		}
	}, update.VersionName)
	if len(version) > 64 {
		version = version[:64]
	}
	return "livedock-app-" + version + ".apk"
}

func toAPIUpdate(update model.AndroidUpdate) apiUpdate {
	return apiUpdate{
		ID: update.ID, Channel: update.Channel, PackageName: update.PackageName,
		VersionName: update.VersionName, VersionCode: update.VersionCode,
		SHA256:    update.SHA256,
		SizeBytes: update.SizeBytes, MinSDK: update.MinSDK, TargetSDK: update.TargetSDK,
		ReleaseNotes: update.ReleaseNotes, Status: update.Status, PublishedAt: update.PublishedAt,
		DownloadPath: "/api/v1/devices/updates/" + update.ID + "/download",
	}
}

func toAPIAdminUpdate(update model.AndroidUpdate) apiAdminUpdate {
	return apiAdminUpdate{
		apiUpdate: toAPIUpdate(update), FileName: update.FileName, MetadataSummary: update.MetadataSummary,
		UploadedBy: update.UploadedByName, UploadedAt: update.UploadedAt,
		WithdrawnAt: update.WithdrawnAt, ArchivedAt: update.ArchivedAt,
	}
}

// ---- Device API ----

func (s *Server) apiDeviceUpdates(w http.ResponseWriter, r *http.Request) {
	device, _, ok := s.authenticateDevice(w, r)
	if !ok {
		return
	}
	update, err := s.store.RecommendedAndroidUpdate(r.Context(), updateChannel)
	if errors.Is(err, database.ErrNotFound) {
		s.writeDeviceJSON(w, http.StatusOK, map[string]any{
			"api_version": deviceAPIVersion, "channel": updateChannel, "update": nil,
			"installed": deviceInstalled(device), "compatible": nil, "available": false,
			"reason": "no_published_update",
		})
		return
	}
	if err != nil {
		s.writeDeviceError(w, http.StatusInternalServerError, "internal_error", "Não foi possível consultar atualizações.")
		return
	}
	if !s.artifactAvailable(update) {
		s.logger.Error("published Android update artifact unavailable", "update", update.ID)
		s.writeDeviceJSON(w, http.StatusOK, map[string]any{
			"api_version": deviceAPIVersion, "channel": updateChannel, "update": nil,
			"installed": deviceInstalled(device), "compatible": nil, "available": false,
			"reason": "artifact_unavailable",
		})
		return
	}
	compatible := true
	if device.AndroidSDK > 0 {
		compatible = device.AndroidSDK >= update.MinSDK
	}
	available := device.InstalledVersionCode > 0 && update.VersionCode > device.InstalledVersionCode && compatible
	s.writeDeviceJSON(w, http.StatusOK, map[string]any{
		"api_version": deviceAPIVersion, "channel": updateChannel,
		"update": toAPIUpdate(update), "installed": deviceInstalled(device),
		"compatible": compatible, "available": available,
		"server": map[string]any{"version": s.cfg.Version, "time": s.now().UTC()},
	})
}

func deviceInstalled(device model.Device) map[string]any {
	return map[string]any{
		"version_name":    device.InstalledVersionName,
		"version_code":    device.InstalledVersionCode,
		"android_version": device.AndroidVersion,
		"android_sdk":     device.AndroidSDK,
	}
}

func (s *Server) apiDeviceUpdateStatus(w http.ResponseWriter, r *http.Request) {
	device, _, ok := s.authenticateDevice(w, r)
	if !ok {
		return
	}
	var input struct {
		InstalledVersionName string `json:"installed_version_name"`
		InstalledVersionCode int64  `json:"installed_version_code"`
		AndroidVersion       string `json:"android_version"`
		AndroidSDK           int    `json:"android_sdk"`
		State                string `json:"state"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	if input.InstalledVersionCode < 0 || input.InstalledVersionCode > 2_000_000_000 {
		s.writeDeviceError(w, http.StatusBadRequest, "invalid_version", "VersionCode inválido.")
		return
	}
	if len(input.InstalledVersionName) > 128 || sanitizeTelemetry(input.InstalledVersionName) != input.InstalledVersionName {
		s.writeDeviceError(w, http.StatusBadRequest, "invalid_version", "VersionName inválido.")
		return
	}
	if len(input.AndroidVersion) > 64 || sanitizeTelemetry(input.AndroidVersion) != input.AndroidVersion {
		s.writeDeviceError(w, http.StatusBadRequest, "invalid_telemetry", "Versão do Android inválida.")
		return
	}
	if input.AndroidSDK < 0 || input.AndroidSDK > 1000 {
		s.writeDeviceError(w, http.StatusBadRequest, "invalid_telemetry", "SDK do Android inválido.")
		return
	}
	recommended, recErr := s.store.RecommendedAndroidUpdate(r.Context(), updateChannel)
	status := model.DeviceUpdateUnknown
	if recErr == nil && input.InstalledVersionCode > 0 {
		switch {
		case input.InstalledVersionCode >= recommended.VersionCode:
			status = model.DeviceUpdateUpToDate
		case input.AndroidSDK > 0 && input.AndroidSDK < recommended.MinSDK:
			status = model.DeviceUpdateIncompatible
		default:
			status = model.DeviceUpdateAvailable
		}
	}
	if input.InstalledVersionCode == 0 {
		status = model.DeviceUpdateNotReported
	}
	now := s.now()
	if err := s.store.SetDeviceUpdateState(r.Context(), device.ID, input.InstalledVersionName,
		input.InstalledVersionCode, input.AndroidVersion, input.AndroidSDK, status, now, now); err != nil {
		if errors.Is(err, database.ErrNotFound) {
			s.writeDeviceError(w, http.StatusUnauthorized, "device_revoked", "Dispositivo revogado.")
			return
		}
		s.writeDeviceError(w, http.StatusInternalServerError, "internal_error", "Não foi possível registrar o estado do APP.")
		return
	}
	response := map[string]any{
		"api_version": deviceAPIVersion, "channel": updateChannel, "status": status,
		"installed": map[string]any{
			"version_name": input.InstalledVersionName, "version_code": input.InstalledVersionCode,
			"android_version": input.AndroidVersion, "android_sdk": input.AndroidSDK,
		},
	}
	if recErr == nil && s.artifactAvailable(recommended) {
		response["update"] = toAPIUpdate(recommended)
	}
	s.writeDeviceJSON(w, http.StatusOK, response)
}

func sanitizeTelemetry(value string) string {
	for _, r := range value {
		if unicode.IsControl(r) {
			return ""
		}
	}
	return value
}

func (s *Server) apiDeviceUpdateDownload(w http.ResponseWriter, r *http.Request) {
	device, _, ok := s.authenticateDevice(w, r)
	if !ok {
		return
	}
	update, err := s.store.GetAndroidUpdate(r.Context(), r.PathValue("id"))
	if err != nil {
		s.writeDeviceError(w, http.StatusNotFound, "update_not_found", "Atualização não encontrada.")
		return
	}
	if update.Status != model.UpdateStatusPublished {
		s.writeDeviceError(w, http.StatusGone, "update_withdrawn", "Esta atualização não está publicada.")
		return
	}
	recommended, recErr := s.store.RecommendedAndroidUpdate(r.Context(), update.Channel)
	if recErr != nil || recommended.ID != update.ID {
		s.writeDeviceError(w, http.StatusGone, "update_withdrawn", "Esta atualização não é mais a versão recomendada.")
		return
	}
	if device.AndroidSDK > 0 && device.AndroidSDK < update.MinSDK {
		s.writeDeviceError(w, http.StatusConflict, "incompatible", "Esta atualização não é compatível com o Android do dispositivo.")
		return
	}
	file, info, err := s.artifacts.OpenStored(update.FileName)
	if file != nil {
		defer file.Close()
	}
	if err != nil || info.Size() != update.SizeBytes {
		s.logger.Error("Android update artifact unavailable for download", "update", update.ID, "error", err)
		s.writeDeviceError(w, http.StatusServiceUnavailable, "artifact_unavailable", "O APK não está disponível no servidor.")
		return
	}
	if ok, err := s.verifyStoredFile(update, file); err != nil || !ok {
		s.logger.Error("Android update artifact failed integrity check", "update", update.ID, "error", err)
		s.writeDeviceError(w, http.StatusServiceUnavailable, "artifact_inconsistent", "O APK armazenado não corresponde aos metadados.")
		return
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		s.writeDeviceError(w, http.StatusInternalServerError, "internal_error", "Não foi possível ler o APK.")
		return
	}
	w.Header().Set("Content-Type", updateDownloadContentType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": sanitizeDownloadName(update)}))
	w.Header().Set("Cache-Control", "no-store, private, max-age=0")
	w.Header().Set("X-Checksum-SHA256", update.SHA256)
	w.Header().Set("X-Content-SHA256", update.SHA256)
	w.Header().Set("X-LiveDock-Update-Version", update.VersionName)
	w.Header().Set("Accept-Ranges", "bytes")
	counter := &countingWriter{ResponseWriter: w}
	start := time.Now()
	http.ServeContent(counter, r, sanitizeDownloadName(update), info.ModTime(), file)
	s.logger.Info("Android update downloaded", "update", update.ID, "device", device.ID,
		"status", counter.status, "bytes", counter.bytes, "duration_ms", time.Since(start).Milliseconds())
}

type countingWriter struct {
	http.ResponseWriter
	status int
	bytes  int64
}

func (w *countingWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *countingWriter) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(data)
	w.bytes += int64(n)
	return n, err
}

// verifyStoredFile rehashes the artifact on every GET, HEAD and Range request.
func (s *Server) verifyStoredFile(update model.AndroidUpdate, file *os.File) (bool, error) {
	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return false, err
	}
	return hex.EncodeToString(hasher.Sum(nil)) == update.SHA256, nil
}

// ---- Admin JSON API ----

func (s *Server) apiAdminUpdates(w http.ResponseWriter, r *http.Request) {
	user, _, ok := s.apiSession(w, r)
	if !ok {
		return
	}
	if user.Role != "admin" {
		writeAPIError(w, http.StatusForbidden, "forbidden", "Acesso restrito.")
		return
	}
	list, err := s.store.ListAndroidUpdates(r.Context())
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "internal_error", "Não foi possível listar atualizações.")
		return
	}
	out := make([]apiAdminUpdate, 0, len(list))
	for _, item := range list {
		view := toAPIAdminUpdate(item)
		view.FileAvailable = s.artifactAvailable(item)
		out = append(out, view)
	}
	recommended, recErr := s.store.RecommendedAndroidUpdate(r.Context(), updateChannel)
	var recommendedOut *apiUpdate
	if recErr == nil {
		value := toAPIUpdate(recommended)
		recommendedOut = &value
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"api_version": deviceAPIVersion, "channel": updateChannel,
		"updates": out, "recommended": recommendedOut,
		"limits": map[string]any{"max_bytes": s.updatePolicy.MaxBytes, "concurrency": cap(s.updateSlots)},
	})
}

func (s *Server) apiAdminUpdateUpload(w http.ResponseWriter, r *http.Request) {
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
	artifact, notes, err := s.receiveUpdateUpload(w, r, session, true)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_update", err.Error())
		return
	}
	created, err := s.persistUpdate(r, user, artifact, notes)
	if err != nil {
		writeAPIError(w, http.StatusConflict, "update_conflict", err.Error())
		return
	}
	s.logger.Info("Android update uploaded via API", "actor", user.Username, "update", created.ID)
	response := toAPIAdminUpdate(created)
	response.FileAvailable = s.artifactAvailable(created)
	writeJSON(w, http.StatusCreated, map[string]any{"update": response})
}

func (s *Server) apiAdminUpdateNotes(w http.ResponseWriter, r *http.Request) {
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
		ReleaseNotes string `json:"release_notes"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	notes, err := normalizeReleaseNotes(input.ReleaseNotes)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "invalid_notes", err.Error())
		return
	}
	if err := s.store.UpdateAndroidUpdateNotes(r.Context(), r.PathValue("id"), notes); err != nil {
		writeAPIError(w, http.StatusNotFound, "not_found", "Atualização não encontrada ou arquivada.")
		return
	}
	s.auditUpdate(r.Context(), user, r.PathValue("id"), "notes_updated", "Notas da versão atualizadas")
	update, _ := s.store.GetAndroidUpdate(r.Context(), r.PathValue("id"))
	writeJSON(w, http.StatusOK, map[string]any{"update": toAPIAdminUpdate(update)})
}

func (s *Server) apiAdminUpdatePublish(w http.ResponseWriter, r *http.Request) {
	s.apiAdminUpdateAction(w, r, "publish")
}

func (s *Server) apiAdminUpdateWithdraw(w http.ResponseWriter, r *http.Request) {
	s.apiAdminUpdateAction(w, r, "withdraw")
}

func (s *Server) apiAdminUpdateArchive(w http.ResponseWriter, r *http.Request) {
	s.apiAdminUpdateAction(w, r, "archive")
}

func (s *Server) apiAdminUpdateDelete(w http.ResponseWriter, r *http.Request) {
	s.apiAdminUpdateAction(w, r, "delete")
}

func (s *Server) apiAdminUpdateAction(w http.ResponseWriter, r *http.Request, action string) {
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
	id := r.PathValue("id")
	update, err := s.store.GetAndroidUpdate(r.Context(), id)
	if err != nil {
		writeAPIError(w, http.StatusNotFound, "not_found", "Atualização não encontrada.")
		return
	}
	var result model.AndroidUpdate
	switch action {
	case "publish":
		if err := s.validateStoredUpdate(update); err != nil {
			writeAPIError(w, http.StatusConflict, "invalid_artifact", err.Error())
			return
		}
		result, err = s.store.PublishAndroidUpdate(r.Context(), id, s.now())
	case "withdraw":
		result, err = s.store.WithdrawAndroidUpdate(r.Context(), id, s.now())
	case "archive":
		result, err = s.store.ArchiveAndroidUpdate(r.Context(), id, s.now())
	case "delete":
		err = s.store.DeleteAndroidUpdate(r.Context(), id)
		if err == nil {
			if removeErr := s.artifacts.Remove(update.FileName); removeErr != nil {
				s.logger.Warn("remove Android update artifact", "update", id, "error", removeErr)
			}
			s.auditUpdate(r.Context(), user, id, "deleted", "Metadados e arquivo não publicado excluídos")
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	if err != nil {
		writeAPIError(w, http.StatusConflict, "invalid_transition", "A operação não é permitida no estado atual.")
		return
	}
	auditAction := map[string]string{
		"publish": "published", "withdraw": "withdrawn", "archive": "archived",
	}[action]
	s.auditUpdate(r.Context(), user, id, auditAction, "Ação administrativa via API")
	writeJSON(w, http.StatusOK, map[string]any{"update": toAPIAdminUpdate(result)})
}

package gateway

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/livedock/livedock/server/internal/database"
)

var mediaProtocols = [...]string{"rtspsessions", "hlssessions", "webrtcsessions"}

const (
	controlInterval = 5 * time.Second
	controlTimeout  = 1500 * time.Millisecond
	sessionSettle   = 15 * time.Second
)

type ControlStatus struct {
	CheckedAt        time.Time
	UnavailableSince time.Time
	Available        bool
}

func (r *Reconciler) ControlStatus() ControlStatus {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.control
}

func (r *Reconciler) probeControl(ctx context.Context, now time.Time) bool {
	probe, cancel := context.WithTimeout(ctx, controlTimeout)
	err := r.client.Ping(probe)
	cancel()
	if ctx.Err() != nil {
		return false
	}
	r.mu.Lock()
	previous := r.control
	r.control.CheckedAt = now
	r.control.Available = err == nil
	if err == nil {
		r.control.UnavailableSince = time.Time{}
	} else if previous.UnavailableSince.IsZero() {
		r.control.UnavailableSince = now
	}
	r.mu.Unlock()
	switch {
	case err != nil && previous.UnavailableSince.IsZero():
		r.logger.Warn("control API unavailable")
	case err == nil && !previous.UnavailableSince.IsZero():
		r.logger.Info("control API recovered", "outage", now.Sub(previous.UnavailableSince))
		r.Trigger()
	}
	return err == nil
}

func (r *Reconciler) runMedia(ctx context.Context) {
	ticker := time.NewTicker(controlInterval)
	defer ticker.Stop()
	var nextAudit time.Time
	var nextExpiry time.Time
	var hadPending, hadStoreError, hadExpiryError bool
	for ctx.Err() == nil {
		now := time.Now()
		up := r.probeControl(ctx, now)
		work, cancel := context.WithTimeout(ctx, 4*time.Second)
		if !now.Before(nextExpiry) {
			expiryCtx, expiryCancel := context.WithTimeout(work, 500*time.Millisecond)
			err := r.store.DeleteExpiredSessions(expiryCtx, now)
			if err != nil && !hadExpiryError && ctx.Err() == nil {
				r.logger.Warn("could not persist expired web session revocations")
			}
			hadExpiryError = err != nil
			expiryCancel()
			nextExpiry = now.Add(30 * time.Second)
		}
		// The inexpensive aggregate also observes newly committed revocations
		// while the Control API is offline.
		count, _, err := r.store.MediaRevocationSummary(work)
		if err == nil && ctx.Err() == nil {
			if count > 0 && !hadPending {
				r.logger.Warn("media revocations pending", "scopes", count)
			}
			hadPending = count > 0
			if count > 0 || (up && !now.Before(nextAudit)) {
				audit := up && !now.Before(nextAudit)
				err = r.processMedia(work, now, up, audit)
				if audit {
					nextAudit = now.Add(30 * time.Second)
				}
			}
		}
		cancel()
		if ctx.Err() == nil && err != nil && !hadStoreError {
			r.logger.Warn("media revocation reconciliation could not record progress")
		}
		hadStoreError = err != nil
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

type mediaScope struct{ kind, subject, path string }

func (r *Reconciler) processMedia(ctx context.Context, now time.Time, up, audit bool) error {
	pending, err := r.store.PendingMediaRevocations(ctx)
	if err != nil {
		return err
	}
	index := make(map[mediaScope]int, len(pending))
	outcomes := make([]string, len(pending))
	for i, item := range pending {
		index[mediaScope{item.Kind, item.Subject, item.Path}] = i
	}
	if !up {
		for i := range outcomes {
			outcomes[i] = "control_unavailable"
		}
	} else {
		r.scanMedia(ctx, pending, index, outcomes, audit)
	}

	var results []database.MediaRevocationResult
	failed := 0
	for i, item := range pending {
		result := outcomes[i]
		if result == "" {
			result = "clean_once"
			if item.LastResult == "clean_once" && !now.Before(item.Cutoff.Add(sessionSettle+time.Millisecond)) {
				result = "confirmed_absent"
			}
		}
		if result == "list_failed" || result == "kick_failed" || result == "session_unverified" || result == "still_present" {
			if item.LastResult != result {
				failed++
			}
		}
		if result != "control_unavailable" || item.LastResult != result {
			results = append(results, database.MediaRevocationResult{MediaRevocation: item, Result: result})
		}
	}
	completed, err := r.store.SaveMediaRevocationResults(ctx, now, results)
	if err != nil {
		return err
	}
	if failed > 0 {
		r.logger.Warn("media session closure not confirmed", "scopes", failed)
	}
	if completed > 0 {
		r.logger.Info("media revocation reconciliation confirmed absence", "scopes", completed)
	}
	return nil
}

func (r *Reconciler) scanMedia(ctx context.Context, pending []database.MediaRevocation, index map[mediaScope]int, outcomes []string, audit bool) {
	r.mu.RLock()
	validator := r.sessionValidator
	r.mu.RUnlock()
	for _, protocol := range mediaProtocols {
		if !audit && !slices.ContainsFunc(pending, func(item database.MediaRevocation) bool {
			return scopeUsesProtocol(item, protocol)
		}) {
			continue
		}
		// Leave time for other transports and for SQLite even if one API
		// endpoint hangs after an otherwise successful health probe.
		work, cancel := context.WithTimeout(ctx, time.Second)
		sessions, err := r.client.ListSessions(work, protocol)
		if err != nil {
			for i, item := range pending {
				if scopeUsesProtocol(item, protocol) {
					outcomes[i] = "list_failed"
				}
			}
			cancel()
			continue
		}
		for _, session := range sessions {
			if session.User == "" || !strings.HasPrefix(session.Path, "livedock-") {
				continue
			}
			matches := matchingScopes(protocol, session, index)
			var revoked [8]int
			total := 0
			for _, i := range matches {
				if i < 0 {
					continue
				}
				matched, err := r.sessionRevoked(work, session, pending[i])
				if err != nil {
					setOutcome(outcomes, i, "session_unverified")
				} else if matched {
					revoked[total] = i
					total++
					if pending[i].LastResult == "awaiting_confirmation" || pending[i].LastResult == "still_present" {
						setOutcome(outcomes, i, "still_present")
					} else {
						setOutcome(outcomes, i, "awaiting_confirmation")
					}
				}
			}
			kick := total > 0
			if !kick && audit && validator != nil {
				allowed, err := validator(work, protocol, session)
				kick = err == nil && !allowed
			}
			if kick {
				err := r.client.KickSession(work, protocol, session.ID)
				if err != nil && !errors.Is(err, ErrNotFound) {
					for _, i := range revoked[:total] {
						setOutcome(outcomes, i, "kick_failed")
					}
				}
			}
		}
		cancel()
	}
}

func scopeUsesProtocol(scope database.MediaRevocation, protocol string) bool {
	if scope.Kind == "protocol" {
		return scope.Subject == protocol
	}
	return protocol != "rtspsessions" || scope.Kind != "web_restart" && scope.Kind != "web_grant"
}

func (r *Reconciler) sessionRevoked(ctx context.Context, session Session, scope database.MediaRevocation) (bool, error) {
	if scope.Kind == "web_grant" || scope.Kind == "protocol" {
		return true, nil
	}
	if !session.Created.IsZero() && !session.Created.Before(scope.Cutoff.Add(time.Millisecond)) {
		return false, nil
	}
	if strings.HasPrefix(strings.TrimSpace(session.User), "pb_") {
		active, err := r.store.MediaGrantActive(ctx, session.User)
		if err != nil || active {
			return false, err
		}
	} else {
		admitted, err := r.store.MediaAdmittedAfter(ctx, session.ID, scope)
		if err != nil || admitted {
			return false, err
		}
	}
	if session.Created.IsZero() {
		return false, errors.New("session creation time unknown")
	}
	return true, nil
}

func setOutcome(outcomes []string, i int, result string) {
	switch outcomes[i] {
	case "", "awaiting_confirmation", "still_present":
		outcomes[i] = result
	}
}

func matchingScopes(protocol string, session Session, index map[mediaScope]int) [8]int {
	result := [8]int{-1, -1, -1, -1, -1, -1, -1, -1}
	n := 0
	add := func(kind, subject, path string) {
		if i, ok := index[mediaScope{kind, subject, path}]; ok {
			result[n] = i
			n++
		}
	}
	user := strings.TrimSpace(session.User)
	add("protocol", protocol, "")
	switch {
	case strings.HasPrefix(user, "pb_"):
		if protocol != "rtspsessions" {
			add("web_grant", user, session.Path)
			add("web_restart", "", "")
		}
	case strings.HasPrefix(user, "dev#"):
		add("device", user, "")
		add("device_credential", user, "")
	default:
		user = strings.ToLower(user)
		add("account", user, "")
	}
	add("permission", user, session.Path)
	add("camera", "", session.Path)
	add("stream", "", session.Path)
	if base, ok := strings.CutSuffix(session.Path, "-sub"); ok {
		add("permission", user, base)
		add("camera", "", base)
	}
	return result
}

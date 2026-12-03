package database

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/livedock/livedock/server/internal/model"
)

// The trigger runs in the same SQLite transaction as the authorization change,
// including changes made by the offline password recovery tool.
func mediaSecurityMigration() string {
	const now = `CAST(unixepoch('subsec') * 1000 AS INTEGER)`
	enqueue := func(kind, subject, path, from string) string {
		return `INSERT INTO media_revocations(kind, subject, path, oldest, cutoff)
SELECT '` + kind + `', ` + subject + `, ` + path + `, ` + now + `, ` + now + ` ` + from + `
ON CONFLICT(kind, subject, path) DO UPDATE SET
    cutoff = max(cutoff, excluded.cutoff), revision = revision + 1, last_result = 'pending';`
	}
	const streamPath = `CASE WHEN OLD.role = 'SUB' AND EXISTS (
        SELECT 1 FROM camera_streams WHERE camera_id = c.id AND role = 'MAIN' AND enabled = 1)
        THEN c.path || '-sub' ELSE c.path END`
	streamChange := func(topology string) string {
		const camera = `FROM cameras c WHERE c.id = OLD.camera_id AND c.enabled = 1`
		const subPresent = ` AND OLD.role = 'MAIN' AND EXISTS (
            SELECT 1 FROM camera_streams WHERE camera_id = c.id AND role = 'SUB' AND enabled = 1)`
		return enqueue("stream", "''", streamPath, camera) +
			enqueue("stream", "''", "c.path || '-sub'", camera+subPresent+topology) +
			`DELETE FROM media_grants WHERE camera_id = OLD.camera_id AND path IN (
    SELECT ` + streamPath + ` ` + camera + `
    UNION ALL
    SELECT c.path || '-sub' ` + camera + subPresent + topology + `);`
	}
	return `
CREATE TABLE media_revocations (
    kind TEXT NOT NULL,
    subject TEXT NOT NULL,
    path TEXT NOT NULL,
    oldest INTEGER NOT NULL,
    cutoff INTEGER NOT NULL,
    revision INTEGER NOT NULL DEFAULT 1,
    last_attempt INTEGER,
    last_result TEXT NOT NULL DEFAULT 'pending',
    PRIMARY KEY (kind, subject, path)
) WITHOUT ROWID;
CREATE TRIGGER limit_media_revocations AFTER INSERT ON media_revocations
WHEN NEW.kind <> 'web_restart' AND (SELECT count(*) FROM media_revocations) > 16385
BEGIN SELECT RAISE(ABORT, 'pending media revocation capacity reached'); END;
` + enqueue("web_restart", "''", "''", "WHERE EXISTS (SELECT 1 FROM gateway_paths) OR EXISTS (SELECT 1 FROM sessions)") + `

CREATE TABLE media_admissions (
    id TEXT NOT NULL,
    kind TEXT NOT NULL,
    subject TEXT NOT NULL,
    path TEXT NOT NULL,
    revision INTEGER NOT NULL,
    PRIMARY KEY (id, kind, subject, path),
    FOREIGN KEY (kind, subject, path) REFERENCES media_revocations(kind, subject, path) ON DELETE CASCADE
) WITHOUT ROWID;
CREATE INDEX idx_media_admissions_scope ON media_admissions(kind, subject, path);
CREATE TRIGGER limit_media_admissions AFTER INSERT ON media_admissions
WHEN (SELECT count(*) FROM media_admissions) > 65536
BEGIN SELECT RAISE(ABORT, 'media admission tracking capacity reached'); END;
CREATE TRIGGER reset_media_admissions AFTER UPDATE OF revision ON media_revocations BEGIN
    DELETE FROM media_admissions WHERE kind = OLD.kind AND subject = OLD.subject AND path = OLD.path;
END;

CREATE TABLE media_grants (
    id TEXT PRIMARY KEY,
    session_hash TEXT NOT NULL REFERENCES sessions(token_hash) ON DELETE CASCADE,
    user_id TEXT NOT NULL,
    camera_id TEXT NOT NULL,
    path TEXT NOT NULL
) WITHOUT ROWID;
CREATE INDEX idx_media_grants_session ON media_grants(session_hash);
CREATE INDEX idx_media_grants_camera ON media_grants(camera_id);
CREATE INDEX idx_media_grants_user_camera ON media_grants(user_id, camera_id);
CREATE TRIGGER limit_media_grants AFTER INSERT ON media_grants
WHEN (SELECT count(*) FROM media_grants) > 8192
BEGIN SELECT RAISE(ABORT, 'media grant tracking capacity reached'); END;

CREATE TRIGGER retire_media_grant AFTER DELETE ON media_grants
WHEN NOT EXISTS (SELECT 1 FROM settings WHERE key = 'media_grant_reset')
BEGIN
    ` + enqueue("web_grant", "OLD.id", "OLD.path", "WHERE 1") + `
END;

CREATE TRIGGER revoke_media_user AFTER UPDATE OF username, password_hash, role, disabled ON users
WHEN NEW.username IS NOT OLD.username OR NEW.password_hash IS NOT OLD.password_hash
     OR NEW.role IS NOT OLD.role OR (NEW.disabled = 1 AND OLD.disabled = 0)
BEGIN
    ` + enqueue("account", "lower(OLD.username)", "''", "WHERE 1") + `
    DELETE FROM sessions WHERE user_id = OLD.id;
    UPDATE devices SET revoked_at = unixepoch()
    WHERE user_id = OLD.id AND revoked_at IS NULL AND NEW.disabled = 1;
END;

CREATE TRIGGER revoke_media_admin_paths AFTER UPDATE OF role ON users
WHEN OLD.role = 'admin' AND NEW.role = 'viewer' AND NEW.disabled = 0
BEGIN
    ` + enqueue("permission", "d.playback_user", "c.path", `FROM devices d CROSS JOIN cameras c
    WHERE d.user_id = OLD.id AND d.revoked_at IS NULL AND c.enabled = 1 AND NOT EXISTS (
        SELECT 1 FROM camera_permissions p WHERE p.user_id = OLD.id AND p.camera_id = c.id AND p.can_read = 1)`) + `
END;

CREATE TRIGGER delete_media_user BEFORE DELETE ON users BEGIN
    ` + enqueue("account", "lower(OLD.username)", "''", "WHERE 1") + `
END;

CREATE TRIGGER revoke_media_device AFTER UPDATE OF revoked_at, playback_password_hash ON devices
WHEN (OLD.revoked_at IS NULL AND NEW.revoked_at IS NOT NULL)
     OR OLD.playback_password_hash IS NOT NEW.playback_password_hash
BEGIN
    ` + enqueue("device", "OLD.playback_user", "''", "WHERE 1") + `
END;

CREATE TRIGGER delete_media_device BEFORE DELETE ON devices WHEN OLD.revoked_at IS NULL BEGIN
    ` + enqueue("device", "OLD.playback_user", "''", "WHERE 1") + `
END;

CREATE TRIGGER revoke_media_permission AFTER DELETE ON camera_permissions
WHEN OLD.can_read = 1 AND EXISTS (SELECT 1 FROM users WHERE id = OLD.user_id AND role = 'viewer')
BEGIN
    ` + enqueue("permission", "lower(u.username)", "c.path", `FROM users u CROSS JOIN cameras c
    WHERE u.id = OLD.user_id AND c.id = OLD.camera_id`) + `
    ` + enqueue("permission", "d.playback_user", "c.path", `FROM devices d CROSS JOIN cameras c
    WHERE d.user_id = OLD.user_id AND d.revoked_at IS NULL AND c.id = OLD.camera_id`) + `
    DELETE FROM media_grants WHERE user_id = OLD.user_id AND camera_id = OLD.camera_id;
END;

CREATE TRIGGER disable_media_camera AFTER UPDATE OF enabled ON cameras
WHEN OLD.enabled = 1 AND NEW.enabled = 0 BEGIN
    ` + enqueue("camera", "''", "OLD.path", "WHERE 1") + `
    DELETE FROM media_grants WHERE camera_id = OLD.id;
END;

CREATE TRIGGER delete_media_camera BEFORE DELETE ON cameras BEGIN
    ` + enqueue("camera", "''", "OLD.path", "WHERE 1") + `
    DELETE FROM media_grants WHERE camera_id = OLD.id;
END;

CREATE TRIGGER update_media_stream AFTER UPDATE OF url_enc, username_enc, password_enc, enabled ON camera_streams
WHEN (OLD.enabled = 1 AND (NEW.enabled = 0 OR NEW.url_enc IS NOT OLD.url_enc
     OR NEW.username_enc IS NOT OLD.username_enc OR NEW.password_enc IS NOT OLD.password_enc))
     OR (OLD.role = 'MAIN' AND OLD.enabled = 0 AND NEW.enabled = 1 AND EXISTS (
         SELECT 1 FROM camera_streams WHERE camera_id = OLD.camera_id AND role = 'SUB' AND enabled = 1))
BEGIN
    ` + streamChange(" AND NEW.enabled = 0") + `
END;

CREATE TRIGGER delete_media_stream AFTER DELETE ON camera_streams WHEN OLD.enabled = 1 BEGIN
    ` + streamChange("") + `
END;

-- The base path can change from SUB-only to MAIN when MAIN is added.
CREATE TRIGGER add_media_main AFTER INSERT ON camera_streams
WHEN NEW.role = 'MAIN' AND NEW.enabled = 1
    AND EXISTS (SELECT 1 FROM camera_streams WHERE camera_id = NEW.camera_id AND role = 'SUB' AND enabled = 1)
BEGIN
    ` + enqueue("stream", "''", "c.path", "FROM cameras c WHERE c.id = NEW.camera_id AND c.enabled = 1") + `
    DELETE FROM media_grants WHERE camera_id = NEW.camera_id AND path = (SELECT path FROM cameras WHERE id = NEW.camera_id);
END;`
}

type MediaRevocation struct {
	Kind, Subject, Path, Severity string
	Oldest, Cutoff                time.Time
	Revision                      int64
	LastResult                    string
}

func (s *Store) PendingMediaRevocations(ctx context.Context) ([]MediaRevocation, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT kind, subject, path, severity, oldest, cutoff, revision, last_result
        FROM media_revocations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var pending []MediaRevocation
	for rows.Next() {
		var item MediaRevocation
		var oldest, cutoff int64
		if err := rows.Scan(&item.Kind, &item.Subject, &item.Path, &item.Severity, &oldest, &cutoff,
			&item.Revision, &item.LastResult); err != nil {
			return nil, err
		}
		item.Oldest, item.Cutoff = time.UnixMilli(oldest), time.UnixMilli(cutoff)
		pending = append(pending, item)
	}
	return pending, rows.Err()
}

func (s *Store) MediaRevocationSummary(ctx context.Context) (int, time.Time, error) {
	var count int
	var oldest sql.NullInt64
	err := s.db.QueryRowContext(ctx, `SELECT count(*), min(oldest) FROM media_revocations`).Scan(&count, &oldest)
	if !oldest.Valid {
		return count, time.Time{}, err
	}
	return count, time.UnixMilli(oldest.Int64), err
}

type MediaRevocationCounts struct {
	Total, Critical, Routine int
	OldestCritical           time.Time
}

// Critical scopes represent access changes whose established sessions must
// not survive a control-plane failure. Routine scopes (browser grants and
// device credential renewal) still need closure but do not justify a global
// media stop.
func (s *Store) MediaRevocationCounts(ctx context.Context) (MediaRevocationCounts, error) {
	var counts MediaRevocationCounts
	var oldest sql.NullInt64
	err := s.db.QueryRowContext(ctx, `SELECT count(*),
        coalesce(sum(CASE WHEN severity = 'critical' THEN 1 ELSE 0 END), 0),
        coalesce(sum(CASE WHEN severity = 'routine' THEN 1 ELSE 0 END), 0),
        min(CASE WHEN severity = 'critical' THEN oldest END)
        FROM media_revocations`).Scan(&counts.Total, &counts.Critical, &counts.Routine, &oldest)
	if oldest.Valid {
		counts.OldestCritical = time.UnixMilli(oldest.Int64)
	}
	return counts, err
}

type MediaRevocationResult struct {
	MediaRevocation
	Result string
}

// AdmitMediaRead is the final authorization check after password verification.
// When a scope is pending, a MediaMTX ID authorized under the current revision
// must not be kicked just because its transport allocated the ID earlier.
func (s *Store) AdmitMediaRead(ctx context.Context, id string, user model.User, device *model.Device, camera model.Camera, path string) (bool, error) {
	return s.admitMediaRead(ctx, id, user, device, camera, path, "", false)
}

func (s *Store) AdmitProtocolRead(ctx context.Context, id string, user model.User, device *model.Device, camera model.Camera, path, group string) (bool, error) {
	return s.admitMediaRead(ctx, id, user, device, camera, path, group, device != nil && group == "hlssessions")
}

func (s *Store) admitMediaRead(ctx context.Context, id string, user model.User, device *model.Device, camera model.Camera, path, group string, deviceHLS bool) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	if group != "" {
		if allowed, err := mediaProtocolAllowed(ctx, tx, group); err != nil || !allowed {
			return false, err
		}
	}
	subject, kind := strings.ToLower(user.Username), "account"
	deviceID, hash := "", user.PasswordHash
	if device != nil {
		subject, kind = device.PlaybackUser, "device"
		deviceID, hash = device.ID, device.PlaybackPasswordHash
		if deviceHLS {
			hash = device.APITokenHash
		}
	}
	var allowed bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(
        SELECT 1 FROM users u CROSS JOIN cameras c
        WHERE u.id = ? AND c.id = ? AND u.disabled = 0 AND c.enabled = 1
          AND (u.role = 'admin' OR EXISTS (SELECT 1 FROM camera_permissions p
            WHERE p.user_id = u.id AND p.camera_id = c.id AND p.can_read = 1))
          AND EXISTS (SELECT 1 FROM camera_streams cs WHERE cs.camera_id = c.id AND cs.enabled = 1
            AND ? = CASE WHEN cs.role = 'SUB' AND EXISTS (
                SELECT 1 FROM camera_streams m WHERE m.camera_id = c.id AND m.role = 'MAIN' AND m.enabled = 1)
                THEN c.path || '-sub' ELSE c.path END)
          AND ((? = 'account' AND lower(u.username) = ? AND u.password_hash = ?) OR
            (? = 'device' AND EXISTS (SELECT 1 FROM devices d
                WHERE d.id = ? AND d.user_id = u.id AND d.playback_user = ?
                  AND d.revoked_at IS NULL AND (
                    (? AND d.api_token_hash = ? AND d.api_expires_at > unixepoch()) OR
                    (NOT ? AND d.playback_password_hash = ? AND d.playback_expires_at > unixepoch())))))
    )`, user.ID, camera.ID, path, kind, subject, hash, kind, deviceID, subject, deviceHLS, hash, deviceHLS, hash).Scan(&allowed)
	if err != nil || !allowed {
		return false, err
	}
	if id != "" {
		var pending bool
		const match = `WHERE (kind = ? AND subject = ? AND path = '')
            OR (kind = 'permission' AND subject = ? AND path = ?)
            OR (kind = 'camera' AND subject = '' AND path = ?)
            OR (kind = 'stream' AND subject = '' AND path = ?)`
		args := []any{kind, subject, subject, camera.Path, camera.Path, path}
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM media_revocations `+match+`)`, args...).Scan(&pending); err != nil {
			return false, err
		}
		if pending {
			_, err := tx.ExecContext(ctx, `INSERT INTO media_admissions(id, kind, subject, path, revision)
                SELECT ?, kind, subject, path, revision FROM media_revocations `+match+`
                ON CONFLICT(id, kind, subject, path) DO UPDATE SET revision = excluded.revision
                WHERE revision <> excluded.revision`, append([]any{id}, args...)...)
			if err != nil {
				return false, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func (s *Store) MediaAdmittedAfter(ctx context.Context, id string, scope MediaRevocation) (bool, error) {
	var admitted bool
	err := s.db.QueryRowContext(ctx, `SELECT NOT EXISTS(SELECT 1 FROM media_revocations
        WHERE kind = ? AND subject = ? AND path = ? AND revision = ?)
        OR EXISTS(SELECT 1 FROM media_admissions
        WHERE id = ? AND kind = ? AND subject = ? AND path = ? AND revision = ?)`,
		scope.Kind, scope.Subject, scope.Path, scope.Revision,
		id, scope.Kind, scope.Subject, scope.Path, scope.Revision).Scan(&admitted)
	return admitted, err
}

func (s *Store) SaveMediaRevocationResults(ctx context.Context, at time.Time, results []MediaRevocationResult) (int64, error) {
	if len(results) == 0 {
		return 0, nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var completed int64
	for _, item := range results {
		args := []any{item.Kind, item.Subject, item.Path, item.Revision}
		if item.Result == "confirmed_absent" {
			result, err := tx.ExecContext(ctx, `DELETE FROM media_revocations WHERE kind = ? AND subject = ?
                AND path = ? AND revision = ?`, args...)
			if err != nil {
				return 0, err
			}
			n, err := result.RowsAffected()
			if err != nil {
				return 0, err
			}
			completed += n
		} else if _, err := tx.ExecContext(ctx, `UPDATE media_revocations SET last_attempt = ?, last_result = ?
            WHERE kind = ? AND subject = ? AND path = ? AND revision = ?`,
			append([]any{at.UnixMilli(), item.Result}, args...)...); err != nil {
			return 0, err
		}
	}
	return completed, tx.Commit()
}

// No playback secret is stored. The session key here references the digest
// already in sessions, not the browser's token.
func (s *Store) RegisterMediaGrant(ctx context.Context, id, sessionHash, userID, cameraID, path string) (bool, error) {
	result, err := s.db.ExecContext(ctx, `INSERT INTO media_grants(id, session_hash, user_id, camera_id, path)
        SELECT ?, s.token_hash, u.id, c.id, ?
        FROM sessions s JOIN users u ON u.id = s.user_id CROSS JOIN cameras c
        WHERE s.token_hash = ? AND u.id = ? AND c.id = ? AND c.enabled = 1
          AND u.disabled = 0 AND s.expires_at > unixepoch()
          AND (u.role = 'admin' OR EXISTS (SELECT 1 FROM camera_permissions p
               WHERE p.user_id = u.id AND p.camera_id = c.id AND p.can_read = 1))`,
		id, path, sessionHash, userID, cameraID)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n == 1, err
}

func (s *Store) MediaGrantActive(ctx context.Context, id string) (bool, error) {
	var active bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM media_grants WHERE id = ?)`, id).Scan(&active)
	return active, err
}

// Only the previous process knew these grants' secrets. A single watermark
// retires them without using the per-scope queue capacity during startup.
func (s *Store) ResetMediaGrants(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now().UnixMilli()
	if _, err := tx.ExecContext(ctx, `INSERT INTO media_revocations(kind, subject, path, oldest, cutoff, severity)
        SELECT 'web_restart', '', '', ?, ?, 'routine' WHERE EXISTS (SELECT 1 FROM media_grants)
        ON CONFLICT(kind, subject, path) DO UPDATE SET cutoff = max(cutoff, excluded.cutoff),
        revision = revision + 1, last_result = 'pending', severity = 'routine'`, now, now); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO settings(key, value, updated_at)
        VALUES ('media_grant_reset', '', unixepoch())`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM media_grants`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM settings WHERE key = 'media_grant_reset'`); err != nil {
		return err
	}
	return tx.Commit()
}

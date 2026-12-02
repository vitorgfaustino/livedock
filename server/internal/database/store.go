package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/livedock/livedock/server/internal/model"
)

var (
	ErrNotFound          = errors.New("not found")
	ErrConflict          = errors.New("conflict")
	ErrUserUpdateHistory = errors.New("user is referenced by Android update history")
	ErrLastAdmin         = errors.New("last active administrator")
)

func nowUnix() int64 {
	return time.Now().UTC().Unix()
}

func fromUnix(value int64) time.Time {
	return time.Unix(value, 0).UTC()
}

func (s *Store) CountUsers(ctx context.Context) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&count)
	return count, err
}

func (s *Store) CountAdmins(ctx context.Context) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE role = 'admin' AND disabled = 0`).Scan(&count)
	return count, err
}

func (s *Store) CreateUser(ctx context.Context, user model.User) error {
	now := nowUnix()
	_, err := s.db.ExecContext(ctx, `INSERT INTO users(id, username, password_hash, role, created_at, updated_at)
        VALUES (?, ?, ?, ?, ?, ?)`, user.ID, user.Username, user.PasswordHash, user.Role, now, now)
	if err != nil {
		if isUniqueError(err) {
			return ErrConflict
		}
		return err
	}
	return nil
}

func (s *Store) GetUserByUsername(ctx context.Context, username string) (model.User, error) {
	return scanUser(s.db.QueryRowContext(ctx, `SELECT id, username, password_hash, role, disabled, created_at, updated_at
        FROM users WHERE username = ? COLLATE NOCASE`, username))
}

func (s *Store) GetUserByID(ctx context.Context, id string) (model.User, error) {
	return scanUser(s.db.QueryRowContext(ctx, `SELECT id, username, password_hash, role, disabled, created_at, updated_at
        FROM users WHERE id = ?`, id))
}

func scanUser(row *sql.Row) (model.User, error) {
	var u model.User
	var disabled int
	var created, updated int64
	if err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &disabled, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return u, ErrNotFound
		}
		return u, err
	}
	u.Disabled = disabled == 1
	u.CreatedAt, u.UpdatedAt = fromUnix(created), fromUnix(updated)
	return u, nil
}

func (s *Store) ListUsers(ctx context.Context) ([]model.UserSummary, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT u.id, u.username, u.password_hash, u.role, u.disabled, u.created_at, u.updated_at,
        (SELECT COUNT(*) FROM camera_permissions p WHERE p.user_id = u.id)
        FROM users u ORDER BY u.username COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.UserSummary
	for rows.Next() {
		var u model.UserSummary
		var disabled int
		var created, updated int64
		if err := rows.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &disabled, &created, &updated, &u.PermissionCount); err != nil {
			return nil, err
		}
		u.Disabled = disabled == 1
		u.CreatedAt, u.UpdatedAt = fromUnix(created), fromUnix(updated)
		out = append(out, u)
	}
	return out, rows.Err()
}

func (s *Store) UpdateUserProfile(ctx context.Context, id, username, role string) error {
	result, err := s.db.ExecContext(ctx, `UPDATE users SET username = ?, role = ?, updated_at = ? WHERE id = ?`,
		username, role, nowUnix(), id)
	if err != nil {
		if isUniqueError(err) {
			return ErrConflict
		}
		return err
	}
	return expectOne(result)
}

func (s *Store) UpdateUserPassword(ctx context.Context, id, hash string) error {
	result, err := s.db.ExecContext(ctx, `UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?`,
		hash, nowUnix(), id)
	if err != nil {
		return err
	}
	return expectOne(result)
}

// ResetUserPassword replaces a password and revokes all web sessions for the
// user in one transaction. It is used by the local administrative recovery
// tool and never by an HTTP endpoint.
func (s *Store) ResetUserPassword(ctx context.Context, id, hash string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?`,
		hash, nowUnix(), id)
	if err != nil {
		return err
	}
	if err := expectOne(result); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) SetUserDisabled(ctx context.Context, id string, disabled bool) error {
	result, err := s.db.ExecContext(ctx, `UPDATE users SET disabled = ?, updated_at = ? WHERE id = ?`,
		boolInt(disabled), nowUnix(), id)
	if err != nil {
		return err
	}
	return expectOne(result)
}

func (s *Store) DeleteUser(ctx context.Context, id string) ([]model.Device, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var referenced bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM android_updates WHERE uploaded_by = ?)
		OR EXISTS(SELECT 1 FROM update_audit WHERE actor_id = ?)`, id, id).Scan(&referenced)
	if err != nil {
		return nil, err
	}
	if referenced {
		return nil, ErrUserUpdateHistory
	}
	rows, err := tx.QueryContext(ctx, activeDevicesByUser, id)
	if err != nil {
		return nil, err
	}
	devices, err := scanDevices(rows)
	if err != nil {
		return nil, err
	}
	result, err := tx.ExecContext(ctx, `DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		return nil, err
	}
	if err := expectOne(result); err != nil {
		return nil, err
	}
	return devices, tx.Commit()
}

func (s *Store) SetPermissions(ctx context.Context, userID string, cameraIDs []string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := setPermissions(ctx, tx, userID, cameraIDs); err != nil {
		return err
	}
	return tx.Commit()
}

func setPermissions(ctx context.Context, tx *sql.Tx, userID string, cameraIDs []string) error {
	rows, err := tx.QueryContext(ctx, `SELECT camera_id FROM camera_permissions WHERE user_id = ?`, userID)
	if err != nil {
		return err
	}
	existing := make(map[string]bool)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		existing[id] = true
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	for _, cameraID := range cameraIDs {
		if _, err := tx.ExecContext(ctx, `INSERT INTO camera_permissions(user_id, camera_id, can_read) VALUES (?, ?, 1)
            ON CONFLICT(user_id, camera_id) DO UPDATE SET can_read = 1 WHERE can_read = 0`,
			userID, cameraID); err != nil {
			return err
		}
		delete(existing, cameraID)
	}
	for id := range existing {
		if _, err := tx.ExecContext(ctx, `DELETE FROM camera_permissions WHERE user_id = ? AND camera_id = ?`, userID, id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) UpdateUserAccess(ctx context.Context, id string, role *string, passwordHash string, disabled *bool, cameraIDs *[]string) (model.User, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.User{}, err
	}
	defer tx.Rollback()
	user, err := scanUser(tx.QueryRowContext(ctx, `SELECT id, username, password_hash, role, disabled, created_at, updated_at
        FROM users WHERE id = ?`, id))
	if err != nil {
		return model.User{}, err
	}
	wasActiveAdmin := user.Role == "admin" && !user.Disabled
	if role != nil {
		user.Role = *role
	}
	if disabled != nil {
		user.Disabled = *disabled
	}
	if wasActiveAdmin && (user.Role != "admin" || user.Disabled) {
		var other bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id <> ? AND role = 'admin' AND disabled = 0)`, id).Scan(&other); err != nil {
			return model.User{}, err
		}
		if !other {
			return model.User{}, ErrLastAdmin
		}
	}
	if user.Role == "admin" {
		if err := setPermissions(ctx, tx, id, nil); err != nil {
			return model.User{}, err
		}
	} else if cameraIDs != nil {
		if err := setPermissions(ctx, tx, id, *cameraIDs); err != nil {
			return model.User{}, err
		}
	}
	if passwordHash != "" {
		user.PasswordHash = passwordHash
	}
	_, err = tx.ExecContext(ctx, `UPDATE users SET role = ?, password_hash = ?, disabled = ?, updated_at = ? WHERE id = ?`,
		user.Role, user.PasswordHash, boolInt(user.Disabled), nowUnix(), id)
	if err != nil {
		return model.User{}, err
	}
	return user, tx.Commit()
}

func (s *Store) ListPermissions(ctx context.Context, userID string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT camera_id FROM camera_permissions WHERE user_id = ? AND can_read = 1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (s *Store) UserCanRead(ctx context.Context, userID, cameraID string) (bool, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM camera_permissions
        WHERE user_id = ? AND camera_id = ? AND can_read = 1`, userID, cameraID).Scan(&count)
	return count > 0, err
}

func (s *Store) ListPermittedCameras(ctx context.Context, userID string) ([]model.Camera, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT c.id, c.name, c.path, c.enabled, c.created_at, c.updated_at
        FROM cameras c JOIN camera_permissions p ON p.camera_id = c.id
        WHERE p.user_id = ? AND p.can_read = 1 ORDER BY c.name COLLATE NOCASE`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCameras(rows)
}

func (s *Store) CreateCamera(ctx context.Context, camera model.Camera, source model.EncryptedSource) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := nowUnix()
	if _, err := tx.ExecContext(ctx, `INSERT INTO cameras(id, name, path, enabled, created_at, updated_at)
        VALUES (?, ?, ?, ?, ?, ?)`, camera.ID, camera.Name, camera.Path, boolInt(camera.Enabled), now, now); err != nil {
		if isUniqueError(err) {
			return ErrConflict
		}
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO sources(camera_id, url_enc, username_enc, password_enc, created_at, updated_at)
        VALUES (?, ?, ?, ?, ?, ?)`, camera.ID, source.URL, nullable(source.Username), nullable(source.Password), now, now); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO camera_streams(camera_id, role, url_enc, username_enc, password_enc, enabled, created_at, updated_at)
        VALUES (?, 'MAIN', ?, ?, ?, 1, ?, ?)`, camera.ID, source.URL, nullable(source.Username), nullable(source.Password), now, now); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) UpdateCamera(ctx context.Context, camera model.Camera, source *model.EncryptedSource) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := nowUnix()
	result, err := tx.ExecContext(ctx, `UPDATE cameras SET name = ?, enabled = ?, updated_at = ? WHERE id = ?`,
		camera.Name, boolInt(camera.Enabled), now, camera.ID)
	if err != nil {
		return err
	}
	if err := expectOne(result); err != nil {
		return err
	}
	if source != nil {
		if _, err := tx.ExecContext(ctx, `UPDATE sources SET url_enc = ?, username_enc = ?, password_enc = ?, updated_at = ?
            WHERE camera_id = ?`, source.URL, nullable(source.Username), nullable(source.Password), now, camera.ID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE camera_streams SET url_enc = ?, username_enc = ?, password_enc = ?, updated_at = ?
            WHERE camera_id = ? AND role = 'MAIN'`, source.URL, nullable(source.Username), nullable(source.Password), now, camera.ID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) SetCameraEnabled(ctx context.Context, id string, enabled bool) error {
	result, err := s.db.ExecContext(ctx, `UPDATE cameras SET enabled = ?, updated_at = ? WHERE id = ?`,
		boolInt(enabled), nowUnix(), id)
	if err != nil {
		return err
	}
	return expectOne(result)
}

func (s *Store) DeleteCamera(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM cameras WHERE id = ?`, id)
	if err != nil {
		return err
	}
	return expectOne(result)
}

func (s *Store) GetCameraByID(ctx context.Context, id string) (model.Camera, error) {
	return scanCamera(s.db.QueryRowContext(ctx, `SELECT id, name, path, enabled, created_at, updated_at FROM cameras WHERE id = ?`, id))
}

func (s *Store) GetCameraByPath(ctx context.Context, path string) (model.Camera, error) {
	return scanCamera(s.db.QueryRowContext(ctx, `SELECT id, name, path, enabled, created_at, updated_at FROM cameras WHERE path = ?`, path))
}

// MigrateCameraPaths rewrites managed camera paths from the legacy prefix to
// the LiveDock prefix in one transaction. It returns the old-to-new mapping.
func (s *Store) MigrateCameraPaths(ctx context.Context, oldPrefix, newPrefix string) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, path FROM cameras ORDER BY id`)
	if err != nil {
		return nil, err
	}
	type cameraPath struct {
		id   string
		path string
	}
	var legacy []cameraPath
	for rows.Next() {
		var item cameraPath
		if err := rows.Scan(&item.id, &item.path); err != nil {
			rows.Close()
			return nil, err
		}
		if strings.HasPrefix(item.path, oldPrefix) {
			legacy = append(legacy, item)
		}
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(legacy) == 0 {
		return map[string]string{}, nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	moved := make(map[string]string, len(legacy))
	for _, item := range legacy {
		next := newPrefix + strings.TrimPrefix(item.path, oldPrefix)
		if _, err := tx.ExecContext(ctx, `UPDATE cameras SET path = ?, updated_at = ? WHERE id = ?`, next, nowUnix(), item.id); err != nil {
			return nil, fmt.Errorf("migrate camera %s path: %w", item.id, err)
		}
		moved[item.path] = next
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return moved, nil
}

// IntegrityCheck returns SQLite's integrity_check result. "ok" means the
// database passed the check.
func (s *Store) IntegrityCheck(ctx context.Context) (string, error) {
	var result string
	if err := s.db.QueryRowContext(ctx, `PRAGMA integrity_check`).Scan(&result); err != nil {
		return "", err
	}
	return result, nil
}

func (s *Store) ListCameras(ctx context.Context) ([]model.Camera, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, name, path, enabled, created_at, updated_at FROM cameras ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCameras(rows)
}

func (s *Store) ListCamerasWithSources(ctx context.Context) ([]model.CameraWithSource, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT c.id, c.name, c.path, c.enabled, c.created_at, c.updated_at,
        s.camera_id, s.url_enc, s.username_enc, s.password_enc, s.created_at, s.updated_at
        FROM cameras c LEFT JOIN sources s ON s.camera_id = c.id ORDER BY c.name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.CameraWithSource
	for rows.Next() {
		var item model.CameraWithSource
		var enabled int
		var cCreated, cUpdated int64
		var sourceID sql.NullString
		var urlEnc, userEnc, passEnc []byte
		var sCreated, sUpdated sql.NullInt64
		if err := rows.Scan(&item.Camera.ID, &item.Camera.Name, &item.Camera.Path, &enabled, &cCreated, &cUpdated,
			&sourceID, &urlEnc, &userEnc, &passEnc, &sCreated, &sUpdated); err != nil {
			return nil, err
		}
		item.Camera.Enabled = enabled == 1
		item.Camera.CreatedAt, item.Camera.UpdatedAt = fromUnix(cCreated), fromUnix(cUpdated)
		if sourceID.Valid {
			item.Source.CameraID = sourceID.String
			item.Source.URL = urlEnc
			item.Source.Username = userEnc
			item.Source.Password = passEnc
			if sCreated.Valid {
				item.Source.CreatedAt = fromUnix(sCreated.Int64)
			}
			if sUpdated.Valid {
				item.Source.UpdatedAt = fromUnix(sUpdated.Int64)
			}
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) GetSource(ctx context.Context, cameraID string) (model.EncryptedSource, error) {
	var source model.EncryptedSource
	var created, updated int64
	err := s.db.QueryRowContext(ctx, `SELECT camera_id, url_enc, username_enc, password_enc, created_at, updated_at
        FROM sources WHERE camera_id = ?`, cameraID).Scan(&source.CameraID, &source.URL, &source.Username, &source.Password, &created, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		return source, ErrNotFound
	}
	if err != nil {
		return source, err
	}
	source.CreatedAt, source.UpdatedAt = fromUnix(created), fromUnix(updated)
	return source, nil
}

func (s *Store) UpsertSource(ctx context.Context, source model.EncryptedSource) error {
	now := nowUnix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `INSERT INTO sources(camera_id, url_enc, username_enc, password_enc, created_at, updated_at)
        VALUES (?, ?, ?, ?, ?, ?)
        ON CONFLICT(camera_id) DO UPDATE SET url_enc = excluded.url_enc,
        username_enc = excluded.username_enc, password_enc = excluded.password_enc, updated_at = excluded.updated_at`,
		source.CameraID, source.URL, nullable(source.Username), nullable(source.Password), now, now); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO camera_streams(camera_id, role, url_enc, username_enc, password_enc, enabled, created_at, updated_at)
        VALUES (?, 'MAIN', ?, ?, ?, 1, ?, ?)
        ON CONFLICT(camera_id, role) DO UPDATE SET url_enc = excluded.url_enc,
        username_enc = excluded.username_enc, password_enc = excluded.password_enc, enabled = 1, updated_at = excluded.updated_at`,
		source.CameraID, source.URL, nullable(source.Username), nullable(source.Password), now, now); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) CreateCameraWithStreams(ctx context.Context, camera model.Camera, main, sub *model.EncryptedStream) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := nowUnix()
	if _, err := tx.ExecContext(ctx, `INSERT INTO cameras(id, name, path, enabled, created_at, updated_at)
        VALUES (?, ?, ?, ?, ?, ?)`, camera.ID, camera.Name, camera.Path, boolInt(camera.Enabled), now, now); err != nil {
		if isUniqueError(err) {
			return ErrConflict
		}
		return err
	}
	for _, stream := range []*model.EncryptedStream{main, sub} {
		if stream == nil {
			continue
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO camera_streams(camera_id, role, url_enc, username_enc, password_enc, enabled, created_at, updated_at)
            VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, camera.ID, stream.Role, stream.URL, nullable(stream.Username), nullable(stream.Password), boolInt(stream.Enabled), now, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) UpdateCameraWithStreams(ctx context.Context, camera model.Camera, main, sub *model.EncryptedStream, replaceMain, replaceSub bool) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := nowUnix()
	result, err := tx.ExecContext(ctx, `UPDATE cameras SET name = ?, enabled = ?, updated_at = ? WHERE id = ?`,
		camera.Name, boolInt(camera.Enabled), now, camera.ID)
	if err != nil {
		return err
	}
	if err := expectOne(result); err != nil {
		return err
	}
	for _, item := range []struct {
		stream  *model.EncryptedStream
		replace bool
		role    string
	}{{main, replaceMain, model.StreamMain}, {sub, replaceSub, model.StreamSub}} {
		if !item.replace {
			continue
		}
		if item.stream == nil {
			if _, err := tx.ExecContext(ctx, `DELETE FROM camera_streams WHERE camera_id = ? AND role = ?`, camera.ID, item.role); err != nil {
				return err
			}
			continue
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO camera_streams(camera_id, role, url_enc, username_enc, password_enc, enabled, created_at, updated_at)
            VALUES (?, ?, ?, ?, ?, ?, ?, ?)
            ON CONFLICT(camera_id, role) DO UPDATE SET url_enc = excluded.url_enc,
            username_enc = excluded.username_enc, password_enc = excluded.password_enc,
            enabled = excluded.enabled, updated_at = excluded.updated_at`,
			camera.ID, item.role, item.stream.URL, nullable(item.stream.Username), nullable(item.stream.Password), boolInt(item.stream.Enabled), now, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) UpsertCameraStream(ctx context.Context, stream model.EncryptedStream) error {
	now := nowUnix()
	_, err := s.db.ExecContext(ctx, `INSERT INTO camera_streams(camera_id, role, url_enc, username_enc, password_enc, enabled, created_at, updated_at)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?)
        ON CONFLICT(camera_id, role) DO UPDATE SET url_enc = excluded.url_enc,
        username_enc = excluded.username_enc, password_enc = excluded.password_enc,
        enabled = excluded.enabled, updated_at = excluded.updated_at`,
		stream.CameraID, stream.Role, stream.URL, nullable(stream.Username), nullable(stream.Password), boolInt(stream.Enabled), now, now)
	return err
}

func (s *Store) DeleteCameraStream(ctx context.Context, cameraID, role string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM camera_streams WHERE camera_id = ? AND role = ?`, cameraID, role)
	return err
}

func (s *Store) GetCameraStreams(ctx context.Context, cameraID string) (*model.EncryptedStream, *model.EncryptedStream, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT camera_id, role, url_enc, username_enc, password_enc, enabled, created_at, updated_at
        FROM camera_streams WHERE camera_id = ?`, cameraID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var main, sub *model.EncryptedStream
	for rows.Next() {
		var stream model.EncryptedStream
		var enabled int
		var created, updated int64
		if err := rows.Scan(&stream.CameraID, &stream.Role, &stream.URL, &stream.Username, &stream.Password, &enabled, &created, &updated); err != nil {
			return nil, nil, err
		}
		stream.Enabled = enabled == 1
		stream.CreatedAt, stream.UpdatedAt = fromUnix(created), fromUnix(updated)
		switch stream.Role {
		case model.StreamMain:
			main = &stream
		case model.StreamSub:
			sub = &stream
		}
	}
	return main, sub, rows.Err()
}

func (s *Store) ListCamerasWithStreams(ctx context.Context) ([]model.CameraWithStreams, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT c.id, c.name, c.path, c.enabled, c.created_at, c.updated_at,
        m.camera_id, m.url_enc, m.username_enc, m.password_enc, m.enabled, m.created_at, m.updated_at,
        s.camera_id, s.url_enc, s.username_enc, s.password_enc, s.enabled, s.created_at, s.updated_at
        FROM cameras c
        LEFT JOIN camera_streams m ON m.camera_id = c.id AND m.role = 'MAIN'
        LEFT JOIN camera_streams s ON s.camera_id = c.id AND s.role = 'SUB'
        ORDER BY c.name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.CameraWithStreams
	for rows.Next() {
		var item model.CameraWithStreams
		var enabled int
		var cCreated, cUpdated int64
		var mID, sID sql.NullString
		var mURL, mUser, mPass, sURL, sUser, sPass []byte
		var mEnabled, sEnabled sql.NullInt64
		var mCreated, mUpdated, sCreated, sUpdated sql.NullInt64
		if err := rows.Scan(&item.Camera.ID, &item.Camera.Name, &item.Camera.Path, &enabled, &cCreated, &cUpdated,
			&mID, &mURL, &mUser, &mPass, &mEnabled, &mCreated, &mUpdated,
			&sID, &sURL, &sUser, &sPass, &sEnabled, &sCreated, &sUpdated); err != nil {
			return nil, err
		}
		item.Camera.Enabled = enabled == 1
		item.Camera.CreatedAt, item.Camera.UpdatedAt = fromUnix(cCreated), fromUnix(cUpdated)
		if mID.Valid {
			item.Main = &model.EncryptedStream{CameraID: mID.String, Role: model.StreamMain, URL: mURL, Username: mUser, Password: mPass, Enabled: mEnabled.Int64 == 1}
			item.Main.CreatedAt, item.Main.UpdatedAt = fromUnix(mCreated.Int64), fromUnix(mUpdated.Int64)
		}
		if sID.Valid {
			item.Sub = &model.EncryptedStream{CameraID: sID.String, Role: model.StreamSub, URL: sURL, Username: sUser, Password: sPass, Enabled: sEnabled.Int64 == 1}
			item.Sub.CreatedAt, item.Sub.UpdatedAt = fromUnix(sCreated.Int64), fromUnix(sUpdated.Int64)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) GetCameraByStreamPath(ctx context.Context, path string) (model.Camera, string, error) {
	camera, err := s.GetCameraByPath(ctx, path)
	if err == nil {
		main, sub, streamErr := s.GetCameraStreams(ctx, camera.ID)
		if streamErr != nil {
			return model.Camera{}, "", streamErr
		}
		if main != nil && main.Enabled {
			return camera, model.StreamMain, nil
		}
		if sub != nil && sub.Enabled {
			return camera, model.StreamSub, nil
		}
		return model.Camera{}, "", ErrNotFound
	}
	if !errors.Is(err, ErrNotFound) || !strings.HasSuffix(path, "-sub") {
		return model.Camera{}, "", err
	}
	camera, err = s.GetCameraByPath(ctx, strings.TrimSuffix(path, "-sub"))
	if err != nil {
		return model.Camera{}, "", err
	}
	_, sub, err := s.GetCameraStreams(ctx, camera.ID)
	if err != nil {
		return model.Camera{}, "", err
	}
	if sub == nil || !sub.Enabled {
		return model.Camera{}, "", ErrNotFound
	}
	return camera, model.StreamSub, nil
}

func (s *Store) CreateSession(ctx context.Context, session model.Session) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO sessions(token_hash, user_id, csrf_token, created_at, expires_at,
        last_seen_at, remote_ip, user_agent) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		session.TokenHash, session.UserID, session.CSRFToken, session.CreatedAt.Unix(),
		session.ExpiresAt.Unix(), session.LastSeenAt.Unix(), session.RemoteIP, session.UserAgent)
	return err
}

func (s *Store) GetSession(ctx context.Context, tokenHash string) (model.Session, error) {
	var session model.Session
	var created, expires, lastSeen int64
	err := s.db.QueryRowContext(ctx, `SELECT token_hash, user_id, csrf_token, created_at, expires_at, last_seen_at,
        remote_ip, user_agent FROM sessions WHERE token_hash = ?`, tokenHash).Scan(
		&session.TokenHash, &session.UserID, &session.CSRFToken, &created, &expires, &lastSeen,
		&session.RemoteIP, &session.UserAgent)
	if errors.Is(err, sql.ErrNoRows) {
		return session, ErrNotFound
	}
	if err != nil {
		return session, err
	}
	session.CreatedAt, session.ExpiresAt, session.LastSeenAt = fromUnix(created), fromUnix(expires), fromUnix(lastSeen)
	return session, nil
}

func (s *Store) TouchSession(ctx context.Context, tokenHash string, at time.Time) error {
	_, err := s.db.ExecContext(ctx, `UPDATE sessions SET last_seen_at = ? WHERE token_hash = ?`, at.Unix(), tokenHash)
	return err
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
	return err
}

func (s *Store) DeleteSessionsByUser(ctx context.Context, userID string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = ?`, userID)
	return err
}

func (s *Store) DeleteExpiredSessions(ctx context.Context, now time.Time) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_at <= ?`, now.Unix())
	return err
}

func (s *Store) ListGatewayPathHashes(ctx context.Context) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT path, source_hash FROM gateway_paths`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]string)
	for rows.Next() {
		var path, hash string
		if err := rows.Scan(&path, &hash); err != nil {
			return nil, err
		}
		out[path] = hash
	}
	return out, rows.Err()
}

func (s *Store) SetGatewayPathHash(ctx context.Context, path, hash string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO gateway_paths(path, source_hash, applied_at) VALUES (?, ?, ?)
        ON CONFLICT(path) DO UPDATE SET source_hash = excluded.source_hash, applied_at = excluded.applied_at`,
		path, hash, nowUnix())
	return err
}

func (s *Store) DeleteGatewayPath(ctx context.Context, path string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM gateway_paths WHERE path = ?`, path)
	return err
}

func (s *Store) GetSetting(ctx context.Context, key string) (string, error) {
	var value string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return value, err
}

func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO settings(key, value, updated_at) VALUES (?, ?, ?)
        ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, key, value, nowUnix())
	return err
}

func (s *Store) DeleteSetting(ctx context.Context, key string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM settings WHERE key = ?`, key)
	return err
}

func (s *Store) CreateDevice(ctx context.Context, device model.Device) error {
	now := nowUnix()
	_, err := s.db.ExecContext(ctx, `INSERT INTO devices(id, user_id, name, app_version, api_token_hash,
        api_expires_at, refresh_token_hash, refresh_expires_at, playback_user, playback_password_hash,
        playback_expires_at, created_at, last_seen_at, revoked_at)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL)`,
		device.ID, device.UserID, device.Name, device.AppVersion, device.APITokenHash,
		device.APIExpiresAt.Unix(), device.RefreshTokenHash, device.RefreshExpiresAt.Unix(),
		device.PlaybackUser, device.PlaybackPasswordHash, device.PlaybackExpiresAt.Unix(),
		now, now)
	if err != nil {
		if isUniqueError(err) {
			return ErrConflict
		}
		return err
	}
	return nil
}

const deviceColumns = `id, user_id, name, app_version, api_token_hash, api_expires_at,
    refresh_token_hash, refresh_expires_at, playback_user, playback_password_hash,
    playback_expires_at, created_at, last_seen_at, revoked_at,
    installed_version_name, installed_version_code, android_version, android_sdk,
    update_status, update_reported_at, update_checked_at`

const qualifiedDeviceColumns = `d.id, d.user_id, d.name, d.app_version, d.api_token_hash,
    d.api_expires_at, d.refresh_token_hash, d.refresh_expires_at, d.playback_user,
    d.playback_password_hash, d.playback_expires_at, d.created_at, d.last_seen_at, d.revoked_at,
    d.installed_version_name, d.installed_version_code, d.android_version, d.android_sdk,
    d.update_status, d.update_reported_at, d.update_checked_at`

func scanDevice(row interface{ Scan(...any) error }) (model.Device, error) {
	var device model.Device
	var apiExpires, refreshExpires, playbackExpires, created, lastSeen int64
	var revoked, reportedAt, checkedAt sql.NullInt64
	if err := row.Scan(&device.ID, &device.UserID, &device.Name, &device.AppVersion,
		&device.APITokenHash, &apiExpires, &device.RefreshTokenHash, &refreshExpires,
		&device.PlaybackUser, &device.PlaybackPasswordHash, &playbackExpires,
		&created, &lastSeen, &revoked,
		&device.InstalledVersionName, &device.InstalledVersionCode, &device.AndroidVersion,
		&device.AndroidSDK, &device.UpdateStatus, &reportedAt, &checkedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return device, ErrNotFound
		}
		return device, err
	}
	device.APIExpiresAt = fromUnix(apiExpires)
	device.RefreshExpiresAt = fromUnix(refreshExpires)
	device.PlaybackExpiresAt = fromUnix(playbackExpires)
	device.CreatedAt = fromUnix(created)
	device.LastSeenAt = fromUnix(lastSeen)
	if revoked.Valid {
		value := fromUnix(revoked.Int64)
		device.RevokedAt = &value
	}
	if reportedAt.Valid {
		value := fromUnix(reportedAt.Int64)
		device.UpdateReportedAt = &value
	}
	if checkedAt.Valid {
		value := fromUnix(checkedAt.Int64)
		device.UpdateCheckedAt = &value
	}
	return device, nil
}

func (s *Store) GetDeviceByID(ctx context.Context, id string) (model.Device, error) {
	return scanDevice(s.db.QueryRowContext(ctx, `SELECT `+deviceColumns+` FROM devices WHERE id = ?`, id))
}

func (s *Store) GetDeviceByAPITokenHash(ctx context.Context, hash string) (model.Device, error) {
	return scanDevice(s.db.QueryRowContext(ctx, `SELECT `+deviceColumns+` FROM devices WHERE api_token_hash = ?`, hash))
}

func (s *Store) GetDeviceByRefreshTokenHash(ctx context.Context, hash string) (model.Device, error) {
	return scanDevice(s.db.QueryRowContext(ctx, `SELECT `+deviceColumns+` FROM devices WHERE refresh_token_hash = ?`, hash))
}

func (s *Store) GetDeviceByPlaybackUser(ctx context.Context, username string) (model.Device, error) {
	return scanDevice(s.db.QueryRowContext(ctx, `SELECT `+deviceColumns+` FROM devices WHERE playback_user = ?`, username))
}

func (s *Store) ListDevices(ctx context.Context) ([]model.DeviceSummary, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+qualifiedDeviceColumns+`, u.username
        FROM devices d JOIN users u ON u.id = d.user_id
        ORDER BY d.created_at DESC, d.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.DeviceSummary
	for rows.Next() {
		var item model.DeviceSummary
		var apiExpires, refreshExpires, playbackExpires, created, lastSeen int64
		var revoked, reportedAt, checkedAt sql.NullInt64
		if err := rows.Scan(&item.ID, &item.UserID, &item.Name, &item.AppVersion,
			&item.APITokenHash, &apiExpires, &item.RefreshTokenHash, &refreshExpires,
			&item.PlaybackUser, &item.PlaybackPasswordHash, &playbackExpires,
			&created, &lastSeen, &revoked,
			&item.InstalledVersionName, &item.InstalledVersionCode, &item.AndroidVersion,
			&item.AndroidSDK, &item.UpdateStatus, &reportedAt, &checkedAt,
			&item.Username); err != nil {
			return nil, err
		}
		item.APIExpiresAt = fromUnix(apiExpires)
		item.RefreshExpiresAt = fromUnix(refreshExpires)
		item.PlaybackExpiresAt = fromUnix(playbackExpires)
		item.CreatedAt = fromUnix(created)
		item.LastSeenAt = fromUnix(lastSeen)
		if revoked.Valid {
			value := fromUnix(revoked.Int64)
			item.RevokedAt = &value
		}
		if reportedAt.Valid {
			value := fromUnix(reportedAt.Int64)
			item.UpdateReportedAt = &value
		}
		if checkedAt.Valid {
			value := fromUnix(checkedAt.Int64)
			item.UpdateCheckedAt = &value
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

const activeDevicesByUser = `SELECT ` + deviceColumns + ` FROM devices
        WHERE user_id = ? AND revoked_at IS NULL ORDER BY created_at`

func (s *Store) ListActiveDevicesByUser(ctx context.Context, userID string) ([]model.Device, error) {
	rows, err := s.db.QueryContext(ctx, activeDevicesByUser, userID)
	if err != nil {
		return nil, err
	}
	return scanDevices(rows)
}

func scanDevices(rows *sql.Rows) ([]model.Device, error) {
	defer rows.Close()
	var out []model.Device
	for rows.Next() {
		device, err := scanDevice(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, device)
	}
	return out, rows.Err()
}

func (s *Store) CountActiveDevicesByUser(ctx context.Context, userID string) (int, error) {
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM devices WHERE user_id = ? AND revoked_at IS NULL`, userID).Scan(&count)
	return count, err
}

func (s *Store) UpdateDeviceTokens(ctx context.Context, id, apiHash string, apiExpires time.Time, refreshHash string, refreshExpires time.Time) error {
	result, err := s.db.ExecContext(ctx, `UPDATE devices SET api_token_hash = ?, api_expires_at = ?,
        refresh_token_hash = ?, refresh_expires_at = ?, last_seen_at = ?
        WHERE id = ? AND revoked_at IS NULL`,
		apiHash, apiExpires.Unix(), refreshHash, refreshExpires.Unix(), nowUnix(), id)
	if err != nil {
		return err
	}
	return expectOne(result)
}

func (s *Store) TouchDevice(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE devices SET last_seen_at = ? WHERE id = ? AND revoked_at IS NULL`, nowUnix(), id)
	return err
}

func (s *Store) ExtendDevicePlayback(ctx context.Context, id string, expires time.Time) error {
	result, err := s.db.ExecContext(ctx, `UPDATE devices SET playback_expires_at = ? WHERE id = ? AND revoked_at IS NULL`,
		expires.Unix(), id)
	if err != nil {
		return err
	}
	return expectOne(result)
}

func (s *Store) UpdateDevicePlaybackCredential(ctx context.Context, id, passwordHash string, expires time.Time) error {
	result, err := s.db.ExecContext(ctx, `UPDATE devices SET playback_password_hash = ?, playback_expires_at = ?
        WHERE id = ? AND revoked_at IS NULL`, passwordHash, expires.Unix(), id)
	if err != nil {
		return err
	}
	return expectOne(result)
}

func (s *Store) RevokeDevice(ctx context.Context, id string) error {
	// Hashes are kept so a revoked device is reported as revoked instead of
	// indistinguishable from a random token. RevokedAt gates every use.
	result, err := s.db.ExecContext(ctx, `UPDATE devices SET revoked_at = ?
        WHERE id = ? AND revoked_at IS NULL`, nowUnix(), id)
	if err != nil {
		return err
	}
	return expectOne(result)
}

func (s *Store) RevokeDevicesByUser(ctx context.Context, userID string) ([]model.Device, error) {
	devices, err := s.ListActiveDevicesByUser(ctx, userID)
	if err != nil || len(devices) == 0 {
		return devices, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	now := nowUnix()
	for _, device := range devices {
		if _, err := tx.ExecContext(ctx, `UPDATE devices SET revoked_at = ?
            WHERE id = ? AND revoked_at IS NULL`, now, device.ID); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return devices, nil
}

const androidUpdateColumns = `u.id, u.channel, u.package_name, u.version_name, u.version_code,
    u.sha256, u.size_bytes, u.min_sdk, u.target_sdk, u.file_name,
    u.release_notes, u.status, u.metadata_summary, u.uploaded_by, COALESCE(a.username, ''),
    u.uploaded_at, u.published_at, u.withdrawn_at, u.archived_at`

func scanAndroidUpdate(row interface{ Scan(...any) error }) (model.AndroidUpdate, error) {
	var update model.AndroidUpdate
	var uploaded int64
	var published, withdrawn, archived sql.NullInt64
	if err := row.Scan(&update.ID, &update.Channel, &update.PackageName, &update.VersionName,
		&update.VersionCode, &update.SHA256, &update.SizeBytes,
		&update.MinSDK, &update.TargetSDK, &update.FileName, &update.ReleaseNotes,
		&update.Status, &update.MetadataSummary, &update.UploadedBy, &update.UploadedByName,
		&uploaded, &published, &withdrawn, &archived); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return update, ErrNotFound
		}
		return update, err
	}
	update.UploadedAt = fromUnix(uploaded)
	if published.Valid {
		value := fromUnix(published.Int64)
		update.PublishedAt = &value
	}
	if withdrawn.Valid {
		value := fromUnix(withdrawn.Int64)
		update.WithdrawnAt = &value
	}
	if archived.Valid {
		value := fromUnix(archived.Int64)
		update.ArchivedAt = &value
	}
	return update, nil
}

func (s *Store) CreateAndroidUpdate(ctx context.Context, update model.AndroidUpdate) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO android_updates(
        id, channel, package_name, version_name, version_code, sha256,
        size_bytes, min_sdk, target_sdk, file_name, release_notes, status, metadata_summary,
        uploaded_by, uploaded_at)
        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		update.ID, update.Channel, update.PackageName, update.VersionName, update.VersionCode,
		update.SHA256, update.SizeBytes, update.MinSDK, update.TargetSDK,
		update.FileName, update.ReleaseNotes, update.Status, update.MetadataSummary,
		update.UploadedBy, update.UploadedAt.Unix())
	if err != nil {
		if isUniqueError(err) {
			return ErrConflict
		}
		return err
	}
	return nil
}

func (s *Store) GetAndroidUpdate(ctx context.Context, id string) (model.AndroidUpdate, error) {
	return scanAndroidUpdate(s.db.QueryRowContext(ctx, `SELECT `+androidUpdateColumns+`
        FROM android_updates u LEFT JOIN users a ON a.id = u.uploaded_by WHERE u.id = ?`, id))
}

func (s *Store) GetAndroidUpdateBySHA(ctx context.Context, sha256 string) (model.AndroidUpdate, error) {
	return scanAndroidUpdate(s.db.QueryRowContext(ctx, `SELECT `+androidUpdateColumns+`
        FROM android_updates u LEFT JOIN users a ON a.id = u.uploaded_by WHERE u.sha256 = ?`, sha256))
}

func (s *Store) ListAndroidUpdates(ctx context.Context) ([]model.AndroidUpdate, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+androidUpdateColumns+`
        FROM android_updates u LEFT JOIN users a ON a.id = u.uploaded_by
        ORDER BY u.version_code DESC, u.uploaded_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.AndroidUpdate
	for rows.Next() {
		item, err := scanAndroidUpdate(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) RecommendedAndroidUpdate(ctx context.Context, channel string) (model.AndroidUpdate, error) {
	return scanAndroidUpdate(s.db.QueryRowContext(ctx, `SELECT `+androidUpdateColumns+`
        FROM update_channel_recommended r
        JOIN android_updates u ON u.id = r.update_id
        LEFT JOIN users a ON a.id = u.uploaded_by
        WHERE r.channel = ? AND u.status = 'published'`, channel))
}

func (s *Store) UpdateAndroidUpdateNotes(ctx context.Context, id, notes string) error {
	result, err := s.db.ExecContext(ctx, `UPDATE android_updates SET release_notes = ?
        WHERE id = ? AND status <> 'archived'`, notes, id)
	if err != nil {
		return err
	}
	return expectOne(result)
}

// PublishAndroidUpdate makes one validated artifact the recommended version for
// its channel. The previous recommendation is withdrawn in the same
// transaction. A lower or equal versionCode can never replace the current one.
func (s *Store) PublishAndroidUpdate(ctx context.Context, id string, now time.Time) (model.AndroidUpdate, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.AndroidUpdate{}, err
	}
	defer tx.Rollback()
	var channel string
	var versionCode int64
	var status string
	err = tx.QueryRowContext(ctx, `SELECT channel, version_code, status FROM android_updates WHERE id = ?`, id).
		Scan(&channel, &versionCode, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return model.AndroidUpdate{}, ErrNotFound
	}
	if err != nil {
		return model.AndroidUpdate{}, err
	}
	if status != model.UpdateStatusDraft && status != model.UpdateStatusWithdrawn {
		return model.AndroidUpdate{}, ErrConflict
	}
	var currentID string
	var currentCode int64
	err = tx.QueryRowContext(ctx, `SELECT u.id, u.version_code FROM update_channel_recommended r
        JOIN android_updates u ON u.id = r.update_id WHERE r.channel = ?`, channel).
		Scan(&currentID, &currentCode)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return model.AndroidUpdate{}, err
	}
	if err == nil {
		if currentID == id {
			return model.AndroidUpdate{}, ErrConflict
		}
		if versionCode <= currentCode {
			return model.AndroidUpdate{}, ErrConflict
		}
		if _, err := tx.ExecContext(ctx, `UPDATE android_updates SET status = 'withdrawn', withdrawn_at = ?
            WHERE id = ? AND status = 'published'`, now.Unix(), currentID); err != nil {
			return model.AndroidUpdate{}, err
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE android_updates SET status = 'published',
        published_at = ?, withdrawn_at = NULL, archived_at = NULL WHERE id = ?`, now.Unix(), id); err != nil {
		return model.AndroidUpdate{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO update_channel_recommended(channel, update_id, updated_at)
        VALUES (?, ?, ?) ON CONFLICT(channel) DO UPDATE SET update_id = excluded.update_id,
        updated_at = excluded.updated_at`, channel, id, now.Unix()); err != nil {
		return model.AndroidUpdate{}, err
	}
	if err := tx.Commit(); err != nil {
		return model.AndroidUpdate{}, err
	}
	return s.GetAndroidUpdate(ctx, id)
}

func (s *Store) WithdrawAndroidUpdate(ctx context.Context, id string, now time.Time) (model.AndroidUpdate, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.AndroidUpdate{}, err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE android_updates SET status = 'withdrawn', withdrawn_at = ?
        WHERE id = ? AND status = 'published'`, now.Unix(), id)
	if err != nil {
		return model.AndroidUpdate{}, err
	}
	if err := expectOne(result); err != nil {
		return model.AndroidUpdate{}, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM update_channel_recommended WHERE update_id = ?`, id); err != nil {
		return model.AndroidUpdate{}, err
	}
	if err := tx.Commit(); err != nil {
		return model.AndroidUpdate{}, err
	}
	return s.GetAndroidUpdate(ctx, id)
}

func (s *Store) ArchiveAndroidUpdate(ctx context.Context, id string, now time.Time) (model.AndroidUpdate, error) {
	result, err := s.db.ExecContext(ctx, `UPDATE android_updates SET status = 'archived', archived_at = ?
        WHERE id = ? AND status IN ('draft','withdrawn')`, now.Unix(), id)
	if err != nil {
		return model.AndroidUpdate{}, err
	}
	if err := expectOne(result); err != nil {
		return model.AndroidUpdate{}, err
	}
	return s.GetAndroidUpdate(ctx, id)
}

func (s *Store) DeleteAndroidUpdate(ctx context.Context, id string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var status string
	var publishedAt sql.NullInt64
	err = tx.QueryRowContext(ctx, `SELECT status, published_at FROM android_updates WHERE id = ?`, id).
		Scan(&status, &publishedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if status == model.UpdateStatusPublished || publishedAt.Valid {
		return ErrConflict
	}
	var recommended int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM update_channel_recommended WHERE update_id = ?`, id).
		Scan(&recommended); err != nil {
		return err
	}
	if recommended > 0 {
		return ErrConflict
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM android_updates WHERE id = ?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) SetDeviceUpdateState(ctx context.Context, id, versionName string, versionCode int64,
	androidVersion string, androidSDK int, status string, reported time.Time, checked time.Time) error {
	result, err := s.db.ExecContext(ctx, `UPDATE devices SET installed_version_name = ?,
        installed_version_code = ?, android_version = ?, android_sdk = ?, update_status = ?,
        update_reported_at = ?, update_checked_at = ? WHERE id = ? AND revoked_at IS NULL`,
		versionName, versionCode, androidVersion, androidSDK, status, reported.Unix(), checked.Unix(), id)
	if err != nil {
		return err
	}
	return expectOne(result)
}

func (s *Store) RecordUpdateAudit(ctx context.Context, audit model.UpdateAudit) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO update_audit(update_id, actor_id, actor_name,
        action, detail, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		audit.UpdateID, audit.ActorID, audit.ActorName, audit.Action, audit.Detail, audit.CreatedAt.Unix())
	return err
}

func (s *Store) ListUpdateAudit(ctx context.Context, limit int) ([]model.UpdateAudit, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, update_id, actor_id, actor_name, action, detail, created_at
        FROM update_audit ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.UpdateAudit
	for rows.Next() {
		var item model.UpdateAudit
		var created int64
		if err := rows.Scan(&item.ID, &item.UpdateID, &item.ActorID, &item.ActorName,
			&item.Action, &item.Detail, &created); err != nil {
			return nil, err
		}
		item.CreatedAt = fromUnix(created)
		out = append(out, item)
	}
	return out, rows.Err()
}

func scanCamera(row *sql.Row) (model.Camera, error) {
	var camera model.Camera
	var enabled int
	var created, updated int64
	if err := row.Scan(&camera.ID, &camera.Name, &camera.Path, &enabled, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return camera, ErrNotFound
		}
		return camera, err
	}
	camera.Enabled = enabled == 1
	camera.CreatedAt, camera.UpdatedAt = fromUnix(created), fromUnix(updated)
	return camera, nil
}

func scanCameras(rows *sql.Rows) ([]model.Camera, error) {
	var out []model.Camera
	for rows.Next() {
		var camera model.Camera
		var enabled int
		var created, updated int64
		if err := rows.Scan(&camera.ID, &camera.Name, &camera.Path, &enabled, &created, &updated); err != nil {
			return nil, err
		}
		camera.Enabled = enabled == 1
		camera.CreatedAt, camera.UpdatedAt = fromUnix(created), fromUnix(updated)
		out = append(out, camera)
	}
	return out, rows.Err()
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func nullable(value []byte) any {
	if len(value) == 0 {
		return nil
	}
	return value
}

func expectOne(result sql.Result) error {
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func isUniqueError(err error) bool {
	if err == nil {
		return false
	}
	message := err.Error()
	return contains(message, "UNIQUE constraint failed") || contains(message, "constraint failed")
}

func contains(value, part string) bool {
	if len(part) == 0 {
		return true
	}
	for i := 0; i+len(part) <= len(value); i++ {
		if value[i:i+len(part)] == part {
			return true
		}
	}
	return false
}

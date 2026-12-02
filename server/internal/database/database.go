package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

type migration struct {
	version int
	sql     string
}

var migrations = []migration{
	{
		version: 1,
		sql: `
CREATE TABLE users (
    id TEXT PRIMARY KEY,
    username TEXT NOT NULL UNIQUE COLLATE NOCASE,
    password_hash TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('admin','viewer')),
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);

CREATE TABLE cameras (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    path TEXT NOT NULL UNIQUE,
    enabled INTEGER NOT NULL DEFAULT 1 CHECK (enabled IN (0,1)),
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);

CREATE TABLE sources (
    camera_id TEXT PRIMARY KEY REFERENCES cameras(id) ON DELETE CASCADE,
    url_enc BLOB NOT NULL,
    username_enc BLOB,
    password_enc BLOB,
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL
);

CREATE TABLE camera_permissions (
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    camera_id TEXT NOT NULL REFERENCES cameras(id) ON DELETE CASCADE,
    can_read INTEGER NOT NULL DEFAULT 1 CHECK (can_read IN (0,1)),
    PRIMARY KEY (user_id, camera_id)
);
CREATE INDEX idx_camera_permissions_camera ON camera_permissions(camera_id);

CREATE TABLE sessions (
    token_hash TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    csrf_token TEXT NOT NULL,
    created_at INTEGER NOT NULL,
    expires_at INTEGER NOT NULL,
    last_seen_at INTEGER NOT NULL,
    remote_ip TEXT NOT NULL DEFAULT '',
    user_agent TEXT NOT NULL DEFAULT ''
);
CREATE INDEX idx_sessions_user ON sessions(user_id);
CREATE INDEX idx_sessions_expires ON sessions(expires_at);

CREATE TABLE settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at INTEGER NOT NULL
);
`,
	},
	{
		version: 2,
		sql: `
CREATE TABLE gateway_paths (
    path TEXT PRIMARY KEY,
    source_hash TEXT NOT NULL,
    applied_at INTEGER NOT NULL
);
`,
	},
	{
		version: 3,
		sql: `
ALTER TABLE users ADD COLUMN disabled INTEGER NOT NULL DEFAULT 0 CHECK (disabled IN (0,1));
`,
	},
	{
		version: 4,
		sql: `
CREATE TABLE devices (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    app_version TEXT NOT NULL DEFAULT '',
    api_token_hash TEXT NOT NULL,
    api_expires_at INTEGER NOT NULL,
    refresh_token_hash TEXT NOT NULL,
    refresh_expires_at INTEGER NOT NULL,
    playback_user TEXT NOT NULL UNIQUE,
    playback_password_hash TEXT NOT NULL,
    playback_expires_at INTEGER NOT NULL,
    created_at INTEGER NOT NULL,
    last_seen_at INTEGER NOT NULL,
    revoked_at INTEGER
);
CREATE INDEX idx_devices_user ON devices(user_id);
CREATE INDEX idx_devices_api_token ON devices(api_token_hash);
CREATE INDEX idx_devices_refresh_token ON devices(refresh_token_hash);
CREATE INDEX idx_devices_active ON devices(revoked_at);
`,
	},
	{
		version: 5,
		sql: `
CREATE TABLE camera_streams (
    camera_id TEXT NOT NULL REFERENCES cameras(id) ON DELETE CASCADE,
    role TEXT NOT NULL CHECK (role IN ('MAIN','SUB')),
    url_enc BLOB NOT NULL,
    username_enc BLOB,
    password_enc BLOB,
    enabled INTEGER NOT NULL DEFAULT 1 CHECK (enabled IN (0,1)),
    created_at INTEGER NOT NULL,
    updated_at INTEGER NOT NULL,
    PRIMARY KEY (camera_id, role)
);
CREATE INDEX idx_camera_streams_role ON camera_streams(role);
INSERT INTO camera_streams(camera_id, role, url_enc, username_enc, password_enc, enabled, created_at, updated_at)
SELECT camera_id, 'MAIN', url_enc, username_enc, password_enc, 1, created_at, updated_at
FROM sources;
`,
	},
	{
		version: 6,
		sql: `
CREATE TABLE update_channels (
    id TEXT PRIMARY KEY,
    created_at INTEGER NOT NULL
);
INSERT INTO update_channels(id, created_at) VALUES ('default', strftime('%s','now'));

CREATE TABLE android_updates (
    id TEXT PRIMARY KEY,
    channel TEXT NOT NULL REFERENCES update_channels(id),
    package_name TEXT NOT NULL,
    version_name TEXT NOT NULL,
    version_code INTEGER NOT NULL,
    sha256 TEXT NOT NULL,
    cert_fingerprint TEXT NOT NULL,
    size_bytes INTEGER NOT NULL,
    min_sdk INTEGER NOT NULL,
    target_sdk INTEGER NOT NULL,
    file_name TEXT NOT NULL,
    release_notes TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL CHECK (status IN ('draft','published','withdrawn','archived')),
    validation TEXT NOT NULL DEFAULT '',
    uploaded_by TEXT NOT NULL REFERENCES users(id),
    uploaded_at INTEGER NOT NULL,
    published_at INTEGER,
    withdrawn_at INTEGER,
    archived_at INTEGER
);
CREATE UNIQUE INDEX idx_android_updates_channel_code ON android_updates(channel, version_code);
CREATE UNIQUE INDEX idx_android_updates_sha ON android_updates(sha256);
CREATE INDEX idx_android_updates_status ON android_updates(channel, status);

CREATE TABLE update_channel_recommended (
    channel TEXT PRIMARY KEY REFERENCES update_channels(id),
    update_id TEXT NOT NULL REFERENCES android_updates(id),
    updated_at INTEGER NOT NULL
);

CREATE TABLE update_audit (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    update_id TEXT NOT NULL DEFAULT '',
    actor_id TEXT NOT NULL DEFAULT '',
    actor_name TEXT NOT NULL DEFAULT '',
    action TEXT NOT NULL,
    detail TEXT NOT NULL DEFAULT '',
    created_at INTEGER NOT NULL
);
CREATE INDEX idx_update_audit_created ON update_audit(created_at DESC);

ALTER TABLE devices ADD COLUMN installed_version_name TEXT NOT NULL DEFAULT '';
ALTER TABLE devices ADD COLUMN installed_version_code INTEGER NOT NULL DEFAULT 0;
ALTER TABLE devices ADD COLUMN android_version TEXT NOT NULL DEFAULT '';
ALTER TABLE devices ADD COLUMN android_sdk INTEGER NOT NULL DEFAULT 0;
ALTER TABLE devices ADD COLUMN update_status TEXT NOT NULL DEFAULT '';
ALTER TABLE devices ADD COLUMN update_reported_at INTEGER;
ALTER TABLE devices ADD COLUMN update_checked_at INTEGER;
`,
	}, {
		version: 7,
		sql: `
UPDATE android_updates
SET validation = 'estrutura e metadados básicos conferidos; assinatura não verificada pelo Server';
ALTER TABLE android_updates RENAME COLUMN validation TO metadata_summary;
ALTER TABLE android_updates DROP COLUMN cert_fingerprint;
`,
	},
	{version: 8, sql: mediaSecurityMigration()},
	{version: 9, sql: mediaWatchdogMigration()},
}

func Open(ctx context.Context, path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_pragma=synchronous(NORMAL)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	if _, err := db.ExecContext(ctx, "PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}
	s := &Store{db: db}
	if err := s.migrate(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// OpenReadOnly opens an existing database without creating directories,
// running migrations or writing to the file. It is intended for local
// credential verification and diagnostics.
func OpenReadOnly(ctx context.Context, path string) (*Store, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("stat sqlite: %w", err)
	}
	dsn := fmt.Sprintf("file:%s?mode=ro&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite read-only: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping sqlite read-only: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) DB() *sql.DB {
	return s.db
}

func (s *Store) migrate(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
        version INTEGER PRIMARY KEY,
        applied_at INTEGER NOT NULL
    )`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}
	for _, m := range migrations {
		var exists int
		err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE version = ?`, m.version).Scan(&exists)
		if err != nil {
			return fmt.Errorf("read migration %d: %w", m.version, err)
		}
		if exists > 0 {
			continue
		}
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin migration %d: %w", m.version, err)
		}
		if _, err := tx.ExecContext(ctx, m.sql); err != nil {
			tx.Rollback()
			return fmt.Errorf("apply migration %d: %w", m.version, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations(version, applied_at) VALUES (?, ?)`, m.version, time.Now().Unix()); err != nil {
			tx.Rollback()
			return fmt.Errorf("record migration %d: %w", m.version, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %d: %w", m.version, err)
		}
	}
	return nil
}

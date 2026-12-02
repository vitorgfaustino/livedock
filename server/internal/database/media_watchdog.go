package database

// Migration 9 distinguishes access revocations that justify interrupting all
// media from routine session-lifetime closures. The watchdog reads this table
// read-only and never treats a logout or a credential rotation as a global
// containment trigger.
func mediaWatchdogMigration() string {
	const now = `CAST(unixepoch('subsec') * 1000 AS INTEGER)`
	enqueue := func(kind, severity, subject, path, from string) string {
		return `INSERT INTO media_revocations(kind, subject, path, oldest, cutoff, severity)
SELECT '` + kind + `', ` + subject + `, ` + path + `, ` + now + `, ` + now + `, '` + severity + `' ` + from + `
ON CONFLICT(kind, subject, path) DO UPDATE SET
    cutoff = max(cutoff, excluded.cutoff), revision = revision + 1, last_result = 'pending',
    severity = CASE WHEN excluded.severity = 'critical' OR media_revocations.severity = 'critical'
        THEN 'critical' ELSE 'routine' END;`
	}
	return `
ALTER TABLE media_revocations ADD COLUMN severity TEXT NOT NULL DEFAULT 'critical'
    CHECK (severity IN ('critical','routine'));
UPDATE media_revocations SET severity = 'routine' WHERE kind IN ('web_grant','web_restart');
CREATE INDEX idx_media_revocations_severity_oldest ON media_revocations(severity, oldest);

DROP TRIGGER limit_media_revocations;
CREATE TRIGGER limit_media_revocations AFTER INSERT ON media_revocations
WHEN NEW.kind <> 'web_restart' AND (
    (NEW.severity = 'critical' AND (SELECT count(*) FROM media_revocations WHERE severity = 'critical') > 8192)
    OR (NEW.severity = 'routine' AND (SELECT count(*) FROM media_revocations WHERE severity = 'routine') > 8192))
BEGIN SELECT RAISE(ABORT, 'pending media revocation capacity reached'); END;

DROP TRIGGER retire_media_grant;
CREATE TRIGGER retire_media_grant AFTER DELETE ON media_grants
WHEN NOT EXISTS (SELECT 1 FROM settings WHERE key = 'media_grant_reset')
BEGIN
    ` + enqueue("web_grant", "routine", "OLD.id", "OLD.path", "WHERE 1") + `
END;

DROP TRIGGER revoke_media_device;
CREATE TRIGGER revoke_media_device AFTER UPDATE OF revoked_at ON devices
WHEN OLD.revoked_at IS NULL AND NEW.revoked_at IS NOT NULL
BEGIN
    ` + enqueue("device", "critical", "OLD.playback_user", "''", "WHERE 1") + `
END;

CREATE TRIGGER rotate_media_device_credential AFTER UPDATE OF playback_password_hash ON devices
WHEN OLD.playback_password_hash IS NOT NEW.playback_password_hash
BEGIN
    ` + enqueue("device_credential", "routine", "OLD.playback_user", "''", "WHERE 1") + `
END;
`
}

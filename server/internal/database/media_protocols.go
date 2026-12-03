package database

import (
	"context"
	"database/sql"
	"errors"
)

type MediaProtocols struct {
	HLS    bool `json:"hls"`
	RTSP   bool `json:"rtsp"`
	WebRTC bool `json:"webrtc"`
}

var (
	ErrMediaProtocolCoverage = errors.New("at least one protocol must remain enabled for each client")
	ErrMediaProtocolPending  = errors.New("protocol closure is still being reconciled")
)

const mediaProtocolPrefix = "media_protocol_disabled:"

func (s *Store) MediaProtocols(ctx context.Context) (MediaProtocols, error) {
	var out MediaProtocols
	err := s.db.QueryRowContext(ctx, `SELECT
NOT EXISTS(SELECT 1 FROM settings WHERE key = 'media_protocol_disabled:hlssessions'),
NOT EXISTS(SELECT 1 FROM settings WHERE key = 'media_protocol_disabled:rtspsessions'),
NOT EXISTS(SELECT 1 FROM settings WHERE key = 'media_protocol_disabled:webrtcsessions')`).Scan(&out.HLS, &out.RTSP, &out.WebRTC)
	return out, err
}

type protocolQuery interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func mediaProtocolAllowed(ctx context.Context, db protocolQuery, group string) (bool, error) {
	var allowed bool
	err := db.QueryRowContext(ctx, `SELECT NOT EXISTS(SELECT 1 FROM settings WHERE key = ?)`, mediaProtocolPrefix+group).Scan(&allowed)
	return allowed, err
}

func (s *Store) MediaProtocolAllowed(ctx context.Context, group string) (bool, error) {
	return mediaProtocolAllowed(ctx, s.db, group)
}

// Commit the protocol gate and the watchdog-visible closure scope together.
// A protocol can be enabled again once MediaMTX closure has been confirmed.
func (s *Store) SetMediaProtocols(ctx context.Context, protocols MediaProtocols) error {
	if !protocols.HLS && !(protocols.RTSP && protocols.WebRTC) {
		return ErrMediaProtocolCoverage
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, entry := range []struct {
		group   string
		enabled bool
	}{{"hlssessions", protocols.HLS}, {"rtspsessions", protocols.RTSP}, {"webrtcsessions", protocols.WebRTC}} {
		current, err := mediaProtocolAllowed(ctx, tx, entry.group)
		if err != nil {
			return err
		}
		if current == entry.enabled {
			continue
		}
		key := mediaProtocolPrefix + entry.group
		if entry.enabled {
			var pending bool
			if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM media_revocations WHERE kind = 'protocol' AND subject = ?)`, entry.group).Scan(&pending); err != nil {
				return err
			}
			if pending {
				return ErrMediaProtocolPending
			}
			_, err = tx.ExecContext(ctx, `DELETE FROM settings WHERE key = ?`, key)
		} else {
			if _, err = tx.ExecContext(ctx, `INSERT INTO settings(key, value, updated_at) VALUES (?, '1', unixepoch())`, key); err != nil {
				return err
			}
			_, err = tx.ExecContext(ctx, `INSERT INTO media_revocations(kind, subject, path, oldest, cutoff, severity)
VALUES ('protocol', ?, '', CAST(unixepoch('subsec') * 1000 AS INTEGER), CAST(unixepoch('subsec') * 1000 AS INTEGER), 'critical')`, entry.group)
		}
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

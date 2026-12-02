package watchdog

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/livedock/livedock/server/internal/database"
)

type DBReader struct {
	store *database.Store
}

func OpenReader(ctx context.Context, cfg Config) (*DBReader, error) {
	store, err := database.OpenReadOnly(ctx, cfg.DBPath)
	if err != nil {
		return nil, err
	}
	if _, err := store.DB().ExecContext(ctx, "PRAGMA busy_timeout = 500"); err != nil {
		store.Close()
		return nil, err
	}
	if _, err := store.DB().ExecContext(ctx, "PRAGMA query_only = ON"); err != nil {
		store.Close()
		return nil, err
	}
	return &DBReader{store: store}, nil
}

func (r *DBReader) Counts(ctx context.Context) (database.MediaRevocationCounts, error) {
	return r.store.MediaRevocationCounts(ctx)
}

func (r *DBReader) Check(ctx context.Context) error {
	var version int
	if err := r.store.DB().QueryRowContext(ctx, `SELECT coalesce(max(version), 0) FROM schema_migrations`).Scan(&version); err != nil {
		return fmt.Errorf("read schema version: %w", err)
	}
	if version < 9 {
		return errors.New("watchdog requires SQLite schema 9")
	}
	var integrity string
	if err := r.store.DB().QueryRowContext(ctx, `PRAGMA quick_check`).Scan(&integrity); err != nil {
		return fmt.Errorf("read integrity: %w", err)
	}
	if integrity != "ok" {
		return fmt.Errorf("SQLite integrity check: %s", integrity)
	}
	return nil
}

func (r *DBReader) Close() error { return r.store.Close() }

type failingReader struct{ err error }

func (f failingReader) Counts(context.Context) (database.MediaRevocationCounts, error) {
	return database.MediaRevocationCounts{}, f.err
}

func FailingReader(err error) Reader { return failingReader{err: err} }

func OpenReaderWithRetry(ctx context.Context, cfg Config, timeout time.Duration) (*DBReader, error) {
	deadline := time.Now().Add(timeout)
	for {
		reader, err := OpenReader(ctx, cfg)
		if err == nil {
			return reader, nil
		}
		if time.Now().After(deadline) {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
}

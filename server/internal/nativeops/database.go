package nativeops

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/livedock/livedock/server/internal/database"
	"github.com/livedock/livedock/server/internal/model"
	"github.com/livedock/livedock/server/internal/security"
)

const Schema = 9

var apkName = regexp.MustCompile(`^[a-f0-9]{64}\.apk$`)
var uploadName = regexp.MustCompile(`^upload-[0-9]+\.part$`)

// SealDatabase is for stopped installations only. It uses SQLite's
// checkpoint, never a raw copy of a live WAL or a schema migration.
func SealDatabase(ctx context.Context, name string) error {
	if err := regular(name); err != nil {
		return err
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		if err := regular(name + suffix); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	u := url.URL{Scheme: "file", Path: name, RawQuery: "mode=rw"}
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return err
	}
	defer db.Close()
	var busy, log, written int
	if err := db.QueryRowContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy, &log, &written); err != nil || busy != 0 {
		return errors.New("could not consolidate the stopped SQLite database")
	}
	return nil
}

func CheckData(ctx context.Context, data, key string, sealed bool) error {
	name := filepath.Join(data, "livedock.db")
	if err := regular(name); err != nil {
		return err
	}
	var db *sql.DB
	var err error
	if sealed {
		var uri string
		uri, err = sealedURI(name)
		if err == nil {
			db, err = sql.Open("sqlite", uri)
		}
	} else {
		var store *database.Store
		store, err = database.OpenReadOnly(ctx, name)
		if err == nil {
			db = store.DB()
		}
	}
	if err != nil {
		return errors.New("cannot open SQLite for integrity verification")
	}
	defer db.Close()
	if err := checkIntegrity(ctx, db); err != nil {
		return err
	}
	if err := checkOrigins(ctx, db, key); err != nil {
		return err
	}
	refs, err := updateRefs(ctx, db)
	if err != nil {
		return err
	}
	for name, ref := range refs {
		st, hash, err := fingerprint(filepath.Join(data, "updates", name))
		if err != nil || st.Size() != ref.size || hash != ref.hash {
			return errors.New("an Android update referenced by SQLite is missing or does not match")
		}
	}
	return nil
}

func sealedURI(name string) (string, error) {
	if err := regular(name); err != nil {
		return "", err
	}
	if st, err := os.Lstat(name + "-wal"); err == nil && (!st.Mode().IsRegular() || st.Size() != 0) || err != nil && !os.IsNotExist(err) {
		return "", errors.New("checkpoint contains an unconsolidated WAL")
	}
	u := url.URL{Scheme: "file", Path: name, RawQuery: "mode=ro&immutable=1"}
	return u.String(), nil
}

// Compare all schema SQL and row data, including revocations and sqlite_sequence.
// A service restart can change the database page/header bytes without changing
// any row. Compare typed values and multiplicity even in WITHOUT ROWID tables.
func sameDatabase(ctx context.Context, live, backup string) (bool, error) {
	left, err := sealedURI(live)
	if err != nil {
		return false, err
	}
	right, err := sealedURI(backup)
	if err != nil {
		return false, err
	}
	db, err := sql.Open("sqlite", left)
	if err != nil {
		return false, err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if err := checkIntegrity(ctx, db); err != nil {
		return false, err
	}
	if _, err := db.ExecContext(ctx, "ATTACH DATABASE ? AS checkpoint", right); err != nil {
		return false, err
	}
	same, err := sameRows(ctx, db, "SELECT type,name,tbl_name,sql FROM main.sqlite_schema", "SELECT type,name,tbl_name,sql FROM checkpoint.sqlite_schema")
	if err != nil || !same {
		return same, err
	}
	tables, err := stringRows(ctx, db, "SELECT name FROM main.sqlite_schema WHERE type='table'")
	if err != nil {
		return false, err
	}
	for _, table := range tables {
		columns, err := stringRows(ctx, db, "SELECT name FROM pragma_table_info(?, 'main')", table)
		if err != nil || len(columns) == 0 {
			return false, err
		}
		var projection, groups []string
		for _, name := range columns {
			col := quoteIdentifier(name)
			projection = append(projection, "typeof("+col+")", "CAST("+col+" AS BLOB)")
			groups = append(groups, fmt.Sprint(len(projection)-1), fmt.Sprint(len(projection)))
		}
		query := "SELECT " + strings.Join(projection, ",") + ",count(*) FROM "
		ident := quoteIdentifier(table)
		group := " GROUP BY " + strings.Join(groups, ",")
		same, err := sameRows(ctx, db, query+"main."+ident+group, query+"checkpoint."+ident+group)
		if err != nil || !same {
			return same, err
		}
	}
	return true, nil
}

func quoteIdentifier(name string) string { return `"` + strings.ReplaceAll(name, `"`, `""`) + `"` }

func sameRows(ctx context.Context, db *sql.DB, left, right string) (bool, error) {
	var different bool
	err := db.QueryRowContext(ctx, "SELECT EXISTS("+left+" EXCEPT "+right+") OR EXISTS("+right+" EXCEPT "+left+")").Scan(&different)
	return !different, err
}

func stringRows(ctx context.Context, db *sql.DB, query string, args ...any) ([]string, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var values []string
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, rows.Err()
}

func checkIntegrity(ctx context.Context, db *sql.DB) error {
	var min, max, count int
	err := db.QueryRowContext(ctx, "SELECT min(version), max(version), count(*) FROM schema_migrations").Scan(&min, &max, &count)
	if err != nil || min != 1 || max != Schema || count != Schema {
		return fmt.Errorf("SQLite schema is not the required schema %d", Schema)
	}
	var integrity string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&integrity); err != nil || integrity != "ok" {
		return errors.New("SQLite integrity check failed")
	}
	rows, err := db.QueryContext(ctx, "PRAGMA foreign_key_check")
	if err != nil {
		return errors.New("could not verify SQLite references")
	}
	defer rows.Close()
	if rows.Next() || rows.Err() != nil {
		return errors.New("SQLite foreign key check failed")
	}
	return nil
}

func checkOrigins(ctx context.Context, db *sql.DB, key string) error {
	if err := regular(key); err != nil {
		return err
	}
	cipher, err := security.LoadCipher(key)
	if err != nil {
		return errors.New("master key is not usable")
	}
	rows, err := db.QueryContext(ctx, `
		SELECT camera_id, role, url_enc, username_enc, password_enc FROM camera_streams
		UNION ALL
		SELECT camera_id, 'MAIN', url_enc, username_enc, password_enc FROM sources`)
	if err != nil {
		return errors.New("could not inspect encrypted origins")
	}
	defer rows.Close()
	for rows.Next() {
		var id, role string
		var u, username, password []byte
		if err := rows.Scan(&id, &role, &u, &username, &password); err != nil {
			return errors.New("could not inspect an encrypted origin")
		}
		prefix := ""
		if role == model.StreamSub {
			prefix = "sub_"
		}
		for field, value := range map[string][]byte{"url": u, "username": username, "password": password} {
			if field != "url" && len(value) == 0 {
				continue
			}
			decoded, err := cipher.OpenSource(value, id, prefix+field)
			if err != nil {
				return errors.New("master key cannot decrypt an origin")
			}
			clear(decoded)
		}
	}
	if rows.Err() != nil {
		return errors.New("could not finish origin verification")
	}
	return nil
}

type artifactReference struct {
	size int64
	hash string
}

func updateRefs(ctx context.Context, db *sql.DB) (map[string]artifactReference, error) {
	rows, err := db.QueryContext(ctx, "SELECT DISTINCT file_name, size_bytes, sha256 FROM android_updates")
	if err != nil {
		return nil, errors.New("cannot inspect APK references")
	}
	defer rows.Close()
	refs := map[string]artifactReference{}
	for rows.Next() {
		var name string
		var ref artifactReference
		if err := rows.Scan(&name, &ref.size, &ref.hash); err != nil ||
			!apkName.MatchString(name) || name != ref.hash+".apk" || ref.size <= 0 {
			return nil, errors.New("invalid APK reference")
		}
		refs[name] = ref
	}
	return refs, rows.Err()
}

type APKReport struct {
	Orphans int   `json:"unreferenced_valid_apks"`
	Uploads int   `json:"abandoned_upload_files"`
	Unknown int   `json:"unknown_entries_left_in_place"`
	Bytes   int64 `json:"recoverable_bytes"`
}

// InspectAPKs requires a stopped Server and the maintenance lock. Removal is
// an atomic move to a private quarantine on the same filesystem.
func InspectAPKs(ctx context.Context, data, quarantine string) (APKReport, error) {
	var report APKReport
	store, err := database.OpenReadOnly(ctx, filepath.Join(data, "livedock.db"))
	if err != nil {
		return report, err
	}
	defer store.Close()
	if err := checkIntegrity(ctx, store.DB()); err != nil {
		return report, err
	}
	refs, err := updateRefs(ctx, store.DB())
	if err != nil {
		return report, err
	}
	root := filepath.Join(data, "updates")
	for _, subdir := range []string{"", ".upload"} {
		dir := filepath.Join(root, subdir)
		st, err := os.Lstat(dir)
		if err != nil || !st.IsDir() {
			return report, errors.New("APK storage directory missing or not a directory")
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return report, err
		}
		for _, entry := range entries {
			name := entry.Name()
			if subdir == "" && name == ".upload" {
				continue
			}
			if _, exists := refs[name]; exists {
				continue
			}
			filename := filepath.Join(dir, name)
			if subdir == "" && apkName.MatchString(name) && entry.Type().IsRegular() {
				st, hash, err := fingerprint(filename)
				if err != nil || name != hash+".apk" {
					report.Unknown++
					continue
				}
				report.Orphans++
				report.Bytes += st.Size()
			} else if subdir == ".upload" && uploadName.MatchString(name) && entry.Type().IsRegular() {
				if err := regular(filename); err != nil {
					return report, err
				}
				st, err := entry.Info()
				if err != nil || time.Since(st.ModTime()) < 24*time.Hour {
					report.Unknown++
					continue
				}
				report.Uploads++
				report.Bytes += st.Size()
			} else {
				report.Unknown++
				continue
			}
			if quarantine != "" {
				if err := os.Rename(filename, filepath.Join(quarantine, name)); err != nil {
					return report, fmt.Errorf("could not quarantine an eligible file; no cross-filesystem copy: %w", err)
				}
			}
		}
	}
	return report, nil
}

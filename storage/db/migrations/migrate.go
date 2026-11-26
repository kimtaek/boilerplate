// Package migrations is called only by the explicit migrate CLI and isolated tests.
package migrations

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"

	"boilerplate/storage"
)

type Migration struct {
	ID               string `json:"id"`
	Forward          string `json:"forward"`
	Rollback         string `json:"rollback"`
	Checksum         string `json:"checksum"`
	RollbackChecksum string `json:"rollback_checksum"`
}

var sources = map[string]fs.FS{}

func Register(driver string, files fs.FS) { sources[driver] = files }
func hash(data []byte) string             { sum := sha256.Sum256(data); return hex.EncodeToString(sum[:]) }

// Plan validates both sides without opening a database connection.
func Plan(driver string) ([]Migration, error) {
	files := sources[driver]
	if files == nil {
		return nil, storage.ErrUnknownDriver
	}
	data, err := fs.ReadFile(files, "migration/manifest.json")
	if err != nil {
		return nil, err
	}
	var list []Migration
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, errors.New("empty migration manifest")
	}
	seen := map[string]bool{}
	named := map[string]bool{}
	for _, m := range list {
		if m.ID == "" || seen[m.ID] {
			return nil, errors.New("empty or duplicate migration ID")
		}
		seen[m.ID] = true
		if m.Forward != m.ID+".sql" || m.Rollback != m.ID+".rollback.sql" || path.Base(m.ID) != m.ID || !fs.ValidPath(m.ID) || m.ID == "." {
			return nil, errors.New("invalid forward/rollback pairing")
		}
		for name, sum := range map[string]string{m.Forward: m.Checksum, m.Rollback: m.RollbackChecksum} {
			content, err := fs.ReadFile(files, "migration/"+name)
			if err != nil {
				return nil, err
			}
			if len(strings.TrimSpace(string(content))) == 0 || hash(content) != sum {
				return nil, fmt.Errorf("checksum mismatch: %s", name)
			}
			named[name] = true
		}
	}
	entries, err := fs.ReadDir(files, "migration")
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".sql") && !named[entry.Name()] {
			return nil, fmt.Errorf("unmanaged SQL: %s", entry.Name())
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list, nil
}

func placeholder(driver string, n int) string {
	if driver == "postgres" {
		return fmt.Sprintf("$%d", n)
	}
	return "?"
}

func readState(ctx context.Context, d storage.SQLDriver, list []Migration) (map[string]bool, error) {
	rows, err := d.SQLDB().QueryContext(ctx, "SELECT id, checksum, rollback_checksum, state FROM schema_migrations")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	known := map[string]Migration{}
	for _, m := range list {
		known[m.ID] = m
	}
	applied := map[string]bool{}
	for rows.Next() {
		var id, forward, rollback, state string
		if err := rows.Scan(&id, &forward, &rollback, &state); err != nil {
			return nil, err
		}
		m, ok := known[id]
		if !ok || m.Checksum != forward || m.RollbackChecksum != rollback {
			return nil, fmt.Errorf("migration history checksum mismatch: %s", id)
		}
		if state != "applied" {
			return nil, fmt.Errorf("migration %s is incomplete; manual inspection required, no automatic retry", id)
		}
		applied[id] = true
	}
	return applied, rows.Err()
}

func Apply(ctx context.Context, d storage.SQLDriver) error {
	list, err := Plan(d.DialectName())
	if err != nil {
		return err
	}
	_, err = d.SQLDB().ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
 id VARCHAR(128) PRIMARY KEY, checksum VARCHAR(64) NOT NULL, rollback_checksum VARCHAR(64) NOT NULL,
 state VARCHAR(16) NOT NULL, created_ts BIGINT NOT NULL, updated_ts BIGINT NOT NULL)`)
	if err != nil {
		return err
	}
	applied, err := readState(ctx, d, list)
	if err != nil {
		return err
	}
	for _, m := range list {
		if applied[m.ID] {
			continue
		}
		now := time.Now().Unix()
		q := "INSERT INTO schema_migrations(id, checksum, rollback_checksum, state, created_ts, updated_ts) VALUES (" + placeholder(d.DialectName(), 1) + ", " + placeholder(d.DialectName(), 2) + ", " + placeholder(d.DialectName(), 3) + ", 'applying', " + placeholder(d.DialectName(), 4) + ", " + placeholder(d.DialectName(), 5) + ")"
		if _, err := d.SQLDB().ExecContext(ctx, q, m.ID, m.Checksum, m.RollbackChecksum, now, now); err != nil {
			return err
		}
		content, err := fs.ReadFile(sources[d.DialectName()], "migration/"+m.Forward)
		if err != nil {
			return err
		}
		tx, err := d.SQLDB().BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		// shortcut: initial schemas contain no quoted semicolons; use a SQL parser before adding routines or complex scripts.
		for _, statement := range strings.Split(string(content), ";") {
			if strings.TrimSpace(statement) == "" {
				continue
			}
			if _, err = tx.ExecContext(ctx, statement); err != nil {
				tx.Rollback()
				return fmt.Errorf("migration %s failed; inspect schema before retry: %w", m.ID, err)
			}
		}
		q = "UPDATE schema_migrations SET state = 'applied', updated_ts = " + placeholder(d.DialectName(), 1) + " WHERE id = " + placeholder(d.DialectName(), 2)
		if _, err = tx.ExecContext(ctx, q, time.Now().Unix(), m.ID); err != nil {
			tx.Rollback()
			return err
		}
		if err = tx.Commit(); err != nil {
			return err
		}
	}
	return Verify(ctx, d)
}

func Verify(ctx context.Context, d storage.SQLDriver) error {
	list, err := Plan(d.DialectName())
	if err != nil {
		return err
	}
	applied, err := readState(ctx, d, list)
	if err != nil {
		return err
	}
	if len(applied) != len(list) {
		return errors.New("pending migrations")
	}
	for _, q := range []string{
		"SELECT id,email,username,password_hash,status,created_ts,updated_ts FROM users WHERE 1=0",
		"SELECT id,code,name,created_ts,updated_ts FROM roles WHERE 1=0",
		"SELECT role_id,permission,created_ts,updated_ts FROM role_permissions WHERE 1=0",
		"SELECT user_id,role_id,created_ts,updated_ts FROM user_roles WHERE 1=0",
		"SELECT id,user_id,token_hash,expires_ts,revoked,created_ts,updated_ts FROM access_tokens WHERE 1=0",
		"SELECT id,owner_id,name,path,size,created_ts,updated_ts FROM files WHERE 1=0",
	} {
		rows, err := d.SQLDB().QueryContext(ctx, q)
		if err != nil {
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}
	}
	return nil
}

package sqlite

import (
	"database/sql"
	"embed"
	"errors"
	"strings"

	"boilerplate/storage"
	"boilerplate/storage/db/migrations"
	"boilerplate/storage/db/sqlstore"
	driver "modernc.org/sqlite"
)

//go:embed migration/*
var schema embed.FS

func init() { storage.Register("sqlite", NewDB); migrations.Register("sqlite", schema) }
func Normalize(err error) error {
	var e *driver.Error
	if errors.As(err, &e) {
		switch e.Code() {
		case 1555, 2067:
			return storage.ErrConflict
		case 787, 1811:
			return storage.ErrReference
		}
	}
	return err
}
func NewDB(dsn string) (storage.Driver, error) {
	if dsn == "" || strings.ContainsAny(dsn, "?:") {
		return nil, errors.New("sqlite DSN must be a local file path")
	}
	conn, err := sql.Open("sqlite", dsn+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, errors.New("cannot open sqlite driver")
	}
	conn.SetMaxOpenConns(1)
	return &sqlstore.DB{Conn: conn, Dialect: sqlstore.Dialect{
		Name: "sqlite", Rebind: sqlstore.Question, InsertID: sqlstore.LastInsertID, Normalize: Normalize,
		UpsertPermission: "INSERT INTO role_permissions(role_id, permission, created_ts, updated_ts) VALUES (?, ?, ?, ?) ON CONFLICT(role_id, permission) DO UPDATE SET updated_ts = excluded.updated_ts",
	}}, nil
}

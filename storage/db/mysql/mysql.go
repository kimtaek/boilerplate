package mysql

import (
	"database/sql"
	"embed"
	"errors"
	"time"

	"boilerplate/storage"
	"boilerplate/storage/db/migrations"
	"boilerplate/storage/db/sqlstore"
	driver "github.com/go-sql-driver/mysql"
)

//go:embed migration/*
var schema embed.FS

func init() {
	storage.Register("mysql", NewDB)
	migrations.Register("mysql", schema)
}
func Normalize(err error) error {
	var e *driver.MySQLError
	if errors.As(err, &e) {
		switch e.Number {
		case 1062:
			return storage.ErrConflict
		case 1451, 1452:
			return storage.ErrReference
		}
	}
	return err
}
func NewDB(dsn string) (storage.Driver, error) {
	cfg, err := driver.ParseDSN(dsn)
	if err != nil {
		return nil, errors.New("invalid mysql DSN")
	}
	cfg.ParseTime = true
	cfg.MultiStatements = false
	cfg.Timeout, cfg.ReadTimeout, cfg.WriteTimeout = 5*time.Second, 10*time.Second, 10*time.Second
	conn, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return nil, errors.New("cannot open mysql driver")
	}
	conn.SetConnMaxLifetime(3 * time.Minute)
	conn.SetMaxOpenConns(10)
	return &sqlstore.DB{Conn: conn, Dialect: sqlstore.Dialect{
		Name: "mysql", Rebind: sqlstore.Question, InsertID: sqlstore.LastInsertID, Normalize: Normalize,
		UpsertPermission: "INSERT INTO role_permissions(role_id, permission, created_ts, updated_ts) VALUES (?, ?, ?, ?) ON DUPLICATE KEY UPDATE updated_ts = VALUES(updated_ts)",
	}}, nil
}

package postgres

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"time"

	"boilerplate/storage"
	"boilerplate/storage/db/migrations"
	"boilerplate/storage/db/sqlstore"
	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed migration/*
var schema embed.FS

func init() { storage.Register("postgres", NewDB); migrations.Register("postgres", schema) }
func Normalize(err error) error {
	var e *pgconn.PgError
	if errors.As(err, &e) {
		switch e.Code {
		case "23505":
			return storage.ErrConflict
		case "23503":
			return storage.ErrReference
		}
	}
	return err
}
func NewDB(dsn string) (storage.Driver, error) {
	conn, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, errors.New("invalid postgres DSN")
	}
	conn.SetMaxOpenConns(10)
	conn.SetConnMaxLifetime(3 * time.Minute)
	return &sqlstore.DB{Conn: conn, Dialect: sqlstore.Dialect{
		Name: "postgres", Rebind: sqlstore.Dollar, Normalize: Normalize,
		InsertID: func(ctx context.Context, tx *sql.Tx, query string, args ...any) (int64, error) {
			var id int64
			err := tx.QueryRowContext(ctx, query+" RETURNING id", args...).Scan(&id)
			return id, err
		},
		UpsertPermission: "INSERT INTO role_permissions(role_id, permission, created_ts, updated_ts) VALUES (?, ?, ?, ?) ON CONFLICT(role_id, permission) DO UPDATE SET updated_ts = excluded.updated_ts",
	}}, nil
}

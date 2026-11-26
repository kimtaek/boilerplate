package sqlstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"boilerplate/storage"
)

type Dialect struct {
	Name             string
	Rebind           func(string) string
	InsertID         func(context.Context, *sql.Tx, string, ...any) (int64, error)
	UpsertPermission string
	Normalize        func(error) error
}

type DB struct {
	Conn    *sql.DB
	Dialect Dialect
}

func (d *DB) SQLDB() *sql.DB                 { return d.Conn }
func (d *DB) DialectName() string            { return d.Dialect.Name }
func (d *DB) Close() error                   { return d.Conn.Close() }
func (d *DB) Ping(ctx context.Context) error { return d.Conn.PingContext(ctx) }
func (d *DB) query(q string) string          { return d.Dialect.Rebind(q) }
func (d *DB) normalize(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return storage.ErrNotFound
	}
	return d.Dialect.Normalize(err)
}
func (d *DB) exec(ctx context.Context, q string, args ...any) error {
	result, err := d.Conn.ExecContext(ctx, d.query(q), args...)
	if err != nil {
		return d.normalize(err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return storage.ErrNotFound
	}
	return nil
}
func LastInsertID(ctx context.Context, tx *sql.Tx, q string, args ...any) (int64, error) {
	result, err := tx.ExecContext(ctx, q, args...)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}
func Question(q string) string { return q }
func Dollar(q string) string {
	var b strings.Builder
	n := 0
	for _, c := range q {
		if c == '?' {
			n++
			fmt.Fprintf(&b, "$%d", n)
		} else {
			b.WriteRune(c)
		}
	}
	return b.String()
}

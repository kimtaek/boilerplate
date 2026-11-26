package sqlstore_test

import (
	"errors"
	"strings"
	"testing"

	"boilerplate/storage"
	"boilerplate/storage/db/mysql"
	"boilerplate/storage/db/postgres"
	"boilerplate/storage/db/sqlstore"
	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestSQLDialectsWithoutConnections(t *testing.T) {
	q := "SELECT id FROM users WHERE email = ? AND status = ? LIMIT ? OFFSET ?"
	want := "SELECT id FROM users WHERE email = $1 AND status = $2 LIMIT $3 OFFSET $4"
	if got := sqlstore.Dollar(q); got != want {
		t.Fatalf("postgres placeholders: %s", got)
	}
	if got := sqlstore.Question(q); got != q {
		t.Fatal("mysql/sqlite placeholders changed")
	}
	if !errors.Is(mysql.Normalize(&mysqlDriver.MySQLError{Number: 1062}), storage.ErrConflict) {
		t.Fatal("mysql conflict normalization")
	}
	if !errors.Is(postgres.Normalize(&pgconn.PgError{Code: "23505"}), storage.ErrConflict) {
		t.Fatal("postgres conflict normalization")
	}
	for _, item := range []struct{ driver, dsn, upsert string }{
		{"mysql", "USER:PASSWORD@tcp(127.0.0.1:3306)/DATABASE", "ON DUPLICATE KEY UPDATE"},
		{"postgres", "postgres://USER:PASSWORD@127.0.0.1:5432/DATABASE?sslmode=disable", "ON CONFLICT"},
	} {
		// sql.Open builds a lazy handle; this test never calls Ping or queries it.
		d, err := storage.Open(item.driver, item.dsn)
		if err != nil {
			t.Fatal(err)
		}
		dialect := d.(*sqlstore.DB).Dialect
		if !strings.Contains(dialect.UpsertPermission, item.upsert) {
			t.Fatal("wrong upsert dialect")
		}
		d.Close()
	}
}

package migrations_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"boilerplate/storage"
	"boilerplate/storage/db"
	"boilerplate/storage/db/migrations"
)

func TestManifestPairingAndChecksums(t *testing.T) {
	for _, driver := range []string{"mysql", "postgres", "sqlite"} {
		list, err := migrations.Plan(driver)
		if err != nil {
			t.Fatal(driver, err)
		}
		if len(list) != 1 || len(list[0].Checksum) != 64 || len(list[0].RollbackChecksum) != 64 {
			t.Fatal("missing checksums")
		}
	}
	migrations.Register("tampered", fstest.MapFS{
		"migration/manifest.json":    &fstest.MapFile{Data: []byte(`[{"id":"001","forward":"001.sql","rollback":"001.rollback.sql","checksum":"bad","rollback_checksum":"bad"}]`)},
		"migration/001.sql":          &fstest.MapFile{Data: []byte("SELECT 1;")},
		"migration/001.rollback.sql": &fstest.MapFile{Data: []byte("SELECT 1;")},
	})
	if _, err := migrations.Plan("tampered"); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatal("tampered SQL accepted")
	}
}
func TestSQLiteMigrationHistoryAndRollback(t *testing.T) {
	root, err := filepath.Abs("../../../data")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(root, "migration-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	driver, err := db.NewDBDriver("sqlite", filepath.Join(dir, "test.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer driver.Close()
	d := driver.(storage.SQLDriver)
	ctx := context.Background()
	if err := migrations.Verify(ctx, d); err == nil {
		t.Fatal("unmigrated database verified")
	}
	if err := migrations.Apply(ctx, d); err != nil {
		t.Fatal(err)
	}
	if err := migrations.Apply(ctx, d); err != nil {
		t.Fatal("idempotent apply:", err)
	}
	if _, err := d.SQLDB().ExecContext(ctx, "UPDATE schema_migrations SET state='applying'"); err != nil {
		t.Fatal(err)
	}
	if err := migrations.Apply(ctx, d); err == nil || !strings.Contains(err.Error(), "manual inspection") {
		t.Fatal("incomplete migration retried")
	}
	if _, err := d.SQLDB().ExecContext(ctx, "UPDATE schema_migrations SET state='applied', checksum='tampered'"); err != nil {
		t.Fatal(err)
	}
	if err := migrations.Verify(ctx, d); err == nil {
		t.Fatal("history drift accepted")
	}
	rollback, err := os.ReadFile("../sqlite/migration/001_initial.rollback.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range strings.Split(string(rollback), ";") {
		if strings.TrimSpace(q) != "" {
			if _, err := d.SQLDB().ExecContext(ctx, q); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := driver.ListRoles(ctx); err == nil {
		t.Fatal("rollback did not remove schema")
	}
}

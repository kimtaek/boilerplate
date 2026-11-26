package sqlite_test

import (
	"boilerplate/storage/db/migrations"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"boilerplate/storage"
	"boilerplate/storage/db"
)

func TestOpenDoesNotMigrate(t *testing.T) {
	path := filepath.Join(projectData(t), "unmigrated.sqlite")
	d, err := db.NewDBDriver("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err = d.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err = d.ListRoles(context.Background()); err == nil {
		t.Fatal("opening a database must not create application tables")
	}
	if _, err = storage.Open("invalid", path); err == nil {
		t.Fatal("unknown driver accepted")
	}
}

func projectData(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "data"), 0700); err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(filepath.Join(root, "data"), "test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	return dir
}

func TestReferencedRoleReturnsTypedError(t *testing.T) {
	d, err := db.NewDBDriver("sqlite", filepath.Join(projectData(t), "reference.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := migrations.Apply(context.Background(), d.(storage.SQLDriver)); err != nil {
		t.Fatal(err)
	}
	if _, err := d.CreateUser(context.Background(), &storage.User{Email: "reference@example.test", Username: "Reference", PasswordHash: "test-only-hash", Status: 1}, "member"); err != nil {
		t.Fatal(err)
	}
	if err := d.DeleteRole(context.Background(), 2); !errors.Is(err, storage.ErrProtected) {
		t.Fatalf("system role not protected: %v", err)
	}
	role, err := d.UpsertRole(context.Background(), &storage.Role{Code: "assigned", Name: "Assigned"})
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetUserRoles(context.Background(), 1, []int64{role.ID}); err != nil {
		t.Fatal(err)
	}
	if err := d.DeleteRole(context.Background(), role.ID); !errors.Is(err, storage.ErrReference) {
		t.Fatalf("foreign-key error not normalized: %T: %v", err, err)
	}
}

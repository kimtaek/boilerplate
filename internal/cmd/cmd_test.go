package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMigrationAndExplicitAdministratorCLI(t *testing.T) {
	root, err := filepath.Abs("../../data")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(root, "cmd-test-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	dsn := filepath.Join(dir, "cmd.sqlite")
	t.Setenv("BOILERPLATE_DRIVER", "sqlite")
	t.Setenv("BOILERPLATE_DSN", dsn)
	var out bytes.Buffer
	call := func(args []string, password string) error {
		out.Reset()
		return Execute(args, strings.NewReader(password), &out)
	}
	if err := call([]string{"migrate", "plan"}, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dsn); !os.IsNotExist(err) {
		t.Fatal("plan opened database")
	}
	if err := call([]string{"migrate", "verify"}, ""); err == nil {
		t.Fatal("unmigrated database verified")
	}
	if err := call([]string{"migrate", "apply"}, ""); err != nil {
		t.Fatal(err)
	}
	if err := call([]string{"migrate", "verify"}, ""); err != nil {
		t.Fatal(err)
	}
	if err := call([]string{"user", "create-admin", "admin@example.test"}, "correct-password\n"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "password") {
		t.Fatal("password exposed")
	}
	if err := call([]string{"user", "create-admin", "admin@example.test"}, "correct-password\n"); err == nil {
		t.Fatal("duplicate admin accepted")
	}
}

package profile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnvironmentOverridesFileAndSecretRequired(t *testing.T) {
	root, err := filepath.Abs("../../data")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(root, "profile-test-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "config.json")
	if err := os.WriteFile(file, []byte(`{"port":8181,"driver":"sqlite"}`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BOILERPLATE_PORT", "8282")
	t.Setenv("BOILERPLATE_JWT_SECRET", "")
	p, err := Load(file)
	if err != nil {
		t.Fatal(err)
	}
	if p.Port != 8282 {
		t.Fatal("env precedence")
	}
	if err := p.ValidateServer(); err == nil {
		t.Fatal("missing secret accepted")
	}
	p.JWTSecret = strings.Repeat("x", 32)
	if err := p.ValidateServer(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("BOILERPLATE_DRIVER", "invalid")
	if _, err := Load(file); err == nil {
		t.Fatal("invalid driver accepted")
	}
}

package frontend

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestStaticAssetsAndSPAFallback(t *testing.T) {
	root, err := filepath.Abs("../../../data")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	dir, err := os.MkdirTemp(root, "frontend-test-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>fixture</html>"), 0600); err != nil {
		t.Fatal(err)
	}
	e := echo.New()
	Register(e, dir)
	for _, test := range []struct {
		path   string
		status int
	}{{"/dashboard", 200}, {"/missing.js", 404}} {
		req := httptest.NewRequest("GET", test.path, nil)
		req.Header.Set("Accept", "text/html")
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != test.status {
			t.Fatalf("%s: %d", test.path, rec.Code)
		}
		if test.status == 200 && !strings.Contains(rec.Body.String(), "fixture") {
			t.Fatal("SPA fallback missing")
		}
	}
}

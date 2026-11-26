package frontend

import (
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/labstack/echo/v4"
)

// Register leaves API routes independent of the optional frontend build.
func Register(e *echo.Echo, dir string) {
	if dir == "" {
		return
	}
	if _, err := os.Stat(dir + "/index.html"); err != nil {
		return
	}
	files := os.DirFS(dir)
	handler := http.FileServer(http.FS(files))
	e.GET("/*", func(c echo.Context) error {
		name := strings.TrimPrefix(path.Clean(c.Request().URL.Path), "/")
		if _, err := fs.Stat(files, name); err != nil && strings.Contains(c.Request().Header.Get("Accept"), "text/html") && path.Ext(name) == "" {
			return c.File(dir + "/index.html")
		}
		handler.ServeHTTP(c.Response(), c.Request())
		return nil
	})
}

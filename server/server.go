package server

import (
	"context"
	"net"
	"net/http"
	"strconv"

	"boilerplate/server/profile"
	apiv1 "boilerplate/server/route/api/v1"
	"boilerplate/server/route/frontend"
	"boilerplate/server/version"
	"boilerplate/storage"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type Server struct {
	e       *echo.Echo
	api     *apiv1.APIV1Service
	Profile *profile.Profile
	Store   *storage.Storage
}

func NewServer(ctx context.Context, p *profile.Profile, store *storage.Storage) (*Server, error) {
	if err := p.ValidateServer(); err != nil {
		return nil, err
	}
	if err := store.Ping(ctx); err != nil {
		return nil, err
	}
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.Debug = false
	e.Use(middleware.Recover(), middleware.BodyLimit("12M"), middleware.Secure())
	s := &Server{e: e, Profile: p, Store: store}
	e.GET("/healthz", func(c echo.Context) error {
		if err := store.Ping(c.Request().Context()); err != nil {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
		}
		return c.JSON(http.StatusOK, map[string]string{"status": "ok", "version": version.Version})
	})
	api, err := apiv1.NewAPIV1Service(p, store)
	if err != nil {
		return nil, err
	}
	s.api = api
	if err := api.RegisterGateway(ctx, e); err != nil {
		api.Close()
		return nil, err
	}
	frontend.Register(e, p.FrontendDir)
	e.Server.ReadHeaderTimeout = 5 * 1e9
	e.Server.IdleTimeout = 60 * 1e9
	return s, nil
}
func (s *Server) Start(ctx context.Context) error {
	return s.e.Start(net.JoinHostPort(s.Profile.Addr, strconv.Itoa(s.Profile.Port)))
}
func (s *Server) Shutdown(ctx context.Context) error {
	err := s.e.Shutdown(ctx)
	s.api.Close()
	closeErr := s.Store.Close()
	if err != nil {
		return err
	}
	return closeErr
}
func (s *Server) GetEcho() *echo.Echo { return s.e }

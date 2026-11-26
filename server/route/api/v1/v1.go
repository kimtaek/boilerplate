package v1

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"sync"

	pb "boilerplate/proto/gen/api/v1"
	"boilerplate/server/profile"
	"boilerplate/storage"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/improbable-eng/grpc-web/go/grpcweb"
	"github.com/labstack/echo/v4"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const MaxFileSize = 8 << 20

type APIV1Service struct {
	pb.UnimplementedAuthServiceServer
	pb.UnimplementedUserServiceServer
	pb.UnimplementedRbacServiceServer
	pb.UnimplementedFileServiceServer
	Storage    *storage.Storage
	Profile    *profile.Profile
	grpcServer *grpc.Server
	conn       *grpc.ClientConn
	files      *os.Root
	fileMu     sync.Mutex
}

func NewAPIV1Service(p *profile.Profile, store *storage.Storage) (*APIV1Service, error) {
	if err := os.MkdirAll(p.Data, 0700); err != nil {
		return nil, err
	}
	files, err := os.OpenRoot(p.Data)
	if err != nil {
		return nil, err
	}
	s := &APIV1Service{Storage: store, Profile: p, files: files}
	s.grpcServer = grpc.NewServer(grpc.ChainUnaryInterceptor(s.recover, s.authenticate, s.authorize), grpc.MaxRecvMsgSize(MaxFileSize+4096), grpc.MaxSendMsgSize(MaxFileSize+4096))
	pb.RegisterAuthServiceServer(s.grpcServer, s)
	pb.RegisterUserServiceServer(s.grpcServer, s)
	pb.RegisterRbacServiceServer(s.grpcServer, s)
	pb.RegisterFileServiceServer(s.grpcServer, s)
	return s, nil
}

func (s *APIV1Service) RegisterGateway(ctx context.Context, e *echo.Echo) error {
	listener, err := net.Listen("tcp", net.JoinHostPort(s.Profile.Addr, strconv.Itoa(s.Profile.Port+1)))
	if err != nil {
		return err
	}
	conn, err := grpc.NewClient(net.JoinHostPort("127.0.0.1", strconv.Itoa(s.Profile.Port+1)), grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(MaxFileSize+4096), grpc.MaxCallSendMsgSize(MaxFileSize+4096)))
	if err != nil {
		listener.Close()
		return err
	}
	s.conn = conn
	mux := runtime.NewServeMux()
	for _, register := range []func(context.Context, *runtime.ServeMux, *grpc.ClientConn) error{
		pb.RegisterAuthServiceHandler, pb.RegisterUserServiceHandler, pb.RegisterRbacServiceHandler, pb.RegisterFileServiceHandler,
	} {
		if err := register(ctx, mux, conn); err != nil {
			conn.Close()
			listener.Close()
			return err
		}
	}
	e.Any("/api/v1/*", echo.WrapHandler(mux))
	wrapped := grpcweb.WrapServer(s.grpcServer, grpcweb.WithOriginFunc(func(string) bool { return true }))
	e.Any("/boilerplate.api.v1.*", func(c echo.Context) error {
		origin := c.Request().Header.Get("Origin")
		if origin != "" {
			parsed, err := url.Parse(origin)
			if err != nil || parsed.Host != c.Request().Host {
				return echo.NewHTTPError(http.StatusForbidden, "origin denied")
			}
		}
		wrapped.ServeHTTP(c.Response(), c.Request())
		return nil
	})
	go func() {
		if err := s.grpcServer.Serve(listener); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			slog.Error("gRPC server stopped")
		}
	}()
	return nil
}
func (s *APIV1Service) Close() {
	s.grpcServer.Stop()
	if s.conn != nil {
		s.conn.Close()
	}
	s.files.Close()
}

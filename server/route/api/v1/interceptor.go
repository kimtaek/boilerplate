package v1

import (
	"context"
	"crypto/subtle"
	"log/slog"
	"strconv"
	"strings"
	"time"

	pb "boilerplate/proto/gen/api/v1"
	"boilerplate/storage"
	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type identity struct {
	User    *storage.User
	TokenID string
}
type identityKey struct{}

func current(ctx context.Context) *identity { id, _ := ctx.Value(identityKey{}).(*identity); return id }
func publicMethod(method string) bool {
	return method == pb.AuthService_Register_FullMethodName || method == pb.AuthService_SignIn_FullMethodName
}
func (s *APIV1Service) recover(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (response any, err error) {
	defer func() {
		if recover() != nil {
			slog.Error("RPC panic", "method", info.FullMethod)
			err = status.Error(codes.Internal, "internal server error")
		}
	}()
	return next(ctx, req)
}
func (s *APIV1Service) authenticate(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
	if publicMethod(info.FullMethod) {
		return next(ctx, req)
	}
	md, _ := metadata.FromIncomingContext(ctx)
	values := md.Get("authorization")
	if len(values) != 1 {
		return nil, status.Error(codes.Unauthenticated, "bearer token required")
	}
	fields := strings.Fields(values[0])
	if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
		return nil, status.Error(codes.Unauthenticated, "bearer token required")
	}
	claims := &jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(fields[1], claims, func(*jwt.Token) (any, error) { return []byte(s.Profile.JWTSecret), nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithIssuer("boilerplate"))
	if err != nil || claims.ID == "" {
		return nil, status.Error(codes.Unauthenticated, "invalid or expired token")
	}
	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil || userID < 1 {
		return nil, status.Error(codes.Unauthenticated, "invalid subject")
	}
	token, err := s.Storage.GetAccessToken(ctx, claims.ID)
	if err != nil || token.Revoked || token.UserID != userID || token.ExpiresTs <= time.Now().Unix() || subtle.ConstantTimeCompare([]byte(token.Hash), []byte(storage.HashAccessToken(fields[1]))) != 1 {
		return nil, status.Error(codes.Unauthenticated, "token revoked or unavailable")
	}
	user, err := s.Storage.GetUser(ctx, userID)
	if err != nil || user.Status != int32(pb.UserStatus_USER_STATUS_ACTIVE) {
		return nil, status.Error(codes.Unauthenticated, "account unavailable")
	}
	return next(context.WithValue(ctx, identityKey{}, &identity{User: user, TokenID: claims.ID}), req)
}

var methodPermission = map[string]string{
	pb.UserService_ListUsers_FullMethodName:                   "users.read",
	pb.UserService_GetUser_FullMethodName:                     "users.read",
	pb.UserService_CreateUser_FullMethodName:                  "users.write",
	pb.UserService_UpdateUser_FullMethodName:                  "users.write",
	pb.UserService_DeleteUser_FullMethodName:                  "users.write",
	pb.RbacService_GetCurrentPermissionContext_FullMethodName: "rbac.context",
	pb.RbacService_ListRoles_FullMethodName:                   "rbac.manage",
	pb.RbacService_UpsertRole_FullMethodName:                  "rbac.manage",
	pb.RbacService_DeleteRole_FullMethodName:                  "rbac.manage",
	pb.RbacService_GetUserAccess_FullMethodName:               "rbac.manage",
	pb.RbacService_UpdateUserAccess_FullMethodName:            "rbac.manage",
	pb.FileService_CreateFile_FullMethodName:                  "files.create",
	pb.FileService_GetFile_FullMethodName:                     "files.read",
	pb.FileService_DeleteFile_FullMethodName:                  "files.delete",
}

func (s *APIV1Service) authorize(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
	if publicMethod(info.FullMethod) {
		return next(ctx, req)
	}
	if info.FullMethod == pb.AuthService_GetAuthStatus_FullMethodName || info.FullMethod == pb.AuthService_SignOut_FullMethodName {
		return next(ctx, req)
	}
	permission, ok := methodPermission[info.FullMethod]
	if !ok {
		return nil, status.Error(codes.PermissionDenied, "method not authorized")
	}
	id := current(ctx)
	permissions, err := s.Storage.Permissions(ctx, id.User.ID)
	if err != nil {
		return nil, apiError(err)
	}
	for _, p := range permissions {
		if p == "*" || p == permission {
			return next(ctx, req)
		}
	}
	return nil, status.Error(codes.PermissionDenied, "permission denied")
}

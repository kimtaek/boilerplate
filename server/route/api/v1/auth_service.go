package v1

import (
	"context"
	"crypto/rand"
	"errors"
	"strconv"
	"strings"
	"time"

	"boilerplate/internal/util"
	pb "boilerplate/proto/gen/api/v1"
	"boilerplate/storage"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *APIV1Service) createUser(ctx context.Context, email, password, username, role string) (*storage.User, error) {
	email, err := util.ValidateCredentials(email, password, username)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, status.Error(codes.Internal, "password hashing failed")
	}
	u, err := s.Storage.CreateUser(ctx, &storage.User{Email: email, Username: strings.TrimSpace(username), PasswordHash: string(hashed), Status: int32(pb.UserStatus_USER_STATUS_ACTIVE)}, role)
	if err != nil {
		return nil, apiError(err)
	}
	return u, nil
}
func (s *APIV1Service) Register(ctx context.Context, r *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	u, err := s.createUser(ctx, r.Email, r.Password, r.Username, "member")
	if err != nil {
		return nil, err
	}
	return &pb.RegisterResponse{User: userMessage(u)}, nil
}

var dummyPasswordHash, _ = bcrypt.GenerateFromPassword([]byte("unusable-login-placeholder"), bcrypt.DefaultCost)

func (s *APIV1Service) SignIn(ctx context.Context, r *pb.SignInRequest) (*pb.SignInResponse, error) {
	if len(r.Password) > 72 || len(r.Email) > 254 {
		return nil, status.Error(codes.InvalidArgument, "invalid credentials")
	}
	u, err := s.Storage.FindUserByEmail(ctx, strings.ToLower(strings.TrimSpace(r.Email)))
	if err != nil {
		if !errors.Is(err, storage.ErrNotFound) {
			return nil, apiError(err)
		}
		bcrypt.CompareHashAndPassword(dummyPasswordHash, []byte(r.Password))
		return nil, status.Error(codes.Unauthenticated, "invalid email or password")
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(r.Password)) != nil || u.Status != int32(pb.UserStatus_USER_STATUS_ACTIVE) {
		return nil, status.Error(codes.Unauthenticated, "invalid email or password")
	}
	now := time.Now()
	claims := jwt.RegisteredClaims{Issuer: "boilerplate", Subject: strconv.FormatInt(u.ID, 10), ID: rand.Text(), IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour))}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.Profile.JWTSecret))
	if err != nil {
		return nil, status.Error(codes.Internal, "token signing failed")
	}
	if err := s.Storage.CreateAccessToken(ctx, &storage.AccessToken{ID: claims.ID, Hash: storage.HashAccessToken(token), UserID: u.ID, CreatedTs: now.Unix(), ExpiresTs: claims.ExpiresAt.Unix()}); err != nil {
		return nil, apiError(err)
	}
	return &pb.SignInResponse{User: userMessage(u), Token: token}, nil
}
func (s *APIV1Service) SignOut(ctx context.Context, r *pb.SignOutRequest) (*pb.SignOutResponse, error) {
	if err := s.Storage.RevokeAccessToken(ctx, current(ctx).TokenID); err != nil {
		return nil, apiError(err)
	}
	return &pb.SignOutResponse{}, nil
}
func (s *APIV1Service) GetAuthStatus(ctx context.Context, r *pb.GetAuthStatusRequest) (*pb.GetAuthStatusResponse, error) {
	return &pb.GetAuthStatusResponse{User: userMessage(current(ctx).User)}, nil
}

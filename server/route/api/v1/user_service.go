package v1

import (
	pb "boilerplate/proto/gen/api/v1"
	"context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"strings"
	"unicode/utf8"
)

func (s *APIV1Service) ListUsers(ctx context.Context, r *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
	page, limit := r.Page, r.Limit
	if page == 0 {
		page = 1
	}
	if limit == 0 {
		limit = 20
	}
	if page < 1 || limit < 1 || limit > 100 || page > 1000000 {
		return nil, status.Error(codes.InvalidArgument, "invalid pagination")
	}
	users, total, err := s.Storage.ListUsers(ctx, int(limit), int(page-1)*int(limit))
	if err != nil {
		return nil, apiError(err)
	}
	response := &pb.ListUsersResponse{Data: []*pb.User{}, Meta: &pb.Metadata{TotalItem: int32(total), TotalPage: int32((total + int(limit) - 1) / int(limit)), CurrentPage: page, PerPage: limit}}
	for _, u := range users {
		response.Data = append(response.Data, userMessage(u))
	}
	return response, nil
}
func (s *APIV1Service) GetUser(ctx context.Context, r *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	if r.Id < 1 {
		return nil, status.Error(codes.InvalidArgument, "positive id required")
	}
	u, err := s.Storage.GetUser(ctx, r.Id)
	if err != nil {
		return nil, apiError(err)
	}
	return &pb.GetUserResponse{User: userMessage(u)}, nil
}
func (s *APIV1Service) CreateUser(ctx context.Context, r *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	u, err := s.createUser(ctx, r.Email, r.Password, r.Username, "member")
	if err != nil {
		return nil, err
	}
	return &pb.CreateUserResponse{User: userMessage(u)}, nil
}
func (s *APIV1Service) UpdateUser(ctx context.Context, r *pb.UpdateUserRequest) (*pb.UpdateUserResponse, error) {
	name := strings.TrimSpace(r.Username)
	if r.Id < 1 || !utf8.ValidString(name) || utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 100 {
		return nil, status.Error(codes.InvalidArgument, "positive id and valid username required")
	}
	if r.Status != pb.UserStatus_USER_STATUS_UNSPECIFIED && r.Status != pb.UserStatus_USER_STATUS_ACTIVE && r.Status != pb.UserStatus_USER_STATUS_DISABLED {
		return nil, status.Error(codes.InvalidArgument, "invalid status")
	}
	u, err := s.Storage.GetUser(ctx, r.Id)
	if err != nil {
		return nil, apiError(err)
	}
	u.Username = name
	if r.Status != pb.UserStatus_USER_STATUS_UNSPECIFIED {
		u.Status = int32(r.Status)
	}
	u, err = s.Storage.UpdateUser(ctx, u)
	if err != nil {
		return nil, apiError(err)
	}
	return &pb.UpdateUserResponse{User: userMessage(u)}, nil
}
func (s *APIV1Service) DeleteUser(ctx context.Context, r *pb.DeleteUserRequest) (*pb.DeleteUserResponse, error) {
	if r.Id < 1 {
		return nil, status.Error(codes.InvalidArgument, "positive id required")
	}
	if err := s.Storage.DeleteUser(ctx, r.Id); err != nil {
		return nil, apiError(err)
	}
	return &pb.DeleteUserResponse{}, nil
}

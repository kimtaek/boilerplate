package v1

import (
	pb "boilerplate/proto/gen/api/v1"
	"boilerplate/storage"
	"context"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

var roleCode = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)

func (s *APIV1Service) GetCurrentPermissionContext(ctx context.Context, r *pb.GetCurrentPermissionContextRequest) (*pb.GetCurrentPermissionContextResponse, error) {
	id := current(ctx).User.ID
	permissions, err := s.Storage.Permissions(ctx, id)
	if err != nil {
		return nil, apiError(err)
	}
	return &pb.GetCurrentPermissionContextResponse{UserId: id, Permissions: permissions}, nil
}
func (s *APIV1Service) ListRoles(ctx context.Context, r *pb.ListRolesRequest) (*pb.ListRolesResponse, error) {
	roles, err := s.Storage.ListRoles(ctx)
	if err != nil {
		return nil, apiError(err)
	}
	result := &pb.ListRolesResponse{Roles: []*pb.Role{}}
	for _, role := range roles {
		result.Roles = append(result.Roles, roleMessage(role))
	}
	return result, nil
}
func (s *APIV1Service) UpsertRole(ctx context.Context, r *pb.UpsertRoleRequest) (*pb.UpsertRoleResponse, error) {
	role := r.Role
	if role == nil || role.Id < 0 || !roleCode.MatchString(role.Code) || !utf8.ValidString(role.Name) || strings.TrimSpace(role.Name) == "" || utf8.RuneCountInString(role.Name) > 100 || len(role.Permissions) > len(storage.PermissionKeys) {
		return nil, status.Error(codes.InvalidArgument, "invalid role")
	}
	seen := map[string]bool{}
	for _, p := range role.Permissions {
		if !slices.Contains(storage.PermissionKeys, p) || seen[p] {
			return nil, status.Error(codes.InvalidArgument, "invalid or duplicate permission")
		}
		seen[p] = true
	}
	saved, err := s.Storage.UpsertRole(ctx, &storage.Role{ID: role.Id, Code: role.Code, Name: role.Name, Permissions: role.Permissions})
	if err != nil {
		return nil, apiError(err)
	}
	return &pb.UpsertRoleResponse{Role: roleMessage(saved)}, nil
}
func (s *APIV1Service) DeleteRole(ctx context.Context, r *pb.DeleteRoleRequest) (*pb.DeleteRoleResponse, error) {
	if r.Id < 1 {
		return nil, status.Error(codes.InvalidArgument, "positive id required")
	}
	if err := s.Storage.DeleteRole(ctx, r.Id); err != nil {
		return nil, apiError(err)
	}
	return &pb.DeleteRoleResponse{}, nil
}
func (s *APIV1Service) GetUserAccess(ctx context.Context, r *pb.GetUserAccessRequest) (*pb.GetUserAccessResponse, error) {
	if r.UserId < 1 {
		return nil, status.Error(codes.InvalidArgument, "positive user id required")
	}
	ids, err := s.Storage.UserRoles(ctx, r.UserId)
	if err != nil {
		return nil, apiError(err)
	}
	return &pb.GetUserAccessResponse{RoleIds: ids}, nil
}
func (s *APIV1Service) UpdateUserAccess(ctx context.Context, r *pb.UpdateUserAccessRequest) (*pb.UpdateUserAccessResponse, error) {
	if r.UserId < 1 || len(r.RoleIds) > 100 {
		return nil, status.Error(codes.InvalidArgument, "invalid user or roles")
	}
	seen := map[int64]bool{}
	for _, id := range r.RoleIds {
		if id < 1 || seen[id] {
			return nil, status.Error(codes.InvalidArgument, "invalid or duplicate role")
		}
		seen[id] = true
	}
	if err := s.Storage.SetUserRoles(ctx, r.UserId, r.RoleIds); err != nil {
		return nil, apiError(err)
	}
	return &pb.UpdateUserAccessResponse{RoleIds: r.RoleIds}, nil
}

package v1

import (
	pb "boilerplate/proto/gen/api/v1"
	"boilerplate/storage"
	"errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"log/slog"
)

func apiError(err error) error {
	switch {
	case errors.Is(err, storage.ErrNotFound):
		return status.Error(codes.NotFound, "resource not found")
	case errors.Is(err, storage.ErrConflict):
		return status.Error(codes.AlreadyExists, "resource already exists")
	case errors.Is(err, storage.ErrProtected):
		return status.Error(codes.FailedPrecondition, "system role or administrator is protected")
	case errors.Is(err, storage.ErrReference):
		return status.Error(codes.FailedPrecondition, "invalid or referenced resource")
	default:
		slog.Error("storage operation failed")
		return status.Error(codes.Internal, "storage operation failed")
	}
}
func userMessage(u *storage.User) *pb.User {
	return &pb.User{Id: u.ID, Email: u.Email, Username: u.Username, Status: pb.UserStatus(u.Status), CreatedTs: u.CreatedTs, UpdatedTs: u.UpdatedTs}
}
func roleMessage(r *storage.Role) *pb.Role {
	return &pb.Role{Id: r.ID, Code: r.Code, Name: r.Name, Permissions: r.Permissions}
}
func fileMessage(f *storage.File) *pb.File {
	return &pb.File{Id: f.ID, Name: f.Name, Size: f.Size, CreatedTs: f.CreatedTs}
}

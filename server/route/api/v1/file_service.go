package v1

import (
	pb "boilerplate/proto/gen/api/v1"
	"boilerplate/storage"
	"context"
	"crypto/rand"
	"errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

func validFileName(name string) bool {
	return name != "" && name != "." && name != ".." && len(name) <= 255 && utf8.ValidString(name) && !strings.ContainsAny(name, "/\\\x00\r\n")
}
func (s *APIV1Service) CreateFile(ctx context.Context, r *pb.CreateFileRequest) (*pb.CreateFileResponse, error) {
	if !validFileName(r.Name) || len(r.Data) > MaxFileSize {
		return nil, status.Error(codes.InvalidArgument, "valid filename and at most 8 MiB required")
	}
	s.fileMu.Lock()
	defer s.fileMu.Unlock()
	name := rand.Text()
	file, err := s.files.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, status.Error(codes.Internal, "cannot create file")
	}
	_, writeErr := file.Write(r.Data)
	if writeErr == nil {
		writeErr = file.Sync()
	}
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		s.removeFile(name)
		return nil, status.Error(codes.Internal, "cannot write file")
	}
	f, err := s.Storage.CreateFile(ctx, &storage.File{OwnerID: current(ctx).User.ID, Name: r.Name, Path: name, Size: int64(len(r.Data)), CreatedTs: time.Now().Unix()})
	if err != nil {
		s.removeFile(name)
		return nil, apiError(err)
	}
	return &pb.CreateFileResponse{File: fileMessage(f)}, nil
}
func (s *APIV1Service) removeFile(name string) {
	if err := s.files.Remove(name); err != nil && !errors.Is(err, os.ErrNotExist) {
		slog.Error("file cleanup failed", "file", name)
	}
}
func (s *APIV1Service) ownedFile(ctx context.Context, id int64) (*storage.File, error) {
	if id < 1 {
		return nil, status.Error(codes.InvalidArgument, "positive file id required")
	}
	f, err := s.Storage.GetFile(ctx, id)
	if err != nil {
		return nil, apiError(err)
	}
	if f.OwnerID != current(ctx).User.ID {
		return nil, status.Error(codes.PermissionDenied, "file owner required")
	}
	return f, nil
}
func (s *APIV1Service) GetFile(ctx context.Context, r *pb.GetFileRequest) (*pb.GetFileResponse, error) {
	s.fileMu.Lock()
	defer s.fileMu.Unlock()
	f, err := s.ownedFile(ctx, r.Id)
	if err != nil {
		return nil, err
	}
	file, err := s.files.Open(f.Path)
	if err != nil {
		return nil, status.Error(codes.Internal, "file content unavailable")
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, MaxFileSize+1))
	if err != nil || len(data) > MaxFileSize || int64(len(data)) != f.Size {
		return nil, status.Error(codes.Internal, "file content invalid")
	}
	return &pb.GetFileResponse{File: fileMessage(f), Data: data}, nil
}
func (s *APIV1Service) DeleteFile(ctx context.Context, r *pb.DeleteFileRequest) (*pb.DeleteFileResponse, error) {
	s.fileMu.Lock()
	defer s.fileMu.Unlock()
	f, err := s.ownedFile(ctx, r.Id)
	if err != nil {
		return nil, err
	}
	trash := f.Path + ".delete"
	if err := s.files.Rename(f.Path, trash); err != nil {
		return nil, status.Error(codes.Internal, "cannot stage file deletion")
	}
	if err := s.Storage.DeleteFile(ctx, f.ID); err != nil {
		if restoreErr := s.files.Rename(trash, f.Path); restoreErr != nil {
			slog.Error("file deletion restore failed", "file", f.Path)
		}
		return nil, apiError(err)
	}
	s.removeFile(trash)
	return &pb.DeleteFileResponse{}, nil
}

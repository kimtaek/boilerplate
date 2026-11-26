package storage

import "errors"

var (
	ErrUnknownDriver = errors.New("unknown storage driver")
	ErrNotFound      = errors.New("not found")
	ErrConflict      = errors.New("already exists")
	ErrProtected     = errors.New("system role or administrator is protected")
	ErrReference     = errors.New("invalid or referenced resource")
)

// Storage retains the project's service-to-driver boundary.
type Storage struct{ Driver }

func New(driver Driver) *Storage { return &Storage{Driver: driver} }

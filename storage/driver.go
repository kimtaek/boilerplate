package storage

import (
	"context"
	"database/sql"
)

// Driver is the complete persistence contract for the four example slices.
// Migrations deliberately are not part of application initialization.
type Driver interface {
	Close() error
	Ping(context.Context) error
	CreateUser(context.Context, *User, string) (*User, error)
	GetUser(context.Context, int64) (*User, error)
	FindUserByEmail(context.Context, string) (*User, error)
	ListUsers(context.Context, int, int) ([]*User, int, error)
	UpdateUser(context.Context, *User) (*User, error)
	DeleteUser(context.Context, int64) error
	CreateAccessToken(context.Context, *AccessToken) error
	GetAccessToken(context.Context, string) (*AccessToken, error)
	RevokeAccessToken(context.Context, string) error
	Permissions(context.Context, int64) ([]string, error)
	ListRoles(context.Context) ([]*Role, error)
	UpsertRole(context.Context, *Role) (*Role, error)
	DeleteRole(context.Context, int64) error
	UserRoles(context.Context, int64) ([]int64, error)
	SetUserRoles(context.Context, int64, []int64) error
	CreateFile(context.Context, *File) (*File, error)
	GetFile(context.Context, int64) (*File, error)
	DeleteFile(context.Context, int64) error
}

type Factory func(string) (Driver, error)

var factories = map[string]Factory{}

func Register(name string, factory Factory) {
	if factories[name] != nil {
		panic("duplicate storage driver: " + name)
	}
	factories[name] = factory
}

func Open(name, dsn string) (Driver, error) {
	f := factories[name]
	if f == nil {
		return nil, ErrUnknownDriver
	}
	return f(dsn)
}

// SQLDriver is used exclusively by the explicit migration CLI.
type SQLDriver interface {
	Driver
	SQLDB() *sql.DB
	DialectName() string
}

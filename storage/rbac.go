package storage

type Role struct {
	ID          int64
	Code, Name  string
	Permissions []string
}

var PermissionKeys = []string{
	"users.read", "users.write", "rbac.context", "rbac.manage",
	"files.create", "files.read", "files.delete",
}

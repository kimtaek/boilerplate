package storage

type File struct {
	ID, OwnerID, Size, CreatedTs int64
	Name, Path                   string
}

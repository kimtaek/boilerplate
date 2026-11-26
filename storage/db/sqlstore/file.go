package sqlstore

import (
	"boilerplate/storage"
	"context"
)

func (d *DB) CreateFile(ctx context.Context, f *storage.File) (*storage.File, error) {
	tx, err := d.Conn.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	f.ID, err = d.Dialect.InsertID(ctx, tx, d.query("INSERT INTO files(owner_id, name, path, size, created_ts, updated_ts) VALUES (?, ?, ?, ?, ?, ?)"), f.OwnerID, f.Name, f.Path, f.Size, f.CreatedTs, f.CreatedTs)
	if err != nil {
		return nil, d.normalize(err)
	}
	return f, tx.Commit()
}
func (d *DB) GetFile(ctx context.Context, id int64) (*storage.File, error) {
	f := &storage.File{}
	err := d.Conn.QueryRowContext(ctx, d.query("SELECT id, owner_id, name, path, size, created_ts FROM files WHERE id = ?"), id).Scan(&f.ID, &f.OwnerID, &f.Name, &f.Path, &f.Size, &f.CreatedTs)
	return f, d.normalize(err)
}
func (d *DB) DeleteFile(ctx context.Context, id int64) error {
	return d.exec(ctx, "DELETE FROM files WHERE id = ?", id)
}

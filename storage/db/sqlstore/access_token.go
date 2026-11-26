package sqlstore

import (
	"boilerplate/storage"
	"context"
	"time"
)

func (d *DB) CreateAccessToken(ctx context.Context, t *storage.AccessToken) error {
	_, err := d.Conn.ExecContext(ctx, d.query("INSERT INTO access_tokens(id, user_id, token_hash, expires_ts, revoked, created_ts, updated_ts) VALUES (?, ?, ?, ?, 0, ?, ?)"), t.ID, t.UserID, t.Hash, t.ExpiresTs, t.CreatedTs, t.CreatedTs)
	return d.normalize(err)
}
func (d *DB) GetAccessToken(ctx context.Context, id string) (*storage.AccessToken, error) {
	t := &storage.AccessToken{}
	var revoked int
	err := d.Conn.QueryRowContext(ctx, d.query("SELECT id, user_id, token_hash, expires_ts, revoked, created_ts FROM access_tokens WHERE id = ?"), id).Scan(&t.ID, &t.UserID, &t.Hash, &t.ExpiresTs, &revoked, &t.CreatedTs)
	t.Revoked = revoked != 0
	return t, d.normalize(err)
}
func (d *DB) RevokeAccessToken(ctx context.Context, id string) error {
	_, err := d.Conn.ExecContext(ctx, d.query("UPDATE access_tokens SET revoked = 1, updated_ts = ? WHERE id = ?"), time.Now().Unix(), id)
	return d.normalize(err)
}

package sqlstore

import (
	"context"
	"time"

	"boilerplate/storage"
)

const userColumns = "id, email, username, password_hash, status, created_ts, updated_ts"

func scanUser(row interface{ Scan(...any) error }) (*storage.User, error) {
	u := &storage.User{}
	err := row.Scan(&u.ID, &u.Email, &u.Username, &u.PasswordHash, &u.Status, &u.CreatedTs, &u.UpdatedTs)
	return u, err
}
func (d *DB) CreateUser(ctx context.Context, u *storage.User, role string) (*storage.User, error) {
	tx, err := d.Conn.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	now := time.Now().Unix()
	id, err := d.Dialect.InsertID(ctx, tx, d.query("INSERT INTO users(email, username, password_hash, status, created_ts, updated_ts) VALUES (?, ?, ?, ?, ?, ?)"), u.Email, u.Username, u.PasswordHash, u.Status, now, now)
	if err != nil {
		return nil, d.normalize(err)
	}
	result, err := tx.ExecContext(ctx, d.query("INSERT INTO user_roles(user_id, role_id, created_ts, updated_ts) SELECT ?, id, ?, ? FROM roles WHERE code = ?"), id, now, now, role)
	if err != nil {
		return nil, d.normalize(err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n != 1 {
		return nil, storage.ErrReference
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	u.ID, u.CreatedTs, u.UpdatedTs = id, now, now
	return u, nil
}
func (d *DB) GetUser(ctx context.Context, id int64) (*storage.User, error) {
	u, err := scanUser(d.Conn.QueryRowContext(ctx, d.query("SELECT "+userColumns+" FROM users WHERE id = ?"), id))
	return u, d.normalize(err)
}
func (d *DB) FindUserByEmail(ctx context.Context, email string) (*storage.User, error) {
	u, err := scanUser(d.Conn.QueryRowContext(ctx, d.query("SELECT "+userColumns+" FROM users WHERE email = ?"), email))
	return u, d.normalize(err)
}
func (d *DB) ListUsers(ctx context.Context, limit, offset int) ([]*storage.User, int, error) {
	var total int
	if err := d.Conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := d.Conn.QueryContext(ctx, d.query("SELECT "+userColumns+" FROM users ORDER BY id LIMIT ? OFFSET ?"), limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	users := []*storage.User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}
	return users, total, rows.Err()
}
func (d *DB) UpdateUser(ctx context.Context, u *storage.User) (*storage.User, error) {
	if u.Status == 2 {
		var count int
		if err := d.Conn.QueryRowContext(ctx, d.query("SELECT COUNT(*) FROM user_roles ur JOIN roles r ON r.id=ur.role_id WHERE ur.user_id=? AND r.code='admin'"), u.ID).Scan(&count); err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, storage.ErrProtected
		}
	}
	// MySQL can report zero changed rows on an identical update; existence is read separately.
	_, err := d.Conn.ExecContext(ctx, d.query("UPDATE users SET username = ?, status = ?, updated_ts = ? WHERE id = ?"), u.Username, u.Status, time.Now().Unix(), u.ID)
	if err != nil {
		return nil, d.normalize(err)
	}
	return d.GetUser(ctx, u.ID)
}
func (d *DB) DeleteUser(ctx context.Context, id int64) error {
	var count int
	if err := d.Conn.QueryRowContext(ctx, d.query("SELECT COUNT(*) FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE ur.user_id = ? AND r.code = 'admin'"), id).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return storage.ErrProtected
	}
	return d.exec(ctx, "DELETE FROM users WHERE id = ?", id)
}

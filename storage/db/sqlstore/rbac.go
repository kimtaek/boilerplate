package sqlstore

import (
	"boilerplate/storage"
	"context"
	"time"
)

func (d *DB) Permissions(ctx context.Context, userID int64) ([]string, error) {
	rows, err := d.Conn.QueryContext(ctx, d.query("SELECT DISTINCT rp.permission FROM role_permissions rp JOIN user_roles ur ON ur.role_id = rp.role_id WHERE ur.user_id = ? ORDER BY rp.permission"), userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	permissions := []string{}
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		permissions = append(permissions, p)
	}
	return permissions, rows.Err()
}
func (d *DB) ListRoles(ctx context.Context) ([]*storage.Role, error) {
	rows, err := d.Conn.QueryContext(ctx, "SELECT r.id, r.code, r.name, rp.permission FROM roles r LEFT JOIN role_permissions rp ON rp.role_id = r.id ORDER BY r.id, rp.permission")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	roles := []*storage.Role{}
	for rows.Next() {
		var id int64
		var code, name string
		var permission *string
		if err := rows.Scan(&id, &code, &name, &permission); err != nil {
			return nil, err
		}
		if len(roles) == 0 || roles[len(roles)-1].ID != id {
			roles = append(roles, &storage.Role{ID: id, Code: code, Name: name, Permissions: []string{}})
		}
		if permission != nil {
			roles[len(roles)-1].Permissions = append(roles[len(roles)-1].Permissions, *permission)
		}
	}
	return roles, rows.Err()
}
func (d *DB) UpsertRole(ctx context.Context, r *storage.Role) (*storage.Role, error) {
	if r.Code == "admin" || r.Code == "member" {
		return nil, storage.ErrProtected
	}
	tx, err := d.Conn.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	now := time.Now().Unix()
	if r.ID == 0 {
		r.ID, err = d.Dialect.InsertID(ctx, tx, d.query("INSERT INTO roles(code, name, created_ts, updated_ts) VALUES (?, ?, ?, ?)"), r.Code, r.Name, now, now)
	} else {
		var code string
		if err = tx.QueryRowContext(ctx, d.query("SELECT code FROM roles WHERE id = ?"), r.ID).Scan(&code); err != nil {
			return nil, d.normalize(err)
		}
		if code == "admin" || code == "member" {
			return nil, storage.ErrProtected
		}
		_, err = tx.ExecContext(ctx, d.query("UPDATE roles SET code = ?, name = ?, updated_ts = ? WHERE id = ?"), r.Code, r.Name, now, r.ID)
	}
	if err != nil {
		return nil, d.normalize(err)
	}
	if _, err = tx.ExecContext(ctx, d.query("DELETE FROM role_permissions WHERE role_id = ?"), r.ID); err != nil {
		return nil, err
	}
	for _, p := range r.Permissions {
		if _, err = tx.ExecContext(ctx, d.query(d.Dialect.UpsertPermission), r.ID, p, now, now); err != nil {
			return nil, d.normalize(err)
		}
	}
	return r, tx.Commit()
}
func (d *DB) DeleteRole(ctx context.Context, id int64) error {
	var code string
	if err := d.Conn.QueryRowContext(ctx, d.query("SELECT code FROM roles WHERE id = ?"), id).Scan(&code); err != nil {
		return d.normalize(err)
	}
	if code == "admin" || code == "member" {
		return storage.ErrProtected
	}
	return d.exec(ctx, "DELETE FROM roles WHERE id = ?", id)
}
func (d *DB) UserRoles(ctx context.Context, id int64) ([]int64, error) {
	if _, err := d.GetUser(ctx, id); err != nil {
		return nil, err
	}
	rows, err := d.Conn.QueryContext(ctx, d.query("SELECT role_id FROM user_roles WHERE user_id = ? ORDER BY role_id"), id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
func (d *DB) SetUserRoles(ctx context.Context, id int64, ids []int64) error {
	tx, err := d.Conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var userID int64
	if err := tx.QueryRowContext(ctx, d.query("SELECT id FROM users WHERE id = ?"), id).Scan(&userID); err != nil {
		return d.normalize(err)
	}
	var adminCount int
	if err := tx.QueryRowContext(ctx, d.query("SELECT COUNT(*) FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE ur.user_id = ? AND r.code = 'admin'"), id).Scan(&adminCount); err != nil {
		return err
	}
	if adminCount > 0 {
		return storage.ErrProtected
	}
	if _, err := tx.ExecContext(ctx, d.query("DELETE FROM user_roles WHERE user_id = ?"), id); err != nil {
		return err
	}
	now := time.Now().Unix()
	for _, roleID := range ids {
		var code string
		if err := tx.QueryRowContext(ctx, d.query("SELECT code FROM roles WHERE id = ?"), roleID).Scan(&code); err != nil {
			return d.normalize(err)
		}
		if code == "admin" {
			return storage.ErrProtected
		}
		if _, err := tx.ExecContext(ctx, d.query("INSERT INTO user_roles(user_id, role_id, created_ts, updated_ts) VALUES (?, ?, ?, ?)"), id, roleID, now, now); err != nil {
			return d.normalize(err)
		}
	}
	return tx.Commit()
}

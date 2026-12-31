// Package user はユーザー、ロールの関連、個人情報を DB で読み書きする。
package user

import (
	"context"
	"database/sql"
	"errors"

	model "go-sample-app-v1/models/user"

	"github.com/jmoiron/sqlx"
)

// Repository は DB にあるユーザー、ロールの関連、個人情報を扱う。
type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

// Register はユーザーを users に登録する。登録済みなら何もしない。
func (d *Repository) Register(ctx context.Context, sub string) error {
	const query = `INSERT INTO users (sub) VALUES ($1) ON CONFLICT (sub) DO NOTHING`
	_, err := d.db.ExecContext(ctx, query, sub)
	return err
}

// RolesOf はユーザーが持つロールの名前を返す。users にいなければ ErrNotFound を返す。
func (d *Repository) RolesOf(ctx context.Context, sub string) ([]string, error) {
	// ロールのないユーザーも 1 行になるように LEFT JOIN する。0 行なら users にいない。
	var rows []sql.NullString
	const query = `SELECT r.name FROM users u
		LEFT JOIN user_role_relations ur ON ur.user_id = u.id
		LEFT JOIN roles r ON r.id = ur.role_id
		WHERE u.sub = $1 ORDER BY r.name`
	if err := d.db.SelectContext(ctx, &rows, query, sub); err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, model.ErrNotFound
	}
	var roles []string
	for _, r := range rows {
		if r.Valid {
			roles = append(roles, r.String)
		}
	}
	return roles, nil
}

// SubsWithRole はロールを持つユーザーの識別子を返す。
func (d *Repository) SubsWithRole(ctx context.Context, role string) ([]string, error) {
	var subs []string
	const query = `SELECT u.sub FROM users u
		JOIN user_role_relations ur ON ur.user_id = u.id
		JOIN roles r ON r.id = ur.role_id
		WHERE r.name = $1`
	if err := d.db.SelectContext(ctx, &subs, query, role); err != nil {
		return nil, err
	}
	return subs, nil
}

// Profiles は登録されているすべてのユーザーの個人情報を、ユーザー識別子をキーにして返す。
func (d *Repository) Profiles(ctx context.Context) (map[string]model.Profile, error) {
	var rows []struct {
		Sub string `db:"sub"`
		model.Profile
	}
	const query = `SELECT sub, coalesce(name, '') AS name, coalesce(address, '') AS address
		FROM users`
	if err := d.db.SelectContext(ctx, &rows, query); err != nil {
		return nil, err
	}
	profiles := make(map[string]model.Profile, len(rows))
	for _, r := range rows {
		profiles[r.Sub] = r.Profile
	}
	return profiles, nil
}

// ProfileOf はユーザーの個人情報を返す。users にいなければ ErrNotFound を返す。
func (d *Repository) ProfileOf(ctx context.Context, sub string) (model.Profile, error) {
	var p model.Profile
	const query = `SELECT coalesce(name, '') AS name, coalesce(address, '') AS address FROM users WHERE sub = $1`
	err := d.db.GetContext(ctx, &p, query, sub)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Profile{}, model.ErrNotFound
	}
	return p, err
}

// SaveProfile は登録済みのユーザーの個人情報を保存する。空の項目は NULL にする。
func (d *Repository) SaveProfile(ctx context.Context, sub string, p model.Profile) error {
	const query = `UPDATE users SET name = nullif($2, ''), address = nullif($3, '') WHERE sub = $1`
	_, err := d.db.ExecContext(ctx, query, sub, p.Name, p.Address)
	return err
}

// AddRole は登録済みのユーザーにロールを付ける。すでに付いていれば何もしない。
// ユーザーかロールが存在しない場合は、NOT NULL の制約でエラーになる。
func (d *Repository) AddRole(ctx context.Context, sub, role string) error {
	const query = `INSERT INTO user_role_relations (user_id, role_id)
		VALUES ((SELECT id FROM users WHERE sub = $1), (SELECT id FROM roles WHERE name = $2))
		ON CONFLICT DO NOTHING`
	_, err := d.db.ExecContext(ctx, query, sub, role)
	return err
}

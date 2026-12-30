package user

import (
	"context"

	"github.com/jmoiron/sqlx"
)

// DAO は DB にあるユーザーとロールの関連を扱う。
type DAO struct {
	db *sqlx.DB
}

func NewDAO(db *sqlx.DB) *DAO {
	return &DAO{db: db}
}

// Register はユーザーを users に登録する。登録済みなら何もしない。
func (d *DAO) Register(ctx context.Context, sub string) error {
	const query = `INSERT INTO users (sub) VALUES ($1) ON CONFLICT (sub) DO NOTHING`
	_, err := d.db.ExecContext(ctx, query, sub)
	return err
}

// RolesOf はユーザーが持つロールの名前を返す。
func (d *DAO) RolesOf(ctx context.Context, sub string) ([]string, error) {
	var roles []string
	const query = `SELECT r.name FROM users u
		JOIN user_role_relations ur ON ur.user_id = u.id
		JOIN roles r ON r.id = ur.role_id
		WHERE u.sub = $1 ORDER BY r.name`
	if err := d.db.SelectContext(ctx, &roles, query, sub); err != nil {
		return nil, err
	}
	return roles, nil
}

// SubsWithRole はロールを持つユーザーの識別子を返す。
func (d *DAO) SubsWithRole(ctx context.Context, role string) ([]string, error) {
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

// AddRole は登録済みのユーザーにロールを付ける。すでに付いていれば何もしない。
// ユーザーかロールが存在しない場合は、NOT NULL の制約でエラーになる。
func (d *DAO) AddRole(ctx context.Context, sub, role string) error {
	const query = `INSERT INTO user_role_relations (user_id, role_id)
		VALUES ((SELECT id FROM users WHERE sub = $1), (SELECT id FROM roles WHERE name = $2))
		ON CONFLICT DO NOTHING`
	_, err := d.db.ExecContext(ctx, query, sub, role)
	return err
}

// Package session はログイン状態を DB で読み書きする。
package session

import (
	"context"
	"database/sql"
	"errors"
	"time"

	model "go-sample-app-v1/models/user"

	"github.com/jmoiron/sqlx"
)

type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

// DeleteExpired は期限の切れたセッションを削除して、削除した件数を返す。
func (r *Repository) DeleteExpired(ctx context.Context) (int64, error) {
	result, err := r.db.ExecContext(ctx, `DELETE FROM sessions WHERE expires_time <= now()`)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// Create はセッションを保存する。
func (r *Repository) Create(ctx context.Context, idHash string, s model.Session) error {
	// users にいない利用者は user_id が NULL になるので、エラーになる。
	const query = `INSERT INTO sessions (id_hash, user_id, email, sysadmin, refresh_token, refresh_time, expires_time)
		VALUES ($1, (SELECT id FROM users WHERE sub = $2), $3, $4, $5, $6, $7)`
	_, err := r.db.ExecContext(ctx, query,
		idHash, s.User.Sub, s.User.Email, s.User.Sysadmin, s.RefreshToken, s.RefreshTime, s.ExpiresTime)
	return err
}

// Find は期限内のセッションを返す。なければ ErrNotFound を返す。
func (r *Repository) Find(ctx context.Context, idHash string) (model.Session, error) {
	var row struct {
		Sub          string    `db:"sub"`
		Email        string    `db:"email"`
		Sysadmin     bool      `db:"sysadmin"`
		RefreshToken []byte    `db:"refresh_token"`
		RefreshTime  time.Time `db:"refresh_time"`
		ExpiresTime  time.Time `db:"expires_time"`
	}
	const query = `SELECT u.sub, s.email, s.sysadmin, s.refresh_token, s.refresh_time, s.expires_time
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.id_hash = $1 AND s.expires_time > now()`
	err := r.db.GetContext(ctx, &row, query, idHash)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Session{}, model.ErrNotFound
	}
	if err != nil {
		return model.Session{}, err
	}
	return model.Session{
		User:         model.User{Sub: row.Sub, Email: row.Email, Sysadmin: row.Sysadmin},
		RefreshToken: row.RefreshToken,
		RefreshTime:  row.RefreshTime,
		ExpiresTime:  row.ExpiresTime,
	}, nil
}

// Update は Cognito から取り直した内容を保存する。期限は延ばさない。
func (r *Repository) Update(ctx context.Context, idHash string, s model.Session) error {
	const query = `UPDATE sessions SET email = $2, sysadmin = $3, refresh_token = $4, refresh_time = $5
		WHERE id_hash = $1`
	_, err := r.db.ExecContext(ctx, query, idHash, s.User.Email, s.User.Sysadmin, s.RefreshToken, s.RefreshTime)
	return err
}

// Delete はセッションを削除する。なければ何もしない。
func (r *Repository) Delete(ctx context.Context, idHash string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM sessions WHERE id_hash = $1`, idHash)
	return err
}

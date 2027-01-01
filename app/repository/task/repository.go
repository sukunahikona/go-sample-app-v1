// Package task はタスクを DB で読み書きする。
package task

import (
	"context"
	"database/sql"
	"errors"
	"time"

	model "go-sample-app-v1/models/task"

	"github.com/jmoiron/sqlx"
)

// taskLockSpace は advisory lock の第 1 キー。別の種類のデータが同じ ID を使っても、
// タスクのロックとぶつからないようにする。
const taskLockSpace = 1

type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{db: db}
}

func (d *Repository) FindAll(ctx context.Context) ([]model.Task, error) {
	var tasks []model.Task
	const query = `SELECT id, title, assignee, status, due_date, created_time, updated_time
		FROM tasks ORDER BY id`
	if err := d.db.SelectContext(ctx, &tasks, query); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (d *Repository) FindByID(ctx context.Context, id int) (model.Task, error) {
	var t model.Task
	const query = `SELECT id, title, assignee, status, due_date, created_time, updated_time
		FROM tasks WHERE id = $1`
	err := d.db.GetContext(ctx, &t, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Task{}, model.ErrNotFound
	}
	return t, err
}

func (d *Repository) Create(ctx context.Context, t model.Task) error {
	const query = `INSERT INTO tasks (title, assignee, status, due_date)
		VALUES (:title, :assignee, :status, :due_date)`
	_, err := d.db.NamedExecContext(ctx, query, t)
	return err
}

// Update は、t.UpdatedTime の時点から行が変わっていない場合だけ保存する。
// advisory lock により、タスクごとに確認と更新をひとまとまりにする。
func (d *Repository) Update(ctx context.Context, t model.Task) error {
	tx, err := d.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // Commit 後は何もしない

	// ロックはトランザクションの終了時に解放される。
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock($1, $2)`, taskLockSpace, t.ID); err != nil {
		return err
	}

	var current time.Time
	err = tx.GetContext(ctx, &current, `SELECT updated_time FROM tasks WHERE id = $1`, t.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return model.ErrNotFound
	}
	if err != nil {
		return err
	}
	if !current.Equal(t.UpdatedTime) {
		return model.ErrConflict
	}

	// now() と違い、clock_timestamp() はロックを取った後の時刻になる。
	const query = `UPDATE tasks
		SET title = :title, assignee = :assignee, status = :status, due_date = :due_date,
			updated_time = clock_timestamp()
		WHERE id = :id`
	if _, err := tx.NamedExecContext(ctx, query, t); err != nil {
		return err
	}
	return tx.Commit()
}

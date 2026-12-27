// Package task はタスクのモデルを持つ。
package task

import (
	"database/sql"
	"errors"
	"time"
)

// ErrNotFound は指定した ID のタスクがない場合に返す。
var ErrNotFound = errors.New("task not found")

// ErrConflict は編集画面を開いた後にタスクが変更されていた場合に返す。
var ErrConflict = errors.New("task was changed by someone else")

type Task struct {
	ID          int            `db:"id"`
	Title       string         `db:"title"`
	Assignee    sql.NullString `db:"assignee"`
	Status      string         `db:"status"`
	DueDate     sql.NullTime   `db:"due_date"`
	CreatedTime time.Time      `db:"created_time"`
	UpdatedTime time.Time      `db:"updated_time"`
}

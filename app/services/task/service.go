package task

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	model "go-sample-app-v1/models/task"
)

const (
	maxTitleLength    = 100
	maxAssigneeLength = 50
)

var Statuses = []string{"todo", "doing", "done"}

type Repository interface {
	FindAll(ctx context.Context) ([]model.Task, error)
	FindByID(ctx context.Context, id int) (model.Task, error)
	Create(ctx context.Context, t model.Task) error
	Update(ctx context.Context, t model.Task) error
}

type Service struct {
	repo Repository
}

func NewService(r Repository) *Service {
	return &Service{repo: r}
}

func (s *Service) List(ctx context.Context) ([]model.Task, error) {
	tasks, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	return tasks, nil
}

func (s *Service) Get(ctx context.Context, id int) (model.Task, error) {
	t, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return model.Task{}, fmt.Errorf("get task %d: %w", id, err)
	}
	return t, nil
}

// Input はフォームに入力された値をそのまま持つ。
type Input struct {
	Title    string
	Assignee string
	Status   string
	DueDate  string
	// UpdatedTime は、編集画面を開いた時点のタスクの updated_time。
	UpdatedTime string
}

// InputFrom は保存済みのタスクをフォームの値に変換する。
func InputFrom(t model.Task) Input {
	in := Input{Title: t.Title, Assignee: t.Assignee.String, Status: t.Status, UpdatedTime: t.UpdatedTime.Format(time.RFC3339Nano)}
	if t.DueDate.Valid {
		in.DueDate = t.DueDate.Time.Format(time.DateOnly)
	}
	return in
}

// ValidationErrors はフォームの項目名とエラーメッセージの対応。
type ValidationErrors map[string]string

func (ValidationErrors) Error() string { return "invalid task input" }

func (s *Service) Create(ctx context.Context, in Input) error {
	task, errs := newTask(in)
	if len(errs) > 0 {
		return errs
	}
	if err := s.repo.Create(ctx, task); err != nil {
		return fmt.Errorf("create task: %w", err)
	}
	return nil
}

func (s *Service) Update(ctx context.Context, id int, in Input) error {
	task, errs := newTask(in)
	if len(errs) > 0 {
		return errs
	}
	task.ID = id
	if err := s.repo.Update(ctx, task); err != nil {
		return fmt.Errorf("update task %d: %w", id, err)
	}
	return nil
}

func newTask(in Input) (model.Task, ValidationErrors) {
	errs := ValidationErrors{}
	title := strings.TrimSpace(in.Title)
	assignee := strings.TrimSpace(in.Assignee)

	switch {
	case title == "":
		errs["Title"] = "タイトルを入力してください"
	case utf8.RuneCountInString(title) > maxTitleLength:
		errs["Title"] = fmt.Sprintf("タイトルは%d文字以内で入力してください", maxTitleLength)
	}
	if utf8.RuneCountInString(assignee) > maxAssigneeLength {
		errs["Assignee"] = fmt.Sprintf("担当は%d文字以内で入力してください", maxAssigneeLength)
	}
	if !slices.Contains(Statuses, in.Status) {
		errs["Status"] = "状態を選択してください"
	}

	var due sql.NullTime
	if in.DueDate != "" {
		t, err := time.Parse(time.DateOnly, in.DueDate)
		if err != nil {
			errs["DueDate"] = "期限はYYYY-MM-DD形式で入力してください"
		} else {
			due = sql.NullTime{Time: t, Valid: true}
		}
	}

	// 値がない、または壊れている場合はゼロ値のままになり、Update で競合として拒否される。
	updated, _ := time.Parse(time.RFC3339Nano, in.UpdatedTime)

	return model.Task{
		Title:       title,
		Assignee:    sql.NullString{String: assignee, Valid: assignee != ""},
		Status:      in.Status,
		DueDate:     due,
		UpdatedTime: updated,
	}, errs
}

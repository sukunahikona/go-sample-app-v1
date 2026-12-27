package task

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	model "go-sample-app-v1/models/task"
)

// fakeRepo は保存された内容を覚えておくだけのリポジトリ。
type fakeRepo struct {
	Repository
	created []model.Task
	updated []model.Task
	err     error
}

func (f *fakeRepo) Create(_ context.Context, t model.Task) error {
	f.created = append(f.created, t)
	return f.err
}

func (f *fakeRepo) Update(_ context.Context, t model.Task) error {
	f.updated = append(f.updated, t)
	return f.err
}

func TestCreateRejectsInvalidInput(t *testing.T) {
	repo := &fakeRepo{}
	in := Input{Title: "  ", Assignee: strings.Repeat("あ", 51), Status: "unknown", DueDate: "2027/01/01"}

	err := NewService(repo).Create(context.Background(), in)

	var invalid ValidationErrors
	if !errors.As(err, &invalid) {
		t.Fatalf("want ValidationErrors, got %v", err)
	}
	for _, field := range []string{"Title", "Assignee", "Status", "DueDate"} {
		if invalid[field] == "" {
			t.Errorf("no error for %s", field)
		}
	}
	if len(repo.created) != 0 {
		t.Error("invalid input was saved")
	}
}

func TestCreateTrimsAndSaves(t *testing.T) {
	repo := &fakeRepo{}

	err := NewService(repo).Create(context.Background(), Input{Title: " title ", Status: "todo", DueDate: "2027-01-01"})
	if err != nil {
		t.Fatal(err)
	}

	got := repo.created[0]
	if got.Title != "title" || got.Assignee.Valid || got.DueDate.Time.Format(time.DateOnly) != "2027-01-01" {
		t.Errorf("unexpected task: %+v", got)
	}
}

func TestUpdatePassesIDAndKeepsConflict(t *testing.T) {
	repo := &fakeRepo{err: model.ErrConflict}
	in := Input{Title: "title", Status: "done", UpdatedTime: "2026-12-27T10:00:00.123456+09:00"}

	err := NewService(repo).Update(context.Background(), 7, in)

	if !errors.Is(err, model.ErrConflict) {
		t.Fatalf("want ErrConflict, got %v", err)
	}
	got := repo.updated[0]
	if got.ID != 7 || got.UpdatedTime.Format(time.RFC3339Nano) != in.UpdatedTime {
		t.Errorf("unexpected task: %+v", got)
	}
}

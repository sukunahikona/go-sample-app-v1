package session

import (
	"context"
	"errors"
	"testing"
)

type fakeRepository struct {
	deleted int64
	err     error
}

func (f fakeRepository) DeleteExpired(context.Context) (int64, error) { return f.deleted, f.err }

func TestDeleteExpired(t *testing.T) {
	if got, err := NewService(fakeRepository{deleted: 3}).DeleteExpired(context.Background()); err != nil || got != 3 {
		t.Errorf("got %d, %v", got, err)
	}

	// 失敗の原因は、呼び出し元で調べられる。
	cause := errors.New("db down")
	if _, err := NewService(fakeRepository{err: cause}).DeleteExpired(context.Background()); !errors.Is(err, cause) {
		t.Errorf("got %v", err)
	}
}

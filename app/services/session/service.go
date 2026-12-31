// Package session はログイン状態の後片付けの処理を持つ。
// セッションの作成と確認は services/auth にある。こちらは Cognito に接続せず、DB だけで動くので、バッチから使える。
package session

import (
	"context"
	"fmt"
)

type Repository interface {
	// DeleteExpired は期限の切れたセッションを削除して、削除した件数を返す。
	DeleteExpired(ctx context.Context) (int64, error)
}

type Service struct {
	repo Repository
}

func NewService(r Repository) *Service {
	return &Service{repo: r}
}

// DeleteExpired は期限の切れたセッション（メールアドレスと暗号化したトークン）を削除して、削除した件数を返す。
// 何度実行しても結果は同じなので、スケジューラーが重ねて起動しても問題ない。
func (s *Service) DeleteExpired(ctx context.Context) (int64, error) {
	deleted, err := s.repo.DeleteExpired(ctx)
	if err != nil {
		return 0, fmt.Errorf("delete expired sessions: %w", err)
	}
	return deleted, nil
}

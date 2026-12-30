// Package user はユーザー管理の処理を持つ。
package user

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"slices"
	"strings"

	model "go-sample-app-v1/models/user"
)

// Directory はユーザーの保存先（Cognito のユーザープール）。
type Directory interface {
	List(ctx context.Context) ([]model.Account, error)
	// Create はユーザーを追加して、ユーザー識別子（sub）を返す。
	Create(ctx context.Context, email string) (string, error)
}

// Store はユーザーとロールの関連の保存先（DB）。
type Store interface {
	Register(ctx context.Context, sub string) error
	RolesOf(ctx context.Context, sub string) ([]string, error)
	SubsWithRole(ctx context.Context, role string) ([]string, error)
	AddRole(ctx context.Context, sub, role string) error
}

// ValidationErrors はフォームの項目名とエラーメッセージの対応。
type ValidationErrors map[string]string

func (ValidationErrors) Error() string { return "invalid user input" }

type Service struct {
	directory Directory
	store     Store
}

func NewService(d Directory, s Store) *Service {
	return &Service{directory: d, store: s}
}

// Register は利用者を DB の users に登録する。登録済みなら何もしない。
func (s *Service) Register(ctx context.Context, sub string) error {
	if err := s.store.Register(ctx, sub); err != nil {
		return fmt.Errorf("register user %s: %w", sub, err)
	}
	return nil
}

// RolesOf はユーザーが持つロールを返す。
func (s *Service) RolesOf(ctx context.Context, sub string) ([]string, error) {
	return s.store.RolesOf(ctx, sub)
}

func (s *Service) List(ctx context.Context) ([]model.Account, error) {
	accounts, err := s.directory.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	subs, err := s.store.SubsWithRole(ctx, model.RoleAdmin)
	if err != nil {
		return nil, fmt.Errorf("list admins: %w", err)
	}
	for i := range accounts {
		accounts[i].Admin = slices.Contains(subs, accounts[i].Sub)
	}
	return accounts, nil
}

// Create はユーザーを追加する。仮パスワードは招待メールで本人に届く。
func (s *Service) Create(ctx context.Context, email string, admin bool) error {
	email = strings.TrimSpace(email)
	// "名前 <a@example.com>" のような形は受け付けない。
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email || len(email) > 254 {
		return ValidationErrors{"Email": "メールアドレスの形式で入力してください"}
	}
	sub, err := s.directory.Create(ctx, email)
	if errors.Is(err, model.ErrExists) {
		return ValidationErrors{"Email": "このメールアドレスは登録済みです"}
	}
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	// ここから先で失敗すると、Cognito のユーザーだけが残る。users の行は初回ログインでも作られる。
	// ロールは、ログの sub を使って DB に手で登録する。
	if err := s.Register(ctx, sub); err != nil {
		return err
	}
	if !admin {
		return nil
	}
	if err := s.store.AddRole(ctx, sub, model.RoleAdmin); err != nil {
		return fmt.Errorf("user %s was created but could not be given %s: %w", sub, model.RoleAdmin, err)
	}
	return nil
}

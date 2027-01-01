// Package user はユーザー管理の処理を持つ。
package user

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"slices"
	"strings"
	"unicode/utf8"

	model "go-sample-app-v1/models/user"
)

// Directory はユーザーの保存先（Cognito のユーザープール）。
type Directory interface {
	List(ctx context.Context) ([]model.Account, error)
	Find(ctx context.Context, sub string) (model.Account, error)
	// Create はユーザーを追加して、ユーザー識別子（sub）を返す。
	Create(ctx context.Context, email string) (string, error)
}

// Store はユーザー、ロールの関連、個人情報の保存先（DB）。
type Store interface {
	Register(ctx context.Context, sub string) error
	RolesOf(ctx context.Context, sub string) ([]string, error)
	SubsWithRole(ctx context.Context, role string) ([]string, error)
	AddRole(ctx context.Context, sub, role string) error
	Profiles(ctx context.Context) (map[string]model.Profile, error)
	ProfileOf(ctx context.Context, sub string) (model.Profile, error)
	SaveProfile(ctx context.Context, sub string, p model.Profile) error
}

// 個人情報の文字数の上限。DB の制約（db/init/03_user_columns.sql）と合わせる。
const (
	maxName    = 100
	maxAddress = 200
)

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

// Admit は認証できた利用者を、このアプリに入れてよいかを確認する。
// 入れるのは users にいる人だけで、いなければ ErrNotFound を返す。
// sysadmin は最初の 1 人を用意できるように、いなくても入れて、users に登録する。
func (s *Service) Admit(ctx context.Context, u model.User) error {
	if u.Sysadmin {
		return s.Register(ctx, u.Sub)
	}
	_, err := s.store.RolesOf(ctx, u.Sub)
	return err
}

// RolesOf はユーザーが持つロールを返す。
func (s *Service) RolesOf(ctx context.Context, sub string) ([]string, error) {
	return s.store.RolesOf(ctx, sub)
}

// List はユーザーの一覧を返す。メールアドレスと状態は Cognito、ロールと個人情報は DB のもの。
func (s *Service) List(ctx context.Context) ([]model.Account, error) {
	accounts, err := s.directory.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	subs, err := s.store.SubsWithRole(ctx, model.RoleAdmin)
	if err != nil {
		return nil, fmt.Errorf("list admins: %w", err)
	}
	profiles, err := s.store.Profiles(ctx)
	if err != nil {
		return nil, fmt.Errorf("list profiles: %w", err)
	}
	for i := range accounts {
		accounts[i].Admin = slices.Contains(subs, accounts[i].Sub)
		accounts[i].Profile, accounts[i].Registered = profiles[accounts[i].Sub]
	}
	return accounts, nil
}

// Find は編集するユーザーを、個人情報と一緒に返す。
func (s *Service) Find(ctx context.Context, sub string) (model.Account, error) {
	account, err := s.directory.Find(ctx, sub)
	if err != nil {
		return model.Account{}, fmt.Errorf("find user: %w", err)
	}
	profile, err := s.store.ProfileOf(ctx, sub)
	switch {
	case errors.Is(err, model.ErrNotFound):
		// users にいない。画面から登録できる。
	case err != nil:
		return model.Account{}, fmt.Errorf("read profile of %s: %w", sub, err)
	default:
		account.Profile, account.Registered = profile, true
	}
	return account, nil
}

// Create はユーザーを追加する。仮パスワードは招待メールで本人に届く。
func (s *Service) Create(ctx context.Context, email string, admin bool, profile model.Profile) error {
	email = strings.TrimSpace(email)
	profile, invalid := checkProfile(profile)
	// "名前 <a@example.com>" のような形は受け付けない。
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email || len(email) > 254 {
		invalid["Email"] = "メールアドレスの形式で入力してください"
	}
	// Cognito にユーザーを作る前に、すべての入力を確認する。
	if len(invalid) > 0 {
		return invalid
	}

	sub, err := s.directory.Create(ctx, email)
	if errors.Is(err, model.ErrExists) {
		return ValidationErrors{"Email": "このメールアドレスは Cognito に作成済みです。一覧で「未登録」なら、その行の「登録」から追加できます"}
	}
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	// ここから先で失敗すると、Cognito のユーザーだけが残る。users にいなければログインできないので、
	// 一覧の「登録」から追加し直す。ロールは、ログの sub を使って DB に手で登録する。
	if err := s.Register(ctx, sub); err != nil {
		return err
	}
	if admin {
		if err := s.store.AddRole(ctx, sub, model.RoleAdmin); err != nil {
			return fmt.Errorf("user %s was created but could not be given %s: %w", sub, model.RoleAdmin, err)
		}
	}
	if profile == (model.Profile{}) {
		return nil
	}
	if err := s.store.SaveProfile(ctx, sub, profile); err != nil {
		return fmt.Errorf("user %s was created but the profile could not be saved: %w", sub, err)
	}
	return nil
}

// UpdateProfile は個人情報を保存する。users にいないユーザーは、ここで登録する。
func (s *Service) UpdateProfile(ctx context.Context, sub string, profile model.Profile) error {
	profile, invalid := checkProfile(profile)
	if len(invalid) > 0 {
		return invalid
	}
	// Cognito にいないユーザーの行は作らない。
	if _, err := s.directory.Find(ctx, sub); err != nil {
		return fmt.Errorf("find user: %w", err)
	}
	if err := s.Register(ctx, sub); err != nil {
		return err
	}
	if err := s.store.SaveProfile(ctx, sub, profile); err != nil {
		return fmt.Errorf("save profile of %s: %w", sub, err)
	}
	return nil
}

// checkProfile は前後の空白を除いて、文字数を確認する。
func checkProfile(p model.Profile) (model.Profile, ValidationErrors) {
	p.Name, p.Address = strings.TrimSpace(p.Name), strings.TrimSpace(p.Address)
	invalid := ValidationErrors{}
	if utf8.RuneCountInString(p.Name) > maxName {
		invalid["Name"] = fmt.Sprintf("%d 文字以内で入力してください", maxName)
	}
	if utf8.RuneCountInString(p.Address) > maxAddress {
		invalid["Address"] = fmt.Sprintf("%d 文字以内で入力してください", maxAddress)
	}
	return p, invalid
}

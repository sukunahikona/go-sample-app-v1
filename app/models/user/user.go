// Package user は利用者のモデルを持つ。
package user

import (
	"errors"
	"slices"
	"time"
)

// RoleAdmin を持つ利用者は、ユーザーを追加できる。DB の roles.name と合わせる。
const RoleAdmin = "admin"

// GroupSysadmin の利用者は、ロールがなくてもすべての権限を使える。Cognito のグループ名と合わせる。
// このグループへの追加は手作業だけで、アプリからはできない。
const GroupSysadmin = "sysadmin"

// ErrExists は同じメールアドレスのユーザーがすでにいる場合に返す。
var ErrExists = errors.New("user already exists")

// ErrUnavailable はユーザー管理が使えない（ログインを省略している）場合に返す。
var ErrUnavailable = errors.New("user management is not available")

// User はログインしている利用者。
type User struct {
	// Sub は Cognito のユーザー識別子。変わらないので、DB のデータと紐づけるのに使う。
	Sub   string
	Email string
	// Sysadmin は sysadmin グループに入っているか。ログインした時点の内容になる。
	Sysadmin bool
	// Roles はリクエストのたびに DB から読む。Cookie には持たない。
	Roles []string
}

// Session は DB に持つログイン状態。
type Session struct {
	User User
	// RefreshToken は Cognito のリフレッシュトークン。暗号化した状態で持つ。
	RefreshToken []byte
	// RefreshTime（ID トークンの期限）を過ぎたら、User の内容を Cognito に確認し直す。
	RefreshTime time.Time
	// ExpiresTime を過ぎたら、ログインし直す。
	ExpiresTime time.Time
}

// HasRole はロールの権限を使えるかを返す。権限の確認は、すべてこれを通す。
func (u User) HasRole(role string) bool { return u.Sysadmin || slices.Contains(u.Roles, role) }

// Admin は管理者の権限を使えるかを返す。
func (u User) Admin() bool { return u.HasRole(RoleAdmin) }

// ErrNotFound は指定したユーザーがいない場合に返す。
var ErrNotFound = errors.New("user not found")

// Profile は DB に持つ個人情報。どの項目も任意。
type Profile struct {
	Name    string `db:"name"`
	Address string `db:"address"`
}

// Account はユーザープールに登録されているユーザー。
type Account struct {
	// Profile は DB から読む。
	Profile
	// Registered は DB の users にいるか。いない人は、認証できてもログインできない。
	Registered bool
	Sub        string
	Email      string
	// Status は CONFIRMED（利用中）、FORCE_CHANGE_PASSWORD（初回ログイン前）など。
	Status      string
	Enabled     bool
	Admin       bool
	Sysadmin    bool
	CreatedTime time.Time
}

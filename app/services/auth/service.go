// Package auth はログインの処理を持つ（OIDC の認可コードフロー＋PKCE）。
//
//	Begin    : ログイン画面に送る URL と、確認用の値を作る
//	Complete : 戻ってきた認可コードを ID トークンに交換して、利用者を確認する
//
// ログイン状態は署名と暗号化をした Cookie に持つので、サーバー側には何も保存しない。
// Cookie に持つのは「誰か」と sysadmin かどうかで、ロールは持たない（routers/login_filter.go が DB から読む）。
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"go-sample-app-v1/config"
	model "go-sample-app-v1/models/user"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gorilla/securecookie"
	"golang.org/x/oauth2"
)

const (
	SessionCookie = "session"
	AttemptCookie = "login_attempt"

	// sessionTTL を過ぎると、ログインし直す。sysadmin グループの変更はこの時間内に反映される。
	sessionTTL = time.Hour
	// attemptTTL は、ログイン画面で入力にかけられる時間。
	attemptTTL = 10 * time.Minute
)

// Attempt はログイン画面に送るときに作り、戻ってきたときの確認に使う値。
type Attempt struct {
	State    string
	Nonce    string
	Verifier string
}

type Service struct {
	cfg      config.Auth
	client   *http.Client
	oauth    *oauth2.Config
	verifier *oidc.IDTokenVerifier
	session  *securecookie.SecureCookie
	attempt  *securecookie.SecureCookie
}

// NewService は発行者から設定を取得する。ログインを省略する場合は何もしない。
func NewService(cfg config.Auth) (*Service, error) {
	s := &Service{cfg: cfg, client: &http.Client{Timeout: 10 * time.Second}}
	if cfg.Disabled {
		return s, nil
	}

	provider, err := oidc.NewProvider(oidc.ClientContext(context.Background(), s.client), cfg.Issuer)
	if err != nil {
		return nil, fmt.Errorf("discover %s: %w", cfg.Issuer, err)
	}
	s.oauth = &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		Endpoint:     provider.Endpoint(),
		RedirectURL:  cfg.AppURL + "/auth/callback",
		Scopes:       []string{oidc.ScopeOpenID, "email"},
	}
	s.verifier = provider.Verifier(&oidc.Config{ClientID: cfg.ClientID})
	s.session = newSecureCookie(cfg.SessionKey, sessionTTL)
	s.attempt = newSecureCookie(cfg.SessionKey, attemptTTL)
	return s, nil
}

func newSecureCookie(key string, ttl time.Duration) *securecookie.SecureCookie {
	hashKey := sha256.Sum256([]byte("hash:" + key))
	blockKey := sha256.Sum256([]byte("block:" + key))
	return securecookie.New(hashKey[:], blockKey[:]).MaxAge(int(ttl.Seconds()))
}

// Disabled はログインを省略しているかを返す。
func (s *Service) Disabled() bool { return s.cfg.Disabled }

// Begin はログイン画面の URL と、確認用の値を作る。
func (s *Service) Begin() (string, Attempt) {
	// 1. 照合用の値を、ログインのたびにランダムに作る。
	//      State    : 戻ってきたのが、このブラウザで始めたログインかを確かめる
	//      Nonce    : ID トークンが、今回のログインのために発行されたかを確かめる
	//      Verifier : 認可コードを交換するのが、ログインを始めた本人かを確かめる（PKCE）
	a := Attempt{State: rand.Text(), Nonce: rand.Text(), Verifier: oauth2.GenerateVerifier()}

	// 2. Cognito の認可エンドポイント（/oauth2/authorize）の URL を組み立てる。
	//    URL には state と nonce を付ける。Verifier はそのまま送らず、ハッシュ（code_challenge）だけを付ける。
	//    lang は、ログイン画面（Managed Login）の表示言語。
	return s.oauth.AuthCodeURL(a.State, oidc.Nonce(a.Nonce), oauth2.S256ChallengeOption(a.Verifier),
		oauth2.SetAuthURLParam("lang", "ja")), a
}

// Complete は認可コードを ID トークンに交換して、利用者を返す。
func (s *Service) Complete(ctx context.Context, code, state string, a Attempt) (model.User, error) {
	// 1. 戻りの URL の state が、Begin で作った値と同じかを確認する。
	//    違う場合は、このブラウザで始めたログインではない（他人が作った URL を開かされた、など）。
	if a.State == "" || state != a.State {
		return model.User{}, errors.New("state does not match")
	}

	// 2. 認可コードを ID トークンに交換する。
	//    認可コードはブラウザの URL を通るので、盗まれてもそれだけではトークンを取れないようになっている。
	//    ブラウザを経由せず、このサーバーから Cognito のトークンエンドポイント（/oauth2/token）に
	//    直接 POST して、次の値を渡す。
	//      code          : 認可コード（有効期間が短く、一度しか使えない）
	//      client_id と client_secret : このアプリからの要求であることの証明
	//      code_verifier : ログインを始めた本人であることの証明。Cognito がハッシュして、
	//                      Begin で送った code_challenge と一致するかを確認する
	//      redirect_uri  : 認可コードを受け取った URL（発行時と同じでないと失敗する）
	//    ClientContext で、この通信にタイムアウトを設定した HTTP クライアントを使わせる。
	ctx = oidc.ClientContext(ctx, s.client)
	token, err := s.oauth.Exchange(ctx, code, oauth2.VerifierOption(a.Verifier))
	if err != nil {
		return model.User{}, fmt.Errorf("exchange code: %w", err)
	}

	// 3. 応答には access_token などと一緒に id_token が入っている。
	//    「誰がログインしたか」を持つのは id_token なので、これを取り出す。
	//    id_token は OIDC の項目で、oauth2 ライブラリの Token にはないため、Extra で読む。
	raw, ok := token.Extra("id_token").(string)
	if !ok {
		return model.User{}, errors.New("no id_token in the token response")
	}

	// 4. ID トークン（JWT）が本物かを確認する。
	//      署名 : Cognito の公開鍵で確認する（公開鍵はライブラリが Cognito から取得する）
	//      iss  : このユーザープールが発行したものか
	//      aud  : このアプリ（クライアント ID）に宛てたものか
	//      exp  : 有効期限が切れていないか
	idToken, err := s.verifier.Verify(ctx, raw)
	if err != nil {
		return model.User{}, fmt.Errorf("verify id_token: %w", err)
	}

	// 5. ID トークンの nonce が、Begin で作った値と同じかを確認する（過去のトークンの使い回しを防ぐ）。
	//    Verify は nonce を確認しないので、ここで比べる。
	if idToken.Nonce != a.Nonce {
		return model.User{}, errors.New("nonce does not match")
	}

	// 6. ID トークンの中身（クレーム）から、使うものだけを取り出す。
	//    cognito:groups は利用者が入っているグループ。どれにも入っていなければ、項目がない。
	var claims struct {
		Email  string   `json:"email"`
		Groups []string `json:"cognito:groups"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return model.User{}, fmt.Errorf("read claims: %w", err)
	}

	// 7. 利用者を返す。sub は Cognito のユーザー識別子で、ロールはこれをキーに DB で管理する。
	//    グループで見るのは sysadmin だけ。トークンはここで役目を終えるので、保存しない。
	return model.User{
		Sub:      idToken.Subject,
		Email:    claims.Email,
		Sysadmin: slices.Contains(claims.Groups, model.GroupSysadmin),
	}, nil
}

// CurrentUser はリクエストの Cookie から、ログインしている利用者を返す。ロールは設定しない。
// ログインを省略する場合は、すべての権限を使える開発用の利用者を返す。
func (s *Service) CurrentUser(r *http.Request) (model.User, bool) {
	if s.cfg.Disabled {
		return model.User{Sub: "dev", Email: "dev@localhost", Sysadmin: true}, true
	}
	var u model.User
	// sub のない Cookie（以前の形式）は、ログインしていないものとして扱う。
	if !read(r, SessionCookie, s.session, &u) || u.Sub == "" {
		return model.User{}, false
	}
	return u, true
}

// ReadAttempt はログイン画面に送ったときの値を返す。
func (s *Service) ReadAttempt(r *http.Request) (Attempt, bool) {
	var a Attempt
	return a, read(r, AttemptCookie, s.attempt, &a)
}

func read(r *http.Request, name string, codec *securecookie.SecureCookie, dst any) bool {
	c, err := r.Cookie(name)
	if err != nil {
		return false
	}
	// 改ざん、期限切れはエラーになる。
	return codec.Decode(name, c.Value, dst) == nil
}

// NewSessionCookie はログイン状態を持つ Cookie を作る。
func (s *Service) NewSessionCookie(u model.User) (*http.Cookie, error) {
	// ロールは Cookie に入れない。
	u.Roles = nil
	return s.newCookie(SessionCookie, s.session, u, sessionTTL)
}

// NewAttemptCookie は確認用の値を持つ Cookie を作る。
func (s *Service) NewAttemptCookie(a Attempt) (*http.Cookie, error) {
	return s.newCookie(AttemptCookie, s.attempt, a, attemptTTL)
}

func (s *Service) newCookie(name string, codec *securecookie.SecureCookie, value any, ttl time.Duration) (*http.Cookie, error) {
	encoded, err := codec.Encode(name, value)
	if err != nil {
		return nil, err
	}
	c := s.baseCookie(name)
	c.Value = encoded
	c.MaxAge = int(ttl.Seconds())
	return c, nil
}

// ExpiredCookie は Cookie を削除するための Cookie を返す。
func (s *Service) ExpiredCookie(name string) *http.Cookie {
	c := s.baseCookie(name)
	c.MaxAge = -1
	return c
}

func (s *Service) baseCookie(name string) *http.Cookie {
	return &http.Cookie{
		Name:     name,
		Path:     "/",
		HttpOnly: true,
		Secure:   strings.HasPrefix(s.cfg.AppURL, "https://"),
		// ログイン画面から戻る遷移で送られるように、Strict ではなく Lax にする。
		SameSite: http.SameSiteLaxMode,
	}
}

// LogoutURL は Cognito 側もログアウトする URL を返す。
func (s *Service) LogoutURL() string {
	if s.cfg.Disabled {
		return "/"
	}
	q := url.Values{"client_id": {s.cfg.ClientID}, "logout_uri": {s.cfg.AppURL + "/"}}
	return s.cfg.DomainURL + "/logout?" + q.Encode()
}

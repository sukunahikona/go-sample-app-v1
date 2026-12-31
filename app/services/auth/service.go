// Package auth はログインの処理を持つ（OIDC の認可コードフロー＋PKCE）。
//
//	Begin        : ログイン画面に送る URL と、確認用の値を作る
//	Complete     : 戻ってきた認可コードをトークンに交換して、利用者を確認する
//	StartSession : 利用者とリフレッシュトークンを DB の sessions に保存する
//	CurrentUser  : セッションを読む。ID トークンの期限が過ぎていれば、Cognito に取り直す
//	EndSession   : セッションを削除して、リフレッシュトークンを無効にする
//
// Cookie にはセッション ID だけを持たせる。
// セッションに持つのは「誰か」と sysadmin かどうかで、ロールは持たない（routers/login_filter.go が DB から読む）。
package auth

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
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

	// sessionTTL は、ログインしてからセッションを使える上限。使っていても延びない。
	// アプリクライアントのリフレッシュトークンの有効期間（Terraform で 24 時間）を短くした場合は、そちらで終わる。
	sessionTTL = 24 * time.Hour
	// attemptTTL は、ログイン画面で入力にかけられる時間。
	attemptTTL = 10 * time.Minute
)

// errLoginEnded は、Cognito がリフレッシュトークンを受け付けない状態
// （期限切れ、無効化、ユーザーの停止や削除）。ログインし直してもらう。
var errLoginEnded = errors.New("login has ended")

// Attempt はログイン画面に送るときに作り、戻ってきたときの確認に使う値。
type Attempt struct {
	State    string
	Nonce    string
	Verifier string
}

// Login はログインの結果。
type Login struct {
	User         model.User
	RefreshToken string
	// RefreshTime は ID トークンの期限。過ぎたら、リフレッシュトークンで取り直す。
	RefreshTime time.Time
}

// Sessions はログイン状態の保存先（DB）。idHash は Cookie のセッション ID のハッシュ。
type Sessions interface {
	Create(ctx context.Context, idHash string, s model.Session) error
	// Find は期限内のセッションを返す。なければ model.ErrNotFound。
	Find(ctx context.Context, idHash string) (model.Session, error)
	// Update は取り直した内容を保存する。期限は変えない。
	Update(ctx context.Context, idHash string, s model.Session) error
	Delete(ctx context.Context, idHash string) error
}

type Service struct {
	cfg      config.Auth
	client   *http.Client
	oauth    *oauth2.Config
	verifier *oidc.IDTokenVerifier
	sessions Sessions
	attempt  *securecookie.SecureCookie
	// tokens は DB に保存するリフレッシュトークンの暗号化に使う。
	tokens cipher.AEAD
}

// NewService は発行者から設定を取得する。ログインを省略する場合は何もしない。
func NewService(cfg config.Auth, sessions Sessions) (*Service, error) {
	s := &Service{cfg: cfg, client: &http.Client{Timeout: 10 * time.Second}, sessions: sessions}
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
	s.attempt = newSecureCookie(cfg.SessionKey, attemptTTL)
	if s.tokens, err = newTokenCipher(cfg.SessionKey); err != nil {
		return nil, fmt.Errorf("token cipher: %w", err)
	}
	return s, nil
}

func newSecureCookie(key string, ttl time.Duration) *securecookie.SecureCookie {
	hashKey := sha256.Sum256([]byte("hash:" + key))
	blockKey := sha256.Sum256([]byte("block:" + key))
	return securecookie.New(hashKey[:], blockKey[:]).MaxAge(int(ttl.Seconds()))
}

// newTokenCipher は AES-GCM を返す。ナンスは暗号化のたびにランダムに作られ、結果の先頭に付く。
func newTokenCipher(key string) (cipher.AEAD, error) {
	tokenKey := sha256.Sum256([]byte("token:" + key))
	block, err := aes.NewCipher(tokenKey[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

// seal はリフレッシュトークンを暗号化する。idHash を付けて、別の行に移すと読めないようにする。
func (s *Service) seal(token, idHash string) []byte {
	return s.tokens.Seal(nil, nil, []byte(token), []byte(idHash))
}

func (s *Service) open(sealed []byte, idHash string) (string, error) {
	token, err := s.tokens.Open(nil, nil, sealed, []byte(idHash))
	return string(token), err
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

// Complete は認可コードをトークンに交換して、ログインの結果を返す。
func (s *Service) Complete(ctx context.Context, code, state string, a Attempt) (Login, error) {
	// 1. 戻りの URL の state が、Begin で作った値と同じかを確認する。
	//    違う場合は、このブラウザで始めたログインではない（他人が作った URL を開かされた、など）。
	if a.State == "" || state != a.State {
		return Login{}, errors.New("state does not match")
	}

	// 2. 認可コードをトークンに交換する。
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
		return Login{}, fmt.Errorf("exchange code: %w", err)
	}
	// 応答には id_token のほかに、後で id_token を取り直すための refresh_token が入っている。
	if token.RefreshToken == "" {
		return Login{}, errors.New("no refresh_token in the token response")
	}

	// 3. id_token を確認する（署名、発行者、宛先、期限）。
	idToken, err := s.verify(ctx, token)
	if err != nil {
		return Login{}, err
	}

	// 4. ID トークンの nonce が、Begin で作った値と同じかを確認する（過去のトークンの使い回しを防ぐ）。
	//    Verify は nonce を確認しないので、ここで比べる。
	if idToken.Nonce != a.Nonce {
		return Login{}, errors.New("nonce does not match")
	}

	u, err := userFrom(idToken)
	if err != nil {
		return Login{}, err
	}
	return Login{User: u, RefreshToken: token.RefreshToken, RefreshTime: idToken.Expiry}, nil
}

// verify は応答の ID トークン（JWT）が本物かを確認する。
//
//	署名 : Cognito の公開鍵で確認する（公開鍵はライブラリが Cognito から取得する）
//	iss  : このユーザープールが発行したものか
//	aud  : このアプリ（クライアント ID）に宛てたものか
//	exp  : 有効期限が切れていないか
func (s *Service) verify(ctx context.Context, token *oauth2.Token) (*oidc.IDToken, error) {
	// id_token は OIDC の項目で、oauth2 ライブラリの Token にはないため、Extra で読む。
	raw, ok := token.Extra("id_token").(string)
	if !ok {
		return nil, errors.New("no id_token in the token response")
	}
	idToken, err := s.verifier.Verify(ctx, raw)
	if err != nil {
		return nil, fmt.Errorf("verify id_token: %w", err)
	}
	return idToken, nil
}

// userFrom は ID トークンの中身（クレーム）から、使うものだけを取り出す。
func userFrom(idToken *oidc.IDToken) (model.User, error) {
	// cognito:groups は利用者が入っているグループ。どれにも入っていなければ、項目がない。
	var claims struct {
		Email  string   `json:"email"`
		Groups []string `json:"cognito:groups"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return model.User{}, fmt.Errorf("read claims: %w", err)
	}
	// sub は Cognito のユーザー識別子で、ロールはこれをキーに DB で管理する。グループで見るのは sysadmin だけ。
	return model.User{
		Sub:      idToken.Subject,
		Email:    claims.Email,
		Sysadmin: slices.Contains(claims.Groups, model.GroupSysadmin),
	}, nil
}

// CurrentUser はリクエストの Cookie のセッション ID から、ログインしている利用者を返す。ロールは設定しない。
// ログインしていなければ false を返す。DB や Cognito に確認できない場合はエラーを返す。
// ログインを省略する場合は、すべての権限を使える開発用の利用者を返す。
func (s *Service) CurrentUser(r *http.Request) (model.User, bool, error) {
	if s.cfg.Disabled {
		return model.User{Sub: "dev", Email: "dev@localhost", Sysadmin: true}, true, nil
	}
	c, err := r.Cookie(SessionCookie)
	if err != nil {
		return model.User{}, false, nil
	}
	idHash := hashID(c.Value)
	session, err := s.sessions.Find(r.Context(), idHash)
	if errors.Is(err, model.ErrNotFound) {
		return model.User{}, false, nil
	}
	if err != nil {
		return model.User{}, false, fmt.Errorf("find session: %w", err)
	}
	if time.Now().Before(session.RefreshTime) {
		return session.User, true, nil
	}

	// ID トークンの期限が過ぎたので、まだログインしていてよいかを Cognito に確認する。
	u, err := s.refresh(r.Context(), idHash, session)
	if errors.Is(err, errLoginEnded) {
		if err := s.sessions.Delete(r.Context(), idHash); err != nil {
			return model.User{}, false, fmt.Errorf("delete session: %w", err)
		}
		return model.User{}, false, nil
	}
	if err != nil {
		return model.User{}, false, err
	}
	return u, true, nil
}

// refresh はリフレッシュトークンで ID トークンを取り直して、セッションの内容を更新する。
func (s *Service) refresh(ctx context.Context, idHash string, session model.Session) (model.User, error) {
	refreshToken, err := s.open(session.RefreshToken, idHash)
	if err != nil {
		// SESSION_KEY を変えると読めなくなる。
		return model.User{}, errLoginEnded
	}

	// アクセストークンを空にして渡すと、ライブラリがリフレッシュトークンで取り直す。
	ctx = oidc.ClientContext(ctx, s.client)
	token, err := s.oauth.TokenSource(ctx, &oauth2.Token{RefreshToken: refreshToken}).Token()
	var rejected *oauth2.RetrieveError
	if errors.As(err, &rejected) && rejected.ErrorCode == "invalid_grant" {
		return model.User{}, errLoginEnded
	}
	if err != nil {
		return model.User{}, fmt.Errorf("refresh tokens: %w", err)
	}

	// 取り直した ID トークンは nonce を確認しない。代わりに、同じ利用者かを確認する。
	idToken, err := s.verify(ctx, token)
	if err != nil {
		return model.User{}, err
	}
	u, err := userFrom(idToken)
	if err != nil {
		return model.User{}, err
	}
	if u.Sub != session.User.Sub {
		return model.User{}, errors.New("refreshed id_token is for another user")
	}

	session.User = u
	session.RefreshTime = idToken.Expiry
	// リフレッシュトークンを入れ替える設定（ローテーション）にした場合は、新しいものが保存される。
	session.RefreshToken = s.seal(token.RefreshToken, idHash)
	if err := s.sessions.Update(ctx, idHash, session); err != nil {
		return model.User{}, fmt.Errorf("update session: %w", err)
	}
	return u, nil
}

// StartSession はセッションを作り、その ID を持つ Cookie を返す。
func (s *Service) StartSession(ctx context.Context, l Login) (*http.Cookie, error) {
	// ID はログインのたびに新しく作る。推測できないランダムな値なので、署名や暗号化はしない。
	id := rand.Text()
	idHash := hashID(id)
	err := s.sessions.Create(ctx, idHash, model.Session{
		User:         l.User,
		RefreshToken: s.seal(l.RefreshToken, idHash),
		RefreshTime:  l.RefreshTime,
		ExpiresTime:  time.Now().Add(sessionTTL),
	})
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}
	c := s.baseCookie(SessionCookie)
	c.Value = id
	c.MaxAge = int(sessionTTL.Seconds())
	return c, nil
}

// EndSession はリクエストの Cookie が指すセッションを削除して、リフレッシュトークンを無効にする。
// Cookie がなければ何もしない。
func (s *Service) EndSession(r *http.Request) error {
	c, err := r.Cookie(SessionCookie)
	if err != nil || s.cfg.Disabled {
		return nil
	}
	idHash := hashID(c.Value)
	// 削除すると読めなくなるので、先にトークンを読んでおく。無効化に失敗しても、セッションは削除する。
	session, findErr := s.sessions.Find(r.Context(), idHash)
	if err := s.sessions.Delete(r.Context(), idHash); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	if errors.Is(findErr, model.ErrNotFound) {
		return nil
	}
	if findErr != nil {
		return fmt.Errorf("find session: %w", findErr)
	}
	refreshToken, err := s.open(session.RefreshToken, idHash)
	if err != nil {
		return fmt.Errorf("read refresh token: %w", err)
	}
	return s.revoke(r.Context(), refreshToken)
}

// revoke は Cognito にリフレッシュトークンを無効にしてもらう。
func (s *Service) revoke(ctx context.Context, refreshToken string) error {
	body := strings.NewReader(url.Values{"token": {refreshToken}}.Encode())
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.DomainURL+"/oauth2/revoke", body)
	if err != nil {
		return fmt.Errorf("revoke token: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(s.cfg.ClientID, s.cfg.ClientSecret)
	res, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("revoke token: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("revoke token: %s", res.Status)
	}
	return nil
}

// hashID はセッション ID のハッシュを返す。DB にはこちらを保存する。
func hashID(id string) string {
	sum := sha256.Sum256([]byte(id))
	return hex.EncodeToString(sum[:])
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

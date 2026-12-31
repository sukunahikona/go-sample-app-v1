// Package auth はログインとログアウトを受け付ける。
package auth

import (
	"errors"
	"log"
	"net/http"

	"go-sample-app-v1/controllers/base"
	model "go-sample-app-v1/models/user"
	authservice "go-sample-app-v1/services/auth"
	userservice "go-sample-app-v1/services/user"
)

type Controller struct {
	base.Controller
	Auth  *authservice.Service
	Users *userservice.Service
}

func NewController(s *authservice.Service, u *userservice.Service) *Controller {
	return &Controller{Auth: s, Users: u}
}

// Login はログイン画面に送る。
func (c *Controller) Login() {
	if c.Auth.Disabled() {
		c.Redirect("/dashboard", http.StatusFound)
		return
	}
	// 1. Cognito のログイン画面の URL と、戻ってきたときに照合する値（state、nonce、verifier）を作る。
	//    この時点ではまだ認証していないし、Cognito とも通信しない。
	loginURL, attempt := c.Auth.Begin()

	// 2. 照合する値は Callback で使う。サーバーには持たないので、暗号化と署名をした Cookie にして
	//    ブラウザに預ける（有効期限は 10 分）。
	cookie, err := c.Auth.NewAttemptCookie(attempt)
	if err != nil {
		log.Printf("login: %v", err)
		c.CustomAbort(http.StatusInternalServerError, "internal error")
	}
	http.SetCookie(c.Ctx.ResponseWriter, cookie)

	// 3. ブラウザを Cognito に送る。メールアドレスとパスワードは Cognito の画面で入力するので、
	//    このアプリには渡らない。
	//    認証に成功すると、Cognito はブラウザを次の URL に戻し、Callback が受け付ける。
	//      /auth/callback?code=<認可コード>&state=<1 で作った state>
	c.Redirect(loginURL, http.StatusFound)
}

// Callback はログイン画面から戻ってきたところ。
func (c *Controller) Callback() {
	if c.Auth.Disabled() {
		c.Redirect("/dashboard", http.StatusFound)
		return
	}
	// 1. Login で預けた照合用の値を、Cookie から取り出す。
	//    Cookie がない、書き換えられている、期限切れのいずれかなら ok は false になる。
	attempt, ok := c.Auth.ReadAttempt(c.Ctx.Request)

	// 2. 照合用の値は一度しか使わないので、このあとの成否にかかわらず Cookie を削除する。
	http.SetCookie(c.Ctx.ResponseWriter, c.Auth.ExpiredCookie(authservice.AttemptCookie))
	// 自動で /login に戻すと、Cookie が使えない場合に繰り返すので、エラーにする。
	if !ok {
		c.CustomAbort(http.StatusBadRequest, "login expired: open /login and try again")
	}

	// 3. URL の code（認可コード）をトークンに交換して、利用者を確認する。
	//    code はまだ「引換券」で、利用者の情報は持たない。ここが成功して、はじめて認証が確定する。
	login, err := c.Auth.Complete(c.Ctx.Request.Context(), c.GetString("code"), c.GetString("state"), attempt)
	if err != nil {
		// 失敗の理由は画面に出さず、ログにだけ残す。
		log.Printf("login: %v", err)
		c.CustomAbort(http.StatusUnauthorized, "login failed: open /login and try again")
	}

	// 4. このアプリのユーザーかを、DB の users で確認する。認証できても、登録がなければログインさせない。
	err = c.Users.Admit(c.Ctx.Request.Context(), login.User)
	if errors.Is(err, model.ErrNotFound) {
		log.Printf("login: %s is not registered", login.User.Sub)
		c.deny(login.User.Email)
		return
	}
	if err != nil {
		log.Printf("login: %v", err)
		c.CustomAbort(http.StatusInternalServerError, "internal error")
	}

	// 5. ログイン状態（利用者、sysadmin かどうか、暗号化したリフレッシュトークン）を DB のセッションに保存し、
	//    Cookie にはそのセッション ID だけを持たせる（有効期限は 24 時間）。前のセッションは削除する。
	c.endSession()
	cookie, err := c.Auth.StartSession(c.Ctx.Request.Context(), login)
	if err != nil {
		log.Printf("login: %v", err)
		c.CustomAbort(http.StatusInternalServerError, "internal error")
	}
	http.SetCookie(c.Ctx.ResponseWriter, cookie)

	// 6. 以降のリクエストは、ブラウザが送ってくるセッション ID で
	//    フィルター（routers/login_filter.go）が DB のセッションを読んで利用者を判別し、ロールを DB から読む。
	c.Redirect("/dashboard", http.StatusFound)
}

// endSession はブラウザが持っているセッションを DB から削除して、リフレッシュトークンを無効にする。
// 失敗してもログに残すだけにする（Cookie は呼び出し元が消すか、上書きする）。
func (c *Controller) endSession() {
	if err := c.Auth.EndSession(c.Ctx.Request); err != nil {
		log.Printf("logout: %v", err)
	}
}

// deny は認証できたが登録がない利用者に、その旨を表示する。
// Cognito にはログインしたままなので、別のアカウントに切り替えられるようにログアウトのリンクを出す。
// （ログインしていない画面なのでフォームを置かず、Cognito のログアウトに直接送る。）
func (c *Controller) deny(email string) {
	c.endSession()
	http.SetCookie(c.Ctx.ResponseWriter, c.Auth.ExpiredCookie(authservice.SessionCookie))
	c.Ctx.Output.SetStatus(http.StatusForbidden)
	c.Data["Email"] = email
	c.Data["LogoutURL"] = c.Auth.LogoutURL()
	c.Layout = "layout.html"
	c.TplName = "auth/denied.tpl"
	// ステータスコードを設定すると、Beego は自動で描画しなくなる。
	if err := c.Render(); err != nil {
		log.Printf("login: render: %v", err)
	}
}

// Logout はアプリと Cognito の両方からログアウトする。セッションが切れたあとでも使える。
func (c *Controller) Logout() {
	c.endSession()
	http.SetCookie(c.Ctx.ResponseWriter, c.Auth.ExpiredCookie(authservice.SessionCookie))
	c.Redirect(c.Auth.LogoutURL(), http.StatusSeeOther)
}

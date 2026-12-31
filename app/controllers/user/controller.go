// Package user はユーザー管理の画面を受け付ける。admin のロールを持つ利用者と sysadmin が使える。
package user

import (
	"errors"
	"log"
	"net/http"

	"go-sample-app-v1/controllers/base"
	model "go-sample-app-v1/models/user"
	userservice "go-sample-app-v1/services/user"
)

type Controller struct {
	base.Controller
	Users *userservice.Service
}

func NewController(s *userservice.Service) *Controller {
	return &Controller{Users: s}
}

// Prepare はすべての操作の前に、管理者かどうかを確認する。
func (c *Controller) Prepare() {
	c.Controller.Prepare()
	if u, ok := base.CurrentUser(c.Ctx); !ok || !u.Admin() {
		c.CustomAbort(http.StatusForbidden, "forbidden")
	}
}

// List はユーザーの一覧と追加フォームを表示する。
func (c *Controller) List() {
	c.renderList("", false, model.Profile{}, nil)
}

// Create はユーザーを追加する。
func (c *Controller) Create() {
	email := c.GetString("email")
	admin := c.GetString("admin") == "on"
	profile := c.profile()
	err := c.Users.Create(c.Ctx.Request.Context(), email, admin, profile)

	var invalid userservice.ValidationErrors
	switch {
	case errors.As(err, &invalid):
		c.Ctx.Output.SetStatus(http.StatusUnprocessableEntity)
		c.renderList(email, admin, profile, invalid)
		c.renderNow()
	case err != nil:
		c.fail(err)
	default:
		c.Redirect("/users?created=1", http.StatusSeeOther)
	}
}

// Edit は個人情報の編集フォームを表示する。users にいないユーザーには、登録のフォームになる。
func (c *Controller) Edit() {
	account := c.find()
	c.renderForm(account, account.Profile, nil)
}

// Update は個人情報を保存する。
func (c *Controller) Update() {
	sub := c.Ctx.Input.Param(":sub")
	profile := c.profile()
	err := c.Users.UpdateProfile(c.Ctx.Request.Context(), sub, profile)

	var invalid userservice.ValidationErrors
	switch {
	case errors.As(err, &invalid):
		account := c.find()
		c.Ctx.Output.SetStatus(http.StatusUnprocessableEntity)
		c.renderForm(account, profile, invalid)
		c.renderNow()
	case errors.Is(err, model.ErrNotFound):
		c.CustomAbort(http.StatusNotFound, "not found")
	case err != nil:
		c.fail(err)
	default:
		c.Redirect("/users?updated=1", http.StatusSeeOther)
	}
}

func (c *Controller) profile() model.Profile {
	return model.Profile{Name: c.GetString("name"), Address: c.GetString("address")}
}

func (c *Controller) find() model.Account {
	account, err := c.Users.Find(c.Ctx.Request.Context(), c.Ctx.Input.Param(":sub"))
	if errors.Is(err, model.ErrNotFound) || errors.Is(err, model.ErrUnavailable) {
		c.CustomAbort(http.StatusNotFound, "not found")
	}
	if err != nil {
		c.fail(err)
	}
	return account
}

func (c *Controller) renderList(email string, admin bool, profile model.Profile, errs userservice.ValidationErrors) {
	accounts, err := c.Users.List(c.Ctx.Request.Context())
	if errors.Is(err, model.ErrUnavailable) {
		c.Data["Unavailable"] = true
	} else if err != nil {
		c.fail(err)
	}
	c.Data["Title"] = "ユーザー管理"
	c.Data["Accounts"] = accounts
	c.Data["Email"] = email
	c.Data["Admin"] = admin
	c.Data["Profile"] = profile
	c.Data["Errors"] = errs
	c.Data["Created"] = c.GetString("created") != ""
	c.Data["Updated"] = c.GetString("updated") != ""
	c.Layout = "layout.html"
	c.TplName = "user/list.tpl"
}

func (c *Controller) renderForm(account model.Account, profile model.Profile, errs userservice.ValidationErrors) {
	c.Data["Title"] = "ユーザーの編集"
	if !account.Registered {
		c.Data["Title"] = "ユーザーの登録"
	}
	c.Data["Account"] = account
	c.Data["Profile"] = profile
	c.Data["Errors"] = errs
	c.Layout = "layout.html"
	c.TplName = "user/form.tpl"
}

// renderNow はすぐに描画する。ステータスコードを設定すると、Beego は自動で描画しなくなる。
func (c *Controller) renderNow() {
	if err := c.Render(); err != nil {
		log.Printf("user: render: %v", err)
	}
}

func (c *Controller) fail(err error) {
	log.Printf("user: %v", err)
	c.CustomAbort(http.StatusInternalServerError, "internal error")
}

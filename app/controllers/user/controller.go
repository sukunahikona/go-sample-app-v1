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
	c.render("", false, nil)
}

// Create はユーザーを追加する。
func (c *Controller) Create() {
	email := c.GetString("email")
	admin := c.GetString("admin") == "on"
	err := c.Users.Create(c.Ctx.Request.Context(), email, admin)

	var invalid userservice.ValidationErrors
	switch {
	case errors.As(err, &invalid):
		c.Ctx.Output.SetStatus(http.StatusUnprocessableEntity)
		c.render(email, admin, invalid)
		// ステータスコードを設定すると、Beego は自動で描画しなくなる。
		if err := c.Render(); err != nil {
			log.Printf("user: render: %v", err)
		}
	case err != nil:
		c.fail(err)
	default:
		c.Redirect("/users?created=1", http.StatusSeeOther)
	}
}

func (c *Controller) render(email string, admin bool, errs userservice.ValidationErrors) {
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
	c.Data["Errors"] = errs
	c.Data["Created"] = c.GetString("created") != ""
	c.Layout = "layout.html"
	c.TplName = "user/list.tpl"
}

func (c *Controller) fail(err error) {
	log.Printf("user: %v", err)
	c.CustomAbort(http.StatusInternalServerError, "internal error")
}

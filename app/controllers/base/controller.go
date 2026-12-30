// Package base はすべてのコントローラに共通の処理を持つ。
package base

import (
	"html/template"

	model "go-sample-app-v1/models/user"

	"github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context"
)

const userKey = "user"

// SetUser はログインしている利用者をリクエストに持たせる。
func SetUser(ctx *context.Context, u model.User) {
	ctx.Input.SetData(userKey, u)
}

// CurrentUser はログインしている利用者を返す。
func CurrentUser(ctx *context.Context) (model.User, bool) {
	u, ok := ctx.Input.GetData(userKey).(model.User)
	return u, ok
}

type Controller struct {
	web.Controller
}

// Prepare はヘッダーの表示（利用者とログアウトのフォーム）に使う値を入れる。
func (c *Controller) Prepare() {
	if u, ok := CurrentUser(c.Ctx); ok {
		c.Data["User"] = u
		c.Data["XSRF"] = template.HTML(c.XSRFFormHTML())
	}
}

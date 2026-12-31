package routers

import (
	stdcontext "context"
	"errors"
	"log"
	"net/http"

	"go-sample-app-v1/controllers/base"
	model "go-sample-app-v1/models/user"
	authservice "go-sample-app-v1/services/auth"

	"github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/context"
)

// publicPaths はログインしていなくても使えるパス。ここにないパスはすべてログインが必要。
// "/" は ALB のヘルスチェックも使う。
var publicPaths = map[string]bool{
	"/":              true,
	"/login":         true,
	"/auth/callback": true,
	"/favicon.ico":   true,
	"/robots.txt":    true,
}

// roleReader はユーザーのロールを返す。users にいなければ ErrNotFound を返す。
type roleReader interface {
	RolesOf(ctx stdcontext.Context, sub string) ([]string, error)
}

func requireLogin(a *authservice.Service, roles roleReader) web.FilterFunc {
	return func(ctx *context.Context) {
		u, ok := a.CurrentUser(ctx.Request)
		if !ok {
			if !publicPaths[ctx.Request.URL.Path] {
				ctx.Redirect(http.StatusFound, "/login")
			}
			return
		}
		// ロールはリクエストのたびに DB から読むので、変更は次の操作から反映される。
		// ログインを省略する場合は、CurrentUser が設定したロールをそのまま使う。
		if !a.Disabled() {
			var err error
			u.Roles, err = roles.RolesOf(ctx.Request.Context(), u.Sub)
			// users から削除された利用者は、ログインしていないものとして扱う。sysadmin は登録がなくても使える。
			if errors.Is(err, model.ErrNotFound) {
				if !u.Sysadmin {
					http.SetCookie(ctx.ResponseWriter, a.ExpiredCookie(authservice.SessionCookie))
					if !publicPaths[ctx.Request.URL.Path] {
						ctx.Redirect(http.StatusFound, "/login")
					}
					return
				}
			} else if err != nil {
				log.Printf("roles: %v", err)
				// 応答を書き込むと、Beego はこのあとの処理をしない。
				ctx.Output.SetStatus(http.StatusInternalServerError)
				if err := ctx.Output.Body([]byte("internal error")); err != nil {
					log.Printf("roles: %v", err)
				}
				return
			}
		}
		base.SetUser(ctx, u)
	}
}

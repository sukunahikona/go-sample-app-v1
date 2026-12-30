package routers

import (
	stdcontext "context"
	"log"
	"net/http"

	"go-sample-app-v1/controllers/base"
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

// roleReader はユーザーのロールを返す。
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
			if err != nil {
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

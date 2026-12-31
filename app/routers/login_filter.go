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
	// セッションが切れても Cognito にはログインが残るので、いつでもログアウトできるようにする。
	"/logout":      true,
	"/favicon.ico": true,
	"/robots.txt":  true,
}

// roleReader はユーザーのロールを返す。users にいなければ ErrNotFound を返す。
type roleReader interface {
	RolesOf(ctx stdcontext.Context, sub string) ([]string, error)
}

func requireLogin(a *authservice.Service, roles roleReader) web.FilterFunc {
	return func(ctx *context.Context) {
		u, ok, err := a.CurrentUser(ctx.Request)
		if err != nil {
			// ログインなしで使えるパス（ログアウトなど）は、Cognito や DB に確認できなくても使えるようにする。
			if publicPaths[ctx.Request.URL.Path] {
				log.Printf("login filter: %v", err)
				return
			}
			fail(ctx, err)
			return
		}
		// ロールはリクエストのたびに DB から読むので、変更は次の操作から反映される。
		// ログインを省略する場合は、CurrentUser が設定したロールをそのまま使う。
		if ok && !a.Disabled() {
			u.Roles, err = roles.RolesOf(ctx.Request.Context(), u.Sub)
			switch {
			case errors.Is(err, model.ErrNotFound):
				// セッションを読んだ直後に users から削除された（削除するとセッションも消える）。
				ok = false
			case err != nil:
				fail(ctx, err)
				return
			}
		}
		if !ok {
			if !publicPaths[ctx.Request.URL.Path] {
				ctx.Redirect(http.StatusFound, "/login")
			}
			return
		}
		base.SetUser(ctx, u)
	}
}

// fail は 500 を返す。応答を書き込むと、Beego はこのあとの処理をしない。
func fail(ctx *context.Context, err error) {
	log.Printf("login filter: %v", err)
	ctx.Output.SetStatus(http.StatusInternalServerError)
	if err := ctx.Output.Body([]byte("internal error")); err != nil {
		log.Printf("login filter: %v", err)
	}
}

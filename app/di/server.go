package di

import (
	"context"

	"go-sample-app-v1/routers"

	"github.com/beego/beego/v2/server/web"
	"go.uber.org/fx"
)

// Server は Web サーバーの起動と停止。
// fx.Module にしないことで、ほかの機能の Invoke（ルートの登録と DB の接続）のあとに実行される。
// そのため、停止するときは DB を閉じるより先にサーバーが止まる。
var Server = fx.Options(fx.Invoke(routers.Home, startServer))

func startServer(lc fx.Lifecycle) {
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			go web.Run()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return web.BeeApp.Server.Shutdown(ctx)
		},
	})
}

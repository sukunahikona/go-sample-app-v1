package di

import (
	"os"

	"go-sample-app-v1/config"
	authcontroller "go-sample-app-v1/controllers/auth"
	sessionrepository "go-sample-app-v1/repository/session"
	"go-sample-app-v1/routers"
	authservice "go-sample-app-v1/services/auth"

	"go.uber.org/fx"
)

// メソッドの不足に、起動時ではなくコンパイル時に気づけるようにする。
var _ authservice.Sessions = (*sessionrepository.Repository)(nil)

// Auth はログインとログアウト。ログインの確認には User の利用者とロールも使う。
var Auth = fx.Module("auth",
	fx.Provide(
		newAuthConfig,
		fx.Annotate(sessionrepository.NewRepository, fx.As(new(authservice.Sessions))),
		authservice.NewService,
		authcontroller.NewController,
	),
	fx.Invoke(routers.Auth),
)

func newAuthConfig() (config.Auth, error) {
	return config.LoadAuth(os.Getenv)
}

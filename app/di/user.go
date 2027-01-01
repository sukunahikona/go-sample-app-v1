package di

import (
	"context"

	"go-sample-app-v1/cognito"
	"go-sample-app-v1/config"
	usercontroller "go-sample-app-v1/controllers/user"
	userrepository "go-sample-app-v1/repository/user"
	"go-sample-app-v1/routers"
	userservice "go-sample-app-v1/services/user"

	"go.uber.org/fx"
)

// メソッドの不足に、起動時ではなくコンパイル時に気づけるようにする。
var _ userservice.Store = (*userrepository.Repository)(nil)

// User はユーザーとロールの管理。
var User = fx.Module("user",
	fx.Provide(
		newUserDirectory,
		fx.Annotate(userrepository.NewRepository, fx.As(new(userservice.Store))),
		userservice.NewService,
		usercontroller.NewController,
	),
	fx.Invoke(routers.User),
)

func newUserDirectory(cfg config.Auth) (userservice.Directory, error) {
	if cfg.Disabled {
		return cognito.Unavailable{}, nil
	}
	return cognito.NewClient(context.Background(), cfg.Region, cfg.UserPoolID)
}

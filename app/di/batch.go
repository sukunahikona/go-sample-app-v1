package di

import (
	"context"
	"fmt"
	"time"

	"go-sample-app-v1/batch"
	sessionrepository "go-sample-app-v1/repository/session"
	sessionservice "go-sample-app-v1/services/session"

	"go.uber.org/fx"
)

var _ sessionservice.Repository = (*sessionrepository.Repository)(nil)

// batches はバッチの名前と部品。バッチを足すときは、ここに追加する。
var batches = map[string]fx.Option{
	"cleanup-sessions": fx.Module("cleanup-sessions",
		fx.Provide(
			fx.Annotate(sessionrepository.NewRepository, fx.As(new(sessionservice.Repository))),
			sessionservice.NewService,
		),
		fx.Invoke(func(lc fx.Lifecycle, s *sessionservice.Service) {
			lc.Append(fx.StartHook(func(ctx context.Context) error { return batch.CleanupSessions(ctx, s) }))
		}),
	),
}

// RunBatch は指定したバッチを実行する。Web サーバーや Cognito は使わないので、DB とバッチの部品だけを組み立てる。
func RunBatch(name string) error {
	module, ok := batches[name]
	if !ok {
		return fmt.Errorf("unknown batch %q", name)
	}
	app := fx.New(DB, module)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err := app.Start(ctx); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return app.Stop(ctx)
}

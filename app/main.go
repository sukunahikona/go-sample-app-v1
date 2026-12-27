package main

import (
	"context"
	"os"
	"time"

	"go-sample-app-v1/config"
	"go-sample-app-v1/controllers"
	taskcontroller "go-sample-app-v1/controllers/task"
	taskdao "go-sample-app-v1/dao/task"
	"go-sample-app-v1/routers"
	taskservice "go-sample-app-v1/services/task"

	"github.com/beego/beego/v2/server/web"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"go.uber.org/fx"
)

func newDB(lc fx.Lifecycle) (*sqlx.DB, error) {
	dsn, err := config.DatabaseURL(os.Getenv)
	if err != nil {
		return nil, err
	}
	db, err := sqlx.Connect("pgx", dsn)
	if err != nil {
		return nil, err
	}
	// 小さい RDS インスタンスでも接続があふれないようにし、古い接続は作り直す。
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	lc.Append(fx.StopHook(db.Close))
	return db, nil
}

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

func main() {
	fx.New(
		fx.Provide(
			newDB,
			fx.Annotate(taskdao.NewDAO, fx.As(new(taskservice.Repository))),
			taskservice.NewService,
			controllers.NewDashboardController,
			taskcontroller.NewController,
		),
		fx.Invoke(routers.Register, startServer),
	).Run()
}

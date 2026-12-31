package di

import (
	"go-sample-app-v1/controllers"
	taskcontroller "go-sample-app-v1/controllers/task"
	taskrepository "go-sample-app-v1/repository/task"
	"go-sample-app-v1/routers"
	taskservice "go-sample-app-v1/services/task"

	"go.uber.org/fx"
)

// メソッドの不足に、起動時ではなくコンパイル時に気づけるようにする。
var _ taskservice.Repository = (*taskrepository.Repository)(nil)

// Task はタスクの管理と、その一覧を表示するダッシュボード。
var Task = fx.Module("task",
	fx.Provide(
		fx.Annotate(taskrepository.NewRepository, fx.As(new(taskservice.Repository))),
		taskservice.NewService,
		taskcontroller.NewController,
		controllers.NewDashboardController,
	),
	fx.Invoke(routers.Task),
)

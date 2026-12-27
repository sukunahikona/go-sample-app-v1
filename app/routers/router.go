// Package routers は URL とコントローラの対応を登録する。
package routers

import (
	"go-sample-app-v1/controllers"
	taskcontroller "go-sample-app-v1/controllers/task"

	"github.com/beego/beego/v2/server/web"
)

func Register(dashboard *controllers.DashboardController, tasks *taskcontroller.Controller) {
	web.Router("/", &controllers.HomeController{})
	web.Router("/dashboard", dashboard)
	web.Router("/tasks/new", tasks, "get:New")
	web.Router("/tasks", tasks, "post:Create")
	web.Router("/tasks/:id:int/edit", tasks, "get:Edit")
	web.Router("/tasks/:id:int", tasks, "post:Update")
}

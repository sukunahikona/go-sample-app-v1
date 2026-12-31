// Package routers は URL とコントローラの対応を登録する。機能ごとの関数を、di パッケージから呼ぶ。
package routers

import (
	"go-sample-app-v1/controllers"
	authcontroller "go-sample-app-v1/controllers/auth"
	taskcontroller "go-sample-app-v1/controllers/task"
	usercontroller "go-sample-app-v1/controllers/user"
	authservice "go-sample-app-v1/services/auth"
	userservice "go-sample-app-v1/services/user"

	"github.com/beego/beego/v2/server/web"
)

// Auth はログインの確認と、ログインとログアウトの URL を登録する。
func Auth(auth *authservice.Service, accounts *userservice.Service, login *authcontroller.Controller) {
	// どの URL の処理よりも先に、ログインを確認する。
	web.InsertFilter("*", web.BeforeRouter, requireLogin(auth, accounts))

	web.Router("/login", login, "get:Login")
	web.Router("/auth/callback", login, "get:Callback")
	web.Router("/logout", login, "post:Logout")
}

// Home はトップページを登録する。
func Home() {
	web.Router("/", &controllers.HomeController{})
}

// Task はダッシュボードとタスクの URL を登録する。
func Task(dashboard *controllers.DashboardController, tasks *taskcontroller.Controller) {
	web.Router("/dashboard", dashboard)
	web.Router("/tasks/new", tasks, "get:New")
	web.Router("/tasks", tasks, "post:Create")
	web.Router("/tasks/:id:int/edit", tasks, "get:Edit")
	web.Router("/tasks/:id:int", tasks, "post:Update")
}

// User はユーザー管理の URL を登録する。
func User(users *usercontroller.Controller) {
	web.Router("/users", users, "get:List;post:Create")
	web.Router("/users/:sub/edit", users, "get:Edit")
	web.Router("/users/:sub", users, "post:Update")
}

package controllers

import (
	"log"

	taskservice "go-sample-app-v1/services/task"

	"github.com/beego/beego/v2/server/web"
)

type DashboardController struct {
	web.Controller
	TaskService *taskservice.Service
}

func NewDashboardController(s *taskservice.Service) *DashboardController {
	return &DashboardController{TaskService: s}
}

func (c *DashboardController) Get() {
	tasks, err := c.TaskService.List(c.Ctx.Request.Context())
	if err != nil {
		log.Printf("dashboard: %v", err)
		c.CustomAbort(500, "internal error")
	}

	c.Data["Title"] = "ダッシュボード"
	c.Data["Tasks"] = tasks
	c.Layout = "layout.html"
	c.TplName = "dashboard.tpl"
}

package controllers

import "go-sample-app-v1/controllers/base"

type HomeController struct {
	base.Controller
}

func (c *HomeController) Get() {
	c.Layout = "layout.html"
	c.TplName = "index.tpl"
}

package task

import (
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"

	model "go-sample-app-v1/models/task"
	service "go-sample-app-v1/services/task"

	"github.com/beego/beego/v2/server/web"
)

type Controller struct {
	web.Controller
	TaskService *service.Service
}

func NewController(s *service.Service) *Controller {
	return &Controller{TaskService: s}
}

// New は空の登録フォームを表示する。
func (c *Controller) New() {
	c.renderNewForm(service.Input{Status: "todo"}, nil)
}

// Create はタスクを登録する。
func (c *Controller) Create() {
	in := c.formInput()
	err := c.TaskService.Create(c.Ctx.Request.Context(), in)
	c.respondSaved(err, func(errs service.ValidationErrors) { c.renderNewForm(in, errs) })
}

// Edit は既存のタスクの内容を入れたフォームを表示する。
func (c *Controller) Edit() {
	id := c.taskID()
	t, err := c.TaskService.Get(c.Ctx.Request.Context(), id)
	if err != nil {
		c.fail(err)
	}
	c.renderEditForm(id, service.InputFrom(t), nil)
}

// Update は既存のタスクへの変更を保存する。
func (c *Controller) Update() {
	id := c.taskID()
	in := c.formInput()
	err := c.TaskService.Update(c.Ctx.Request.Context(), id, in)
	if errors.Is(err, model.ErrConflict) {
		c.showLatest(id)
		return
	}
	c.respondSaved(err, func(errs service.ValidationErrors) { c.renderEditForm(id, in, errs) })
}

// showLatest は入力内容を捨てて、現在のタスクの内容を表示する。
// 次の保存は、最新の updated_time を基準にすることになる。
func (c *Controller) showLatest(id int) {
	t, err := c.TaskService.Get(c.Ctx.Request.Context(), id)
	if err != nil {
		c.fail(err)
	}
	conflict := service.ValidationErrors{
		"Conflict": "他の人が先に更新したため、あなたの変更は保存していません。最新の内容を表示しているので、確認してもう一度編集してください。",
	}
	c.reject(http.StatusConflict, conflict, func(errs service.ValidationErrors) {
		c.renderEditForm(id, service.InputFrom(t), errs)
	})
}

// taskID はパスから :id を読み取る。DB の列は 32 ビット整数。
func (c *Controller) taskID() int {
	id, err := strconv.ParseInt(c.Ctx.Input.Param(":id"), 10, 32)
	if err != nil {
		c.fail(model.ErrNotFound)
	}
	return int(id)
}

func (c *Controller) formInput() service.Input {
	return service.Input{
		Title:       c.GetString("title"),
		Assignee:    c.GetString("assignee"),
		Status:      c.GetString("status"),
		DueDate:     c.GetString("due_date"),
		UpdatedTime: c.GetString("updated_time"),
	}
}

// respondSaved は保存できたらリダイレクトする（再読み込みで再送信されないように）。
// 保存できなかった場合は、フォームをもう一度表示する。
func (c *Controller) respondSaved(err error, showForm func(service.ValidationErrors)) {
	var invalid service.ValidationErrors
	switch {
	case errors.As(err, &invalid):
		c.reject(http.StatusUnprocessableEntity, invalid, showForm)
	case err != nil:
		c.fail(err)
	default:
		c.Redirect("/dashboard", http.StatusSeeOther)
	}
}

func (c *Controller) reject(status int, errs service.ValidationErrors, showForm func(service.ValidationErrors)) {
	c.Ctx.Output.SetStatus(status)
	showForm(errs)
	// ステータスコードを設定すると、Beego は自動で描画しなくなる。
	if err := c.Render(); err != nil {
		log.Printf("task: render: %v", err)
	}
}

// fail は 404 か 500 を返してリクエストを終える。
func (c *Controller) fail(err error) {
	if errors.Is(err, model.ErrNotFound) {
		c.CustomAbort(http.StatusNotFound, "task not found")
	}
	log.Printf("task: %v", err)
	c.CustomAbort(http.StatusInternalServerError, "internal error")
}

func (c *Controller) renderNewForm(in service.Input, errs service.ValidationErrors) {
	c.renderForm("タスク登録", "/tasks", "登録", in, errs)
}

func (c *Controller) renderEditForm(id int, in service.Input, errs service.ValidationErrors) {
	c.renderForm("タスク編集", fmt.Sprintf("/tasks/%d", id), "保存", in, errs)
}

func (c *Controller) renderForm(title, action, submit string, in service.Input, errs service.ValidationErrors) {
	c.Data["Title"] = title
	c.Data["Action"] = action
	c.Data["Submit"] = submit
	c.Data["Input"] = in
	c.Data["Errors"] = errs
	c.Data["Statuses"] = service.Statuses
	c.Data["XSRF"] = template.HTML(c.XSRFFormHTML())
	c.Layout = "layout.html"
	c.TplName = "task/form.tpl"
}

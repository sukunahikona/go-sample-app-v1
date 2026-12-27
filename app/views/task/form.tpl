<h1>{{.Title}}</h1>
<form class="max-w-md" method="post" action="{{.Action}}">
	{{.XSRF}}
	{{with .Input.UpdatedTime}}<input type="hidden" name="updated_time" value="{{.}}">{{end}}
	{{with .Errors.Conflict}}<p class="alert">{{.}}</p>{{end}}
	<div class="mb-4">
		<label for="title">タイトル（必須）</label>
		<input type="text" id="title" name="title" value="{{.Input.Title}}" maxlength="100" required>
		{{with .Errors.Title}}<span class="error">{{.}}</span>{{end}}
	</div>
	<div class="mb-4">
		<label for="assignee">担当</label>
		<input type="text" id="assignee" name="assignee" value="{{.Input.Assignee}}" maxlength="50">
		{{with .Errors.Assignee}}<span class="error">{{.}}</span>{{end}}
	</div>
	<div class="mb-4">
		<label for="status">状態</label>
		<select id="status" name="status">
			{{range .Statuses}}
			<option value="{{.}}" {{if eq . $.Input.Status}}selected{{end}}>{{.}}</option>
			{{end}}
		</select>
		{{with .Errors.Status}}<span class="error">{{.}}</span>{{end}}
	</div>
	<div class="mb-4">
		<label for="due_date">期限</label>
		<input type="date" id="due_date" name="due_date" value="{{.Input.DueDate}}">
		{{with .Errors.DueDate}}<span class="error">{{.}}</span>{{end}}
	</div>
	<div class="flex items-center gap-4">
		<button type="submit" class="btn">{{.Submit}}</button>
		<a href="/dashboard">戻る</a>
	</div>
</form>

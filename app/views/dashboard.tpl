<div class="mb-4 flex items-center justify-between gap-4">
	<h1 class="mb-0">{{.Title}}</h1>
	<a class="btn" href="/tasks/new">タスクを登録</a>
</div>
<div class="overflow-x-auto">
	<table>
		<thead>
			<tr><th>ID</th><th>タイトル</th><th>担当</th><th>状態</th><th>期限</th><th>操作</th></tr>
		</thead>
		<tbody>
		{{range .Tasks}}
			<tr>
				<td>{{.ID}}</td>
				<td>{{.Title}}</td>
				<td>{{if .Assignee.Valid}}{{.Assignee.String}}{{else}}-{{end}}</td>
				<td><span class="badge badge-{{.Status}}">{{.Status}}</span></td>
				<td>{{if .DueDate.Valid}}{{.DueDate.Time.Format "2006-01-02"}}{{else}}-{{end}}</td>
				<td><a href="/tasks/{{.ID}}/edit">編集</a></td>
			</tr>
		{{else}}
			<tr><td colspan="6">タスクはありません</td></tr>
		{{end}}
		</tbody>
	</table>
</div>

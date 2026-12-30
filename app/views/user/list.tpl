<h1>{{.Title}}</h1>
{{if .Unavailable}}
<p class="alert">ログインを省略している間は、ユーザー管理は使えません。</p>
{{else}}
{{if .Created}}<p class="notice">ユーザーを追加しました。仮パスワードを記載した招待メールが届きます。</p>{{end}}
<form class="mb-8 max-w-md" method="post" action="/users">
	{{.XSRF}}
	<div class="mb-4">
		<label for="email">メールアドレス（必須）</label>
		<input type="email" id="email" name="email" value="{{.Email}}" maxlength="254" required>
		{{with .Errors.Email}}<span class="error">{{.}}</span>{{end}}
	</div>
	<label class="mb-4 flex items-center gap-2">
		<input type="checkbox" name="admin" {{if .Admin}}checked{{end}}>
		管理者にする（ユーザーを追加できる）
	</label>
	<button type="submit" class="btn">追加</button>
</form>
<div class="overflow-x-auto">
	<table>
		<thead>
			<tr><th>メールアドレス</th><th>権限</th><th>状態</th><th>登録日</th></tr>
		</thead>
		<tbody>
		{{range .Accounts}}
			<tr>
				<td>{{.Email}}</td>
				<td>{{if .Sysadmin}}システム管理者{{else if .Admin}}管理者{{else}}一般{{end}}</td>
				<td>{{if not .Enabled}}無効{{else if eq .Status "CONFIRMED"}}利用中{{else if eq .Status "FORCE_CHANGE_PASSWORD"}}初回ログイン前{{else}}{{.Status}}{{end}}</td>
				<td>{{.CreatedTime.Format "2006-01-02"}}</td>
			</tr>
		{{else}}
			<tr><td colspan="4">ユーザーはいません</td></tr>
		{{end}}
		</tbody>
	</table>
</div>
{{end}}

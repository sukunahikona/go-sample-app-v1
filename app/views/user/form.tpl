<h1>{{.Title}}</h1>
<p class="mb-4">{{.Account.Email}}</p>
{{if not .Account.Registered}}<p class="alert">このアプリには未登録です。登録すると、ログインできるようになります。</p>{{end}}
<form class="max-w-md" method="post" action="/users/{{.Account.Sub}}">
	{{.XSRF}}
	<div class="mb-4">
		<label for="name">氏名</label>
		<input type="text" id="name" name="name" value="{{.Profile.Name}}" maxlength="100">
		{{with .Errors.Name}}<span class="error">{{.}}</span>{{end}}
	</div>
	<div class="mb-4">
		<label for="address">住所</label>
		<input type="text" id="address" name="address" value="{{.Profile.Address}}" maxlength="200">
		{{with .Errors.Address}}<span class="error">{{.}}</span>{{end}}
	</div>
	<div class="flex items-center gap-4">
		<button type="submit" class="btn">{{if .Account.Registered}}保存{{else}}登録{{end}}</button>
		<a href="/users">戻る</a>
	</div>
</form>

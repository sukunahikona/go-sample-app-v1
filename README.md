# go-sample-app-v1

## 手元で動かす

```bash
cd app
docker compose up -d --build   # http://localhost:8080
```

そのままではログインを省略します（`AUTH_DISABLED=true`）。

テーブルとアプリ用の DB ユーザーは、DB を最初に作るときに `app/db/init/` から作られます。前に作った DB には、`app/` で足りないファイルを番号順に一度だけ実行します。

```bash
docker compose up -d db   # APP_DB_PASSWORD を反映する
docker compose exec -T db psql -U app -d app -v ON_ERROR_STOP=1 < db/init/02_users_roles.sql     # users がない場合
docker compose exec -T db psql -U app -d app -v ON_ERROR_STOP=1 < db/init/03_user_columns.sql
docker compose exec -T db psql -U app -d app -v ON_ERROR_STOP=1 < db/init/04_app_user.sql
docker compose exec -T db psql -U app -d app -v ON_ERROR_STOP=1 < db/init/05_sessions.sql
docker compose up -d --build
```

### DB のユーザー

| ユーザー | 使う人 | できること |
|---|---|---|
| `app`（staging では RDS のマスターユーザー） | 人（表の作成などの管理） | すべて |
| `app_user` | アプリ | `db/init/04_app_user.sql` で許可した表の読み書きだけ。表の作成や削除はできない |

表を追加した場合は、その表を作るファイルに `app_user` への `GRANT` も書きます（`05_sessions.sql` の形）。

### Cognito でログインする

`infra/bootstrap` と `infra/auth` を `apply` していれば使えます（VPC や RDS などの課金されるものは不要です）。`app/.env`（コミットしない）を作ってから、上のコマンドを実行し直します。

```powershell
cd infra/auth/env/staging
$key = -join ((48..57 + 97..122) * 2 | Get-Random -Count 48 | ForEach-Object { [char]$_ })
@"
AUTH_DISABLED=false
COGNITO_USER_POOL_ID=$(terraform output -raw cognito_user_pool_id)
COGNITO_CLIENT_ID=$(terraform output -raw cognito_local_client_id)
COGNITO_CLIENT_SECRET=$(terraform output -raw cognito_local_client_secret)
COGNITO_DOMAIN_URL=$(terraform output -raw cognito_domain_url)
SESSION_KEY=$key
"@ | Set-Content -Encoding ascii ../../../../app/.env
```

ユーザー管理の画面（`/users`）も使う場合は、PC の IAM ユーザーの認証情報（`~/.aws`）をコンテナに渡します。`app/.env` に次の 1 行を追加します。

```
# WSL の Docker の場合は、WSL 側のパスで書く
AWS_DIR=/mnt/c/Users/<Windows のユーザー名>/.aws
```

- `~/.aws` は読み取り専用で渡しますが、**IAM ユーザーの権限はそのままコンテナから使えます**。staging は Cognito の 3 操作（ユーザーの一覧と追加、グループの所属の参照）だけを許可したタスクロールなので、手元で動いても staging で権限が足りないことがあります。
- `default` 以外のプロファイルを使う場合は、`docker-compose.yml` の `environment` に `AWS_PROFILE` を追加します。
- コンテナは `nobody` ユーザーで動きます。Linux で認証情報のファイルが所有者しか読めない設定になっていると、読み込めません。

ログインを省略する状態に戻すには、`app/.env` を削除して `docker compose up -d` を実行します。

### ユーザーとロール

認証は Cognito、権限（ロール）はアプリの DB で管理します。

```
Cognito
  ユーザー               : メールアドレス、パスワード、sub
  グループ sysadmin      : ロールがなくても、すべての権限を使える

DB
  users                  : このアプリを使えるユーザー。id、sub、name、address（任意の個人情報）
  roles                  : id、name（いまは admin だけ）
  user_role_relations    : user_id、role_id（行がないユーザーは一般の利用者）
  sessions               : ログイン中の状態。セッション ID のハッシュ、user_id、email、sysadmin、
                           暗号化したリフレッシュトークン、期限
```

**ログインできるのは `users` にいる人だけ**です。Cognito で認証できても、`users` にいなければ「ログインできません」の画面（403）になります。

- 登録するには、`/users` の「追加」を使います（Cognito と `users` の両方に作る）。一覧に出るのは `users` にいる人だけです。
- Cognito に作成済みのメールアドレスは、「追加」がエラーになります。CLI やコンソールで作った人や、手元と staging の片方にだけ登録した人を登録するときは、管理用の DB ユーザー（`app`）で `INSERT INTO users (sub) VALUES ('<sub>') ON CONFLICT DO NOTHING;` を実行します。
- 使えなくするには、管理用の DB ユーザー（`app`）で `DELETE FROM users WHERE sub = '<sub>';` を実行します（ロール、氏名、住所も消えます）。次の操作から締め出されます。
- `sysadmin` は `users` にいなくてもログインでき、そのときに登録されます。使えなくするには、グループから外します（反映まで最大 1 時間）。

氏名と住所は任意で、`/users` で登録、表示、編集します（admin と sysadmin だけ）。空にした項目は DB からも消えます。メールアドレスは Cognito に置きます。DB には、セッションに画面の表示用として持つだけです（期限が切れた行の削除は、下の「期限切れのセッションの削除」）。

| 権限 | 指定のしかた | 反映 | 範囲 |
|---|---|---|---|
| sysadmin | Cognito のグループに**手作業で**追加する（アプリからは追加できない） | ID トークンを取り直したとき（最大 1 時間） | 手元と staging で共通 |
| ロール | DB の `user_role_relations`（`/users` の「管理者にする」） | 次の操作から | DB ごと |

#### ログインを保つ時間

ログインは 24 時間保ちます。Cookie はセッション ID だけで、利用者の情報と、暗号化した Cognito のリフレッシュトークンは DB の `sessions` に持ちます。

| 対象 | 時間 | 指定 |
|---|---|---|
| アプリのセッション（上限。使っていても延びない） | 24 時間 | `app/services/auth/service.go` の `sessionTTL` |
| リフレッシュトークン（アプリクライアントごと） | 24 時間 | 手元は `infra/auth`、公開は `infra/individual` の `terraform.tfvars` |
| ID トークン（切れたら次の操作で Cognito に確認して取り直す） | 1 時間 | 各アプリクライアントの定義 |

- Cognito でユーザーを停止、削除すると、最大 1 時間でログアウトします。`users` から削除すると、次の操作でログアウトします。
- ログアウトすると、セッションを削除して、リフレッシュトークンも無効にします。
- `SESSION_KEY` を変えると、保存したトークンを読めなくなり、全員がログインし直しになります。

#### 期限切れのセッションの削除

期限が切れたセッションは使えませんが、行は自動では消えません。削除するのはバッチ `cleanup-sessions` だけです。

| 環境 | 実行するタイミング |
|---|---|
| AWS | EventBridge Scheduler が 1 時間ごとに、アプリと同じタスク定義で ECS のタスクを起動する（`infra/individual`） |
| 手元 | 自動では動かない。`app/` で `docker compose run --rm app cleanup-sessions` |

AWS でバッチが失敗しても通知はされず、行（メールアドレスを含む）が残り続けるので、アプリのロググループで確認します。

#### 最初の管理者

自分で登録する画面はありません。最初の 1 人は CLI で作って `sysadmin` にし、2 人目からは `/users` で追加します。招待メールの仮パスワードでログインすると、パスワードの変更を求められます。

```powershell
cd infra/auth/env/staging
$pool = terraform output -raw cognito_user_pool_id
aws cognito-idp admin-create-user --user-pool-id $pool --username you@example.com --user-attributes Name=email,Value=you@example.com Name=email_verified,Value=true
aws cognito-idp admin-add-user-to-group --user-pool-id $pool --username you@example.com --group-name sysadmin
```

#### 登録済みのユーザーのロールを変える

画面はまだないので、SQL で変えます。`sub` は次で調べます。

```powershell
aws cognito-idp admin-get-user --user-pool-id $pool --username you@example.com --query "UserAttributes[?Name=='sub'].Value" --output text
```

手元の DB では `app/` で `docker compose exec db psql -U app -d app` を実行します。staging の DB は、下の「staging の DB に PC から接続する」の手順で接続します。

```sql
-- admin を付ける（users にいなければ登録するので、ログインもできるようになる）
INSERT INTO users (sub) VALUES ('<sub>') ON CONFLICT DO NOTHING;
INSERT INTO user_role_relations (user_id, role_id)
SELECT u.id, r.id FROM users u, roles r WHERE u.sub = '<sub>' AND r.name = 'admin';

-- admin を外す
DELETE FROM user_role_relations
WHERE user_id = (SELECT id FROM users WHERE sub = '<sub>')
  AND role_id = (SELECT id FROM roles WHERE name = 'admin');
```

## AWS へのデプロイ

```
ブラウザ ──> CloudFront ─┬─ /s3-static/* ──> S3
                         └─ それ以外 ──> 内部 ALB ──> ECS (Fargate) ──> RDS
```

| ディレクトリ | 作るもの | 消すタイミング |
|---|---|---|
| `infra/bootstrap` | state 用の S3、GitHub の OIDC プロバイダ、CI 用のロール | 消さない |
| `infra/auth` | Cognito（ユーザープール、`sysadmin` グループ、ログイン画面（Managed Login、日本語）のドメイン、手元の開発用クライアント） | 消さない（ユーザー情報を持つ） |
| `infra/common` | VPC、RDS、踏み台 | 使わないとき |
| `infra/individual` | CloudFront、WAF、ACM、Route53、内部 ALB、ECR、ECS、Athena のテーブル、Cognito のアプリクライアント、GitHub Actions 用のロール、EventBridge Scheduler（バッチの定期実行） | 使わないとき |

`individual` は `common` と `auth` の state を読みます。ほかの層どうしは依存しません。

### 手順

Terraform 1.17 系と AWS プロバイダ 6 系を使います。どのディレクトリも、`env/staging` で `terraform init` と `terraform apply` を実行します。

1. `infra/bootstrap`（最初の一度だけ。state はこの PC のファイルに置かれるので消さない）。続けて、CI 用のロールの ARN を GitHub に登録する

   ```powershell
   gh variable set AWS_CI_ROLE_ARN -R sukunahikona/go-sample-app-v1 --body (terraform -chdir=infra/bootstrap/env/staging output -raw github_actions_ci_role_arn)
   ```

   CI と Deploy は、このロールで ECR Public にログインしてベースイメージを取得します。登録していないときと、フォークからの PR は、匿名で取得します。

2. `infra/auth` と `infra/common`
3. テーブルと、アプリ用の DB ユーザーを作る。タスクのサンプルデータ 5 件も入る（下の「staging の DB に PC から接続する」でトンネルを張ってから、リポジトリの直下で実行。`psql` のパスワードは、そこの手順 2 の値）。最初の管理者は「ユーザーとロール」の手順で用意する

   ```powershell
   $env:PGCLIENTENCODING = 'UTF8'
   $conn = "host=localhost port=15432 dbname=app user=app sslmode=require"
   psql $conn -v ON_ERROR_STOP=1 -f app/db/init/01_tasks.sql -f app/db/init/02_users_roles.sql -f app/db/init/03_user_columns.sql

   # app_user のパスワードは、アプリ（ECS）が読むシークレットと同じ値にする。
   $arn = terraform -chdir=infra/common/env/staging output -raw db_app_secret_arn
   $env:APP_DB_PASSWORD = (aws secretsmanager get-secret-value --region ap-northeast-1 --secret-id $arn --query SecretString --output text | ConvertFrom-Json).password
   psql $conn -v ON_ERROR_STOP=1 -f app/db/init/04_app_user.sql -f app/db/init/05_sessions.sql
   Remove-Item Env:APP_DB_PASSWORD
   ```

4. `infra/individual`
5. `infra/individual/env/staging` で、ロールの ARN を GitHub に登録する

   ```powershell
   gh variable set AWS_ROLE_ARN -R sukunahikona/go-sample-app-v1 --body (terraform output -raw github_actions_role_arn)
   ```

6. GitHub の Actions → Deploy → **Run workflow** でブランチを選んでデプロイする（`deploy.yml` が `main` にあると表示される）

公開先は https://go-sample.sukunahikona.org です。最初のデプロイが終わるまでは、アプリがないため 503 になります。

### 静的ファイルとログ

```powershell
# https://go-sample.sukunahikona.org/s3-static/sample.png で配信される
aws s3 cp sample.png s3://go-sample-staging-s3-static/s3-static/sample.png
```

アクセスログは `s3://go-sample-staging-access-logs/` に出ます。`alb/` は ALB のログ（接続元は CloudFront の IP）、`cloudfront/` は CloudFront のログ（閲覧者の IP とパス）です。

`terraform.tfvars` の `cloudwatch_access_logs.enabled` が `true` の間は、同じログを CloudWatch Logs にも出します（staging は有効、保存 7 日）。S3 と違い、Logs Insights ですぐに検索できます。

| ログ | ロググループ | リージョン |
|---|---|---|
| ALB | `go-sample-staging-alb-access-logs` | 東京（ap-northeast-1） |
| CloudFront | `go-sample-staging-cloudfront-access-logs` | バージニア北部（us-east-1） |

S3 への反映は数分遅れます（ALB は 5 分ごと）。

### WAF

CloudFront に WAF（`modules/waf`）を付けています。設定は `terraform.tfvars` の `waf` です。

- **拒否**：`allowed_countries`（日本）以外からのアクセス、不審な IP、同じ IP からの大量アクセス、一般的な攻撃、既知の脆弱性を狙う入力
- **記録だけ**：VPN やプロキシの IP、SQL インジェクション、Linux のファイルを狙う入力、上限より低い回数での大量アクセス

拒否と記録に当たったリクエストは、us-east-1 のロググループ `aws-waf-logs-go-sample-staging-cloudfront` に 7 日間残ります（Cookie の値は伏せます）。Logs Insights では、次のように調べます。

```
fields @timestamp, action, terminatingRuleId, nonTerminatingMatchingRules.0.ruleId, httpRequest.clientIp, httpRequest.uri
| sort @timestamp desc
```

### Athena でアクセスログを調べる

東京の Athena で、ワークグループ `go-sample-staging-logs`、データベース `go_sample_staging_logs` を選びます。テーブルは `alb_access_logs` と `cloudfront_access_logs` で、「保存したクエリ」によく使うものがあります。日付は `day` 列（UTC、`yyyy/MM/dd`）で絞ります。

### 削除

`infra/individual` → `infra/common` の順に `terraform destroy` します。`auth` と `bootstrap` は残します。

### 削除保護

各層の `terraform.tfvars` で指定します。**本番だけ `true`** にします。`true` のものを消すときは、`false` にして `apply` してから `destroy` します。

| 層 | 設定 | 守るもの |
|---|---|---|
| `bootstrap` | `deletion_protection` | state のバケット（中身ごとの削除） |
| `auth` | `cognito.deletion_protection` | ユーザープール |
| `common` | `db.deletion_protection` | RDS |
| `individual` | `deletion_protection` | ALB、ECR、ログと静的ファイルのバケット |

## staging の DB に PC から接続する

RDS は private subnet にあるので、踏み台 EC2 経由の Session Manager トンネルで接続します。

```
PC (localhost:15432) ── Session Manager ──> 踏み台 EC2 ── 5432 ──> RDS
```

### 前提

- `infra/common/env/staging` を `terraform apply` 済み
- AWS CLI と Terraform が使える
- Session Manager プラグインを入れている（入れたらターミナルを開き直す）

```powershell
winget install --id Amazon.SessionManagerPlugin
```

### 1. トンネルを張る

接続している間はウィンドウを開いたままにします。終了は `Ctrl+C` です。

```powershell
cd infra/common/env/staging
$id = terraform output -raw bastion_instance_id
$db = terraform output -raw db_primary_address
aws ssm start-session --region ap-northeast-1 --target $id --document-name AWS-StartPortForwardingSessionToRemoteHost --parameters "host=$db,portNumber=5432,localPortNumber=15432"
```

`Waiting for connections...` と出たら接続できます。ローカルの Docker の DB が `5432` を使うので、`15432` にしています。

### 2. パスワードを取り出す

別のターミナルで実行すると、クリップボードにコピーされます。

```powershell
cd infra/common/env/staging
$arn = terraform output -raw db_master_secret_arn
(aws secretsmanager get-secret-value --region ap-northeast-1 --secret-id $arn --query SecretString --output text | ConvertFrom-Json).password | Set-Clipboard
```

### 3. DB クライアントで接続する

DBeaver なら「新しい接続」→ PostgreSQL で次を入力します。

| 項目 | 値 |
|---|---|
| ホスト | `localhost` |
| ポート | `15432` |
| データベース | `app` |
| ユーザー名 | `app` |
| パスワード | 手順 2 の値 |

RDS は SSL 接続が必須です。クライアントに SSL の設定がある場合は `require` にします。

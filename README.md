# go-sample-app-v1

## AWS へのデプロイ

```
ブラウザ ──> CloudFront ─┬─ /s3-static/* ──> S3
                         └─ それ以外 ──> 内部 ALB ──> ECS (Fargate) ──> RDS
```

| ディレクトリ | 作るもの |
|---|---|
| `infra/common` | state 用の S3、VPC、RDS、踏み台 |
| `infra/individual` | CloudFront、ACM、Route53、内部 ALB、ECR、ECS、GitHub Actions 用のロール |

### 手順

1. `infra/common/env/staging` で `terraform apply`
2. テーブルを作る。サンプルデータ 5 件も入る（下の「staging の DB に PC から接続する」でトンネルを張ってから、リポジトリの直下で実行）

   ```powershell
   $env:PGCLIENTENCODING = 'UTF8'
   psql "host=localhost port=15432 dbname=app user=app sslmode=require" -f app/db/init/01_tasks.sql
   ```

3. `infra/individual/env/staging` で `terraform init` と `terraform apply`
4. 同じディレクトリで、ロールの ARN を GitHub に登録する

   ```powershell
   gh variable set AWS_ROLE_ARN -R sukunahikona/go-sample-app-v1 --body (terraform output -raw github_actions_role_arn)
   ```

5. GitHub の Actions → Deploy → **Run workflow** でブランチを選んでデプロイする（`deploy.yml` が `main` にあると表示される）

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

### 削除

`infra/individual` → `infra/common` の順に `terraform destroy` します（`common` は先に `db.deletion_protection = false` にして `apply`）。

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

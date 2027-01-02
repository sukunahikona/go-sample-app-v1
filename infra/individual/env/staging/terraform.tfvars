# 全リソース共通。common と同じ値にする。
base = {
  project_id  = "go-sample"
  environment = "staging"
  aws_region  = "ap-northeast-1"
}

# 削除保護は本番だけ true にする。true の間は ALB、ECR、S3（ログ、静的ファイル）を destroy できない
# （false にして apply してから destroy する）。
deletion_protection = false

cloudfront = {
  zone_name   = "sukunahikona.org"
  domain_name = "go-sample.sukunahikona.org"

  custom_headers = {
    "X-Custom-Origin" = "go-sample-staging"
  }
}

# CloudFront の WAF。許可した国以外は常に拒否する。
# block = false にすると、ほかの拒否ルール（不審な IP、回数制限、一般的な攻撃）も記録だけになる。
waf = {
  block              = true
  allowed_countries  = ["JP"]
  rate_limit         = 1000 # 同じ IP から 5 分間に受け付けるリクエスト数
  rate_watch_limit   = 300  # これを超えたら記録する（止めない）
  log_retention_days = 7    # 拒否と記録のログ（CloudWatch Logs）を残す日数
}

alb = {
  health_check_path  = "/"
  log_retention_days = 90
}

# アクセスログを CloudWatch Logs にも出す（S3 への出力は常に有効）。開発中の調査用で、本番では false にする。
cloudwatch_access_logs = {
  enabled        = true
  retention_days = 7
}

# Fargate の最小の組み合わせ（0.25 vCPU / 512 MiB）。
ecs = {
  cpu                = 256
  memory             = 512
  desired_count      = 1
  container_port     = 8080
  log_retention_days = 30
}

# OIDC トークンの sub には、オーナーとリポジトリの ID が含まれる。
github = {
  org     = "sukunahikona"
  org_id  = "127575809"
  repo    = "go-sample-app-v1"
  repo_id = "1511827842"
}

# ログインを保つ時間。アプリ側の上限（24 時間）より長くしても延びない。
refresh_token_hours = 24

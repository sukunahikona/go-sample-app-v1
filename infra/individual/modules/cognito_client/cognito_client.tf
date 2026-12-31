# Cognito のアプリクライアント。ユーザープールは auth で作成し、ここではこのアプリ用の設定を作る。
#
#   アプリ ──クライアント ID とシークレット──> ユーザープール（auth）
#
# resource の一覧
#   aws_cognito_user_pool_client  : アプリクライアント（コールバック URL、使う OAuth のフロー）
#   aws_cognito_managed_login_branding : ログイン画面の見た目
#   aws_secretsmanager_secret     : クライアントシークレットの保存先（ECS に渡す）

locals {
  name_prefix = "${var.base.project_id}-${var.base.environment}"
}

# ============================================================
# アプリクライアント（本体）
# ============================================================
resource "aws_cognito_user_pool_client" "app" {
  name         = "${local.name_prefix}-app"
  user_pool_id = var.user_pool_id

  # 認可コードフロー。ログイン画面で認証して、アプリがコードをトークンに交換する。
  generate_secret                      = true
  allowed_oauth_flows_user_pool_client = true
  allowed_oauth_flows                  = ["code"]
  allowed_oauth_scopes                 = ["openid", "email"]
  supported_identity_providers         = ["COGNITO"]
  explicit_auth_flows                  = ["ALLOW_REFRESH_TOKEN_AUTH"]
  prevent_user_existence_errors        = "ENABLED"

  # ここにない URL には戻れない。
  callback_urls = ["${var.app_url}/auth/callback"]
  logout_urls   = ["${var.app_url}/"]

  # ログインを保つ時間は、リフレッシュトークンの有効期間。
  # アプリは ID トークン（1 時間）が切れるたびに取り直し、この時間を過ぎるとログインし直しになる。
  access_token_validity  = 1
  id_token_validity      = 1
  refresh_token_validity = var.refresh_token_hours
  # ログアウトしたときに、リフレッシュトークンを無効にできるようにする。
  enable_token_revocation = true

  token_validity_units {
    access_token  = "hours"
    id_token      = "hours"
    refresh_token = "hours"
  }
}

# Managed Login の画面は、アプリクライアントごとにスタイルを割り当てないと表示されない。
# 見た目は標準のデザインを使う。
resource "aws_cognito_managed_login_branding" "app" {
  user_pool_id = var.user_pool_id
  client_id    = aws_cognito_user_pool_client.app.id

  use_cognito_provided_values = true
}

# ============================================================
# クライアントシークレット
# ============================================================
resource "aws_secretsmanager_secret" "client" {
  name_prefix = "${local.name_prefix}-cognito-client-"

  tags = {
    Name = "${local.name_prefix}-cognito-client"
  }
}

resource "aws_secretsmanager_secret_version" "client" {
  secret_id     = aws_secretsmanager_secret.client.id
  secret_string = aws_cognito_user_pool_client.app.client_secret
}

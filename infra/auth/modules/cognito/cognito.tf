# Cognito の設定。中心は下の aws_cognito_user_pool（ユーザープール）。
#
#   利用者 ──> ログイン画面（ドメイン）──> ユーザープール（ユーザーの保存と認証）
#                                            └─ グループ sysadmin（すべての権限を使える人）
#
# resource の一覧
#   aws_cognito_user_pool        : ユーザープール（本体）
#   aws_cognito_user_pool_domain : ログイン画面のドメイン
#   aws_cognito_user_group       : sysadmin グループ
#   aws_cognito_user_pool_client : 手元の開発用のアプリクライアント
#   aws_cognito_managed_login_branding : そのクライアントのログイン画面の見た目
#
# Cognito が受け持つのは認証（誰か）と sysadmin の指定。通常の権限（ロール）はアプリの DB で管理する。
#
# ユーザー情報を持つので、基盤やアプリを作り直しても残るように auth の層に置く。
# 公開するアプリのアプリクライアントは infra/individual で作る。手元の開発用は auth だけで
# 使えるように、ここで作る。

locals {
  name_prefix = "${var.base.project_id}-${var.base.environment}"
}

# ============================================================
# ユーザープール（本体）
# ============================================================
resource "aws_cognito_user_pool" "this" {
  name                = "${local.name_prefix}-users"
  deletion_protection = var.cognito.deletion_protection ? "ACTIVE" : "INACTIVE"

  # メールアドレスでサインインする。
  username_attributes      = ["email"]
  auto_verified_attributes = ["email"]

  username_configuration {
    case_sensitive = false
  }

  # URL が公開されるので、利用者が自分で登録することはできないようにする。
  admin_create_user_config {
    allow_admin_create_user_only = true
  }

  password_policy {
    minimum_length                   = var.cognito.password_policy.minimum_length
    require_lowercase                = var.cognito.password_policy.require_lowercase
    require_uppercase                = var.cognito.password_policy.require_uppercase
    require_numbers                  = var.cognito.password_policy.require_numbers
    require_symbols                  = var.cognito.password_policy.require_symbols
    temporary_password_validity_days = var.cognito.password_policy.temporary_password_validity_days
  }

  account_recovery_setting {
    recovery_mechanism {
      name     = "verified_email"
      priority = 1
    }
  }

  tags = {
    Name = "${local.name_prefix}-users"
  }
}

# ============================================================
# ログイン画面のドメイン
# ============================================================
# ドメインの接頭辞はリージョン内（全アカウント）で一意にする必要がある。
resource "random_string" "domain_suffix" {
  length  = 8
  upper   = false
  special = false
}

resource "aws_cognito_user_pool_domain" "this" {
  domain       = "${local.name_prefix}-${random_string.domain_suffix.result}"
  user_pool_id = aws_cognito_user_pool.this.id

  # 2 は Managed Login（新しいログイン画面）。1 にすると、以前の画面に戻る。
  managed_login_version = 2
}

# ============================================================
# グループ
# ============================================================
# 名前はアプリの models/user の GroupSysadmin と合わせる。
# 所属させるのはコンソールか CLI の手作業だけで、Terraform でもアプリでも追加しない。
resource "aws_cognito_user_group" "sysadmin" {
  name         = "sysadmin"
  description  = "Full access to the application. Add members by hand only."
  user_pool_id = aws_cognito_user_pool.this.id
}

# ============================================================
# 手元の開発用のアプリクライアント
# ============================================================
# Cognito は、http://localhost だけは HTTP のコールバックを許可する。
resource "aws_cognito_user_pool_client" "local" {
  count = var.cognito.local_app_url == null ? 0 : 1

  name         = "${local.name_prefix}-local"
  user_pool_id = aws_cognito_user_pool.this.id

  generate_secret                      = true
  allowed_oauth_flows_user_pool_client = true
  allowed_oauth_flows                  = ["code"]
  allowed_oauth_scopes                 = ["openid", "email"]
  supported_identity_providers         = ["COGNITO"]
  explicit_auth_flows                  = ["ALLOW_REFRESH_TOKEN_AUTH"]
  prevent_user_existence_errors        = "ENABLED"

  callback_urls = ["${var.cognito.local_app_url}/auth/callback"]
  logout_urls   = ["${var.cognito.local_app_url}/"]

  # ログインを保つ時間は、リフレッシュトークンの有効期間。
  # アプリは ID トークン（1 時間）が切れるたびに取り直し、この時間を過ぎるとログインし直しになる。
  access_token_validity  = 1
  id_token_validity      = 1
  refresh_token_validity = var.cognito.local_refresh_token_hours
  # ログアウトしたときに、リフレッシュトークンを無効にできるようにする。
  enable_token_revocation = true

  token_validity_units {
    access_token  = "hours"
    id_token      = "hours"
    refresh_token = "hours"
  }
}

# Managed Login の画面は、アプリクライアントごとにスタイルを割り当てないと表示されない。
resource "aws_cognito_managed_login_branding" "local" {
  count = var.cognito.local_app_url == null ? 0 : 1

  user_pool_id = aws_cognito_user_pool.this.id
  client_id    = aws_cognito_user_pool_client.local[0].id

  # 標準のデザインを使う。
  use_cognito_provided_values = true
}

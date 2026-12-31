# 値は terraform.tfvars で設定する。
variable "base" {
  type = object({
    project_id  = string
    environment = string
    aws_region  = string
  })
}

variable "cognito" {
  type = object({
    deletion_protection = bool
    # パスワードの条件。
    password_policy = object({
      minimum_length                   = number
      require_lowercase                = bool
      require_uppercase                = bool
      require_numbers                  = bool
      require_symbols                  = bool
      temporary_password_validity_days = number
    })
    # 手元の開発用のアプリクライアントを作る場合の、手元の URL。
    local_app_url = optional(string)
    # 手元用のクライアントで、ログインを保つ時間（リフレッシュトークンの有効期間）。
    local_refresh_token_hours = optional(number, 24)
  })
}

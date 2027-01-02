# 値は terraform.tfvars で設定する。
variable "base" {
  type = object({
    project_id  = string
    environment = string
    aws_region  = string
  })
}

variable "cloudfront" {
  type = object({
    zone_name   = string
    domain_name = string
    # CloudFront が ALB へのリクエストに付けるヘッダー。
    custom_headers = map(string)
  })
}

variable "waf" {
  type = object({
    block              = bool
    allowed_countries  = list(string)
    rate_limit         = number
    rate_watch_limit   = number
    log_retention_days = number
  })
}

variable "alb" {
  type = object({
    health_check_path  = string
    log_retention_days = number
  })
}

# アクセスログ（ALB、CloudFront）を S3 に加えて CloudWatch Logs にも出すかどうか。
# 指定しなければ出さない。
variable "cloudwatch_access_logs" {
  type = object({
    enabled        = optional(bool, false)
    retention_days = optional(number, 7)
  })
  default = {}
}

variable "ecs" {
  type = object({
    cpu                = number
    memory             = number
    desired_count      = number
    container_port     = number
    log_retention_days = number
  })
}

variable "github" {
  type = object({
    org     = string
    org_id  = string
    repo    = string
    repo_id = string
  })
}

# 削除保護。本番だけ true にする。
variable "deletion_protection" {
  type = bool
}

# 公開アプリのクライアントで、ログインを保つ時間（リフレッシュトークンの有効期間）。
variable "refresh_token_hours" {
  type = number
}

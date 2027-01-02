variable "base" {
  type = object({
    project_id  = string
    environment = string
  })
}

variable "waf" {
  type = object({
    # false にすると、拒否のルール（国の制限を除く）も記録だけになる。
    block = bool
    # アクセスを許可する国（ISO 3166-1 の 2 文字）。
    allowed_countries = list(string)
    # 同じ IP から 5 分間に受け付けるリクエスト数の上限。
    rate_limit = number
    # これを超えたら記録する回数（止めない）。
    rate_watch_limit = number
    # WAF のログを CloudWatch Logs に残す日数。
    log_retention_days = number
  })
}

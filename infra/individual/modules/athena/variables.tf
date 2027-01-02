variable "base" {
  type = object({
    project_id  = string
    environment = string
  })
}

# ALB と CloudFront のアクセスログが出るバケット。
variable "log_bucket_name" {
  type = string
}

# ログを残す日数。テーブルが対象にする日付の範囲に使う。
variable "log_retention_days" {
  type = number
}

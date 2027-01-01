# 値は terraform.tfvars で設定する。
variable "base" {
  type = object({
    project_id  = string
    environment = string
    aws_region  = string
  })
}

# 削除保護。本番だけ true にする。
variable "deletion_protection" {
  type = bool
}

# CI 用ロールを引き受けられる GitHub のリポジトリ。
variable "github" {
  type = object({
    org     = string
    org_id  = string
    repo    = string
    repo_id = string
  })
}

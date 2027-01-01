variable "base" {
  type = object({
    project_id  = string
    environment = string
    aws_region  = string
  })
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

variable "image" {
  type = string
}

variable "vpc_id" {
  type = string
}

variable "private_subnet_ids" {
  type = list(string)
}

variable "alb_security_group_id" {
  type = string
}

variable "target_group_arn" {
  type = string
}

variable "db_client_security_group_id" {
  type = string
}

variable "db_host" {
  type = string
}

variable "db_name" {
  type = string
}

# アプリ用の DB ユーザー（app_user）の username と password を持つ Secrets Manager のシークレット。
variable "db_secret_arn" {
  type = string
}

# ログイン（Cognito）の接続先。
variable "auth" {
  type = object({
    app_url           = string
    user_pool_id      = string
    user_pool_arn     = string
    domain_url        = string
    client_id         = string
    client_secret_arn = string
  })
}

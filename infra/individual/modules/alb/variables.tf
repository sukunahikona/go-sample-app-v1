variable "base" {
  type = object({
    project_id  = string
    environment = string
  })
}

variable "alb" {
  type = object({
    health_check_path  = string
    log_retention_days = number
  })
}

variable "vpc_id" {
  type = string
}

variable "private_subnet_ids" {
  type = list(string)
}

variable "container_port" {
  type = number
}

# CloudFront がオリジンへのリクエストに付けるヘッダ。これがないリクエストは拒否する。
variable "custom_headers" {
  type = map(string)
}

variable "task_security_group_id" {
  type = string
}

variable "cloudwatch_access_logs" {
  type = object({
    enabled        = bool
    retention_days = number
  })
}

# true にすると、ALB と、中身のあるログ用バケットを削除できなくする。
variable "deletion_protection" {
  type = bool
}

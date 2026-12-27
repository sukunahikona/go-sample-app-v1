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

# username と password を持つ Secrets Manager のシークレット。
variable "db_secret_arn" {
  type = string
}

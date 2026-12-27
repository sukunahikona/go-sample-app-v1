# 値は terraform.tfvars で設定する。
variable "base" {
  type = object({
    project_id  = string
    environment = string
    aws_region  = string
  })
}

variable "vpc" {
  type = object({
    cidr            = string
    public_subnets  = list(object({ cidr = string, az = string }))
    private_subnets = list(object({ cidr = string, az = string }))
  })
}

variable "db" {
  type = object({
    name                  = string
    master_username       = string
    engine_version        = string
    instance_class        = string
    allocated_storage     = number
    backup_retention_days = number
    deletion_protection   = bool
    password_version      = number
    take_final_snapshot   = optional(bool, false)
  })
}

variable "bastion" {
  type = object({
    instance_type = string
  })
}

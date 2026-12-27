variable "base" {
  type = object({
    project_id  = string
    environment = string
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

variable "vpc_id" {
  type = string
}

variable "private_subnet_ids" {
  type = list(string)
}

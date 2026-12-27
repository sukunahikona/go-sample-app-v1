variable "base" {
  type = object({
    project_id  = string
    environment = string
  })
}

variable "bastion" {
  type = object({
    instance_type = string
  })
}

variable "vpc_id" {
  type = string
}

variable "subnet_id" {
  type = string
}

# このセキュリティグループを付けると、DB に接続できる。
variable "db_client_security_group_id" {
  type = string
}

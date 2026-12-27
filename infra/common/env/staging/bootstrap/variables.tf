# 値は terraform.tfvars で設定する。
variable "base" {
  type = object({
    project_id  = string
    environment = string
    aws_region  = string
  })
}

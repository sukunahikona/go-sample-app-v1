terraform {
  required_providers {
    aws = {
      source                = "hashicorp/aws"
      configuration_aliases = [aws.us_east_1]
    }
  }
}

variable "base" {
  type = object({
    project_id  = string
    environment = string
  })
}

variable "cloudfront" {
  type = object({
    zone_name      = string
    domain_name    = string
    custom_headers = map(string)
  })
}

# ディストリビューションに付ける WAF（modules/waf で作る）。
variable "web_acl_arn" {
  type = string
}

variable "alb_arn" {
  type = string
}

variable "alb_dns_name" {
  type = string
}

variable "log_bucket_arn" {
  type = string
}

variable "cloudwatch_access_logs" {
  type = object({
    enabled        = bool
    retention_days = number
  })
}

# true にすると、中身のあるバケットを削除できなくする。
variable "deletion_protection" {
  type = bool
}

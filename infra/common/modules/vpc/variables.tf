variable "base" {
  type = object({
    project_id  = string
    environment = string
  })
}

variable "vpc" {
  type = object({
    # VPC のプライマリ CIDR ブロック。この範囲外のサブネットは自動で追加される。
    cidr            = string
    public_subnets  = list(object({ cidr = string, az = string }))
    private_subnets = list(object({ cidr = string, az = string }))
  })
}

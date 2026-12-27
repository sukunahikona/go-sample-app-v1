locals {
  name_prefix = "${var.base.project_id}-${var.base.environment}"

  # VPC の CIDR ブロックは最大 /16 のため、残りの /16 の範囲は追加で関連付ける。
  additional_cidrs = setsubtract(concat(var.vpc.public_subnets[*].cidr, var.vpc.private_subnets[*].cidr), [var.vpc.cidr])
}

resource "aws_vpc" "this" {
  cidr_block           = var.vpc.cidr
  enable_dns_support   = true
  enable_dns_hostnames = true

  tags = {
    Name = "${local.name_prefix}-vpc"
  }
}

resource "aws_vpc_ipv4_cidr_block_association" "additional" {
  for_each = local.additional_cidrs

  vpc_id     = aws_vpc.this.id
  cidr_block = each.value
}

resource "aws_internet_gateway" "this" {
  vpc_id = aws_vpc.this.id

  tags = {
    Name = "${local.name_prefix}-igw"
  }
}

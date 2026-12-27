resource "aws_subnet" "public" {
  count             = length(var.vpc.public_subnets)
  vpc_id            = aws_vpc.this.id
  cidr_block        = var.vpc.public_subnets[count.index].cidr
  availability_zone = var.vpc.public_subnets[count.index].az

  tags = {
    Name = "${local.name_prefix}-public-${var.vpc.public_subnets[count.index].az}"
  }

  depends_on = [aws_vpc_ipv4_cidr_block_association.additional]
}

resource "aws_subnet" "private" {
  count             = length(var.vpc.private_subnets)
  vpc_id            = aws_vpc.this.id
  cidr_block        = var.vpc.private_subnets[count.index].cidr
  availability_zone = var.vpc.private_subnets[count.index].az

  tags = {
    Name = "${local.name_prefix}-private-${var.vpc.private_subnets[count.index].az}"
  }

  depends_on = [aws_vpc_ipv4_cidr_block_association.additional]
}

# DB に接続するリソースには、このセキュリティグループを付ける。
resource "aws_security_group" "client" {
  name        = "${local.name_prefix}-db-client-sg"
  description = "Attach to resources that connect to the database"
  vpc_id      = var.vpc_id

  tags = {
    Name = "${local.name_prefix}-db-client-sg"
  }
}

resource "aws_security_group" "db" {
  name        = "${local.name_prefix}-db-sg"
  description = "Postgres from the db client security group only"
  vpc_id      = var.vpc_id

  tags = {
    Name = "${local.name_prefix}-db-sg"
  }
}

resource "aws_vpc_security_group_ingress_rule" "db_from_client" {
  security_group_id            = aws_security_group.db.id
  referenced_security_group_id = aws_security_group.client.id
  from_port                    = 5432
  to_port                      = 5432
  ip_protocol                  = "tcp"

  tags = {
    Name = "${local.name_prefix}-db-from-client"
  }
}

resource "aws_vpc_security_group_egress_rule" "client_to_db" {
  security_group_id            = aws_security_group.client.id
  referenced_security_group_id = aws_security_group.db.id
  from_port                    = 5432
  to_port                      = 5432
  ip_protocol                  = "tcp"

  tags = {
    Name = "${local.name_prefix}-client-to-db"
  }
}

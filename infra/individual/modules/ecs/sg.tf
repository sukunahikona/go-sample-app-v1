# タスクのセキュリティグループ。
#   受信 : ALB からコンテナのポートだけ
#   送信 : HTTPS（443）。DB への通信は common の DB 接続用の SG で許可する

resource "aws_security_group" "task" {
  name        = "${local.name_prefix}-ecs-task-sg"
  description = "App tasks, reachable from the ALB only"
  vpc_id      = var.vpc_id

  tags = {
    Name = "${local.name_prefix}-ecs-task-sg"
  }
}

resource "aws_vpc_security_group_ingress_rule" "from_alb" {
  security_group_id            = aws_security_group.task.id
  referenced_security_group_id = var.alb_security_group_id
  from_port                    = var.ecs.container_port
  to_port                      = var.ecs.container_port
  ip_protocol                  = "tcp"
}

# イメージの取得、ログ、シークレットは HTTPS。DB への通信は DB 接続用の SG が許可する。
resource "aws_vpc_security_group_egress_rule" "https" {
  security_group_id = aws_security_group.task.id
  cidr_ipv4         = "0.0.0.0/0"
  from_port         = 443
  to_port           = 443
  ip_protocol       = "tcp"
}

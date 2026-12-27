# ALB のセキュリティグループ。
#   受信 : CloudFront からの HTTP（80）だけ
#   送信 : ECS タスクのコンテナのポートだけ

# CloudFront（VPC オリジン）からの通信だけを受け付ける。
data "aws_ec2_managed_prefix_list" "cloudfront" {
  name = "com.amazonaws.global.cloudfront.origin-facing"
}

resource "aws_security_group" "alb" {
  name        = "${local.name_prefix}-alb-sg"
  description = "HTTP from CloudFront only"
  vpc_id      = var.vpc_id

  tags = {
    Name = "${local.name_prefix}-alb-sg"
  }
}

resource "aws_vpc_security_group_ingress_rule" "from_cloudfront" {
  security_group_id = aws_security_group.alb.id
  prefix_list_id    = data.aws_ec2_managed_prefix_list.cloudfront.id
  from_port         = 80
  to_port           = 80
  ip_protocol       = "tcp"

  tags = {
    Name = "${local.name_prefix}-alb-from-cloudfront"
  }
}

resource "aws_vpc_security_group_egress_rule" "to_task" {
  security_group_id            = aws_security_group.alb.id
  referenced_security_group_id = var.task_security_group_id
  from_port                    = var.container_port
  to_port                      = var.container_port
  ip_protocol                  = "tcp"

  tags = {
    Name = "${local.name_prefix}-alb-to-task"
  }
}

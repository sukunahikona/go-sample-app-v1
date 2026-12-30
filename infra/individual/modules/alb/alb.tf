# 内部 ALB の設定。中心は下の aws_lb（ロードバランサー）。
#
#   CloudFront ──HTTP:80──> ALB（リスナー）──> ターゲットグループ ──> ECS タスク
#                            └─ アクセスログ ──> S3（有効にすれば CloudWatch Logs にも）
#
# resource の一覧（ファイル別）
#   alb.tf  : ALB 本体、ターゲットグループ、リスナー
#   sg.tf   : ALB のセキュリティグループ
#   s3.tf   : アクセスログのバケット
#   logs.tf : アクセスログの CloudWatch Logs への配信

locals {
  name_prefix = "${var.base.project_id}-${var.base.environment}"
}

# ============================================================
# ロードバランサー（本体）
# ============================================================
# private subnet に置き、インターネットからは直接アクセスできない。
resource "aws_lb" "this" {
  name                       = "${local.name_prefix}-alb"
  internal                   = true
  load_balancer_type         = "application"
  subnets                    = var.private_subnet_ids
  security_groups            = [aws_security_group.alb.id]
  drop_invalid_header_fields = true
  enable_deletion_protection = var.deletion_protection

  # アクセスログの S3 への出力。
  access_logs {
    bucket  = aws_s3_bucket.logs.id
    prefix  = "alb"
    enabled = true
  }

  tags = {
    Name = "${local.name_prefix}-alb"
  }

  # 書き込みを許可する前にログを有効にすると失敗する。
  depends_on = [aws_s3_bucket_policy.logs]
}

# ============================================================
# ターゲットグループ（転送先。ECS タスクがここに登録される）
# ============================================================
resource "aws_lb_target_group" "app" {
  name                 = "${local.name_prefix}-tg"
  port                 = var.container_port
  protocol             = "HTTP"
  target_type          = "ip"
  vpc_id               = var.vpc_id
  deregistration_delay = 30

  # ヘルスチェック。トップページ（/）は DB を使わないので、アプリの生存確認になる。
  health_check {
    path                = var.alb.health_check_path
    matcher             = "200"
    interval            = 30
    timeout             = 5
    healthy_threshold   = 2
    unhealthy_threshold = 3
  }

  tags = {
    Name = "${local.name_prefix}-tg"
  }
}

# ============================================================
# リスナー（受け付けるポートと、転送のルール）
# ============================================================
# CloudFront と ALB の間は VPC 内の通信なので HTTP にする。
resource "aws_lb_listener" "http" {
  load_balancer_arn = aws_lb.this.arn
  port              = 80
  protocol          = "HTTP"

  default_action {
    type             = "forward"
    target_group_arn = aws_lb_target_group.app.arn
  }
}

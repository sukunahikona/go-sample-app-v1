# ECS（Fargate）の設定。中心は下の aws_ecs_service（サービス）。
#
#   クラスタ
#     └─ サービス（タスク数を保ち、ALB のターゲットグループに登録する）
#          └─ タスク（タスク定義をもとに起動するコンテナ）
#               ├─ イメージ     : ECR
#               ├─ 環境変数     : tasks/app.json.tpl
#               ├─ シークレット : Secrets Manager（DB の認証情報、XSRF と Cookie の鍵、Cognito）
#               └─ ログ         : CloudWatch Logs
#
# resource の一覧（ファイル別）
#   ecs.tf             : XSRF と Cookie の鍵、ロググループ、クラスタ、タスク定義、サービス
#   iam.tf             : タスク実行ロールと権限
#   sg.tf              : タスクのセキュリティグループ
#   scheduler.tf       : 期限切れのセッションを削除するバッチの定期実行
#   tasks/app.json.tpl : コンテナの定義

locals {
  name_prefix    = "${var.base.project_id}-${var.base.environment}"
  container_name = "app"
}

# ============================================================
# XSRF の署名鍵（Secrets Manager）
# ============================================================
# ephemeral と write-only 引数を使うので、state には残らない。
ephemeral "random_password" "xsrf" {
  length  = 48
  special = false
}

resource "aws_secretsmanager_secret" "xsrf" {
  name_prefix = "${local.name_prefix}-xsrf-"

  tags = {
    Name = "${local.name_prefix}-xsrf"
  }
}

resource "aws_secretsmanager_secret_version" "xsrf" {
  secret_id                = aws_secretsmanager_secret.xsrf.id
  secret_string_wo         = ephemeral.random_password.xsrf.result
  secret_string_wo_version = 1
}

# ============================================================
# ログイン状態の Cookie の署名と暗号化に使う鍵（Secrets Manager）
# ============================================================
ephemeral "random_password" "session" {
  length  = 48
  special = false
}

resource "aws_secretsmanager_secret" "session" {
  name_prefix = "${local.name_prefix}-session-"

  tags = {
    Name = "${local.name_prefix}-session"
  }
}

resource "aws_secretsmanager_secret_version" "session" {
  secret_id                = aws_secretsmanager_secret.session.id
  secret_string_wo         = ephemeral.random_password.session.result
  secret_string_wo_version = 1
}

# ============================================================
# ロググループ（アプリの標準出力の保存先）
# ============================================================
resource "aws_cloudwatch_log_group" "app" {
  name              = "/ecs/${local.name_prefix}-app"
  retention_in_days = var.ecs.log_retention_days
}

# ============================================================
# クラスタ（サービスを入れる器）
# ============================================================
resource "aws_ecs_cluster" "this" {
  name = "${local.name_prefix}-cluster"

  tags = {
    Name = "${local.name_prefix}-cluster"
  }
}

# ============================================================
# タスク定義（コンテナをどう起動するか）
# ============================================================
resource "aws_ecs_task_definition" "app" {
  family                   = "${local.name_prefix}-app"
  requires_compatibilities = ["FARGATE"]
  network_mode             = "awsvpc"
  cpu                      = var.ecs.cpu
  memory                   = var.ecs.memory
  execution_role_arn       = aws_iam_role.execution.arn
  task_role_arn            = aws_iam_role.task.arn

  # CI（GitHub Actions）でビルドするイメージに合わせる。
  runtime_platform {
    operating_system_family = "LINUX"
    cpu_architecture        = "X86_64"
  }

  # コンテナの定義。テンプレートに Terraform の値を渡す。
  container_definitions = templatefile("${path.module}/tasks/app.json.tpl", {
    container_name  = local.container_name
    image           = var.image
    container_port  = var.ecs.container_port
    db_host         = var.db_host
    db_name         = var.db_name
    db_secret_arn   = var.db_secret_arn
    xsrf_secret_arn = aws_secretsmanager_secret.xsrf.arn

    session_secret_arn = aws_secretsmanager_secret.session.arn
    auth               = var.auth
    log_group_name     = aws_cloudwatch_log_group.app.name
    region             = var.base.aws_region
  })

  depends_on = [
    aws_secretsmanager_secret_version.xsrf,
    aws_secretsmanager_secret_version.session,
  ]
}

# ============================================================
# サービス（本体）
# ============================================================
# 最初の apply の時点ではイメージがないため、タスクは CI の初回デプロイで起動する。
resource "aws_ecs_service" "app" {
  name                              = "${local.name_prefix}-app"
  cluster                           = aws_ecs_cluster.this.id
  task_definition                   = aws_ecs_task_definition.app.arn
  desired_count                     = var.ecs.desired_count
  launch_type                       = "FARGATE"
  health_check_grace_period_seconds = 30

  # デプロイに失敗したら、前の状態に戻す。
  deployment_circuit_breaker {
    enable   = true
    rollback = true
  }

  # private subnet で起動する。SG はタスク用と DB 接続用の 2 つ。
  network_configuration {
    subnets          = var.private_subnet_ids
    security_groups  = [aws_security_group.task.id, var.db_client_security_group_id]
    assign_public_ip = false
  }

  # ALB のターゲットグループに登録する。
  load_balancer {
    target_group_arn = var.target_group_arn
    container_name   = local.container_name
    container_port   = var.ecs.container_port
  }

  depends_on = [
    aws_iam_role_policy_attachment.execution,
    aws_iam_role_policy.secrets,
  ]
}

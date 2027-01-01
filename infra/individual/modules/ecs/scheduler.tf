# 定期実行のバッチ。サービスと同じタスク定義を使い、引数だけを変えて 1 回ずつ起動する。
#
#   EventBridge Scheduler ──ecs:RunTask──> タスク（./server cleanup-sessions）──> RDS
#
# resource の一覧
#   aws_scheduler_schedule  : 期限切れのセッションを削除するスケジュール（1 時間ごと）
#   aws_iam_role            : スケジューラーがタスクを起動するためのロール
#   aws_iam_role_policy     : そのロールに許可する操作

data "aws_caller_identity" "current" {}

# ============================================================
# スケジュール
# ============================================================
# 起動できなかった場合は再試行する。起動したあとのバッチの失敗は、ロググループで確認する。
resource "aws_scheduler_schedule" "cleanup_sessions" {
  name        = "${local.name_prefix}-cleanup-sessions"
  description = "Delete expired login sessions"

  schedule_expression = "rate(1 hour)"

  flexible_time_window {
    mode = "OFF"
  }

  target {
    arn      = aws_ecs_cluster.this.arn
    role_arn = aws_iam_role.scheduler.arn

    ecs_parameters {
      # apply でタスク定義を作り直すと、ここも新しいものに変わる。イメージは latest なので、デプロイのたびの変更はない。
      task_definition_arn = aws_ecs_task_definition.app.arn
      launch_type         = "FARGATE"
      task_count          = 1

      # サービスと同じネットワークと SG を使う。
      network_configuration {
        subnets          = var.private_subnet_ids
        security_groups  = [aws_security_group.task.id, var.db_client_security_group_id]
        assign_public_ip = false
      }
    }

    # イメージの ENTRYPOINT（./server）に渡す引数を指定する。
    input = jsonencode({
      containerOverrides = [{
        name    = local.container_name
        command = ["cleanup-sessions"]
      }]
    })

    # 次の回があるので、長くは再試行しない。
    retry_policy {
      maximum_retry_attempts       = 3
      maximum_event_age_in_seconds = 3600
    }
  }

  depends_on = [aws_iam_role_policy.scheduler]
}

# ============================================================
# スケジューラーのロール
# ============================================================
resource "aws_iam_role" "scheduler" {
  name = "${local.name_prefix}-scheduler"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Principal = { Service = "scheduler.amazonaws.com" }
      Action    = "sts:AssumeRole"
      # このアカウントのスケジューラーだけが引き受けられる。
      Condition = { StringEquals = { "aws:SourceAccount" = data.aws_caller_identity.current.account_id } }
    }]
  })
}

# このタスク定義を、このクラスタで起動することだけを許可する。
resource "aws_iam_role_policy" "scheduler" {
  name = "run-batch-task"
  role = aws_iam_role.scheduler.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect    = "Allow"
        Action    = "ecs:RunTask"
        Resource  = aws_ecs_task_definition.app.arn
        Condition = { ArnEquals = { "ecs:cluster" = aws_ecs_cluster.this.arn } }
      },
      {
        # タスクに 2 つのロールを渡すために必要。
        Effect    = "Allow"
        Action    = "iam:PassRole"
        Resource  = [aws_iam_role.execution.arn, aws_iam_role.task.arn]
        Condition = { StringEquals = { "iam:PassedToService" = "ecs-tasks.amazonaws.com" } }
      },
    ]
  })
}

locals {
  name_prefix    = "${var.base.project_id}-${var.base.environment}"
  container_name = "app"
}

# XSRF の署名鍵。ephemeral と write-only 引数を使うので、state には残らない。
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

resource "aws_cloudwatch_log_group" "app" {
  name              = "/ecs/${local.name_prefix}-app"
  retention_in_days = var.ecs.log_retention_days
}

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

resource "aws_ecs_cluster" "this" {
  name = "${local.name_prefix}-cluster"

  tags = {
    Name = "${local.name_prefix}-cluster"
  }
}

resource "aws_ecs_task_definition" "app" {
  family                   = "${local.name_prefix}-app"
  requires_compatibilities = ["FARGATE"]
  network_mode             = "awsvpc"
  cpu                      = var.ecs.cpu
  memory                   = var.ecs.memory
  execution_role_arn       = aws_iam_role.execution.arn

  # CI（GitHub Actions）でビルドするイメージに合わせる。
  runtime_platform {
    operating_system_family = "LINUX"
    cpu_architecture        = "X86_64"
  }

  container_definitions = jsonencode([{
    name      = local.container_name
    image     = var.image
    essential = true

    portMappings = [{ containerPort = var.ecs.container_port, protocol = "tcp" }]

    environment = [
      { name = "PORT", value = tostring(var.ecs.container_port) },
      { name = "RUN_MODE", value = "prod" },
      { name = "DB_HOST", value = var.db_host },
      { name = "DB_PORT", value = "5432" },
      { name = "DB_NAME", value = var.db_name },
      { name = "DB_SSLMODE", value = "verify-full" },
    ]

    secrets = [
      { name = "DB_USER", valueFrom = "${var.db_secret_arn}:username::" },
      { name = "DB_PASSWORD", valueFrom = "${var.db_secret_arn}:password::" },
      { name = "XSRF_KEY", valueFrom = aws_secretsmanager_secret.xsrf.arn },
    ]

    logConfiguration = {
      logDriver = "awslogs"
      options = {
        "awslogs-group"         = aws_cloudwatch_log_group.app.name
        "awslogs-region"        = var.base.aws_region
        "awslogs-stream-prefix" = "app"
      }
    }
  }])

  depends_on = [aws_secretsmanager_secret_version.xsrf]
}

# 最初の apply の時点ではイメージがないため、タスクは CI の初回デプロイで起動する。
resource "aws_ecs_service" "app" {
  name                              = "${local.name_prefix}-app"
  cluster                           = aws_ecs_cluster.this.id
  task_definition                   = aws_ecs_task_definition.app.arn
  desired_count                     = var.ecs.desired_count
  launch_type                       = "FARGATE"
  health_check_grace_period_seconds = 30

  deployment_circuit_breaker {
    enable   = true
    rollback = true
  }

  network_configuration {
    subnets          = var.private_subnet_ids
    security_groups  = [aws_security_group.task.id, var.db_client_security_group_id]
    assign_public_ip = false
  }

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

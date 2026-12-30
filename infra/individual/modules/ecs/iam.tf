# ECS が使う IAM。
#   aws_iam_role                    : タスク実行ロール
#   aws_iam_role_policy_attachment  : AWS 管理ポリシー（イメージの取得、ログ出力）
#   aws_iam_role_policy             : アプリのシークレットの読み取り
#   タスクロール（aws_iam_role.task）: アプリが Cognito のユーザーを管理する権限

# タスク実行ロール。イメージの取得、ログ出力、シークレットの読み取りに使う。
resource "aws_iam_role" "execution" {
  name = "${local.name_prefix}-ecs-execution"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Principal = { Service = "ecs-tasks.amazonaws.com" }
      Action    = "sts:AssumeRole"
    }]
  })
}

resource "aws_iam_role_policy_attachment" "execution" {
  role       = aws_iam_role.execution.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AmazonECSTaskExecutionRolePolicy"
}

resource "aws_iam_role_policy" "secrets" {
  name = "read-app-secrets"
  role = aws_iam_role.execution.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect = "Allow"
      Action = "secretsmanager:GetSecretValue"
      Resource = [
        var.db_secret_arn,
        aws_secretsmanager_secret.xsrf.arn,
        aws_secretsmanager_secret.session.arn,
        var.auth.client_secret_arn,
      ]
    }]
  })
}

# タスクロール。アプリ自身が AWS の API を呼び出すときに使う。
resource "aws_iam_role" "task" {
  name               = "${local.name_prefix}-ecs-task"
  assume_role_policy = aws_iam_role.execution.assume_role_policy
}

# ユーザー管理の画面で使う操作だけを、このユーザープールに許可する。
# グループへ追加する操作は許可しないので、アプリから sysadmin は増やせない。
resource "aws_iam_role_policy" "users" {
  name = "manage-users"
  role = aws_iam_role.task.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect = "Allow"
      Action = [
        "cognito-idp:ListUsers",
        "cognito-idp:ListUsersInGroup",
        "cognito-idp:AdminCreateUser",
      ]
      Resource = [var.auth.user_pool_arn]
    }]
  })
}

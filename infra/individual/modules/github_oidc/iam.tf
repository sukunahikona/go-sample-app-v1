variable "base" {
  type = object({
    project_id  = string
    environment = string
  })
}

variable "github" {
  type = object({
    org     = string
    org_id  = string
    repo    = string
    repo_id = string
  })
}

variable "ecr_repository_arn" {
  type = string
}

variable "ecs_service_arn" {
  type = string
}

locals {
  name_prefix = "${var.base.project_id}-${var.base.environment}"
}

# GitHub Actions の OIDC プロバイダ。AWS アカウントに 1 つだけ作れるので、
# 他のリポジトリで使うときは、ここで作ったものを data で参照する。
resource "aws_iam_openid_connect_provider" "github" {
  url            = "https://token.actions.githubusercontent.com"
  client_id_list = ["sts.amazonaws.com"]
}

# このリポジトリのすべてのブランチから引き受けられる。
# PR（fork を含む）のジョブは sub の形が違うので、引き受けられない。
resource "aws_iam_role" "github_actions" {
  name = "${local.name_prefix}-github-actions"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Principal = { Federated = aws_iam_openid_connect_provider.github.arn }
      Action    = "sts:AssumeRoleWithWebIdentity"
      Condition = {
        StringEquals = {
          "token.actions.githubusercontent.com:aud" = "sts.amazonaws.com"
        }
        StringLike = {
          "token.actions.githubusercontent.com:sub" = "repo:${var.github.org}@${var.github.org_id}/${var.github.repo}@${var.github.repo_id}:ref:refs/heads/*"
        }
      }
    }]
  })
}

# ECR へのプッシュと、ECS サービスの再起動だけを許可する。
resource "aws_iam_role_policy" "deploy" {
  name = "push-and-restart"
  role = aws_iam_role.github_actions.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect   = "Allow"
        Action   = "ecr:GetAuthorizationToken"
        Resource = "*"
      },
      {
        Effect = "Allow"
        Action = [
          "ecr:BatchCheckLayerAvailability",
          "ecr:BatchGetImage",
          "ecr:CompleteLayerUpload",
          "ecr:GetDownloadUrlForLayer",
          "ecr:InitiateLayerUpload",
          "ecr:PutImage",
          "ecr:UploadLayerPart",
        ]
        Resource = var.ecr_repository_arn
      },
      {
        Effect   = "Allow"
        Action   = ["ecs:UpdateService", "ecs:DescribeServices"]
        Resource = var.ecs_service_arn
      }
    ]
  })
}

output "role_arn" {
  value = aws_iam_role.github_actions.arn
}

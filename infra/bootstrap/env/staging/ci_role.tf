# CI と Deploy が ECR Public にログインして、ベースイメージを取得するためのロール。
#
#   GitHub Actions ──OIDC トークン──> STS ──一時的な認証情報──> ECR Public にログイン
#
# 権限はログインだけ。ECR への push や ECS の操作は、infra/individual のデプロイ用ロールが持つ。
# 公開する環境を消しても CI が動くように、bootstrap に置く。

locals {
  # OIDC トークンの sub の先頭。オーナーとリポジトリの ID が含まれる。
  github_sub = "repo:${var.github.org}@${var.github.org_id}/${var.github.repo}@${var.github.repo_id}"
}

resource "aws_iam_role" "github_actions_ci" {
  name = "${var.base.project_id}-${var.base.environment}-github-actions-ci"

  # 信頼ポリシー：誰がこのロールを引き受けられるか。
  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect    = "Allow"
      Principal = { Federated = aws_iam_openid_connect_provider.github.arn }
      Action    = "sts:AssumeRoleWithWebIdentity"
      Condition = {
        # aud はトークンの宛先。どのリポジトリでも同じ値になるので、絞り込みは sub で行う。
        StringEquals = {
          "token.actions.githubusercontent.com:aud" = "sts.amazonaws.com"
        }
        # どれか 1 つに一致すればよい。
        StringLike = {
          "token.actions.githubusercontent.com:sub" = [
            "${local.github_sub}:ref:refs/*",   # push と手動実行
            "${local.github_sub}:pull_request", # PR
          ]
        }
      }
    }]
  })
}

# 権限ポリシー：引き受けた後に何ができるか。
resource "aws_iam_role_policy" "github_actions_ci" {
  name = "ecr-public-login"
  role = aws_iam_role.github_actions_ci.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Effect = "Allow"
      Action = [
        "ecr-public:GetAuthorizationToken",
        "sts:GetServiceBearerToken",
      ]
      Resource = "*" # この 2 つはリソースを指定できない
    }]
  })
}

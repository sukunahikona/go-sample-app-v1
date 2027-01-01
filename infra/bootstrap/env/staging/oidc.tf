# GitHub Actions の OIDC プロバイダ。AWS アカウントに 1 つだけ作れるので、destroy しない bootstrap に置き、
# 各アプリ（infra/individual）は data で参照する。
resource "aws_iam_openid_connect_provider" "github" {
  url            = "https://token.actions.githubusercontent.com"
  client_id_list = ["sts.amazonaws.com"]
}

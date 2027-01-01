output "tfstate_bucket_name" {
  value = aws_s3_bucket.tfstate.bucket
}

# GitHub の Repository variables の AWS_CI_ROLE_ARN に登録する。
output "github_actions_ci_role_arn" {
  value = aws_iam_role.github_actions_ci.arn
}

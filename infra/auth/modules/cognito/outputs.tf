output "user_pool_id" {
  value = aws_cognito_user_pool.this.id
}

output "user_pool_arn" {
  value = aws_cognito_user_pool.this.arn
}

# ログイン画面の URL。
output "domain_url" {
  value = "https://${aws_cognito_user_pool_domain.this.domain}.auth.${var.base.aws_region}.amazoncognito.com"
}

output "local_client_id" {
  value = one(aws_cognito_user_pool_client.local[*].id)
}

output "local_client_secret" {
  value     = one(aws_cognito_user_pool_client.local[*].client_secret)
  sensitive = true
}

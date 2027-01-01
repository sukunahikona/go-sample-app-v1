output "client_id" {
  value = aws_cognito_user_pool_client.app.id
}

# シークレットの値が入ってから使えるように、version の作成を待つ。
output "client_secret_arn" {
  value      = aws_secretsmanager_secret.client.arn
  depends_on = [aws_secretsmanager_secret_version.client]
}

output "primary_address" {
  value = aws_db_instance.primary.address
}

output "master_secret_arn" {
  value = aws_secretsmanager_secret.master.arn
}

output "app_secret_arn" {
  value = aws_secretsmanager_secret.app.arn
  # 値が入る前に ECS が読みに行かないようにする。
  depends_on = [aws_secretsmanager_secret_version.app]
}

output "client_security_group_id" {
  value = aws_security_group.client.id
}

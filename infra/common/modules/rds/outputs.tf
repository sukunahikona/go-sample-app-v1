output "primary_address" {
  value = aws_db_instance.primary.address
}

output "master_secret_arn" {
  value = aws_secretsmanager_secret.master.arn
}

output "client_security_group_id" {
  value = aws_security_group.client.id
}

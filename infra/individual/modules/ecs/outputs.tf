output "task_security_group_id" {
  value = aws_security_group.task.id
}

output "cluster_name" {
  value = aws_ecs_cluster.this.name
}

output "service_name" {
  value = aws_ecs_service.app.name
}

# aws_ecs_service の id はサービスの ARN。
output "service_arn" {
  value = aws_ecs_service.app.id
}

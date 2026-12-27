output "app_url" {
  value = module.cloudfront.url
}

output "static_bucket_name" {
  value = module.cloudfront.static_bucket_name
}

output "log_bucket_name" {
  value = module.alb.log_bucket_name
}

output "ecr_repository_url" {
  value = module.ecr.repository_url
}

output "ecs_cluster_name" {
  value = module.ecs.cluster_name
}

output "ecs_service_name" {
  value = module.ecs.service_name
}

# GitHub の Repository variables に AWS_ROLE_ARN として登録する。
output "github_actions_role_arn" {
  value = module.github_oidc.role_arn
}

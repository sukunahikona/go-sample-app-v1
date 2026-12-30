output "cognito_user_pool_id" {
  value = module.cognito.user_pool_id
}

output "cognito_user_pool_arn" {
  value = module.cognito.user_pool_arn
}

output "cognito_domain_url" {
  value = module.cognito.domain_url
}

# 手元の Docker から Cognito でログインするための値。
output "cognito_local_client_id" {
  value = module.cognito.local_client_id
}

output "cognito_local_client_secret" {
  value     = module.cognito.local_client_secret
  sensitive = true
}

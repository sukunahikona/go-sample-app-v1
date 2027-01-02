# アプリ単位のリソース。VPC と RDS は common、Cognito は auth で作成し、それぞれの state から値を読む。
# そのため、先に bootstrap、common、auth を apply しておく。
data "terraform_remote_state" "common" {
  backend = "s3"

  config = {
    bucket = "go-sample-tfstate-staging"
    key    = "common/staging/terraform.tfstate"
    region = "ap-northeast-1"
  }
}

data "terraform_remote_state" "auth" {
  backend = "s3"

  config = {
    bucket = "go-sample-tfstate-staging"
    key    = "auth/staging/terraform.tfstate"
    region = "ap-northeast-1"
  }
}

locals {
  common = data.terraform_remote_state.common.outputs
  auth   = data.terraform_remote_state.auth.outputs
}

module "ecr" {
  source = "../../modules/ecr"

  base                = var.base
  deletion_protection = var.deletion_protection
}

module "alb" {
  source = "../../modules/alb"

  base                   = var.base
  alb                    = var.alb
  vpc_id                 = local.common.vpc_id
  private_subnet_ids     = local.common.private_subnet_ids
  container_port         = var.ecs.container_port
  task_security_group_id = module.ecs.task_security_group_id
  cloudwatch_access_logs = var.cloudwatch_access_logs
  deletion_protection    = var.deletion_protection
  # CloudFront が付けるのと同じ値を渡す。
  custom_headers = var.cloudfront.custom_headers
}

module "waf" {
  source = "../../modules/waf"

  providers = {
    aws.us_east_1 = aws.us_east_1
  }

  base = var.base
  waf  = var.waf
}

module "cloudfront" {
  source = "../../modules/cloudfront"

  providers = {
    aws           = aws
    aws.us_east_1 = aws.us_east_1
  }

  base           = var.base
  cloudfront     = var.cloudfront
  web_acl_arn    = module.waf.web_acl_arn
  alb_arn        = module.alb.alb_arn
  alb_dns_name   = module.alb.alb_dns_name
  log_bucket_arn = module.alb.log_bucket_arn

  cloudwatch_access_logs = var.cloudwatch_access_logs
  deletion_protection    = var.deletion_protection
}

module "cognito_client" {
  source = "../../modules/cognito_client"

  base         = var.base
  user_pool_id = local.auth.cognito_user_pool_id
  app_url      = "https://${var.cloudfront.domain_name}"

  refresh_token_hours = var.refresh_token_hours
}

module "ecs" {
  source = "../../modules/ecs"

  base                        = var.base
  ecs                         = var.ecs
  image                       = "${module.ecr.repository_url}:latest"
  vpc_id                      = local.common.vpc_id
  private_subnet_ids          = local.common.private_subnet_ids
  alb_security_group_id       = module.alb.security_group_id
  target_group_arn            = module.alb.target_group_arn
  db_client_security_group_id = local.common.db_client_security_group_id
  db_host                     = local.common.db_primary_address
  db_name                     = local.common.db_name
  db_secret_arn               = local.common.db_app_secret_arn

  auth = {
    app_url           = "https://${var.cloudfront.domain_name}"
    user_pool_id      = local.auth.cognito_user_pool_id
    user_pool_arn     = local.auth.cognito_user_pool_arn
    domain_url        = local.auth.cognito_domain_url
    client_id         = module.cognito_client.client_id
    client_secret_arn = module.cognito_client.client_secret_arn
  }
}

module "github_oidc" {
  source = "../../modules/github_oidc"

  base               = var.base
  github             = var.github
  ecr_repository_arn = module.ecr.repository_arn
  ecs_service_arn    = module.ecs.service_arn
}

# アクセスログ（ALB、CloudFront）を調べる Athena のテーブル。
module "athena" {
  source = "../../modules/athena"

  base               = var.base
  log_bucket_name    = module.alb.log_bucket_name
  log_retention_days = var.alb.log_retention_days
}

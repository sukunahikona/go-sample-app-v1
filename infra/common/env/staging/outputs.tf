output "vpc_id" {
  value = module.vpc.vpc_id
}

output "private_subnet_ids" {
  value = module.vpc.private_subnet_ids
}

output "db_primary_address" {
  value = module.rds.primary_address
}

output "db_name" {
  value = var.db.name
}

output "db_master_secret_arn" {
  value = module.rds.master_secret_arn
}

# アプリが DB に接続するときに使う。
output "db_app_secret_arn" {
  value = module.rds.app_secret_arn
}

output "db_client_security_group_id" {
  value = module.rds.client_security_group_id
}

output "bastion_instance_id" {
  value = module.ec2.bastion_instance_id
}

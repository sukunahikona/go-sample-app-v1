module "vpc" {
  source = "../../modules/vpc"

  base = var.base
  vpc  = var.vpc
}

module "rds" {
  source = "../../modules/rds"

  base               = var.base
  db                 = var.db
  vpc_id             = module.vpc.vpc_id
  private_subnet_ids = module.vpc.private_subnet_ids
}

module "ec2" {
  source = "../../modules/ec2"

  base                        = var.base
  bastion                     = var.bastion
  vpc_id                      = module.vpc.vpc_id
  subnet_id                   = module.vpc.public_subnet_ids[0]
  db_client_security_group_id = module.rds.client_security_group_id
}

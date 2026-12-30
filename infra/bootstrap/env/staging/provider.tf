terraform {
  required_version = "~> 1.17"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.12"
    }
  }

  # このスタックは state 用のバケット自体を作るため、自身の state はローカルに置く。
  # 作るのは state 用のバケットと GitHub の OIDC プロバイダ。どの層よりも先に apply し、destroy しない。
}

provider "aws" {
  region = var.base.aws_region

  default_tags {
    tags = {
      Project     = var.base.project_id
      Environment = var.base.environment
    }
  }
}

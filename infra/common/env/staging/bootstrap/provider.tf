terraform {
  required_version = "~> 1.14"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.90"
    }
  }

  # このスタックは state 用のバケット自体を作るため、自身の state はローカルに置く。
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

terraform {
  required_version = "~> 1.17"

  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 6.12"
    }
    random = {
      source  = "hashicorp/random"
      version = "~> 3.7"
    }
  }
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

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

# CloudFront の証明書とログ配信の設定は、バージニア北部で作る必要がある。
provider "aws" {
  alias  = "us_east_1"
  region = "us-east-1"

  default_tags {
    tags = {
      Project     = var.base.project_id
      Environment = var.base.environment
    }
  }
}

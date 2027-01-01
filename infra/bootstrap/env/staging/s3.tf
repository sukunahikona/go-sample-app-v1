# 全層（auth、common、individual）の Terraform state を置く S3 バケットを作成する。
# ほかの層で terraform init する前に、一度だけ apply する。

locals {
  bucket_name = "${var.base.project_id}-tfstate-${var.base.environment}"
}

resource "aws_s3_bucket" "tfstate" {
  bucket = local.bucket_name

  # 削除保護がなければ、中身（state）があっても destroy やバケットの作り直しで削除される。
  force_destroy = !var.deletion_protection

  tags = {
    Name = local.bucket_name
  }
}

resource "aws_s3_bucket_versioning" "tfstate" {
  bucket = aws_s3_bucket.tfstate.id

  versioning_configuration {
    status = "Enabled"
  }
}

resource "aws_s3_bucket_server_side_encryption_configuration" "tfstate" {
  bucket = aws_s3_bucket.tfstate.id

  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm = "AES256"
    }
  }
}

resource "aws_s3_bucket_public_access_block" "tfstate" {
  bucket = aws_s3_bucket.tfstate.id

  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

# 古い版の state と、ロックファイルの削除マーカーがたまらないようにする。
resource "aws_s3_bucket_lifecycle_configuration" "tfstate" {
  bucket = aws_s3_bucket.tfstate.id

  rule {
    id     = "expire-old-versions"
    status = "Enabled"

    filter {}

    noncurrent_version_expiration {
      noncurrent_days = 90
    }

    expiration {
      expired_object_delete_marker = true
    }
  }

  depends_on = [aws_s3_bucket_versioning.tfstate]
}

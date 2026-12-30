# resource の一覧
#   aws_s3_bucket                                      : ログのバケット
#   aws_s3_bucket_public_access_block                  : パブリックアクセスをすべて拒否
#   aws_s3_bucket_server_side_encryption_configuration : 暗号化（SSE-S3）
#   aws_s3_bucket_lifecycle_configuration              : 保存期間を過ぎたログの削除
#   aws_s3_bucket_policy                               : ALB と CloudFront のログ配信の書き込み許可
#
# アクセスログの保存先。ALB のログは alb/、CloudFront のログは cloudfront/ に出る。
# ALB のログには CloudFront 側の IP が残り、閲覧者の IP は CloudFront のログに残る。
data "aws_caller_identity" "current" {}

resource "aws_s3_bucket" "logs" {
  bucket = "${local.name_prefix}-access-logs"

  # 削除保護がなければ、中身（ログ）があっても destroy で削除される。
  force_destroy = !var.deletion_protection

  tags = {
    Name = "${local.name_prefix}-access-logs"
  }
}

resource "aws_s3_bucket_public_access_block" "logs" {
  bucket = aws_s3_bucket.logs.id

  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

# ALB のアクセスログは SSE-S3 にしか対応していない。
resource "aws_s3_bucket_server_side_encryption_configuration" "logs" {
  bucket = aws_s3_bucket.logs.id

  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm = "AES256"
    }
  }
}

resource "aws_s3_bucket_lifecycle_configuration" "logs" {
  bucket = aws_s3_bucket.logs.id

  rule {
    id     = "expire-logs"
    status = "Enabled"

    filter {}

    expiration {
      days = var.alb.log_retention_days
    }
  }
}

# AWS のログ配信サービスはロールを持てないので、バケット側で書き込みを許可する。
data "aws_iam_policy_document" "logs" {
  statement {
    sid       = "AlbAccessLogs"
    actions   = ["s3:PutObject"]
    resources = ["${aws_s3_bucket.logs.arn}/alb/AWSLogs/${data.aws_caller_identity.current.account_id}/*"]

    principals {
      type        = "Service"
      identifiers = ["logdelivery.elasticloadbalancing.amazonaws.com"]
    }
  }

  statement {
    sid       = "CloudFrontAccessLogs"
    actions   = ["s3:PutObject"]
    resources = ["${aws_s3_bucket.logs.arn}/cloudfront/*"]

    principals {
      type        = "Service"
      identifiers = ["delivery.logs.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "s3:x-amz-acl"
      values   = ["bucket-owner-full-control"]
    }

    condition {
      test     = "StringEquals"
      variable = "aws:SourceAccount"
      values   = [data.aws_caller_identity.current.account_id]
    }

    condition {
      test     = "ArnLike"
      variable = "aws:SourceArn"
      values   = ["arn:aws:logs:us-east-1:${data.aws_caller_identity.current.account_id}:delivery-source:*"]
    }
  }
}

resource "aws_s3_bucket_policy" "logs" {
  bucket = aws_s3_bucket.logs.id
  policy = data.aws_iam_policy_document.logs.json

  depends_on = [aws_s3_bucket_public_access_block.logs]
}

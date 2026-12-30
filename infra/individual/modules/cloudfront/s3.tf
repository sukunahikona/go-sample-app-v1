# /s3-static で配信するファイルの置き場所。
resource "aws_s3_bucket" "static" {
  bucket = "${local.name_prefix}-s3-static"

  # 削除保護がなければ、中身があっても destroy で削除される。
  force_destroy = !var.deletion_protection

  tags = {
    Name = "${local.name_prefix}-s3-static"
  }
}

resource "aws_s3_bucket_public_access_block" "static" {
  bucket = aws_s3_bucket.static.id

  block_public_acls       = true
  block_public_policy     = true
  ignore_public_acls      = true
  restrict_public_buckets = true
}

resource "aws_cloudfront_origin_access_control" "static" {
  name                              = "${local.name_prefix}-s3-static"
  origin_access_control_origin_type = "s3"
  signing_behavior                  = "always"
  signing_protocol                  = "sigv4"
}

# CloudFront は IAM ロールを持てないので、バケット側で読み取りを許可する。
# 許可するのは、このディストリビューションからの読み取りだけ。
data "aws_iam_policy_document" "static" {
  statement {
    sid       = "AllowCloudFrontRead"
    actions   = ["s3:GetObject"]
    resources = ["${aws_s3_bucket.static.arn}/s3-static/*"]

    principals {
      type        = "Service"
      identifiers = ["cloudfront.amazonaws.com"]
    }

    condition {
      test     = "StringEquals"
      variable = "AWS:SourceArn"
      values   = [aws_cloudfront_distribution.this.arn]
    }
  }
}

resource "aws_s3_bucket_policy" "static" {
  bucket = aws_s3_bucket.static.id
  policy = data.aws_iam_policy_document.static.json

  depends_on = [aws_s3_bucket_public_access_block.static]
}

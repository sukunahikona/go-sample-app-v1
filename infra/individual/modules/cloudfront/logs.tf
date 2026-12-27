# CloudFront のアクセスログ（閲覧者の IP とパスが残る）。配信の設定はバージニア北部で作る。
#
#   配信元（ディストリビューション） ─┬─> S3（常に有効）
#                                     └─> CloudWatch Logs（cloudwatch_access_logs.enabled のとき）

resource "aws_cloudwatch_log_delivery_source" "this" {
  provider = aws.us_east_1

  name         = "${local.name_prefix}-cloudfront-access-logs"
  log_type     = "ACCESS_LOGS"
  resource_arn = aws_cloudfront_distribution.this.arn
}

# ---------- S3 への配信 ----------
resource "aws_cloudwatch_log_delivery_destination" "s3" {
  provider = aws.us_east_1

  name          = "${local.name_prefix}-cloudfront-logs-s3"
  output_format = "json"

  delivery_destination_configuration {
    destination_resource_arn = "${var.log_bucket_arn}/cloudfront"
  }
}

resource "aws_cloudwatch_log_delivery" "this" {
  provider = aws.us_east_1

  delivery_source_name     = aws_cloudwatch_log_delivery_source.this.name
  delivery_destination_arn = aws_cloudwatch_log_delivery_destination.s3.arn

  s3_delivery_configuration = [{
    suffix_path                 = "/{yyyy}/{MM}/{dd}"
    enable_hive_compatible_path = false
  }]
}

# ---------- CloudWatch Logs への配信（開発中の調査用） ----------
# ロググループ名に使えるのは英数字、_、- だけ。
resource "aws_cloudwatch_log_group" "access" {
  count    = var.cloudwatch_access_logs.enabled ? 1 : 0
  provider = aws.us_east_1

  name              = "${local.name_prefix}-cloudfront-access-logs"
  retention_in_days = var.cloudwatch_access_logs.retention_days
}

resource "aws_cloudwatch_log_delivery_destination" "cloudwatch" {
  count    = var.cloudwatch_access_logs.enabled ? 1 : 0
  provider = aws.us_east_1

  name          = "${local.name_prefix}-cloudfront-logs-cwl"
  output_format = "json"

  delivery_destination_configuration {
    destination_resource_arn = aws_cloudwatch_log_group.access[0].arn
  }
}

resource "aws_cloudwatch_log_delivery" "cloudwatch" {
  count    = var.cloudwatch_access_logs.enabled ? 1 : 0
  provider = aws.us_east_1

  delivery_source_name     = aws_cloudwatch_log_delivery_source.this.name
  delivery_destination_arn = aws_cloudwatch_log_delivery_destination.cloudwatch[0].arn

  # 同じ配信元への配信は、並行させず順番に作る。
  depends_on = [aws_cloudwatch_log_delivery.this]
}

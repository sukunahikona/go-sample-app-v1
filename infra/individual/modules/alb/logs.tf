# ALB のアクセスログを CloudWatch Logs にも出す（開発中の調査用）。
# S3 への出力は、alb.tf の access_logs と s3.tf で常に有効にしている。

resource "aws_cloudwatch_log_group" "access" {
  count = var.cloudwatch_access_logs.enabled ? 1 : 0

  name              = "${local.name_prefix}-alb-access-logs"
  retention_in_days = var.cloudwatch_access_logs.retention_days
}

resource "aws_cloudwatch_log_delivery_source" "access" {
  count = var.cloudwatch_access_logs.enabled ? 1 : 0

  name         = "${local.name_prefix}-alb-access-logs"
  log_type     = "ALB_ACCESS_LOGS"
  resource_arn = aws_lb.this.arn
}

resource "aws_cloudwatch_log_delivery_destination" "cloudwatch" {
  count = var.cloudwatch_access_logs.enabled ? 1 : 0

  name          = "${local.name_prefix}-alb-logs-cwl"
  output_format = "json"

  delivery_destination_configuration {
    destination_resource_arn = aws_cloudwatch_log_group.access[0].arn
  }
}

resource "aws_cloudwatch_log_delivery" "cloudwatch" {
  count = var.cloudwatch_access_logs.enabled ? 1 : 0

  delivery_source_name     = aws_cloudwatch_log_delivery_source.access[0].name
  delivery_destination_arn = aws_cloudwatch_log_delivery_destination.cloudwatch[0].arn
}

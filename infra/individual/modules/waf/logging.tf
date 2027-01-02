# WAF のログ。拒否（BLOCK）と記録（COUNT）に当たったリクエストだけを CloudWatch Logs に出す。
# 通したリクエストは CloudFront のアクセスログにあるので、ここには出さない（費用を抑える）。
#
# CloudFront 用の Web ACL のログは us-east-1 に出る。ロググループ名は aws-waf-logs- で始める必要がある。
resource "aws_cloudwatch_log_group" "waf" {
  provider = aws.us_east_1

  name              = "aws-waf-logs-${local.name}"
  retention_in_days = var.waf.log_retention_days
}

resource "aws_wafv2_web_acl_logging_configuration" "this" {
  provider = aws.us_east_1

  resource_arn            = aws_wafv2_web_acl.this.arn
  log_destination_configs = [aws_cloudwatch_log_group.waf.arn]

  logging_filter {
    default_behavior = "DROP"

    filter {
      behavior    = "KEEP"
      requirement = "MEETS_ANY"

      condition {
        action_condition {
          action = "BLOCK"
        }
      }

      condition {
        action_condition {
          action = "COUNT"
        }
      }

      condition {
        action_condition {
          action = "EXCLUDED_AS_COUNT"
        }
      }
    }
  }
}

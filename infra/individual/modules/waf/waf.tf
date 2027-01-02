# CloudFront の前で、リクエストを検査する WAF（Web ACL）。
#
#   閲覧者 ──> WAF ──> CloudFront ──> オリジン
#               └─ ルールを priority の小さい順に調べ、止めるルールに当たったら 403
#
# 順番 | 動作 | ルール                                 | 対象
#   0  | 拒否 | block-outside-allowed-countries        | 許可した国（allowed_countries）以外
#  10  | 拒否 | AWSManagedRulesAmazonIpReputationList  | 不審な接続元の IP
#  20  | 拒否 | rate-limit                             | 同じ IP からの大量アクセス
#  30  | 拒否 | AWSManagedRulesCommonRuleSet           | XSS などの一般的な攻撃
#  40  | 拒否 | AWSManagedRulesKnownBadInputsRuleSet   | 既知の脆弱性を狙う入力
#  50  | 記録 | rate-watch                             | 上限より低い回数での大量アクセス（上限の調整用）
#  60  | 記録 | AWSManagedRulesAnonymousIpList         | VPN、プロキシ、Tor、クラウドの IP
#  70  | 記録 | AWSManagedRulesSQLiRuleSet             | SQL インジェクション
#  80  | 記録 | AWSManagedRulesLinuxRuleSet            | Linux のファイルを読み出そうとする入力
#
# 記録（Count）のルールは止めない。正しい利用者も当たりうるので、件数を見てから拒否にするか決める。
# 拒否のルールも、var.waf.block を false にすると記録だけになる（国の制限は常に拒否）。
#
# 拒否・記録に当たったリクエストは、CloudWatch Logs に出す（logging.tf）。
#
# CloudFront 用の Web ACL は us-east-1 にしか作れない。

terraform {
  required_providers {
    aws = {
      source                = "hashicorp/aws"
      configuration_aliases = [aws.us_east_1]
    }
  }
}

locals {
  name = "${var.base.project_id}-${var.base.environment}-cloudfront"

  # AWS が管理するルールグループ。count_only のものは、記録だけする。
  managed_rule_groups = {
    AWSManagedRulesAmazonIpReputationList = { priority = 10, count_only = false }
    AWSManagedRulesCommonRuleSet          = { priority = 30, count_only = false }
    AWSManagedRulesKnownBadInputsRuleSet  = { priority = 40, count_only = false }
    AWSManagedRulesAnonymousIpList        = { priority = 60, count_only = true }
    AWSManagedRulesSQLiRuleSet            = { priority = 70, count_only = true }
    AWSManagedRulesLinuxRuleSet           = { priority = 80, count_only = true }
  }

  # 同じ IP からのリクエストが、5 分間で limit を超えたら当たるルール。
  rate_rules = {
    rate-limit = { priority = 20, limit = var.waf.rate_limit, count_only = false }
    rate-watch = { priority = 50, limit = var.waf.rate_watch_limit, count_only = true }
  }
}

resource "aws_wafv2_web_acl" "this" {
  provider = aws.us_east_1

  name        = local.name
  description = "Protect the CloudFront distribution" # 日本語は使えない
  scope       = "CLOUDFRONT"

  # どのルールにも当たらなければ通す。
  default_action {
    allow {}
  }

  # Cookie（セッション ID）と Authorization は、ログやサンプルに値を残さない。
  data_protection_config {
    data_protection {
      action = "SUBSTITUTION"

      field {
        field_type = "SINGLE_HEADER"
        field_keys = ["cookie", "authorization"]
      }
    }
  }

  # 許可した国以外は拒否する。
  rule {
    name     = "block-outside-allowed-countries"
    priority = 0

    action {
      block {}
    }

    statement {
      not_statement {
        statement {
          geo_match_statement {
            country_codes = var.waf.allowed_countries
          }
        }
      }
    }

    visibility_config {
      cloudwatch_metrics_enabled = true
      metric_name                = "block-outside-allowed-countries"
      sampled_requests_enabled   = true
    }
  }

  dynamic "rule" {
    for_each = local.rate_rules

    content {
      name     = rule.key
      priority = rule.value.priority

      action {
        dynamic "block" {
          for_each = var.waf.block && !rule.value.count_only ? [true] : []
          content {}
        }

        dynamic "count" {
          for_each = var.waf.block && !rule.value.count_only ? [] : [true]
          content {}
        }
      }

      statement {
        rate_based_statement {
          limit              = rule.value.limit
          aggregate_key_type = "IP"
        }
      }

      visibility_config {
        cloudwatch_metrics_enabled = true
        metric_name                = rule.key
        sampled_requests_enabled   = true
      }
    }
  }

  dynamic "rule" {
    for_each = local.managed_rule_groups

    content {
      name     = rule.key
      priority = rule.value.priority

      # ルールグループは、中のルールの動作を「そのまま（none）」か「記録だけ（count）」かで指定する。
      override_action {
        dynamic "none" {
          for_each = var.waf.block && !rule.value.count_only ? [true] : []
          content {}
        }

        dynamic "count" {
          for_each = var.waf.block && !rule.value.count_only ? [] : [true]
          content {}
        }
      }

      statement {
        managed_rule_group_statement {
          name        = rule.key
          vendor_name = "AWS"
        }
      }

      visibility_config {
        cloudwatch_metrics_enabled = true
        metric_name                = rule.key
        sampled_requests_enabled   = true
      }
    }
  }

  visibility_config {
    cloudwatch_metrics_enabled = true
    metric_name                = local.name
    sampled_requests_enabled   = true
  }

  tags = {
    Name = local.name
  }
}

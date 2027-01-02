# CloudFront の設定。中心は下の aws_cloudfront_distribution（ディストリビューション）。
#
#   閲覧者 ──HTTPS──> ディストリビューション
#                       ├─ /s3-static/* ──> オリジン "s3-static"（S3。OAC で署名して取得）
#                       └─ それ以外     ──> オリジン "alb"（内部 ALB。VPC オリジンで接続）
#
#   オリジン   : 取得先（どこから取るか）
#   ビヘイビア : パスごとのルール（どのオリジンに、どう渡してキャッシュするか）
#
# 関連ファイル: s3.tf（静的ファイルのバケット）、acm.tf（証明書）、logs.tf（アクセスログ）

locals {
  name_prefix = "${var.base.project_id}-${var.base.environment}"
}

# ============================================================
# ディストリビューションから参照する部品
# ============================================================

# ビヘイビアで使う AWS 管理のポリシー。disabled はキャッシュなし（ALB 用）。
data "aws_cloudfront_cache_policy" "disabled" {
  name = "Managed-CachingDisabled"
}

# キャッシュあり（S3 用）。
data "aws_cloudfront_cache_policy" "optimized" {
  name = "Managed-CachingOptimized"
}

# ヘッダー、Cookie、クエリをすべてアプリに渡す。
data "aws_cloudfront_origin_request_policy" "all_viewer" {
  name = "Managed-AllViewer"
}

# 閲覧者の IP をヘッダーに入れる関数。既定のビヘイビアで使う。
resource "aws_cloudfront_function" "viewer_ip" {
  name    = "${local.name_prefix}-viewer-ip"
  runtime = "cloudfront-js-2.0"
  publish = true
  code    = file("${path.module}/viewer_ip.js")
}

# private subnet の内部 ALB に接続するための VPC オリジン。オリジン "alb" で使う。
resource "aws_cloudfront_vpc_origin" "alb" {
  vpc_origin_endpoint_config {
    name                   = "${local.name_prefix}-alb"
    arn                    = var.alb_arn
    http_port              = 80
    https_port             = 443
    origin_protocol_policy = "http-only"

    origin_ssl_protocols {
      items    = ["TLSv1.2"]
      quantity = 1
    }
  }
}

# ============================================================
# ディストリビューション（本体）
# ============================================================
resource "aws_cloudfront_distribution" "this" {
  enabled         = true
  is_ipv6_enabled = true
  comment         = local.name_prefix
  aliases         = [var.cloudfront.domain_name]
  price_class     = "PriceClass_200"
  http_version    = "http2and3"
  web_acl_id      = var.web_acl_arn # WAF（国の制限もここで行う）

  # ---------- オリジン "alb": アプリ（内部 ALB） ----------
  origin {
    origin_id   = "alb"
    domain_name = var.alb_dns_name

    vpc_origin_config {
      vpc_origin_id = aws_cloudfront_vpc_origin.alb.id
    }

    # ALB へのリクエストに付けるカスタムヘッダー。
    dynamic "custom_header" {
      for_each = var.cloudfront.custom_headers

      content {
        name  = custom_header.key
        value = custom_header.value
      }
    }
  }

  # ---------- オリジン "s3-static": 静的ファイル（S3） ----------
  origin {
    origin_id                = "s3-static"
    domain_name              = aws_s3_bucket.static.bucket_regional_domain_name
    origin_access_control_id = aws_cloudfront_origin_access_control.static.id
  }

  # ---------- ビヘイビア（既定）: ほかに一致しないパスはすべて "alb" ----------
  # 動的なページなのでキャッシュしない。
  default_cache_behavior {
    target_origin_id         = "alb"
    viewer_protocol_policy   = "redirect-to-https"
    allowed_methods          = ["DELETE", "GET", "HEAD", "OPTIONS", "PATCH", "POST", "PUT"]
    cached_methods           = ["GET", "HEAD"]
    cache_policy_id          = data.aws_cloudfront_cache_policy.disabled.id
    origin_request_policy_id = data.aws_cloudfront_origin_request_policy.all_viewer.id
    compress                 = true

    function_association {
      event_type   = "viewer-request"
      function_arn = aws_cloudfront_function.viewer_ip.arn
    }
  }

  # ---------- ビヘイビア: /s3-static/* は "s3-static" ----------
  # S3 のオブジェクトのキーも s3-static/ で始める。
  ordered_cache_behavior {
    path_pattern           = "/s3-static/*"
    target_origin_id       = "s3-static"
    viewer_protocol_policy = "redirect-to-https"
    allowed_methods        = ["GET", "HEAD"]
    cached_methods         = ["GET", "HEAD"]
    cache_policy_id        = data.aws_cloudfront_cache_policy.optimized.id
    compress               = true
  }

  # ---------- 地域制限と証明書 ----------
  restrictions {
    geo_restriction {
      restriction_type = "none"
    }
  }

  viewer_certificate {
    acm_certificate_arn      = aws_acm_certificate_validation.this.certificate_arn
    ssl_support_method       = "sni-only"
    minimum_protocol_version = "TLSv1.2_2021"
  }

  tags = {
    Name = local.name_prefix
  }
}

# ============================================================
# 独自ドメインをディストリビューションに向ける DNS レコード
# ============================================================
resource "aws_route53_record" "alias" {
  for_each = toset(["A", "AAAA"])

  zone_id = data.aws_route53_zone.this.zone_id
  name    = var.cloudfront.domain_name
  type    = each.value

  alias {
    name                   = aws_cloudfront_distribution.this.domain_name
    zone_id                = aws_cloudfront_distribution.this.hosted_zone_id
    evaluate_target_health = false
  }
}

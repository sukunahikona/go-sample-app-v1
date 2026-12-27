# CloudFront に設定する証明書（バージニア北部）と、Route53 での DNS 検証。
data "aws_route53_zone" "this" {
  name = var.cloudfront.zone_name
}

resource "aws_acm_certificate" "this" {
  provider = aws.us_east_1

  domain_name       = var.cloudfront.domain_name
  validation_method = "DNS"

  tags = {
    Name = var.cloudfront.domain_name
  }

  lifecycle {
    create_before_destroy = true
  }
}

# 検証用の CNAME レコード。
resource "aws_route53_record" "validation" {
  for_each = {
    for o in aws_acm_certificate.this.domain_validation_options : o.domain_name => o
  }

  zone_id         = data.aws_route53_zone.this.zone_id
  name            = each.value.resource_record_name
  type            = each.value.resource_record_type
  records         = [each.value.resource_record_value]
  ttl             = 300
  allow_overwrite = true
}

# 検証が終わるまで待つ。
resource "aws_acm_certificate_validation" "this" {
  provider = aws.us_east_1

  certificate_arn         = aws_acm_certificate.this.arn
  validation_record_fqdns = [for r in aws_route53_record.validation : r.fqdn]
}

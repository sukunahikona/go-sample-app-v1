output "alb_arn" {
  value = aws_lb.this.arn
}

output "alb_dns_name" {
  value = aws_lb.this.dns_name
}

output "security_group_id" {
  value = aws_security_group.alb.id
}

# ECS サービスは、リスナー（のルール）に紐づいた後のターゲットグループしか使えない。
output "target_group_arn" {
  value      = aws_lb_target_group.app.arn
  depends_on = [aws_lb_listener_rule.from_cloudfront]
}

output "log_bucket_name" {
  value = aws_s3_bucket.logs.id
}

output "log_bucket_arn" {
  value      = aws_s3_bucket.logs.arn
  depends_on = [aws_s3_bucket_policy.logs]
}

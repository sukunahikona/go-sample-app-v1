output "url" {
  value = "https://${var.cf.domain_name}"
}

output "static_bucket_name" {
  value = aws_s3_bucket.static.id
}

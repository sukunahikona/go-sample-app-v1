# Athena の画面の「保存したクエリ」から開いて使う。時刻とパーティションの日付は UTC。
locals {
  # 昨日と今日（UTC）に絞る条件。
  recent = "day >= date_format(current_date - interval '1' day, '%Y/%m/%d')"

  queries = {
    "cloudfront-status-by-path" = <<-SQL
      -- パスとステータスコードごとの件数
      SELECT sc_status, cs_method, cs_uri_stem, count(*) AS requests
      FROM cloudfront_access_logs
      WHERE ${local.recent}
      GROUP BY 1, 2, 3
      ORDER BY requests DESC
      LIMIT 100
    SQL

    "cloudfront-errors" = <<-SQL
      -- 4xx と 5xx のリクエスト（閲覧者の IP つき。WAF の拒否は 403）
      SELECT log_date, log_time, c_ip, sc_status, cs_method, cs_uri_stem, cs_uri_query,
             x_edge_detailed_result_type, cs_user_agent
      FROM cloudfront_access_logs
      WHERE ${local.recent} AND sc_status >= 400
      ORDER BY log_date DESC, log_time DESC
      LIMIT 100
    SQL

    "alb-errors-and-slow" = <<-SQL
      -- ALB の 4xx、5xx と、1 秒以上かかったリクエスト
      -- matched_rule_priority は、1 が CloudFront のヘッダに一致、0 がデフォルト（403）
      SELECT time, elb_status_code, target_status_code, matched_rule_priority,
             target_processing_time, request_verb, request_url
      FROM alb_access_logs
      WHERE ${local.recent} AND (elb_status_code >= 400 OR target_processing_time >= 1)
      ORDER BY time DESC
      LIMIT 100
    SQL
  }
}

resource "aws_athena_named_query" "this" {
  for_each = local.queries

  name      = each.key
  workgroup = aws_athena_workgroup.logs.name
  database  = aws_glue_catalog_database.logs.name
  query     = each.value
}

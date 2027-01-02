locals {
  alb_location        = "s3://${var.log_bucket_name}/alb/AWSLogs/${data.aws_caller_identity.current.account_id}/elasticloadbalancing/${data.aws_region.current.region}"
  cloudfront_location = "s3://${var.log_bucket_name}/cloudfront"

  # 日付ごとのフォルダ（yyyy/MM/dd）を、day 列として扱う。範囲はログの保存期間に合わせる。
  partition_projection = {
    "EXTERNAL"                     = "TRUE"
    "projection.enabled"           = "true"
    "projection.day.type"          = "date"
    "projection.day.format"        = "yyyy/MM/dd"
    "projection.day.range"         = "NOW-${var.log_retention_days}DAYS,NOW"
    "projection.day.interval"      = "1"
    "projection.day.interval.unit" = "DAYS"
  }

  # ALB のログの列。順番は、下の input.regex のかっこの順番と一致させる。
  alb_columns = [
    ["type", "string"],
    ["time", "string"],
    ["elb", "string"],
    ["client_ip", "string"],
    ["client_port", "int"],
    ["target_ip", "string"],
    ["target_port", "int"],
    ["request_processing_time", "double"],
    ["target_processing_time", "double"],
    ["response_processing_time", "double"],
    ["elb_status_code", "int"],
    ["target_status_code", "string"],
    ["received_bytes", "bigint"],
    ["sent_bytes", "bigint"],
    ["request_verb", "string"],
    ["request_url", "string"],
    ["request_proto", "string"],
    ["user_agent", "string"],
    ["ssl_cipher", "string"],
    ["ssl_protocol", "string"],
    ["target_group_arn", "string"],
    ["trace_id", "string"],
    ["domain_name", "string"],
    ["chosen_cert_arn", "string"],
    ["matched_rule_priority", "string"],
    ["request_creation_time", "string"],
    ["actions_executed", "string"],
    ["redirect_url", "string"],
    ["lambda_error_reason", "string"],
    ["target_port_list", "string"],
    ["target_status_code_list", "string"],
    ["classification", "string"],
    ["classification_reason", "string"],
    ["conn_trace_id", "string"],
    ["transformed_host", "string"],
    ["transformed_uri", "string"],
    ["request_transform_status", "string"],
    ["ip_address", "string"],
  ]

  # AWS のドキュメント（ALB のアクセスログを Athena で読む）の正規表現。
  alb_regex = "([^ ]*) ([^ ]*) ([^ ]*) ([^ ]*):([0-9]*) ([^ ]*)[:-]([0-9]*) ([-.0-9]*) ([-.0-9]*) ([-.0-9]*) (|[-0-9]*) (-|[-0-9]*) ([-0-9]*) ([-0-9]*) \"([^ ]*) (.*) (- |[^ ]*)\" \"([^\"]*)\" ([A-Z0-9-_]+) ([A-Za-z0-9.-]*) ([^ ]*) \"([^\"]*)\" \"([^\"]*)\" \"([^\"]*)\" ([-.0-9]*) ([^ ]*) \"([^\"]*)\" \"([^\"]*)\" \"([^ ]*)\" \"([^\\s]+?)\" \"([^\\s]+)\" \"([^ ]*)\" \"([^ ]*)\" ?([^ ]*)?(?: \"([^\"]*)\" \"([^\"]*)\" \"([^\"]*)\")?(?: ([^ ]*))? ?( .*)?"

  # CloudFront のログ（JSON）の [列名, ログの項目名, 型]。
  cloudfront_columns = [
    ["log_date", "date", "string"],
    ["log_time", "time", "string"],
    ["x_edge_location", "x-edge-location", "string"],
    ["sc_bytes", "sc-bytes", "bigint"],
    ["c_ip", "c-ip", "string"], # 閲覧者の IP
    ["cs_method", "cs-method", "string"],
    ["cs_host", "cs(Host)", "string"],
    ["cs_uri_stem", "cs-uri-stem", "string"],
    ["sc_status", "sc-status", "int"],
    ["cs_referer", "cs(Referer)", "string"],
    ["cs_user_agent", "cs(User-Agent)", "string"],
    ["cs_uri_query", "cs-uri-query", "string"],
    ["cs_cookie", "cs(Cookie)", "string"],
    ["x_edge_result_type", "x-edge-result-type", "string"],
    ["x_edge_request_id", "x-edge-request-id", "string"],
    ["x_host_header", "x-host-header", "string"],
    ["cs_protocol", "cs-protocol", "string"],
    ["cs_bytes", "cs-bytes", "bigint"],
    ["time_taken", "time-taken", "double"],
    ["x_forwarded_for", "x-forwarded-for", "string"],
    ["ssl_protocol", "ssl-protocol", "string"],
    ["ssl_cipher", "ssl-cipher", "string"],
    ["x_edge_response_result_type", "x-edge-response-result-type", "string"],
    ["cs_protocol_version", "cs-protocol-version", "string"],
    ["fle_status", "fle-status", "string"],
    ["fle_encrypted_fields", "fle-encrypted-fields", "string"],
    ["c_port", "c-port", "int"],
    ["time_to_first_byte", "time-to-first-byte", "double"],
    ["x_edge_detailed_result_type", "x-edge-detailed-result-type", "string"],
    ["sc_content_type", "sc-content-type", "string"],
    ["sc_content_len", "sc-content-len", "string"], # 値がないと "-"
    ["sc_range_start", "sc-range-start", "string"],
    ["sc_range_end", "sc-range-end", "string"],
  ]
}

resource "aws_glue_catalog_table" "alb" {
  name          = "alb_access_logs"
  database_name = aws_glue_catalog_database.logs.name
  table_type    = "EXTERNAL_TABLE"

  parameters = merge(local.partition_projection, {
    "storage.location.template" = "${local.alb_location}/$${day}"
  })

  partition_keys {
    name = "day"
    type = "string"
  }

  storage_descriptor {
    location      = "${local.alb_location}/"
    input_format  = "org.apache.hadoop.mapred.TextInputFormat"
    output_format = "org.apache.hadoop.hive.ql.io.HiveIgnoreKeyTextOutputFormat"

    ser_de_info {
      serialization_library = "org.apache.hadoop.hive.serde2.RegexSerDe"
      parameters = {
        "serialization.format" = "1"
        "input.regex"          = local.alb_regex
      }
    }

    dynamic "columns" {
      for_each = local.alb_columns

      content {
        name = columns.value[0]
        type = columns.value[1]
      }
    }
  }
}

resource "aws_glue_catalog_table" "cloudfront" {
  name          = "cloudfront_access_logs"
  database_name = aws_glue_catalog_database.logs.name
  table_type    = "EXTERNAL_TABLE"

  parameters = merge(local.partition_projection, {
    "storage.location.template" = "${local.cloudfront_location}/$${day}"
  })

  partition_keys {
    name = "day"
    type = "string"
  }

  storage_descriptor {
    location      = "${local.cloudfront_location}/"
    input_format  = "org.apache.hadoop.mapred.TextInputFormat"
    output_format = "org.apache.hadoop.hive.ql.io.HiveIgnoreKeyTextOutputFormat"

    # 項目名の "-" や "()" は列名に使えないので、mapping で列名に対応させる。
    ser_de_info {
      serialization_library = "org.openx.data.jsonserde.JsonSerDe"
      parameters            = { for c in local.cloudfront_columns : "mapping.${c[0]}" => c[1] }
    }

    dynamic "columns" {
      for_each = local.cloudfront_columns

      content {
        name = columns.value[0]
        type = columns.value[2]
      }
    }
  }
}

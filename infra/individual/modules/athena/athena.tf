# ALB と CloudFront のアクセスログ（S3）を、Athena の SQL で調べるための設定。
#
#   S3 のログ ──> Glue のテーブル（読み方の定義） ──> Athena で SQL ──> 結果は S3 の athena-results/
#
# ファイル
#   athena.tf  : ワークグループ（クエリの実行設定）と、データベース
#   tables.tf  : テーブル（ALB、CloudFront）
#   queries.tf : 保存済みのクエリ
#
# テーブルはパーティション射影を使うので、ログが増えても登録の操作はいらない。
# 日付は day 列（UTC、'yyyy/MM/dd'）で絞る。絞ると、読むファイルが減る。

data "aws_caller_identity" "current" {}
data "aws_region" "current" {}

locals {
  name_prefix = "${var.base.project_id}-${var.base.environment}"
  database    = replace("${local.name_prefix}_logs", "-", "_")
}

resource "aws_athena_workgroup" "logs" {
  name          = "${local.name_prefix}-logs"
  force_destroy = true # クエリの履歴が残っていても destroy できる

  configuration {
    enforce_workgroup_configuration = true

    result_configuration {
      # ログと同じバケットに置くので、保存期間を過ぎると結果も消える。
      output_location = "s3://${var.log_bucket_name}/athena-results/"

      encryption_configuration {
        encryption_option = "SSE_S3"
      }
    }
  }
}

resource "aws_glue_catalog_database" "logs" {
  name = local.database
}

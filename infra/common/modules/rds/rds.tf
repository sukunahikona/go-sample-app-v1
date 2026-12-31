locals {
  name_prefix = "${var.base.project_id}-${var.base.environment}"
}

resource "aws_db_subnet_group" "this" {
  name       = "${local.name_prefix}-db-subnet-group"
  subnet_ids = var.private_subnet_ids

  tags = {
    Name = "${local.name_prefix}-db-subnet-group"
  }
}

# パスワードはここで生成して Secrets Manager に保存する。
# ephemeral と write-only 引数を使うので、Terraform の state には残らない。
ephemeral "random_password" "master" {
  length  = 32
  special = false
}

resource "aws_secretsmanager_secret" "master" {
  name_prefix = "${local.name_prefix}-db-master-"

  tags = {
    Name = "${local.name_prefix}-db-master"
  }
}

resource "aws_secretsmanager_secret_version" "master" {
  secret_id = aws_secretsmanager_secret.master.id
  secret_string_wo = jsonencode({
    username = var.db.master_username
    password = ephemeral.random_password.master.result
  })
  # パスワードを入れ替えるときは、この数値を上げる。
  secret_string_wo_version = var.db.password_version
}

# 保存した値を読み戻して使うので、DB には常にシークレットと同じ値が設定される。
ephemeral "aws_secretsmanager_secret_version" "master" {
  secret_id = aws_secretsmanager_secret_version.master.secret_id
}

# アプリが接続する DB ユーザー app_user のシークレット。マスターユーザーは表の作成などの管理にだけ使う。
# DB ユーザー自体は Terraform では作れないので、このパスワードを指定して app/db/init/04_app_user.sql を実行する。
ephemeral "random_password" "app" {
  length  = 32
  special = false
}

resource "aws_secretsmanager_secret" "app" {
  name_prefix = "${local.name_prefix}-db-app-"

  tags = {
    Name = "${local.name_prefix}-db-app"
  }
}

resource "aws_secretsmanager_secret_version" "app" {
  secret_id = aws_secretsmanager_secret.app.id
  secret_string_wo = jsonencode({
    username = "app_user"
    password = ephemeral.random_password.app.result
  })
  # 上げた場合は、04_app_user.sql を実行し直して DB のパスワードも合わせる。
  secret_string_wo_version = var.db.password_version
}

# プライマリ（読み書き）。multi_az で、別の AZ にフェイルオーバー用の待機系を持つ。
resource "aws_db_instance" "primary" {
  identifier     = "${local.name_prefix}-db"
  engine         = "postgres"
  engine_version = var.db.engine_version
  instance_class = var.db.instance_class

  allocated_storage = var.db.allocated_storage
  storage_type      = "gp3"
  storage_encrypted = true

  db_name             = var.db.name
  username            = var.db.master_username
  password_wo         = jsondecode(ephemeral.aws_secretsmanager_secret_version.master.secret_string)["password"]
  password_wo_version = var.db.password_version

  multi_az               = true
  db_subnet_group_name   = aws_db_subnet_group.this.name
  vpc_security_group_ids = [aws_security_group.db.id]
  publicly_accessible    = false

  backup_retention_period = var.db.backup_retention_days
  deletion_protection     = var.db.deletion_protection
  # スナップショットを取る場合、同じ名前のものが残っていると destroy に失敗する。
  skip_final_snapshot       = !var.db.take_final_snapshot
  final_snapshot_identifier = "${local.name_prefix}-db-final"

  tags = {
    Name = "${local.name_prefix}-db"
  }
}

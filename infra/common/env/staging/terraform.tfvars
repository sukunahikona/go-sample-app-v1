# 全リソース共通。名前は "<project_id>-<environment>-..." の形になる。
base = {
  project_id  = "go-sample"
  environment = "staging"
  aws_region  = "ap-northeast-1"
}

vpc = {
  cidr = "10.21.0.0/16"

  # NAT Gateway は、先頭の public subnet に置く。
  public_subnets = [
    { cidr = "10.21.0.0/16", az = "ap-northeast-1a" },
    { cidr = "10.22.0.0/16", az = "ap-northeast-1c" },
  ]

  # RDS の条件のため、private subnet は 2 つ以上の AZ に分ける。
  private_subnets = [
    { cidr = "10.31.0.0/16", az = "ap-northeast-1a" },
    { cidr = "10.32.0.0/16", az = "ap-northeast-1c" },
  ]
}

db = {
  name              = "app"
  master_username   = "app"
  engine_version    = "17"
  instance_class    = "db.t4g.micro"
  allocated_storage = 20

  # 自動バックアップを残す日数。0 にすると無効になる。
  backup_retention_days = 7
  deletion_protection   = false

  # true にすると、DB の削除前にスナップショットを残す。
  # 変更は apply してから destroy すること（destroy は apply 済みの値を使う）。
  take_final_snapshot = false

  # パスワードを入れ替えるときは、この数値を上げる。
  password_version = 1
}

# 踏み台。arm64 の AMI を使うので、t4g などの Graviton 系を指定する。
bastion = {
  instance_type = "t4g.nano"
}
